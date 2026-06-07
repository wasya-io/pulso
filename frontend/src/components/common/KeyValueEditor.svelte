<script>
  /**
   * KeyValueEditor - 汎用的な Key-Value ペアエディタ
   * Headers, Query Params, Environment Variables などで共通化
   */

  import EnvVarInput from './EnvVarInput.svelte';

  export let items = [];
  export let showEnabled = true;
  export let showSecret = false;
  export let loading = false;
  export let onChange = (items) => {};

  // 内部用の編集可能なアイテムリスト（常に末尾に空行を持つ）
  let editableItems = [];

  // items が変更されたら editableItems を更新
  $: {
    if (items.length === 0 || items[items.length - 1].key !== '' || items[items.length - 1].value !== '') {
      // 末尾に空行を追加
      editableItems = [
        ...items,
        { key: '', value: '', enabled: true, isSecret: false }
      ];
    } else {
      editableItems = [...items];
    }
  }

  /**
   * アイテムの変更を処理
   */
  function handleChange(index, field, value) {
    const updated = [...editableItems];
    updated[index] = { ...updated[index], [field]: value };
    editableItems = updated;

    // 空行以外のアイテムを親に通知
    const nonEmpty = updated.filter((item, idx) => {
      // 最後の行（空行）は除外
      if (idx === updated.length - 1 && item.key === '' && item.value === '') {
        return false;
      }
      return true;
    });

    onChange(nonEmpty);
  }

  /**
   * チェックボックスの切り替え
   */
  function handleToggle(index, field, event) {
    const newValue = event.target.checked;
    handleChange(index, field, newValue);
  }

  /**
   * アイテムの削除
   */
  function handleDelete(index) {
    const updated = editableItems.filter((_, idx) => idx !== index);
    editableItems = updated;

    // 空行以外のアイテムを親に通知
    const nonEmpty = updated.filter((item, idx) => {
      if (idx === updated.length - 1 && item.key === '' && item.value === '') {
        return false;
      }
      return true;
    });

    onChange(nonEmpty);
  }
</script>

<div class="key-value-editor">
  <table>
    <thead>
      <tr>
        {#if showEnabled}
          <th class="col-enabled"></th>
        {/if}
        <th class="col-key">Key</th>
        <th class="col-value">Value</th>
        {#if showSecret}
          <th class="col-secret">Secret</th>
        {/if}
        <th class="col-actions"></th>
      </tr>
    </thead>
    <tbody>
      {#each editableItems as item, index}
        <tr class="item-row" class:empty-row={index === editableItems.length - 1 && item.key === '' && item.value === ''}>
          {#if showEnabled}
            <td class="col-enabled">
              <input
                type="checkbox"
                checked={item.enabled}
                disabled={loading}
                on:change={(e) => handleToggle(index, 'enabled', e)}
                class="checkbox"
              />
            </td>
          {/if}
          <td class="col-key">
            <input
              type="text"
              value={item.key}
              disabled={loading}
              on:input={(e) => handleChange(index, 'key', e.target.value)}
              placeholder="Key"
              class="input"
            />
          </td>
          <td class="col-value">
            <EnvVarInput
              value={item.value}
              type={item.isSecret && showSecret ? 'password' : 'text'}
              disabled={loading}
              placeholder="Value"
              on:change={(e) => handleChange(index, 'value', e.detail)}
            />
          </td>
          {#if showSecret}
            <td class="col-secret">
              <input
                type="checkbox"
                checked={item.isSecret}
                disabled={loading}
                on:change={(e) => handleToggle(index, 'isSecret', e)}
                class="checkbox"
                title="Secret"
              />
            </td>
          {/if}
          <td class="col-actions">
            {#if index !== editableItems.length - 1 || item.key !== '' || item.value !== ''}
              <button
                class="delete-btn"
                disabled={loading}
                on:click={() => handleDelete(index)}
                type="button"
                title="削除"
                aria-label="削除"
              >
                ×
              </button>
            {/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .key-value-editor {
    width: 100%;
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    background: #1e1e1e;
  }

  thead {
    background: #252525;
    border-bottom: 1px solid #3a3a3a;
  }

  th {
    padding: 8px;
    text-align: left;
    font-size: 0.75rem;
    font-weight: 600;
    color: #999;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .col-enabled {
    width: 40px;
    text-align: center;
  }

  .col-key {
    width: 35%;
  }

  .col-value {
    width: auto;
  }

  .col-secret {
    width: 60px;
    text-align: center;
  }

  .col-actions {
    width: 50px;
    text-align: center;
  }

  .item-row {
    border-bottom: 1px solid #2a2a2a;
    transition: background 0.2s;
  }

  .item-row:hover {
    background: #252525;
  }

  .item-row.empty-row {
    background: #1a1a1a;
  }

  td {
    padding: 4px 8px;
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
  }

  .input:focus {
    outline: none;
    border-color: #6366f1;
    box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.1);
  }

  .input::placeholder {
    color: #666;
  }

  .checkbox {
    cursor: pointer;
    width: 16px;
    height: 16px;
    accent-color: #6366f1;
  }

  .delete-btn {
    background: none;
    border: none;
    color: #999;
    font-size: 1.25rem;
    cursor: pointer;
    padding: 0.25rem 0.5rem;
    line-height: 1;
    opacity: 0;
    transition: all 0.2s;
  }

  .item-row:hover .delete-btn {
    opacity: 1;
  }

  .delete-btn:hover {
    color: #ef4444;
    transform: scale(1.2);
  }

  .delete-btn:active {
    transform: scale(0.95);
  }

  /* スクロールバーのスタイル */
  .key-value-editor::-webkit-scrollbar {
    height: 8px;
  }

  .key-value-editor::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .key-value-editor::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 4px;
  }

  .key-value-editor::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
