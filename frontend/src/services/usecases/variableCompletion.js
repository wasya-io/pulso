/**
 * 変数補完のユースケース
 */

import { environmentStore } from '../stores/environmentStore';

/**
 * 変数補完候補を取得する
 * @param {object} params - パラメータ
 * @param {string} params.collectionID - コレクション ID
 * @param {string} params.nodeID - ノード ID
 * @param {string} params.filterText - フィルタテキスト
 * @returns {Promise<Array>} 補完候補のリスト
 */
export async function getVariableCompletions({ collectionID, nodeID, filterText = '' }) {
  try {
    const variables = await environmentStore.loadVariablesForScope({
      collectionId: collectionID,
      nodeId: nodeID,
    });

    // フィルタリング（前方一致、大文字小文字を区別しない）
    const filter = filterText.toLowerCase();
    const filtered = variables.filter(v =>
      v.Key.toLowerCase().startsWith(filter)
    );

    // 最大50件まで
    return filtered.slice(0, 50).map(v => ({
      key: v.Key,
      value: v.Value,
      scope: v.Scope,
      label: getScopeLabel(v.Scope),
    }));
  } catch (error) {
    console.error('Get variable completions failed:', error);
    return [];
  }
}

/**
 * スコープラベルを取得する
 * @param {string} scope - スコープ
 * @returns {string} ラベル
 */
function getScopeLabel(scope) {
  const labels = {
    'environment': 'Env',
    'collection': 'Col',
    'folder': 'Folder',
    'request': 'Req',
  };
  return labels[scope.toLowerCase()] || scope;
}

/**
 * 変数プレースホルダーを検出する
 * @param {string} text - テキスト
 * @param {number} cursorPosition - カーソル位置
 * @returns {object|null} プレースホルダー情報 { start, end, filterText } または null
 */
export function detectVariablePlaceholder(text, cursorPosition) {
  // カーソル位置から前方に `{{` を探す
  let start = -1;
  for (let i = cursorPosition - 1; i >= 1; i--) {
    if (text[i] === '{' && text[i - 1] === '{') {
      start = i + 1;
      break;
    }
    // `}}` が見つかったら中断（既に閉じられている）
    if (text[i] === '}' && i > 0 && text[i - 1] === '}') {
      break;
    }
  }

  if (start === -1) return null;

  // `{{` から `}}` までの範囲を探す（または カーソル位置まで）
  let end = cursorPosition;
  for (let i = start; i < text.length - 1; i++) {
    if (text[i] === '}' && text[i + 1] === '}') {
      end = i;
      break;
    }
  }

  const filterText = text.substring(start, end);
  return { start: start - 2, end, filterText };
}

/**
 * 変数を挿入する
 * @param {string} text - 元のテキスト
 * @param {number} start - 開始位置
 * @param {number} end - 終了位置
 * @param {string} variableKey - 変数名
 * @returns {object} { newText, newCursorPosition }
 */
export function insertVariable(text, start, end, variableKey) {
  const replacement = `{{${variableKey}}}`;
  const newText = text.substring(0, start) + replacement + text.substring(end + 2);
  const newCursorPosition = start + replacement.length;
  return { newText, newCursorPosition };
}
