/**
 * コレクションランナー関連の API ラッパー
 */

import * as runnerHandler from '../../wailsjs/go/presentation/RunnerHandler';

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
 * コレクションを実行する
 * @param {object} input - コレクション実行の入力
 * @returns {Promise<object>} 実行結果
 */
export async function runCollection(input) {
  return handleError(() => runnerHandler.RunCollection(input));
}
