<script>
  /**
   * HistoryModal - 全履歴を表示するモーダル
   */
  import { onMount } from 'svelte';
  import { historyStore } from '../../services/stores/historyStore.js';
  import Modal from '../common/Modal.svelte';
  import Button from '../common/Button.svelte';
  import logger from '../../api/logger.js';

  export let isOpen = false;
  export let onClose = () => {};
  export let onSelectEntry = (entry) => {};

  // Svelte の自動購読を使用
  $: storeState = $historyStore;
  $: entries = storeState.allEntries || [];
  $: totalCount = storeState.totalCount || 0;
  $: loading = storeState.loading;
  $: offset = storeState.offset || 0;
  $: limit = storeState.limit || 10;

  // ページネーション計算
  $: currentPage = Math.floor(offset / limit) + 1;
  $: totalPages = Math.ceil(totalCount / limit);
  $: hasPrevious = offset > 0;
  $: hasNext = offset + limit < totalCount;

  // リアクティブステートメントでログ出力
  $: logger.debug('[HistoryModal] Store state changed', {
    entriesCount: entries.length,
    totalCount,
    offset,
    limit,
    currentPage,
    totalPages,
    hasPrevious,
    hasNext,
    showPagination: totalPages > 1
  });

  // フィルター状態
  let filterMethod = '';
  let filterStatus = '';

  onMount(() => {
    if (isOpen) {
      loadHistory();
    }
  });

  // isOpen が変更されたときに履歴を読み込む
  $: if (isOpen) {
    loadHistory();
  }

  async function loadHistory() {
    logger.debug('[HistoryModal] loadHistory function called', { offset, limit });
    await historyStore.loadHistory(offset, limit);
  }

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
      return date.toLocaleString('ja-JP', { 
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      });
    } catch {
      return '';
    }
  }

  function getStatusClass(statusCode) {
    if (!statusCode) return '';
    if (statusCode >= 200 && statusCode < 300) return 'success';
    if (statusCode >= 400) return 'error';
    return '';
  }

  function handleSelectEntry(entry) {
    logger.debug('[HistoryModal] Entry selected', { entryId: entry.id });
    onSelectEntry(entry);
  }

  async function handlePrevious() {
    logger.debug('[HistoryModal] handlePrevious called', { hasPrevious, offset, limit });
    if (!hasPrevious) {
      logger.warn('[HistoryModal] handlePrevious blocked - already at first page');
      return;
    }
    await historyStore.loadPreviousPage();
  }

  async function handleNext() {
    logger.debug('[HistoryModal] handleNext called', { hasNext, offset, limit, totalCount });
    if (!hasNext) {
      logger.warn('[HistoryModal] handleNext blocked - already at last page');
      return;
    }
    await historyStore.loadNextPage();
  }

  function handleClose() {
    onClose();
  }

  // フィルタリング済みエントリ
  $: filteredEntries = entries.filter(entry => {
    if (filterMethod && entry.method !== filterMethod) return false;
    if (filterStatus && entry.statusCode.toString()[0] !== filterStatus) return false;
    return true;
  });
</script>

<Modal {isOpen} title="Request History" onClose={handleClose} size="large">
  <div class="history-modal">
    <!-- フィルター -->
    <div class="filters">
      <div class="filter-group">
        <label for="method-filter">Method:</label>
        <select id="method-filter" bind:value={filterMethod}>
          <option value="">All</option>
          <option value="GET">GET</option>
          <option value="POST">POST</option>
          <option value="PUT">PUT</option>
          <option value="PATCH">PATCH</option>
          <option value="DELETE">DELETE</option>
          <option value="HEAD">HEAD</option>
          <option value="OPTIONS">OPTIONS</option>
        </select>
      </div>

      <div class="filter-group">
        <label for="status-filter">Status:</label>
        <select id="status-filter" bind:value={filterStatus}>
          <option value="">All</option>
          <option value="2">2xx Success</option>
          <option value="3">3xx Redirect</option>
          <option value="4">4xx Client Error</option>
          <option value="5">5xx Server Error</option>
        </select>
      </div>

      <div class="stats">
        Total: {totalCount} entries
      </div>
    </div>

    <!-- 履歴一覧 -->
    <div class="history-list">
      {#if loading && entries.length === 0}
        <div class="loading">読み込み中...</div>
      {:else if filteredEntries.length === 0}
        <div class="empty">履歴がありません</div>
      {:else}
        <table class="history-table">
          <thead>
            <tr>
              <th>Method</th>
              <th>URL</th>
              <th>Status</th>
              <th>Duration</th>
              <th>Time</th>
              <th>Tests</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {#each filteredEntries as entry (entry.id)}
              <tr on:click={() => handleSelectEntry(entry)}>
                <td class="method">{formatMethod(entry.method)}</td>
                <td class="url" title={entry.url}>{entry.url}</td>
                <td class="status {getStatusClass(entry.statusCode)}">
                  {formatStatusCode(entry.statusCode)}
                </td>
                <td class="duration">{entry.durationMs}ms</td>
                <td class="timestamp">{formatTimestamp(entry.timestamp)}</td>
                <td class="tests">{entry.testSummary || '-'}</td>
                <td class="action">
                  <Button size="small" variant="secondary" on:click={(e) => {
                    e.stopPropagation();
                    handleSelectEntry(entry);
                  }}>
                    View
                  </Button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    </div>

    <!-- ページネーション -->
    {#if totalPages > 1}
      <div class="pagination">
        <Button 
          size="small" 
          variant="secondary" 
          disabled={!hasPrevious}
          on:click={handlePrevious}
        >
          ← Previous
        </Button>

        <span class="page-info">
          Page {currentPage} of {totalPages}
        </span>

        <Button 
          size="small" 
          variant="secondary" 
          disabled={!hasNext}
          on:click={handleNext}
        >
          Next →
        </Button>
      </div>
    {/if}
  </div>
</Modal>

<style>
  .history-modal {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    height: 70vh;
    max-height: 700px;
  }

  .filters {
    display: flex;
    gap: 1rem;
    align-items: center;
    padding: 0.75rem;
    background-color: #2a2a2a;
    border-radius: 4px;
    flex-shrink: 0;
  }

  .filter-group {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .filter-group label {
    font-size: 0.875rem;
    color: #bbb;
  }

  .filter-group select {
    padding: 0.375rem 0.75rem;
    background-color: #1e1e1e;
    color: #e0e0e0;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    font-size: 0.875rem;
  }

  .stats {
    margin-left: auto;
    font-size: 0.875rem;
    color: #888;
  }

  .history-list {
    flex: 1;
    overflow-y: auto;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    min-height: 400px;
  }

  .loading,
  .empty {
    padding: 2rem;
    text-align: center;
    color: #999;
  }

  .history-table {
    width: 100%;
    border-collapse: collapse;
  }

  .history-table th {
    position: sticky;
    top: 0;
    background-color: #2a2a2a;
    padding: 0.75rem;
    text-align: left;
    font-size: 0.875rem;
    font-weight: 600;
    color: #e0e0e0;
    border-bottom: 2px solid #3a3a3a;
  }

  .history-table td {
    padding: 0.75rem;
    font-size: 0.875rem;
    border-bottom: 1px solid #2a2a2a;
  }

  .history-table tbody tr {
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .history-table tbody tr:hover {
    background-color: #2a2a2a;
  }

  .method {
    font-weight: 600;
    color: #64b5f6;
  }

  .url {
    max-width: 300px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: #bbb;
  }

  .status {
    font-weight: 600;
  }

  .status.success {
    color: #81c784;
  }

  .status.error {
    color: #e57373;
  }

  .duration,
  .timestamp,
  .tests {
    color: #999;
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 1rem;
    padding: 0.75rem;
    border-top: 1px solid #3a3a3a;
    flex-shrink: 0;
  }

  .page-info {
    font-size: 0.875rem;
    color: #bbb;
  }
</style>
