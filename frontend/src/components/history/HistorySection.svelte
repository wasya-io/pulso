<script>
  /**
   * HistorySection - 履歴セクション（サイドバー用）
   */
  import { onMount } from 'svelte';
  import { historyStore } from '../../services/stores/historyStore.js';
  import Button from '../common/Button.svelte';

  export let onViewAllHistory = () => {};
  export let onSelectEntry = (entry) => {};

  // Svelte の自動購読を使用
  $: storeState = $historyStore;
  $: recentEntries = storeState.recentEntries || [];
  $: loading = storeState.loadingRecent;

  onMount(async () => {
    console.log('[HistorySection] onMount - loading recent history');
    await historyStore.loadRecentHistory();
  });

  function formatMethod(method) {
    return method ? method.toUpperCase() : '';
  }

  function formatStatusCode(statusCode) {
    return statusCode || '';
  }

  function formatTimestamp(timestamp) {
    if (!timestamp) return '';
    try {
      const date = new Date(timestamp);
      return date.toLocaleTimeString('ja-JP', { 
        hour: '2-digit', 
        minute: '2-digit'
      });
    } catch {
      return '';
    }
  }

  function getMethodClass(method) {
    const m = (method || '').toUpperCase();
    const map = { GET: 'method-get', POST: 'method-post', PUT: 'method-put', PATCH: 'method-patch', DELETE: 'method-delete' };
    return map[m] || 'method-other';
  }

  function getStatusClass(statusCode) {
    if (!statusCode) return '';
    if (statusCode >= 200 && statusCode < 300) return 'success';
    if (statusCode >= 400) return 'error';
    return '';
  }

  function handleViewAllHistory() {
    console.log('[HistorySection] handleViewAllHistory');
    onViewAllHistory();
  }

  function handleSelectEntry(entry) {
    console.log('[HistorySection] handleSelectEntry:', entry.id);
    onSelectEntry(entry);
  }
</script>

<div class="history-section">
  <div class="section-header">
    <h3>History</h3>
  </div>

  <div class="section-content">
    {#if loading && recentEntries.length === 0}
      <div class="loading">読み込み中...</div>
    {:else if recentEntries.length === 0}
      <div class="empty">履歴がありません</div>
    {:else}
      <div class="history-list">
        {#each recentEntries as entry (entry.id)}
          <div class="history-item" on:click={() => handleSelectEntry(entry)}>
            <div class="item-header">
              <span class="method {getMethodClass(entry.method)}">{formatMethod(entry.method)}</span>
              <span class="status {getStatusClass(entry.statusCode)}">
                {formatStatusCode(entry.statusCode)}
              </span>
            </div>
            <div class="item-url" title={entry.url}>
              {entry.url}
            </div>
            <div class="item-footer">
              <span class="timestamp">{formatTimestamp(entry.timestamp)}</span>
              <span class="duration">{entry.durationMs}ms</span>
            </div>
          </div>
        {/each}
      </div>

      <div class="actions">
        <Button 
          size="small" 
          variant="secondary" 
          on:click={handleViewAllHistory}
        >
          View All History
        </Button>
      </div>
    {/if}
  </div>
</div>

<style>
  .history-section {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 1rem;
  }

  .section-header {
    margin-bottom: 0.75rem;
    flex-shrink: 0;
  }

  .section-header h3 {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: #e0e0e0;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .section-content {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .loading,
  .empty {
    padding: 0.5rem;
    text-align: center;
    color: #999;
    font-size: 0.875rem;
  }

  .history-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    flex: 1;
  }

  .history-item {
    background-color: #2a2a2a;
    border-radius: 4px;
    padding: 0.625rem;
    font-size: 0.875rem;
    cursor: pointer;
    transition: background-color 0.2s;
    flex-shrink: 0;
  }

  .history-item:hover {
    background-color: #333;
  }

  .item-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.25rem;
  }

  .method {
    font-weight: 700;
    font-size: 0.6875rem;
    letter-spacing: 0.04em;
    padding: 1px 5px;
    border-radius: 3px;
  }
  .method-get    { color: var(--method-get,    #22c55e); background: rgba(34,197,94,0.1); }
  .method-post   { color: var(--method-post,   #f59e0b); background: rgba(245,158,11,0.1); }
  .method-put    { color: var(--method-put,    #3b82f6); background: rgba(59,130,246,0.1); }
  .method-patch  { color: var(--method-patch,  #8b5cf6); background: rgba(139,92,246,0.1); }
  .method-delete { color: var(--method-delete, #ef4444); background: rgba(239,68,68,0.1); }
  .method-other  { color: var(--color-text-muted, #8b949e); }

  .status {
    font-weight: 600;
    padding: 0.125rem 0.375rem;
    border-radius: 3px;
    background-color: #3a3a3a;
  }

  .status.success {
    color: #81c784;
  }

  .status.error {
    color: #e57373;
  }

  .item-url {
    color: #bbb;
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 0.8rem;
  }

  .item-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    color: #888;
    font-size: 0.75rem;
  }

  .actions {
    display: flex;
    gap: 0.5rem;
    flex-shrink: 0;
    margin-top: auto;
    padding-top: 0.75rem;
  }
</style>
