<script>
  /**
   * EnvVarInput - 環境変数補完 + ハイライト付き入力コンポーネント
   *
   * contenteditable div を使って {{VAR}} をアンバー色にハイライトする。
   * 値はプレーンテキストとして管理し、表示のみ HTML に変換する。
   */
  import { getEnvVarKeys } from '../../services/envVarCompletions.js';
  import { createEventDispatcher, onMount, onDestroy, tick } from 'svelte';

  export let value = '';
  export let placeholder = 'Value';
  export let disabled = false;
  export let onKeydown = null;
  export let inputClass = '';

  const dispatch = createEventDispatcher();

  let editorElement;
  let wrapperElement;
  let suggestions = [];
  let showSuggestions = false;
  let selectedIndex = 0;
  // 候補リストの表示位置（position: fixed で overflow を回避）
  let dropdownStyle = '';

  function updateDropdownPosition() {
    if (!editorElement) return;
    const rect = editorElement.getBoundingClientRect();
    const spaceBelow = window.innerHeight - rect.bottom;
    const dropdownHeight = Math.min(200, suggestions.length * 36 + 8);

    if (spaceBelow >= dropdownHeight || spaceBelow >= 100) {
      // 下に表示
      dropdownStyle = `left:${rect.left}px; top:${rect.bottom + 2}px; width:${rect.width}px;`;
    } else {
      // 上に表示
      dropdownStyle = `left:${rect.left}px; bottom:${window.innerHeight - rect.top + 2}px; width:${rect.width}px;`;
    }
  }
  // 内部更新中フラグ（innerHTML 書き換え時に input イベントを無視する）
  let isUpdatingInternally = false;

  // ---- HTML ハイライト変換 ----

  function toHighlightedHtml(text) {
    // {{VAR}} を <span class="env-var"> でラップ
    // XSS 対策: テキスト部分を先にエスケープ
    const escaped = text
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
    return escaped.replace(
      /\{\{([\w.-]+)\}\}/g,
      '<span class="env-var">{{$1}}</span>'
    );
  }

  // ---- カーソル位置の取得・復元 ----

  /** contenteditable div のカーソルオフセット（プレーンテキスト換算）を返す */
  function getCursorOffset() {
    const sel = window.getSelection();
    if (!sel || sel.rangeCount === 0 || !editorElement) return 0;
    const range = sel.getRangeAt(0);
    // editorElement の先頭からカーソルまでのテキスト長を計算
    const preRange = document.createRange();
    preRange.setStart(editorElement, 0);
    preRange.setEnd(range.endContainer, range.endOffset);
    return preRange.toString().length;
  }

  /** プレーンテキストオフセット位置にカーソルを移動する */
  function setCursorOffset(offset) {
    if (!editorElement) return;
    const sel = window.getSelection();
    if (!sel) return;

    let remaining = offset;
    let found = false;

    function walk(node) {
      if (found) return;
      if (node.nodeType === Node.TEXT_NODE) {
        if (remaining <= node.textContent.length) {
          const range = document.createRange();
          range.setStart(node, remaining);
          range.collapse(true);
          sel.removeAllRanges();
          sel.addRange(range);
          found = true;
        } else {
          remaining -= node.textContent.length;
        }
      } else {
        for (const child of node.childNodes) walk(child);
      }
    }
    walk(editorElement);

    if (!found && editorElement.lastChild) {
      // 末尾に配置
      const range = document.createRange();
      range.selectNodeContents(editorElement);
      range.collapse(false);
      sel.removeAllRanges();
      sel.addRange(range);
    }
  }

  /** editorElement のプレーンテキストを返す */
  function getPlainText() {
    if (!editorElement) return '';
    return editorElement.textContent || '';
  }

  // ---- DOM 同期 ----

  /** value → editorElement の innerHTML を更新（カーソル位置を保持） */
  async function syncHtml(restoreCursor = true) {
    if (!editorElement) return;
    const pos = restoreCursor ? getCursorOffset() : null;
    isUpdatingInternally = true;
    editorElement.innerHTML = toHighlightedHtml(value);
    isUpdatingInternally = false;
    if (pos !== null) {
      // tick を待ってから復元（DOM 更新後）
      await tick();
      setCursorOffset(pos);
    }
    // カーソル復元が完了した後に呼ばれる想定
  }

  // value が外部から変わったとき（リクエスト切り替えなど）に DOM を更新
  // handleInput 経由の変化（内部操作）では不要なので isUpdatingInternally でガード
  let prevValue = value;
  $: if (value !== prevValue && !isUpdatingInternally) {
    prevValue = value;
    if (editorElement && editorElement.textContent !== value) {
      syncHtml(false);
    }
  }

  onMount(() => {
    if (editorElement) {
      editorElement.innerHTML = toHighlightedHtml(value);
    }
    document.addEventListener('click', handleDocumentClick, true);
    window.addEventListener('scroll', handleScrollResize, true);
    window.addEventListener('resize', handleScrollResize);
  });

  onDestroy(() => {
    document.removeEventListener('click', handleDocumentClick, true);
    window.removeEventListener('scroll', handleScrollResize, true);
    window.removeEventListener('resize', handleScrollResize);
  });

  function handleScrollResize() {
    if (showSuggestions) updateDropdownPosition();
  }

  // ---- 外側クリックで補完を閉じる ----
  function handleDocumentClick(e) {
    if (wrapperElement && !wrapperElement.contains(e.target)) {
      showSuggestions = false;
    }
  }

  // ---- 補完ロジック ----

  function parseEnvVarInput() {
    if (!editorElement) return null;
    const pos = getCursorOffset();
    const text = getPlainText().slice(0, pos);
    const match = text.match(/\{\{([\w.-]*)$/);
    if (!match) return null;
    return { fullMatch: match[0], prefix: match[1] };
  }

  function updateSuggestions() {
    const parsed = parseEnvVarInput();
    if (!parsed) {
      showSuggestions = false;
      return;
    }
    const keys = getEnvVarKeys();
    suggestions = keys.filter(k =>
      k.toLowerCase().startsWith(parsed.prefix.toLowerCase())
    );
    showSuggestions = suggestions.length > 0;
    selectedIndex = 0;
    if (showSuggestions) updateDropdownPosition();
  }

  async function applySuggestion(key) {
    if (!editorElement) return;

    const pos = getCursorOffset();
    const plain = getPlainText();
    const before = plain.slice(0, pos);
    const after = plain.slice(pos);

    const match = before.match(/\{\{([\w.-]*)$/);
    if (!match) return;

    const cleanAfter = after.startsWith('}}') ? after.slice(2) : after;
    const newValue =
      before.slice(0, before.length - match[0].length) +
      `{{${key}}}` +
      cleanAfter;
    const newPos = before.length - match[0].length + key.length + 4;

    value = newValue;
    showSuggestions = false;
    dispatch('change', newValue);

    await syncHtml(false);
    setCursorOffset(newPos);
    editorElement?.focus();
  }

  // ---- イベントハンドラー ----

  async function handleInput() {
    if (isUpdatingInternally) return;
    const plain = getPlainText();
    if (plain !== value) {
      isUpdatingInternally = true;
      value = plain;
      prevValue = plain;
      isUpdatingInternally = false;
      dispatch('change', plain);
      // ハイライトを更新してカーソル位置が安定してから補完を判定
      await syncHtml(true);
      updateSuggestions();
    }
  }

  function handleKeydown(e) {
    if (showSuggestions) {
      switch (e.key) {
        case 'ArrowDown':
          e.preventDefault();
          selectedIndex = (selectedIndex + 1) % suggestions.length;
          return;
        case 'ArrowUp':
          e.preventDefault();
          selectedIndex = (selectedIndex - 1 + suggestions.length) % suggestions.length;
          return;
        case 'Enter':
          e.preventDefault();
          e.stopPropagation();
          applySuggestion(suggestions[selectedIndex]);
          return;
        case 'Escape':
          e.preventDefault();
          showSuggestions = false;
          return;
      }
    }
    if (onKeydown) onKeydown(e);
  }

  function handlePaste(e) {
    // リッチテキストのペーストを防いでプレーンテキストのみ受け付ける
    e.preventDefault();
    const text = e.clipboardData?.getData('text/plain') || '';
    document.execCommand('insertText', false, text);
  }

  $: hasEnvVar = /\{\{[\w.-]+\}\}/.test(value);
  $: isEmpty = !value;
</script>

<div class="env-input-wrapper" bind:this={wrapperElement}>
  <!-- contenteditable div で {{VAR}} をハイライト表示 -->
  <div
    bind:this={editorElement}
    class="input {inputClass}"
    class:has-env-var={hasEnvVar}
    class:is-empty={isEmpty}
    contenteditable={disabled ? 'false' : 'true'}
    spellcheck="false"
    autocorrect="off"
    autocapitalize="off"
    data-placeholder={placeholder}
    role="textbox"
    aria-multiline="false"
    tabindex={disabled ? -1 : 0}
    on:input={handleInput}
    on:keydown={handleKeydown}
    on:paste={handlePaste}
  ></div>

  {#if showSuggestions}
    <div class="suggestions" style={dropdownStyle} role="listbox">
      {#each suggestions as key, i}
        <button
          class="suggestion-item"
          class:selected={i === selectedIndex}
          role="option"
          aria-selected={i === selectedIndex}
          type="button"
          on:mousedown|preventDefault={() => applySuggestion(key)}
        >
          <span class="suggestion-prefix">{'{{'}</span>{key}<span class="suggestion-suffix">{'}}'}</span>
          <span class="suggestion-type">env</span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .env-input-wrapper {
    position: relative;
    width: 100%;
  }

  .input {
    width: 100%;
    padding: 6px 8px;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    font-size: 0.875rem;
    background: #1e1e1e;
    color: #e0e0e0;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
    box-sizing: border-box;
    outline: none;
    white-space: nowrap;
    overflow: hidden;
    line-height: 1.5;
    min-height: 2em;
    cursor: text;
  }

  .input:focus {
    border-color: #6366f1;
    box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.1);
  }

  /* placeholder 代替（contenteditable は placeholder 属性を持たない） */
  .input.is-empty::before {
    content: attr(data-placeholder);
    color: #666;
    pointer-events: none;
  }

  .input.has-env-var {
    border-color: rgba(245, 158, 11, 0.4);
  }

  /* {{VAR}} のハイライト */
  :global(.env-input-wrapper .input .env-var) {
    color: #f59e0b;
    font-weight: 600;
  }

  .suggestions {
    position: fixed;
    /* left/top/width は JS で設定 */
    margin-top: 0;
    background: #1e2430;
    border: 1px solid #364152;
    border-radius: 6px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
    z-index: 9999;
    max-height: 200px;
    overflow-y: auto;
    padding: 3px;
  }

  .suggestion-item {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 6px 10px;
    border: none;
    background: none;
    color: #e2e8f0;
    font-size: 0.875rem;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
    text-align: left;
    cursor: pointer;
    border-radius: 4px;
    transition: background 0.1s;
    gap: 0;
  }

  .suggestion-item:hover,
  .suggestion-item.selected {
    background: #252d3a;
  }

  .suggestion-prefix,
  .suggestion-suffix {
    color: #8b949e;
    font-size: 0.8em;
  }

  .suggestion-type {
    margin-left: auto;
    font-size: 0.75rem;
    color: #f59e0b;
    opacity: 0.8;
    padding-left: 8px;
    font-family: inherit;
  }
</style>
