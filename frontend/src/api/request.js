/**
 * リクエスト関連の API ラッパー
 */

import * as requestHandler from '../../wailsjs/go/presentation/RequestHandler';

/**
 * 共通エラーハンドリング
 * @param {Function} fn - 実行する関数
 * @returns {Promise<any>} 結果または例外
 */
async function handleError(fn) {
  try {
    const result = await fn();
    if (result?.Error) {
      throw new Error(result.Error.Message || result.Error.message || 'Unknown error');
    }
    return result;
  } catch (error) {
    console.error('API Error:', error);
    throw error;
  }
}

/**
 * リクエストを送信する
 * @param {object} input - リクエスト送信の入力
 * @returns {Promise<object>} レスポンス結果
 */
export async function sendRequest(input) {
  return handleError(() => requestHandler.SendRequest(input));
}

/**
 * curl コマンドを生成する
 * @param {object} input - curl 生成の入力
 * @returns {Promise<object>} curl コマンド
 */
export async function generateCurl(input) {
  return handleError(() => requestHandler.GenerateCurl(input));
}
