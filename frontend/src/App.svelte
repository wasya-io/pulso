<script>
  import { sendRequest as sendRequestAPI } from './api/request.js'
  import { saveRequest as saveRequestAPI } from './api/collection.js'
  import CollectionSidebar from './components/collections/CollectionSidebar.svelte'
  import EnvironmentSection from './components/environment/EnvironmentSection.svelte'
  import EnvironmentModal from './components/environment/EnvironmentModal.svelte'
  import RequestEditor from './components/request/RequestEditor.svelte'
  import ResponseViewer from './components/response/ResponseViewer.svelte'
  import SaveRequestModal from './components/request/SaveRequestModal.svelte'
  import { collectionStore } from './services/stores/collectionStore.js'
  import { environmentStore } from './services/stores/environmentStore.js'

  let method = 'GET'
  let url = 'https://httpbin.org/get'
  let requestBody = ''
  let headers = []
  let queryParams = []
  let auth = { type: 'none', token: '', username: '', password: '' }
  let response = null
  let testResult = null
  let loading = false
  let selectedCollectionId = null
  let selectedNode = null
  let showSaveModal = false
  let showEnvironmentModal = false
  let currentEnvironment = null
  let collections = []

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
          statusCode: result.response.statusCode,
          bodyLength: result.response.bodyString?.length || 0
        })
        const resp = result.response
        response = {
          statusCode: resp.statusCode,
          status: `${resp.statusCode}`,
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
        TimeoutMs: 30000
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
        alert('リクエストの保存に失敗しました: ' + (result.error.message || result.error.Message))
      } else {
        showSaveModal = false
        // コレクションを再読み込み
        await collectionStore.loadCollection(collectionId)
      }
    } catch (err) {
      console.error('[handleSaveSubmit] Error:', err)
      alert('リクエストの保存中にエラーが発生しました: ' + err.toString())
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
    console.log('[handleEnvironmentSubmit]', { name, variables })
    
    try {
      // Variables を API 用の形式に変換
      const formattedVariables = variables.map(v => ({
        Key: v.key,
        Value: v.value,
        IsSecret: v.isSecret || false,
        Scope: 'environment'
      }))

      if (currentEnvironment) {
        // 更新
        const input = {
          EnvironmentID: currentEnvironment.id || currentEnvironment.ID,
          Name: name,
          Variables: formattedVariables
        }
        await environmentStore.updateEnvironment(input)
      } else {
        // 新規作成
        const input = {
          Name: name,
          Variables: formattedVariables
        }
        await environmentStore.createEnvironment(input)
      }

      showEnvironmentModal = false
      currentEnvironment = null
    } catch (err) {
      console.error('[handleEnvironmentSubmit] Error:', err)
      alert('環境の保存中にエラーが発生しました: ' + err.toString())
    }
  }

  async function handleEnvironmentDelete() {
    if (!currentEnvironment) return

    try {
      const environmentId = currentEnvironment.id || currentEnvironment.ID
      await environmentStore.deleteEnvironment(environmentId)
      showEnvironmentModal = false
      currentEnvironment = null
    } catch (err) {
      console.error('[handleEnvironmentDelete] Error:', err)
      alert('環境の削除中にエラーが発生しました: ' + err.toString())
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
  <div class="sidebar-container">
    <EnvironmentSection 
      onNewEnvironment={handleNewEnvironment}
      onEditEnvironment={handleEditEnvironment}
    />
    <CollectionSidebar onSelectNode={handleSelectNode} />
  </div>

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
  isOpen={showEnvironmentModal}
  onClose={() => {
    showEnvironmentModal = false
    currentEnvironment = null
  }}
  onSubmit={handleEnvironmentSubmit}
  onDelete={currentEnvironment ? handleEnvironmentDelete : null}
  environment={currentEnvironment}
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
