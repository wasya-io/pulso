/**
 * 履歴関連の API ラッパー
 */

import * as historyHandler from '../../wailsjs/go/presentation/HistoryHandler';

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
 * 履歴エントリを取得する
 * @param {string} historyID - 履歴 ID
 * @returns {Promise<object>} 履歴エントリ
 */
export async function getHistoryEntry(historyID) {
  return handleError(() => historyHandler.GetHistoryEntry(historyID));
}

/**
 * 履歴一覧を取得する
 * @param {number} offset - オフセット
 * @param {number} limit - 取得件数
 * @returns {Promise<object>} 履歴一覧
 */
export async function listHistory(offset = 0, limit = 50) {
  console.log('[history.js] listHistory called:', { offset, limit });
  const result = await handleError(() => historyHandler.ListHistory(offset, limit));
  console.log('[history.js] listHistory result:', { 
    entriesCount: result?.entries?.length || 0, 
    totalCount: result?.totalCount || 0 
  });
  return result;
}
