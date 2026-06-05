<script>
  /**
   * ResponseViewer - レスポンス表示コンポーネント（タブ形式）
   */
  export let response = null;
  export let testResult = null;

  let activeTab = 'body';

  function getStatusClass(code) {
    if (code >= 200 && code < 300) return 'status-success'
    if (code >= 300 && code < 400) return 'status-redirect'
    if (code >= 400 && code < 500) return 'status-client-error'
    return 'status-server-error'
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
    try {
      return JSON.stringify(JSON.parse(body), null, 2)
    } catch {
      return body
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

  function setActiveTab(tab) {
    activeTab = tab;
  }
</script>

<div class="response-viewer">
  {#if response.error}
    <div class="response-error">{response.error}</div>
  {:else}
    <div class="response-meta">
      <span class="status {getStatusClass(response.statusCode)}">
        {response.statusCode} {getStatusText(response.statusCode)}
      </span>
      <span class="duration">{response.duration}ms</span>
    </div>

    <!-- タブナビゲーション -->
    <div class="tabs">
      <button
        class="tab"
        class:active={activeTab === 'body'}
        on:click={() => setActiveTab('body')}
      >
        Body
      </button>
      <button
        class="tab"
        class:active={activeTab === 'headers'}
        on:click={() => setActiveTab('headers')}
      >
        Headers
      </button>
      {#if testResult}
        <button
          class="tab"
          class:active={activeTab === 'tests'}
          on:click={() => setActiveTab('tests')}
        >
          Tests
          <span class="badge" class:success={testResult.summary.failCount === 0} class:failure={testResult.summary.failCount > 0}>
            {testResult.summary.passCount}/{testResult.summary.totalCount}
          </span>
        </button>
      {/if}
    </div>

    <!-- タブコンテンツ -->
    <div class="tab-content">
      {#if activeTab === 'body'}
        <pre class="response-body">{@html getBodyHTML(response.body)}</pre>
      {:else if activeTab === 'headers'}
        <pre class="response-headers">{response.headers}</pre>
      {:else if activeTab === 'tests' && testResult}
        <div class="tests-content">
          <div class="test-summary">
            <h3>Test Summary</h3>
            <div class="summary-stats">
              <span class="stat success">✓ {testResult.summary.passCount} passed</span>
              <span class="stat failure">✗ {testResult.summary.failCount} failed</span>
              <span class="stat skip">⊘ {testResult.summary.skipCount} skipped</span>
            </div>
          </div>

          <div class="test-results">
            {#each testResult.assertions as assertion}
              <div class="test-item" class:pass={assertion.status === 'pass'} class:fail={assertion.status === 'fail'} class:skip={assertion.status === 'skip'}>
                <div class="test-header">
                  <span class="test-icon">
                    {#if assertion.status === 'pass'}✓{:else if assertion.status === 'fail'}✗{:else}⊘{/if}
                  </span>
                  <span class="test-name">{assertion.name}</span>
                </div>
                {#if assertion.status === 'fail' && assertion.error}
                  <div class="test-error">{assertion.error}</div>
                {/if}
                <div class="test-details">
                  <span class="label">Expected:</span> <span class="value">{assertion.expected}</span><br/>
                  <span class="label">Actual:</span> <span class="value">{assertion.actual}</span>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .response-viewer {
    border: 1px solid #3a3a3a;
    border-radius: 8px;
    overflow: hidden;
    background: #1e1e1e;
  }

  .response-error {
    padding: 1rem;
    color: #ef4444;
    font-size: 0.875rem;
  }

  .response-meta {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid #3a3a3a;
    background: #252525;
  }

  .status {
    font-weight: 600;
    font-size: 0.875rem;
    padding: 0.125rem 0.5rem;
    border-radius: 4px;
  }

  .status-success { background: #065f46; color: #6ee7b7; }
  .status-redirect { background: #92400e; color: #fcd34d; }
  .status-client-error { background: #7f1d1d; color: #fca5a5; }
  .status-server-error { background: #7f1d1d; color: #fca5a5; }

  .duration {
    font-size: 0.75rem;
    color: #999;
  }

  .tabs {
    display: flex;
    border-bottom: 1px solid #3a3a3a;
    background: #252525;
  }

  .tab {
    padding: 0.75rem 1rem;
    border: none;
    background: none;
    color: #999;
    font-size: 0.875rem;
    font-weight: 500;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .tab:hover {
    color: #e0e0e0;
    background: #2a2a2a;
  }

  .tab.active {
    color: #6366f1;
    border-bottom-color: #6366f1;
  }

  .badge {
    display: inline-block;
    padding: 0.125rem 0.375rem;
    background: #3a3a3a;
    color: #999;
    font-size: 0.75rem;
    border-radius: 10px;
    min-width: 18px;
    text-align: center;
  }

  .badge.success {
    background: #065f46;
    color: #6ee7b7;
  }

  .badge.failure {
    background: #7f1d1d;
    color: #fca5a5;
  }

  .tab.active .badge {
    background: #6366f1;
    color: white;
  }

  .tab-content {
    max-height: 400px;
    overflow-y: auto;
  }

  .response-body,
  .response-headers {
    margin: 0;
    padding: 1rem;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
    font-size: 0.8125rem;
    color: #e0e0e0;
    overflow-x: auto;
    white-space: pre-wrap;
    word-break: break-word;
  }

  /* JSON Syntax Highlighting */
  .response-body :global(.json-key) {
    color: #9cdcfe;
  }

  .response-body :global(.json-string) {
    color: #ce9178;
  }

  .response-body :global(.json-number) {
    color: #b5cea8;
  }

  .response-body :global(.json-boolean) {
    color: #569cd6;
  }

  .response-body :global(.json-null) {
    color: #569cd6;
  }

  .tests-content {
    padding: 1rem;
  }

  .test-summary {
    margin-bottom: 1rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid #3a3a3a;
  }

  .test-summary h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    font-weight: 600;
    color: #e0e0e0;
  }

  .summary-stats {
    display: flex;
    gap: 1rem;
  }

  .stat {
    font-size: 0.875rem;
    font-weight: 500;
  }

  .stat.success { color: #6ee7b7; }
  .stat.failure { color: #fca5a5; }
  .stat.skip { color: #999; }

  .test-results {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .test-item {
    padding: 0.75rem;
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    background: #252525;
  }

  .test-item.pass {
    border-color: #065f46;
    background: #0a2f2a;
  }

  .test-item.fail {
    border-color: #7f1d1d;
    background: #2a1a1a;
  }

  .test-item.skip {
    border-color: #3a3a3a;
    background: #2a2a2a;
    opacity: 0.7;
  }

  .test-header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
  }

  .test-icon {
    font-size: 1rem;
    font-weight: bold;
  }

  .test-item.pass .test-icon { color: #6ee7b7; }
  .test-item.fail .test-icon { color: #fca5a5; }
  .test-item.skip .test-icon { color: #999; }

  .test-name {
    font-size: 0.875rem;
    font-weight: 500;
    color: #e0e0e0;
  }

  .test-error {
    margin-bottom: 0.5rem;
    padding: 0.5rem;
    background: #1e1e1e;
    border-radius: 4px;
    font-size: 0.8125rem;
    color: #fca5a5;
  }

  .test-details {
    font-size: 0.8125rem;
    color: #999;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  }

  .test-details .label {
    font-weight: 500;
    color: #e0e0e0;
  }

  .test-details .value {
    color: #6ee7b7;
  }

  /* スクロールバーのスタイル */
  .tab-content::-webkit-scrollbar {
    width: 8px;
  }

  .tab-content::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .tab-content::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 4px;
  }

  .tab-content::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
