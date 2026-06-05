/**
 * リクエスト送信のユースケース
 */

import { requestStore } from '../stores/requestStore';
import { historyStore } from '../stores/historyStore';

/**
 * リクエストを送信する
 * @param {object} params - リクエスト送信のパラメータ
 * @param {string} params.collectionID - コレクション ID
 * @param {string} params.nodeID - ノード ID
 * @param {object} params.request - リクエスト
 * @returns {Promise<object>} レスポンス結果
 */
export async function sendRequest({ collectionID, nodeID, request }) {
  try {
    const input = {
      collectionId: collectionID,
      nodeId: nodeID,
      request: request,
    };

    const result = await requestStore.sendRequest(input);

    // 履歴を再読み込み（バックグラウンドで）
    historyStore.loadHistory().catch(err => {
      console.warn('Failed to reload history:', err);
    });

    return result;
  } catch (error) {
    console.error('Send request failed:', error);
    throw error;
  }
}

/**
 * curl コマンドを生成してクリップボードにコピーする
 * @param {object} params - curl 生成のパラメータ
 * @param {string} params.collectionID - コレクション ID
 * @param {string} params.nodeID - ノード ID
 * @param {object} params.request - リクエスト
 * @returns {Promise<string>} curl コマンド
 */
export async function generateAndCopyCurl({ collectionID, nodeID, request }) {
  try {
    const input = {
      collectionId: collectionID,
      nodeId: nodeID,
      request: request,
    };

    const curlCommand = await requestStore.generateCurl(input);

    // クリップボードにコピー
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(curlCommand);
    }

    return curlCommand;
  } catch (error) {
    console.error('Generate curl failed:', error);
    throw error;
  }
}
