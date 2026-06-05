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
        update(state => ({
          ...state,
          collections: result.Collections || [],
          loading: false,
        }));
      } catch (error) {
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
     */
    async loadCollection(collectionID) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        const result = await collectionAPI.getCollection(collectionID);
        update(state => ({
          ...state,
          currentCollection: result.Collection,
          loading: false,
        }));
      } catch (error) {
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
        update(state => ({
          ...state,
          collections: [...state.collections, { id: result.Collection.ID, name: result.Collection.Name }],
          loading: false,
        }));
        return result.Collection;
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
     * フォルダを作成する
     * @param {string} collectionID - コレクション ID
     * @param {string} parentID - 親ノード ID
     * @param {string} name - フォルダ名
     */
    async createFolder(collectionID, parentID, name) {
      update(state => ({ ...state, loading: true, error: null }));
      try {
        await collectionAPI.createFolder(collectionID, parentID, name);
        // コレクションを再読み込み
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
        await collectionAPI.deleteCollection(collectionID);
        update(state => ({
          ...state,
          collections: state.collections.filter(c => c.id !== collectionID),
          currentCollection: state.currentCollection?.ID === collectionID ? null : state.currentCollection,
          loading: false,
        }));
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
