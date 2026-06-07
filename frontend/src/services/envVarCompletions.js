/**
 * 環境変数の補完候補を提供するユーティリティ。
 */
import { get } from 'svelte/store';
import { environmentStore } from './stores/environmentStore.js';

/**
 * 現在のアクティブ環境の変数キー一覧を返す。
 * @returns {string[]}
 */
export function getEnvVarKeys() {
  const state = get(environmentStore);
  const env = state.activeEnvironment || state.currentEnvironment;
  if (!env?.variables) return [];
  return env.variables.map(v => v.key).filter(Boolean);
}

/**
 * CodeMirror 用の環境変数補完ソース。
 *
 * JSON 言語パーサーのトークン境界に依存しないよう、
 * カーソル位置から生テキストを直接走査して `{{` を探す。
 *
 * - `{{` または `{{prefix` の直後でトリガー
 * - 候補選択で `{{VAR_NAME}}` 全体を挿入（`{{` 部分を置換）
 *
 * @param {import('@codemirror/autocomplete').CompletionContext} context
 * @returns {import('@codemirror/autocomplete').CompletionResult | null}
 */
export function envVarCompletionSource(context) {
  // カーソル位置までのテキストを取得
  const line = context.state.doc.lineAt(context.pos);
  const textToCursor = line.text.slice(0, context.pos - line.from);

  // `{{` + 変数名プレフィックスを探す（行末から逆方向に）
  const match = textToCursor.match(/\{\{([\w.-]*)$/);
  if (!match) return null;

  const keys = getEnvVarKeys();
  if (keys.length === 0) return null;

  const prefix = match[1];
  const from = context.pos - match[0].length; // `{{` の開始位置

  // カーソルの後ろに `}}` が既にあるかチェック
  const textAfter = line.text.slice(context.pos - line.from);
  const hasClosingBraces = textAfter.startsWith('}}');

  const filtered = keys.filter(k =>
    k.toLowerCase().startsWith(prefix.toLowerCase())
  );
  if (filtered.length === 0) return null;

  return {
    from,
    // カーソル後に `}}` があれば to をそこまで伸ばして置換（重複防止）
    to: hasClosingBraces ? context.pos + 2 : context.pos,
    options: filtered.map(k => ({
      label: `{{${k}}}`,
      apply: `{{${k}}}`,
      detail: '環境変数',
      type: 'variable',
      boost: 10,
    })),
    // 入力中も継続して補完を更新する
    validFor: /^\{\{[\w.-]*$/,
  };
}
