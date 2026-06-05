<script>
  import { sendRequest as sendRequestAPI } from './api/request.js'
  import { saveRequest as saveRequestAPI } from './api/collection.js'
  import CollectionSidebar from './components/collections/CollectionSidebar.svelte'
  import EnvironmentSection from './components/environment/EnvironmentSection.svelte'
  import EnvironmentModal from './components/environment/EnvironmentModal.svelte'
  import HistorySection from './components/history/HistorySection.svelte'
  import HistoryModal from './components/history/HistoryModal.svelte'
  import HistoryDetailModal from './components/history/HistoryDetailModal.svelte'
  import RequestEditor from './components/request/RequestEditor.svelte'
  import ResponseViewer from './components/response/ResponseViewer.svelte'
  import SaveRequestModal from './components/request/SaveRequestModal.svelte'
  import { collectionStore } from './services/stores/collectionStore.js'
  import { environmentStore } from './services/stores/environmentStore.js'
  import { historyStore } from './services/stores/historyStore.js'

  let method = 'GET'
  let url = 'https://httpbin.org/get'
  let requestBody = ''
  let headers = []
  let queryParams = []
  let auth = { type: 'none', token: '', username: '', password: '' }
  let timeoutMs = 0 // 0 = use default
  let response = null
  let testResult = null
  let loading = false
  let selectedCollectionId = null
  let selectedNode = null
  let showSaveModal = false
  let showEnvironmentModal = false
  let showHistoryModal = false
  let showHistoryDetailModal = false
  let selectedHistoryId = null
  let environmentModalRef = null // EnvironmentModal への参照
  let currentEnvironment = null
  let collections = []
  let sidebarTab = 'collections' // 'collections' | 'history'

  // Store の購読
  collectionStore.subscribe(state => {
    collections = state.collections
  })

  async function sendRequest() {
    console.log('[sendRequest] Starting request:', { method, url })
    loading = true
    response = null
    testResult = null
    try {
      // Headers と QueryParams を enabled なものだけフィルタ
      const enabledHeaders = headers.filter(h => h.enabled).map(h => ({
        key: h.key,
        value: h.value,
        enabled: h.enabled
      }))

      const enabledQueryParams = queryParams.filter(q => q.enabled).map(q => ({
        key: q.key,
        value: q.value,
        enabled: q.enabled
      }))

      // Auth 設定を構築
      const authConfig = auth.type !== 'none' ? {
        type: auth.type,
        token: auth.token || '',
        username: auth.username || '',
        password: auth.password || ''
      } : null

      // シンプルなリクエスト用に Request オブジェクトを構築
      const request = {
        ID: '',
        Name: 'Quick Request',
        Method: method,
        URL: url,
        Headers: enabledHeaders,
        QueryParams: enabledQueryParams,
        Body: requestBody ? {
          ContentType: 'application/json',
          Content: requestBody
        } : null,
        Auth: authConfig,
        PreRequests: [],
        Extractions: [],
        Tests: [],
        Variables: [],
        TimeoutMs: timeoutMs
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
          statusCode: result.response.statusCode,
          bodyLength: result.response.bodyString?.length || 0
        })
        const resp = result.response
        response = {
          statusCode: resp.statusCode,
          body: resp.bodyString || '',
          headers: JSON.stringify(resp.headers, null, 2),
          duration: resp.durationMs
        }
        // テスト結果を保存
        if (result.testResult) {
          testResult = result.testResult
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
      // リクエスト送信後に履歴を再読み込み（最近の5件のみ）
      await historyStore.loadRecentHistory()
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
      headers = node.Request.Headers || []
      queryParams = node.Request.QueryParams || []
      auth = node.Request.Auth || { type: 'none', token: '', username: '', password: '' }
      timeoutMs = node.Request.TimeoutMs || 0
    }
  }

  function handleSave() {
    showSaveModal = true
  }

  async function handleSaveSubmit(name, collectionId, parentId) {
    console.log('[handleSaveSubmit]', { name, collectionId, parentId })
    
    try {
      // Headers と QueryParams を enabled なものだけフィルタ
      const enabledHeaders = headers.filter(h => h.enabled).map(h => ({
        key: h.key,
        value: h.value,
        enabled: h.enabled
      }))

      const enabledQueryParams = queryParams.filter(q => q.enabled).map(q => ({
        key: q.key,
        value: q.value,
        enabled: q.enabled
      }))

      // Auth 設定を構築
      const authConfig = auth.type !== 'none' ? {
        type: auth.type,
        token: auth.token || '',
        username: auth.username || '',
        password: auth.password || ''
      } : null

      // Request オブジェクトを構築
      const request = {
        ID: '',
        Name: name,
        Method: method,
        URL: url,
        Headers: enabledHeaders,
        QueryParams: enabledQueryParams,
        Body: requestBody ? {
          ContentType: 'application/json',
          Content: requestBody
        } : null,
        Auth: authConfig,
        PreRequests: [],
        Extractions: [],
        Tests: [],
        Variables: [],
        TimeoutMs: timeoutMs
      }

      const input = {
        CollectionID: collectionId,
        ParentID: parentId,
        Name: name,
        Request: request
      }

      const result = await saveRequestAPI(input)
      console.log('[handleSaveSubmit] Result:', result)

      if (result.error) {
        console.error('[handleSaveSubmit] Failed to save request:', result.error)
      } else {
        showSaveModal = false
        // コレクションを再読み込み
        await collectionStore.loadCollection(collectionId)
      }
    } catch (err) {
      console.error('[handleSaveSubmit] Error:', err)
    }
  }

  function handleNewEnvironment() {
    currentEnvironment = null
    showEnvironmentModal = true
  }

  function handleEditEnvironment(environment) {
    currentEnvironment = environment
    showEnvironmentModal = true
  }

  async function handleEnvironmentSubmit(name, variables) {
    console.log('[handleEnvironmentSubmit] Called:', { name, variablesCount: variables.length, variables })
    
    try {
      // Variables を API 用の形式に変換
      const formattedVariables = variables.map(v => ({
        key: v.key,
        value: v.value,
        isSecret: v.isSecret || false,
        scope: 'environment'
      }))

      console.log('[handleEnvironmentSubmit] Formatted variables:', formattedVariables)

      if (currentEnvironment) {
        // 更新
        const input = {
          environmentId: currentEnvironment.id,
          name: name,
          variables: formattedVariables
        }
        console.log('[handleEnvironmentSubmit] Updating environment:', input)
        const result = await environmentStore.updateEnvironment(input)
        console.log('[handleEnvironmentSubmit] Update result:', result)
      } else {
        // 新規作成
        const input = {
          name: name,
          variables: formattedVariables
        }
        console.log('[handleEnvironmentSubmit] Creating environment:', input)
        const result = await environmentStore.createEnvironment(input)
        console.log('[handleEnvironmentSubmit] Create result:', result)
      }

      showEnvironmentModal = false
      currentEnvironment = null
      console.log('[handleEnvironmentSubmit] Modal closed - success')
    } catch (err) {
      console.error('[handleEnvironmentSubmit] Error:', err)
      // エラー時はダイアログを閉じない
      // エラーメッセージを EnvironmentModal に表示
      if (environmentModalRef && environmentModalRef.setError) {
        environmentModalRef.setError(err.message || 'An error occurred')
      }
    }
  }

  async function handleEnvironmentDelete() {
    if (!currentEnvironment) return

    try {
      const environmentId = currentEnvironment.id
      await environmentStore.deleteEnvironment(environmentId)
      showEnvironmentModal = false
      currentEnvironment = null
    } catch (err) {
      console.error('[handleEnvironmentDelete] Error:', err)
    }
  }

  function handleViewAllHistory() {
    console.log('[handleViewAllHistory] Opening history modal')
    showHistoryModal = true
  }

  function handleSelectHistoryEntry(entry) {
    console.log('[handleSelectHistoryEntry] Entry selected:', entry)
    selectedHistoryId = entry.id
    showHistoryDetailModal = true
  }

  async function handleRerunRequest(historyEntry) {
    console.log('[handleRerunRequest] Re-running request from history:', historyEntry)
    
    // 履歴詳細モーダルを閉じる
    showHistoryDetailModal = false
    
    // リクエスト情報を UI にセット
    if (historyEntry.request) {
      method = historyEntry.request.method || 'GET'
      url = historyEntry.request.url || ''
      
      // Headers を KeyValue 形式に変換
      headers = (historyEntry.request.headers || []).map(h => ({
        key: h.key,
        value: h.value,
        enabled: true
      }))
      
      // Body があれば設定
      requestBody = historyEntry.request.body || ''
      
      // QueryParams はURLに含まれているのでここでは設定しない
      queryParams = []
      
      // Auth はデフォルト（履歴に含まれていない）
      auth = { type: 'none', token: '', username: '', password: '' }
    }
    
    // リクエストを即座に実行
    await sendRequest()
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
  <div class="sidebar-container">
    <EnvironmentSection 
      onNewEnvironment={handleNewEnvironment}
      onEditEnvironment={handleEditEnvironment}
    />
    
    <!-- タブナビゲーション -->
    <div class="sidebar-tabs">
      <button
        class="sidebar-tab"
        class:active={sidebarTab === 'collections'}
        on:click={() => sidebarTab = 'collections'}
      >
        Collections
      </button>
      <button
        class="sidebar-tab"
        class:active={sidebarTab === 'history'}
        on:click={() => sidebarTab = 'history'}
      >
        History
      </button>
    </div>
    
    <!-- タブコンテンツ -->
    <div class="sidebar-tab-content">
      {#if sidebarTab === 'collections'}
        <CollectionSidebar onSelectNode={handleSelectNode} />
      {:else if sidebarTab === 'history'}
        <HistorySection 
          onViewAllHistory={handleViewAllHistory}
          onSelectEntry={handleSelectHistoryEntry}
        />
      {/if}
    </div>
  </div>

  <!-- 一時的なデバッグパネル -->
  {#if true}
    <div style="position: fixed; bottom: 10px; right: 10px; background: rgba(0, 0, 0, 0.9); color: #0f0; padding: 12px; font-family: 'Courier New', monospace; font-size: 11px; max-width: 450px; max-height: 300px; overflow: auto; z-index: 99999; border: 2px solid #0f0; border-radius: 4px; box-shadow: 0 4px 8px rgba(0,0,0,0.5);">
      <div style="color: #ff0; font-weight: bold; margin-bottom: 8px; border-bottom: 1px solid #0f0; padding-bottom: 4px;">🐛 Debug Panel</div>
      <div style="font-size: 10px; color: #888; margin-bottom: 8px;">Press 'Cmd+D' to toggle (not implemented)</div>
      <div><strong>Response:</strong> {response ? 'Present' : 'None'}</div>
      <div><strong>Loading:</strong> {loading}</div>
      <div><strong>Method:</strong> {method}</div>
      <div><strong>URL:</strong> {url}</div>
      {#if response}
        <div style="margin-top: 8px; padding-top: 8px; border-top: 1px solid #333;">
          <strong>Status:</strong> {response.statusCode || 'N/A'}<br/>
          <strong>Body Length:</strong> {response.body?.length || 0}
        </div>
      {/if}
    </div>
  {/if}

  <main class="main-content">
    <header class="app-header">
      <h1>API Client</h1>
    </header>

    <section class="request-section">
      <RequestEditor
        bind:method
        bind:url
        bind:requestBody
        bind:headers
        bind:queryParams
        bind:auth
        bind:timeoutMs
        {loading}
        onSend={sendRequest}
        onSave={handleSave}
      />
    </section>

    {#if response}
      <section class="response">
        <ResponseViewer {response} {testResult} />
      </section>
    {/if}
  </main>
</div>

<SaveRequestModal
  isOpen={showSaveModal}
  onClose={() => showSaveModal = false}
  onSubmit={handleSaveSubmit}
  {collections}
  currentCollection={null}
/>

<EnvironmentModal
  bind:this={environmentModalRef}
  isOpen={showEnvironmentModal}
  onClose={() => {
    showEnvironmentModal = false
    currentEnvironment = null
  }}
  onSubmit={handleEnvironmentSubmit}
  onDelete={currentEnvironment ? handleEnvironmentDelete : null}
  environment={currentEnvironment}
/>

<HistoryModal
  isOpen={showHistoryModal}
  onClose={() => showHistoryModal = false}
  onSelectEntry={handleSelectHistoryEntry}
/>

<HistoryDetailModal
  isOpen={showHistoryDetailModal}
  onClose={() => {
    showHistoryDetailModal = false
    selectedHistoryId = null
  }}
  onRerun={handleRerunRequest}
  historyId={selectedHistoryId}
/>

<style>
  .app-container {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }

  .sidebar-container {
    width: 300px;
    height: 100vh;
    background: #252525;
    border-right: 1px solid #3a3a3a;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .sidebar-tabs {
    display: flex;
    border-bottom: 1px solid #3a3a3a;
    background: #2a2a2a;
    flex-shrink: 0;
  }

  .sidebar-tab {
    flex: 1;
    padding: 0.75rem 1rem;
    border: none;
    background: none;
    color: #999;
    font-size: 0.875rem;
    font-weight: 500;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
  }

  .sidebar-tab:hover {
    color: #e0e0e0;
    background: #2d2d2d;
  }

  .sidebar-tab.active {
    color: #6366f1;
    border-bottom-color: #6366f1;
    background: #252525;
  }

  .sidebar-tab-content {
    flex: 1;
    overflow-y: auto;
    min-height: 0;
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

  .request-section {
    border: 1px solid #3a3a3a;
    border-radius: 8px;
    overflow: hidden;
    margin-bottom: 1rem;
    height: 400px;
    display: flex;
    flex-direction: column;
  }

  .response {
    margin-bottom: 1rem;
  }
</style>
