/**
 * コレクションランナーのユースケース
 */

import * as runnerAPI from '../../api/runner';
import { historyStore } from '../stores/historyStore';

/**
 * コレクションを実行する
 * @param {object} params - コレクション実行のパラメータ
 * @param {Array} params.nodes - 実行するノードのリスト
 * @param {object} params.resolveCtx - 変数解決コンテキスト
 * @param {boolean} params.stopOnError - エラー時に停止するか
 * @param {Function} params.onProgress - 進捗コールバック (optional)
 * @returns {Promise<object>} 実行結果
 */
export async function runCollection({ nodes, resolveCtx, stopOnError = false, onProgress }) {
  try {
    const input = {
      nodes: nodes,
      resolveCtx: resolveCtx,
      stopOnError: stopOnError,
    };

    const result = await runnerAPI.runCollection(input);

    // 進捗通知（オプション）
    if (onProgress && result.Entries) {
      result.Entries.forEach(entry => {
        onProgress(entry);
      });
    }

    // 履歴を再読み込み（バックグラウンドで）
    historyStore.loadHistory().catch(err => {
      console.warn('Failed to reload history:', err);
    });

    return result;
  } catch (error) {
    console.error('Run collection failed:', error);
    throw error;
  }
}

/**
 * 実行結果のサマリーを整形する
 * @param {object} result - 実行結果
 * @returns {string} サマリーテキスト
 */
export function formatRunSummary(result) {
  const { Summary } = result;
  if (!Summary) return '';

  const parts = [
    `Total: ${Summary.Total}`,
    `Success: ${Summary.Success}`,
    `Failed: ${Summary.Failed}`,
    `Skipped: ${Summary.Skipped}`,
    `Duration: ${Summary.TotalDuration}ms`,
  ];

  return parts.join(' | ');
}
