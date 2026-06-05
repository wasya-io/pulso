<script>
  /**
   * HistoryDetailModal - 履歴エントリの詳細表示モーダル
   */
  import { onMount } from 'svelte';
  import { historyStore } from '../../services/stores/historyStore.js';
  import Modal from '../common/Modal.svelte';
  import Button from '../common/Button.svelte';

  export let isOpen = false;
  export let onClose = () => {};
  export let onRerun = (entry) => {};
  export let historyId = null;

  // Svelte の自動購読を使用
  $: storeState = $historyStore;
  $: currentEntry = storeState.currentEntry;
  $: loading = storeState.loading;

  // historyId が変更されたときに履歴エントリを読み込む
  $: if (isOpen && historyId) {
    loadEntry();
  }

  async function loadEntry() {
    console.log('[HistoryDetailModal] Loading entry:', historyId);
    await historyStore.loadEntry(historyId);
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

  function getStatusText(code) {
    const statusTexts = {
      // 2xx Success
      200: 'OK',
      201: 'Created',
      202: 'Accepted',
      204: 'No Content',
      206: 'Partial Content',
      
      // 3xx Redirection
      301: 'Moved Permanently',
      302: 'Found',
      303: 'See Other',
      304: 'Not Modified',
      307: 'Temporary Redirect',
      308: 'Permanent Redirect',
      
      // 4xx Client Error
      400: 'Bad Request',
      401: 'Unauthorized',
      403: 'Forbidden',
      404: 'Not Found',
      405: 'Method Not Allowed',
      408: 'Request Timeout',
      409: 'Conflict',
      410: 'Gone',
      413: 'Payload Too Large',
      414: 'URI Too Long',
      415: 'Unsupported Media Type',
      422: 'Unprocessable Entity',
      429: 'Too Many Requests',
      
      // 5xx Server Error
      500: 'Internal Server Error',
      501: 'Not Implemented',
      502: 'Bad Gateway',
      503: 'Service Unavailable',
      504: 'Gateway Timeout',
      505: 'HTTP Version Not Supported',
    };
    
    return statusTexts[code] || 'Unknown';
  }

  function formatBody(body) {
    if (!body) return '';
    try {
      const parsed = JSON.parse(body);
      return JSON.stringify(parsed, null, 2);
    } catch {
      return body;
    }
  }

  function highlightJSON(json) {
    if (!json) return '';
    try {
      const parsed = JSON.parse(json);
      const formatted = JSON.stringify(parsed, null, 2);
      
      return formatted
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g, (match) => {
          let cls = 'json-number';
          if (/^"/.test(match)) {
            if (/:$/.test(match)) {
              cls = 'json-key';
            } else {
              cls = 'json-string';
            }
          } else if (/true|false/.test(match)) {
            cls = 'json-boolean';
          } else if (/null/.test(match)) {
            cls = 'json-null';
          }
          return '<span class="' + cls + '">' + match + '</span>';
        });
    } catch {
      // JSONでない場合はエスケープのみ（プレーンテキスト）
      return json
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;');
    }
  }

  function getBodyHTML(body) {
    return highlightJSON(body);
  }

  function handleRerun() {
    if (currentEntry) {
      console.log('[HistoryDetailModal] Re-running request');
      onRerun(currentEntry);
    }
  }

  function handleClose() {
    onClose();
  }
</script>

<Modal {isOpen} title="History Details" onClose={handleClose} size="large">
  <div class="history-detail">
    {#if loading}
      <div class="loading">読み込み中...</div>
    {:else if !currentEntry}
      <div class="empty">履歴が見つかりません</div>
    {:else}
      <!-- ヘッダー情報 -->
      <div class="detail-header">
        <div class="header-info">
          <div class="info-item">
            <span class="info-label">時刻</span>
            <span class="info-value">{formatTimestamp(currentEntry.timestamp)}</span>
          </div>
          <div class="info-item">
            <span class="info-label">実行時間</span>
            <span class="info-value">{currentEntry.response?.durationMs || 0}ms</span>
          </div>
        </div>
        <div class="header-actions">
          <Button variant="primary" on:click={handleRerun}>
            Re-run Request
          </Button>
        </div>
      </div>

      <!-- リクエスト情報 -->
      <section class="detail-section">
        <h3>Request</h3>
        <div class="request-info">
          <div class="info-row">
            <span class="method">{currentEntry.request.method}</span>
            <span class="url">{currentEntry.request.url}</span>
          </div>

          {#if currentEntry.request.headers && currentEntry.request.headers.length > 0}
            <div class="subsection">
              <h4>Headers</h4>
              <table class="kv-table">
                <thead>
                  <tr>
                    <th>Key</th>
                    <th>Value</th>
                  </tr>
                </thead>
                <tbody>
                  {#each currentEntry.request.headers as header}
                    <tr>
                      <td class="key">{header.key}</td>
                      <td class="value">{header.value}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}

          {#if currentEntry.request.body}
            <div class="subsection">
              <h4>Body</h4>
              <pre class="body-content">{@html getBodyHTML(currentEntry.request.body)}</pre>
            </div>
          {/if}
        </div>
      </section>

      <!-- レスポンス情報 -->
      <section class="detail-section">
        <h3>Response</h3>
        <div class="response-info">
          <div class="info-row">
            <span class="label">Status:</span>
            <span class="status-code {getStatusClass(currentEntry.response?.statusCode)}">
              {currentEntry.response?.statusCode || 'N/A'} {currentEntry.response?.statusCode ? getStatusText(currentEntry.response.statusCode) : ''}
            </span>
          </div>

          {#if currentEntry.response?.headers && currentEntry.response.headers.length > 0}
            <div class="subsection">
              <h4>Headers</h4>
              <table class="kv-table">
                <thead>
                  <tr>
                    <th>Key</th>
                    <th>Value</th>
                  </tr>
                </thead>
                <tbody>
                  {#each currentEntry.response.headers as header}
                    <tr>
                      <td class="key">{header.key}</td>
                      <td class="value">{header.value}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}

          {#if currentEntry.response?.body}
            <div class="subsection">
              <h4>Body</h4>
              <pre class="body-content">{@html getBodyHTML(currentEntry.response.body)}</pre>
            </div>
          {/if}
        </div>
      </section>

      <!-- テスト結果 -->
      {#if currentEntry.testResult}
        <section class="detail-section">
          <h3>Test Results</h3>
          <div class="test-results">
            <div class="test-summary">
              <span class="pass">✓ {currentEntry.testResult.summary.passCount} passed</span>
              <span class="fail">✗ {currentEntry.testResult.summary.failCount} failed</span>
              <span class="skip">⊘ {currentEntry.testResult.summary.skipCount} skipped</span>
            </div>

            {#if currentEntry.testResult.assertions && currentEntry.testResult.assertions.length > 0}
              <table class="test-table">
                <thead>
                  <tr>
                    <th>Test Name</th>
                    <th>Status</th>
                    <th>Expected</th>
                    <th>Actual</th>
                    <th>Error</th>
                  </tr>
                </thead>
                <tbody>
                  {#each currentEntry.testResult.assertions as assertion}
                    <tr class={assertion.status}>
                      <td>{assertion.name}</td>
                      <td class="status">{assertion.status}</td>
                      <td>{assertion.expected}</td>
                      <td>{assertion.actual}</td>
                      <td class="error">{assertion.error || '-'}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            {/if}
          </div>
        </section>
      {/if}
    {/if}
  </div>
</Modal>

<style>
  .history-detail {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    min-height: 400px;
    max-height: 70vh;
    overflow-y: auto;
  }

  .loading,
  .empty {
    padding: 2rem;
    text-align: center;
    color: #999;
  }

  .detail-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.25rem 1.5rem;
    background-color: #2a2a2a;
    border-radius: 6px;
    gap: 2rem;
  }

  .header-info {
    display: flex;
    gap: 3rem;
    flex: 1;
  }

  .info-item {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .info-label {
    font-size: 0.75rem;
    font-weight: 600;
    color: #888;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .info-value {
    font-size: 0.9375rem;
    font-weight: 500;
    color: #e0e0e0;
  }

  .header-actions {
    display: flex;
    gap: 0.75rem;
    flex-shrink: 0;
  }

  .detail-section {
    padding: 1rem;
    background-color: #2a2a2a;
    border-radius: 4px;
  }

  .detail-section h3 {
    margin: 0 0 1rem 0;
    font-size: 1rem;
    font-weight: 600;
    color: #e0e0e0;
    border-bottom: 1px solid #3a3a3a;
    padding-bottom: 0.5rem;
  }

  .detail-section h4 {
    margin: 1rem 0 0.5rem 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: #bbb;
  }

  .request-info,
  .response-info {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .info-row {
    display: flex;
    gap: 0.75rem;
    align-items: center;
  }

  .method {
    font-weight: 600;
    color: #64b5f6;
    padding: 0.25rem 0.5rem;
    background-color: #1e1e1e;
    border-radius: 3px;
  }

  .url {
    color: #e0e0e0;
    word-break: break-all;
  }

  .status-code {
    font-weight: 600;
    padding: 0.25rem 0.5rem;
    border-radius: 3px;
    background-color: #1e1e1e;
  }

  .status-code.success {
    color: #81c784;
  }

  .status-code.error {
    color: #e57373;
  }

  .subsection {
    margin-top: 0.5rem;
  }

  .kv-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .kv-table th {
    text-align: left;
    padding: 0.5rem;
    background-color: #1e1e1e;
    color: #bbb;
    border-bottom: 1px solid #3a3a3a;
  }

  .kv-table td {
    padding: 0.5rem;
    border-bottom: 1px solid #2a2a2a;
  }

  .kv-table td.key {
    color: #64b5f6;
    font-weight: 500;
  }

  .kv-table td.value {
    color: #e0e0e0;
    word-break: break-word;
  }

  .body-content {
    background-color: #1e1e1e;
    color: #e0e0e0;
    padding: 1rem;
    border-radius: 4px;
    overflow-x: auto;
    font-size: 0.875rem;
    line-height: 1.5;
    margin: 0;
  }

  /* JSON Syntax Highlighting */
  .body-content :global(.json-key) {
    color: #9cdcfe;
  }

  .body-content :global(.json-string) {
    color: #ce9178;
  }

  .body-content :global(.json-number) {
    color: #b5cea8;
  }

  .body-content :global(.json-boolean) {
    color: #569cd6;
  }

  .body-content :global(.json-null) {
    color: #569cd6;
  }

  .test-results {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .test-summary {
    display: flex;
    gap: 1rem;
    padding: 0.75rem;
    background-color: #1e1e1e;
    border-radius: 4px;
  }

  .test-summary .pass {
    color: #81c784;
    font-weight: 600;
  }

  .test-summary .fail {
    color: #e57373;
    font-weight: 600;
  }

  .test-summary .skip {
    color: #888;
    font-weight: 600;
  }

  .test-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .test-table th {
    text-align: left;
    padding: 0.5rem;
    background-color: #1e1e1e;
    color: #bbb;
    border-bottom: 1px solid #3a3a3a;
  }

  .test-table td {
    padding: 0.5rem;
    border-bottom: 1px solid #2a2a2a;
    color: #e0e0e0;
  }

  .test-table tr.pass {
    background-color: rgba(129, 199, 132, 0.1);
  }

  .test-table tr.fail {
    background-color: rgba(229, 115, 115, 0.1);
  }

  .test-table td.status {
    font-weight: 600;
    text-transform: uppercase;
  }

  .test-table tr.pass td.status {
    color: #81c784;
  }

  .test-table tr.fail td.status {
    color: #e57373;
  }

  .test-table td.error {
    color: #e57373;
    font-size: 0.8rem;
  }
</style>
