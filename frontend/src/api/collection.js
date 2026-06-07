/**
 * コレクション関連の API ラッパー
 */

import * as collectionHandler from '../../wailsjs/go/presentation/CollectionHandler';

/**
 * 共通エラーハンドリング
 * @param {Function} fn - 実行する関数
 * @returns {Promise<any>} 結果または例外
 */
async function handleError(fn) {
  try {
    const result = await fn();
    console.log('[API] Result:', result);
    
    // エラーチェック（複数の形式に対応）
    if (result?.error || result?.Error) {
      const error = result.error || result.Error;
      throw new Error(error.message || error.Message || 'Unknown error');
    }
    
    return result;
  } catch (error) {
    console.error('[API] Error:', error);
    throw error;
  }
}

/**
 * コレクションを作成する
 * @param {string} name - コレクション名
 * @returns {Promise<object>} 作成されたコレクション
 */
export async function createCollection(name) {
  return handleError(() => collectionHandler.CreateCollection(name));
}

/**
 * フォルダを作成する
 * @param {string} collectionID - コレクション ID
 * @param {string} parentID - 親ノード ID
 * @param {string} name - フォルダ名
 * @returns {Promise<object>} 作成されたノード
 */
export async function createFolder(collectionID, parentID, name) {
  return handleError(() => collectionHandler.CreateFolder(collectionID, parentID, name));
}

/**
 * ノードを削除する
 * @param {string} collectionID - コレクション ID
 * @param {string} nodeID - ノード ID
 * @returns {Promise<object>} 結果
 */
export async function deleteNode(collectionID, nodeID) {
  return handleError(() => collectionHandler.DeleteNode(collectionID, nodeID));
}

/**
 * リクエストを上書き更新する
 * @param {object} input - { collectionId, nodeId, name, request }
 */
export async function updateRequest(input) {
  return handleError(() => collectionHandler.UpdateRequest(input));
}

/**
 * ノードを移動する
 * @param {string} collectionID - コレクション ID
 * @param {string} nodeID - ノード ID
 * @param {string} newParentID - 新しい親ノード ID
 * @returns {Promise<object>} 結果
 */
export async function moveNode(collectionID, nodeID, newParentID) {
  return handleError(() => collectionHandler.MoveNode(collectionID, nodeID, newParentID));
}

/**
 * ノードを並び替える
 * @param {string} collectionID - コレクション ID
 * @param {string} parentID - 親ノード ID
 * @param {string[]} nodeIDs - ノード ID の配列（新しい順序）
 * @returns {Promise<object>} 結果
 */
export async function reorderNodes(collectionID, parentID, nodeIDs) {
  return handleError(() => collectionHandler.ReorderNodes(collectionID, parentID, nodeIDs));
}

/**
 * コレクションを削除する
 * @param {string} collectionID - コレクション ID
 * @returns {Promise<object>} 結果
 */
export async function deleteCollection(collectionID) {
  return handleError(() => collectionHandler.DeleteCollection(collectionID));
}

/**
 * リクエストを保存する
 * @param {object} input - リクエスト保存の入力
 * @returns {Promise<object>} 作成されたノード
 */
export async function saveRequest(input) {
  return handleError(() => collectionHandler.SaveRequest(input));
}

/**
 * コレクションを取得する
 * @param {string} collectionID - コレクション ID
 * @returns {Promise<object>} コレクション
 */
export async function getCollection(collectionID) {
  return handleError(() => collectionHandler.GetCollection(collectionID));
}

/**
 * コレクション一覧を取得する
 * @returns {Promise<Array>} コレクションのサマリー一覧
 */
export async function listCollections() {
  return handleError(() => collectionHandler.ListCollections());
}
