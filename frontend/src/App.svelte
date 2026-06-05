<script>
  import { sendRequest as sendRequestAPI } from './api/request.js'
  import CollectionSidebar from './components/collections/CollectionSidebar.svelte'

  let method = 'GET'
  let url = 'https://httpbin.org/get'
  let requestBody = ''
  let response = null
  let loading = false
  let selectedCollectionId = null
  let selectedNode = null

  const methods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']

  async function sendRequest() {
    console.log('[sendRequest] Starting request:', { method, url })
    loading = true
    response = null
    try {
      // シンプルなリクエスト用に Request オブジェクトを構築
      const request = {
        ID: '',
        Name: 'Quick Request',
        Method: method,
        URL: url,
        Headers: [],
        QueryParams: [],
        Body: requestBody ? {
          ContentType: 'application/json',
          Content: requestBody
        } : null,
        Auth: null,
        PreRequests: [],
        Extractions: [],
        Tests: [],
        Variables: [],
        TimeoutMs: 30000
      }

      const input = {
        CollectionID: selectedCollectionId || '',
        NodeID: selectedNode?.ID || '',
        Request: request
      }
      
      const result = await sendRequestAPI(input)
      console.log('[sendRequest] Result received:', result)
      
      if (result.error) {
        console.error('[sendRequest] Error:', result.error)
        response = { error: result.error.message || result.error.Message || 'Unknown error' }
      } else if (result.response) {
        console.log('[sendRequest] Success:', {
          statusCode: result.response.StatusCode,
          bodyLength: result.response.BodyString?.length || 0
        })
        const resp = result.response
        response = {
          statusCode: resp.StatusCode,
          status: `${resp.StatusCode}`,
          body: resp.BodyString || '',
          headers: JSON.stringify(resp.Headers, null, 2),
          duration: resp.DurationMs
        }
      } else {
        console.warn('[sendRequest] No response or error in result')
        response = { error: 'No response received' }
      }
    } catch (err) {
      console.error('[sendRequest] Exception:', err)
      response = { error: err.toString() }
    } finally {
      loading = false
    }
  }

  function handleSelectNode(collectionId, node) {
    selectedCollectionId = collectionId
    selectedNode = node
    
    if (node.Type === 'request' && node.Request) {
      // ノードのリクエスト情報を表示エリアに読み込む
      method = node.Request.Method || 'GET'
      url = node.Request.URL || ''
      requestBody = node.Request.Body?.Content || ''
    }
  }

  function getStatusClass(code) {
    if (code >= 200 && code < 300) return 'status-success'
    if (code >= 300 && code < 400) return 'status-redirect'
    if (code >= 400 && code < 500) return 'status-client-error'
    return 'status-server-error'
  }

  function formatBody(body) {
    try {
      return JSON.stringify(JSON.parse(body), null, 2)
    } catch {
      return body
    }
  }
</script>

<div class="app-container">
  <CollectionSidebar onSelectNode={handleSelectNode} />

  <main class="main-content">
    <header class="app-header">
      <h1>API Client</h1>
    </header>

    <section class="request-bar">
      <select bind:value={method} class="method-select">
        {#each methods as m}
          <option value={m}>{m}</option>
        {/each}
      </select>
      <input
        bind:value={url}
        class="url-input"
        placeholder="Enter request URL"
        type="text"
        on:keydown={(e) => e.key === 'Enter' && sendRequest()}
      />
      <button class="send-btn" on:click={sendRequest} disabled={loading}>
        {loading ? 'Sending...' : 'Send'}
      </button>
    </section>

    {#if method !== 'GET' && method !== 'HEAD'}
      <section class="request-body">
        <label for="body">Request Body</label>
        <textarea
          id="body"
          bind:value={requestBody}
          placeholder={'{"key": "value"}'}
          rows="6"
        ></textarea>
      </section>
    {/if}

    {#if response}
      <section class="response">
        {#if response.error}
          <div class="response-error">{response.error}</div>
        {:else}
          <div class="response-meta">
            <span class="status {getStatusClass(response.statusCode)}">
              {response.statusCode} {response.status?.replace(`${response.statusCode} `, '')}
            </span>
            <span class="duration">{response.duration}ms</span>
          </div>

          <div class="response-tabs">
            <details open>
              <summary>Body</summary>
              <pre class="response-body">{formatBody(response.body)}</pre>
            </details>
            <details>
              <summary>Headers</summary>
              <pre class="response-headers">{response.headers}</pre>
            </details>
          </div>
        {/if}
      </section>
    {/if}
  </main>
</div>

<style>
  .app-container {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }

  .main-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow-y: auto;
    padding: 1rem;
  }

  .app-header h1 {
    font-size: 1.25rem;
    font-weight: 600;
    color: #e0e0e0;
    margin: 0 0 1rem 0;
  }

  .request-bar {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 1rem;
  }

  .method-select {
    padding: 0.5rem 0.75rem;
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    background: #2a2a2a;
    color: #e0e0e0;
    font-weight: 600;
    font-size: 0.875rem;
    cursor: pointer;
  }

  .url-input {
    flex: 1;
    padding: 0.5rem 0.75rem;
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    background: #2a2a2a;
    color: #e0e0e0;
    font-size: 0.875rem;
    outline: none;
    transition: border-color 0.2s;
  }

  .url-input:focus {
    border-color: #6366f1;
  }

  .send-btn {
    padding: 0.5rem 1.25rem;
    border: none;
    border-radius: 6px;
    background: #6366f1;
    color: white;
    font-weight: 600;
    font-size: 0.875rem;
    cursor: pointer;
    transition: background 0.2s;
  }

  .send-btn:hover:not(:disabled) {
    background: #4f46e5;
  }

  .send-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .request-body {
    margin-bottom: 1rem;
  }

  .request-body label {
    display: block;
    font-size: 0.75rem;
    color: #999;
    margin-bottom: 0.25rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .request-body textarea {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    background: #2a2a2a;
    color: #e0e0e0;
    font-family: 'SF Mono', 'Fira Code', monospace;
    font-size: 0.8125rem;
    resize: vertical;
    outline: none;
    box-sizing: border-box;
  }

  .request-body textarea:focus {
    border-color: #6366f1;
  }

  .response {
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

  .response-tabs details {
    border-bottom: 1px solid #3a3a3a;
  }

  .response-tabs details:last-child {
    border-bottom: none;
  }

  .response-tabs summary {
    padding: 0.5rem 1rem;
    font-size: 0.75rem;
    font-weight: 600;
    color: #999;
    cursor: pointer;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    user-select: none;
  }

  .response-tabs summary:hover {
    color: #e0e0e0;
  }

  .response-body,
  .response-headers {
    margin: 0;
    padding: 1rem;
    font-family: 'SF Mono', 'Fira Code', monospace;
    font-size: 0.8125rem;
    color: #e0e0e0;
    overflow-x: auto;
    white-space: pre-wrap;
    word-break: break-word;
  }
</style>
