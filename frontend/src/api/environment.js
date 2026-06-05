/**
 * 環境変数関連の API ラッパー
 */

import * as environmentHandler from '../../wailsjs/go/presentation/EnvironmentHandler';

/**
 * 共通エラーハンドリング
 * @param {Function} fn - 実行する関数
 * @returns {Promise<any>} 結果または例外
 */
async function handleError(fn) {
  try {
    const result = await fn();
    console.log('[environment API] Result:', result);
    
    // エラーチェック（大文字・小文字両方対応）
    if (result?.error || result?.Error) {
      const error = result.error || result.Error;
      const errorMessage = error.message || error.Message || 'Unknown error';
      console.error('[environment API] Error in result:', error);
      
      // エラーメッセージを日本語化
      let translatedMessage = errorMessage;
      if (errorMessage.includes('already exists')) {
        translatedMessage = 'この環境名は既に使用されています';
      } else if (errorMessage.includes('not found')) {
        translatedMessage = '環境が見つかりません';
      }
      
      throw new Error(translatedMessage);
    }
    
    return result;
  } catch (error) {
    console.error('[environment API] Exception:', error);
    throw error;
  }
}

/**
 * 環境を作成する
 * @param {object} input - 環境作成の入力
 * @returns {Promise<object>} 作成された環境
 */
export async function createEnvironment(input) {
  return handleError(() => environmentHandler.CreateEnvironment(input));
}

/**
 * 環境を更新する
 * @param {object} input - 環境更新の入力
 * @returns {Promise<object>} 更新された環境
 */
export async function updateEnvironment(input) {
  return handleError(() => environmentHandler.UpdateEnvironment(input));
}

/**
 * 環境を削除する
 * @param {string} environmentID - 環境 ID
 * @returns {Promise<object>} 結果
 */
export async function deleteEnvironment(environmentID) {
  return handleError(() => environmentHandler.DeleteEnvironment(environmentID));
}

/**
 * 環境をアクティブにする
 * @param {string} environmentID - 環境 ID
 * @returns {Promise<object>} 結果
 */
export async function setActiveEnvironment(environmentID) {
  return handleError(() => environmentHandler.SetActiveEnvironment(environmentID));
}

/**
 * 環境を取得する
 * @param {string} environmentID - 環境 ID
 * @returns {Promise<object>} 環境
 */
export async function getEnvironment(environmentID) {
  return handleError(() => environmentHandler.GetEnvironment(environmentID));
}

/**
 * 環境一覧を取得する
 * @returns {Promise<Array>} 環境のサマリー一覧
 */
export async function listEnvironments() {
  return handleError(() => environmentHandler.ListEnvironments());
}

/**
 * 現在アクティブな環境を取得する
 * @returns {Promise<object>} アクティブな環境
 */
export async function getActiveEnvironment() {
  return handleError(() => environmentHandler.GetActiveEnvironment());
}

/**
 * 指定されたノードに適用される全スコープの変数を取得する
 * @param {object} input - 変数取得の入力
 * @returns {Promise<Array>} 変数リスト
 */
export async function listVariablesForScope(input) {
  return handleError(() => environmentHandler.ListVariablesForScope(input));
}
