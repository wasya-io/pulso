<script>
  /**
   * JsonEditor - CodeMirror 6 ベースの JSON エディタ
   *
   * 機能:
   * - JSON 構文ハイライト
   * - JSON lint（リアルタイムエラー表示）
   * - JSON キー/値の補完
   * - 環境変数 {{VAR}} 補完（{{ でトリガー）
   */
  import { onMount, onDestroy, createEventDispatcher } from 'svelte';
  import { EditorState, Compartment } from '@codemirror/state';
  import { EditorView, keymap, lineNumbers, highlightActiveLine, drawSelection } from '@codemirror/view';
  import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
  import { indentOnInput, syntaxHighlighting, defaultHighlightStyle, bracketMatching, foldGutter } from '@codemirror/language';
  import { lintGutter, linter } from '@codemirror/lint';
  import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap } from '@codemirror/autocomplete';
  import { json, jsonParseLinter, jsonLanguage } from '@codemirror/lang-json';
  import { oneDark } from '@codemirror/theme-one-dark';
  import { envVarCompletionSource } from '../../services/envVarCompletions.js';

  export let value = '';
  export let disabled = false;
  export let placeholder = '{"key": "value"}';

  const dispatch = createEventDispatcher();

  let container;
  let view;
  const editableCompartment = new Compartment();

  // 環境変数のハイライト: {{VAR}} を目立たせるデコレーション
  import { ViewPlugin, Decoration, MatchDecorator } from '@codemirror/view';

  const envVarMatcher = new MatchDecorator({
    regexp: /\{\{[\w.-]+\}\}/g,
    decoration: () => Decoration.mark({ class: 'cm-env-var' }),
  });

  const envVarHighlighter = ViewPlugin.fromClass(
    class {
      constructor(view) { this.decorations = envVarMatcher.createDeco(view); }
      update(update) { this.decorations = envVarMatcher.updateDeco(update, this.decorations); }
    },
    { decorations: v => v.decorations }
  );

  onMount(() => {
    const updateListener = EditorView.updateListener.of(update => {
      if (update.docChanged) {
        const newValue = update.state.doc.toString();
        if (newValue !== value) {
          value = newValue;
          dispatch('change', newValue);
        }
      }
    });

    const state = EditorState.create({
      doc: value,
      extensions: [
        // テーマ
        oneDark,
        // 行番号・UI
        lineNumbers(),
        foldGutter(),
        highlightActiveLine(),
        drawSelection(),
        bracketMatching(),
        closeBrackets(),
        // JSON 言語サポート
        json(),
        // lint（空の場合はエラーを表示しない）
        linter((view) => {
          const text = view.state.doc.toString().trim();
          if (!text) return [];
          return jsonParseLinter()(view);
        }),
        lintGutter(),
        // 補完: JSON キー値（json()組み込み）+ 環境変数（{{でトリガー）
        // jsonLanguage.data.of で環境変数補完を言語に追加（override しないので共存）
        autocompletion({ activateOnTyping: true }),
        jsonLanguage.data.of({ autocomplete: envVarCompletionSource }),
        // インデント
        indentOnInput(),
        syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
        // キーバインド
        history(),
        keymap.of([
          ...closeBracketsKeymap,
          ...defaultKeymap,
          ...historyKeymap,
          ...completionKeymap,
          indentWithTab,
        ]),
        // 環境変数ハイライト
        envVarHighlighter,
        // 編集可否
        editableCompartment.of(EditorState.readOnly.of(disabled)),
        // 変更リスナー
        updateListener,
        // 基本スタイル
        EditorView.baseTheme({
          '&': {
            fontSize: '14px',
            height: '100%',
          },
          '.cm-scroller': {
            fontFamily: "'Consolas', 'Monaco', 'Courier New', monospace",
            overflow: 'auto',
          },
          '.cm-content': {
            padding: '0.75rem 0',
          },
          // 環境変数ハイライト
          '.cm-env-var': {
            color: '#f59e0b',
            fontWeight: '600',
          },
          // lint エラー
          '.cm-lintPoint-error': {
            borderBottom: '2px solid #ef4444',
          },
        }),
      ],
    });

    view = new EditorView({ state, parent: container });

    return () => {
      view?.destroy();
    };
  });

  onDestroy(() => {
    view?.destroy();
  });

  // value が外部から変更された場合にエディタを同期
  $: if (view && view.state.doc.toString() !== value) {
    view.dispatch({
      changes: { from: 0, to: view.state.doc.length, insert: value },
    });
  }

  // disabled が変わったら編集可否を更新
  $: if (view) {
    view.dispatch({
      effects: editableCompartment.reconfigure(EditorState.readOnly.of(disabled)),
    });
  }
</script>

<div class="json-editor" bind:this={container}></div>

<style>
  .json-editor {
    height: 100%;
    overflow: hidden;
    border-radius: 0;
  }

  /* CodeMirror のコンテナが height: 100% を継承するよう設定 */
  :global(.json-editor .cm-editor) {
    height: 100%;
  }

  :global(.json-editor .cm-scroller) {
    height: 100%;
  }
</style>
