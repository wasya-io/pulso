/**
 * コレクション管理の状態管理 Store
 */

import { writable } from 'svelte/store';
import * as collectionAPI from '../../api/collection';

/**
 * コレクションストアの初期状態
 */
const initialState = {
  collections: [],
  currentCollection: null,
  selectedCollectionId: null,  // アクティブなコレクションID（青線の状態管理）
  selectedNodeId: null,
  loading: false,
  error: null,
};

/**
 * コレクションストア
 */
function createCollectionStore() {
  const { subscribe, set, update } = writable(initialState);

  return {
    subscribe,

    /**
     * コレクション一覧を読み込む
     */
    async loadCollections() {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.listCollections();
        console.log('[collectionStore] loadCollections result:', result);
        
        const collections = result.collections || result.Collections || [];
        update(state => ({
          ...state,
          collections: collections,
          loading: false,
        }));
      } catch (error) {
        console.error('[collectionStore] loadCollections error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
      }
    },

    /**
     * コレクションを読み込む
     * @param {string} collectionID - コレクション ID
     * @param {boolean} [select=false] - trueのときselectedCollectionIdも更新する
     */
    async loadCollection(collectionID, select = false) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.getCollection(collectionID);
        console.log('[collectionStore] loadCollection result:', result);
        
        const collection = result.collection || result.Collection;
        console.log('[collectionStore] loadCollection parsed:', collection?.id,
          'nodes count:', collection?.nodes?.length ?? 0);
        update(state => ({
          ...state,
          currentCollection: collection,
          // select=true のときのみ selectedCollectionId を更新
          ...(select ? { selectedCollectionId: collection?.id ?? state.selectedCollectionId } : {}),
          loading: false,
        }));
      } catch (error) {
        console.error('[collectionStore] loadCollection error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
      }
    },

    /**
     * コレクションを作成する
     * @param {string} name - コレクション名
     */
    async createCollection(name) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.createCollection(name);
        console.log('[collectionStore] createCollection result:', result);
        
        // Go からの戻り値の構造を確認
        const collection = result.collection || result.Collection;
        if (!collection) {
          throw new Error('Collection not returned from API');
        }
        
        // ID と Name の両方の形式に対応
        const id = collection.id || collection.ID;
        const collectionName = collection.name || collection.Name;
        
        update(state => ({
          ...state,
          collections: [...state.collections, { id, name: collectionName }],
          loading: false,
        }));
        return { id, name: collectionName };
      } catch (error) {
        console.error('[collectionStore] createCollection error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * リクエストを上書き更新する
     * @param {object} input - { collectionId, nodeId, name, request }
     */
    async updateRequest(input) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.updateRequest(input);
        await this.loadCollection(input.collectionId);
      } catch (error) {
        console.error('[collectionStore] updateRequest error:', error);
        update(state => ({ ...state, loading: false, error: error.message }));
        throw error;
      }
    },

    /**
     * ノードを削除する
     * @param {string} collectionID - コレクション ID
     * @param {string} nodeID - ノード ID
     */
    async deleteNode(collectionID, nodeID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.deleteNode(collectionID, nodeID);
        await this.loadCollection(collectionID);
      } catch (error) {
        console.error('[collectionStore] deleteNode error:', error);
        update(state => ({ ...state, loading: false, error: error.message }));
        throw error;
      }
    },

    /**
     * フォルダを作成する
     * @param {string} collectionID - コレクション ID
     * @param {string} parentID - 親ノード ID
     * @param {string} name - フォルダ名
     */
    async createFolder(collectionID, parentID, name) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.createFolder(collectionID, parentID, name);
        console.log('[collectionStore] createFolder result:', result);
        // コレクションを再読み込み
        await this.loadCollection(collectionID);
      } catch (error) {
        console.error('[collectionStore] createFolder error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * ノードを移動する
     * @param {string} collectionID - コレクション ID
     * @param {string} nodeID - ノード ID
     * @param {string} newParentID - 新しい親ノード ID
     */
    async moveNode(collectionID, nodeID, newParentID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.moveNode(collectionID, nodeID, newParentID);
        await this.loadCollection(collectionID);
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * ノードを並び替える
     * @param {string} collectionID - コレクション ID
     * @param {string} parentID - 親ノード ID
     * @param {string[]} nodeIDs - ノード ID の配列
     */
    async reorderNodes(collectionID, parentID, nodeIDs) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.reorderNodes(collectionID, parentID, nodeIDs);
        await this.loadCollection(collectionID);
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * コレクションを削除する
     * @param {string} collectionID - コレクション ID
     */
    async deleteCollection(collectionID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.deleteCollection(collectionID);
        console.log('[collectionStore] deleteCollection result:', result);
        
        update(state => ({
          ...state,
          collections: state.collections.filter(c => (c.id || c.ID) !== collectionID),
          currentCollection: (state.currentCollection?.ID || state.currentCollection?.id) === collectionID ? null : state.currentCollection,
          loading: false,
        }));
      } catch (error) {
        console.error('[collectionStore] deleteCollection error:', error);
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * リクエストを保存する
     * @param {object} input - リクエスト保存の入力
     */
    async saveRequest(input) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.saveRequest(input);
        await this.loadCollection(input.collectionId);
      } catch (error) {
        update(state => ({
          ...state,
          loading: false,
          error: error.message,
        }));
        throw error;
      }
    },

    /**
     * 現在のコレクションをクリアする（ツリーを折りたたむ）
     */
    clearCurrentCollection() {
      update(state => ({ ...state, currentCollection: null, selectedCollectionId: null }));
    },

    /**
     * 選択されたノードを設定する
     * @param {string} nodeId - ノード ID
     */
    selectNode(nodeId) {
      update(state => ({ ...state, selectedNodeId: nodeId }));
    },

    /**
     * ストアをリセットする
     */
    reset() {
      set(initialState);
    },
  };
}

export const collectionStore = createCollectionStore();
