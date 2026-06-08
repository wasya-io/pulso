<script>
  import { sendRequest as sendRequestAPI } from './api/request.js'
  import { saveRequest as saveRequestAPI, updateRequest as updateRequestAPI } from './api/collection.js'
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
  let tests = []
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

  // 未保存状態の管理
  let savedSnapshot = null
  let isDirty = false

  function takeSnapshot() {
    savedSnapshot = JSON.stringify({ method, url, requestBody, headers, queryParams, auth, tests, timeoutMs })
    isDirty = false
  }

  // method/url/body など編集されたら isDirty を立てる
  // （$: による再計算ではなく、各バインド変数の変化を個別に追跡）
  $: if (savedSnapshot !== null) {
    const current = JSON.stringify({ method, url, requestBody, headers, queryParams, auth, tests, timeoutMs })
    isDirty = current !== savedSnapshot
  }

  // ブレッドクラムの構築
  // コレクション名 > フォルダ名... > リクエスト名
  let currentCollectionData = null

  $: breadcrumb = (() => {
    if (!selectedNode || selectedNode.type !== 'request') return []
    const parts = []

    // コレクション名
    const col = collections.find(c => c.id === selectedCollectionId)
    if (col) parts.push({ label: col.name, type: 'collection' })

    // フォルダパスを再帰的に検索（ルート直下の場合は null が返る）
    if (currentCollectionData?.nodes) {
      const folderPath = findFolderPath(currentCollectionData.nodes, selectedNode.id)
      if (folderPath) {
        for (const folder of folderPath) {
          parts.push({ label: folder.name, type: 'folder' })
        }
      }
    }

    // リクエスト名
    parts.push({ label: selectedNode.name, type: 'request' })
    return parts
  })()

  // ノードIDに至るフォルダパスを返す（フォルダノードの配列）
  function findFolderPath(nodes, targetId, path = []) {
    for (const node of nodes) {
      if (node.id === targetId) return path
      if (node.type === 'folder' && node.children?.length) {
        const found = findFolderPath(node.children, targetId, [...path, node])
        if (found !== null) return found
      }
    }
    return null
  }

  // Store の購読
  collectionStore.subscribe(state => {
    collections = state.collections
    currentCollectionData = state.currentCollection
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
        Tests: tests
          .filter(t => t.expected.trim() !== '')
          .map(t => ({
            name:       t.name || '',
            target:     t.target,
            expression: t.expression || '',
            operator:   t.operator,
            expected:   t.expected,
          })),
        Variables: [],
        TimeoutMs: timeoutMs
      }

      const input = {
        CollectionID: selectedCollectionId || '',
        NodeID: selectedNode?.id || '',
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
    
    if (node.type === 'request' && node.request) {
      method = node.request.method || 'GET'
      url = node.request.url || ''
      requestBody = node.request.body?.content || ''
      headers = (node.request.headers || []).map(h => ({ key: h.key, value: h.value, enabled: h.enabled ?? true }))
      queryParams = (node.request.queryParams || []).map(q => ({ key: q.key, value: q.value, enabled: q.enabled ?? true }))
      auth = node.request.auth || { type: 'none', token: '', username: '', password: '' }
      timeoutMs = node.request.timeoutMs || 0
      tests = (node.request.tests || []).map(t => ({
        name:       t.name || '',
        target:     t.target || 'status',
        expression: t.expression || '',
        operator:   t.operator || 'eq',
        expected:   t.expected || '',
      }))
      // 選択直後にスナップショットを取る（未保存判定の基準）
      takeSnapshot()
    }
  }

  function handleSave() {
    // 既存リクエストが選択されている場合は上書き保存、それ以外は Save As ダイアログ
    if (selectedNode && selectedNode.type === 'request') {
      handleUpdateRequest()
    } else {
      showSaveModal = true
    }
  }

  // 新規リクエスト: 選択を解除してエディタをデフォルト状態に戻す
  function handleNew() {
    selectedNode = null
    selectedCollectionId = null
    method = 'GET'
    url = ''
    requestBody = ''
    headers = []
    queryParams = []
    auth = { type: 'none', token: '', username: '', password: '' }
    tests = []
    timeoutMs = 0
    response = null
    testResult = null
    savedSnapshot = null
    isDirty = false
  }

  // コレクション右クリック → 新規リクエスト
  // エディタをリセットしてから Save As ダイアログを指定コレクション初期選択で開く
  let saveModalInitialCollectionId = null
  function handleNewRequest(collectionId) {
    handleNew()
    saveModalInitialCollectionId = collectionId
    showSaveModal = true
  }

  async function handleUpdateRequest() {
    // 選択中のリクエストノードを上書き更新する
    try {
      const enabledHeaders = headers.filter(h => h.enabled).map(h => ({ key: h.key, value: h.value, enabled: h.enabled }))
      const enabledQueryParams = queryParams.filter(q => q.enabled).map(q => ({ key: q.key, value: q.value, enabled: q.enabled }))
      const authConfig = auth.type !== 'none'
        ? { type: auth.type, token: auth.token || '', username: auth.username || '', password: auth.password || '' }
        : null

      const request = {
        method,
        url,
        headers: enabledHeaders,
        queryParams: enabledQueryParams,
        body: requestBody ? { contentType: 'application/json', content: requestBody } : null,
        auth: authConfig,
        preRequests: [],
        extractions: [],
        tests: tests
          .filter(t => t.expected.trim() !== '')
          .map(t => ({
            name:       t.name || '',
            target:     t.target,
            expression: t.expression || '',
            operator:   t.operator,
            expected:   t.expected,
          })),
        variables: [],
        timeoutMs,
      }

      await collectionStore.updateRequest({
        collectionId: selectedCollectionId,
        nodeId: selectedNode.id,
        name: selectedNode.name,
        request,
      })

      // 保存成功後に isDirty をリセット
      takeSnapshot()
    } catch (err) {
      console.error('[handleUpdateRequest] Error:', err)
    }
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
        Tests: tests
          .filter(t => t.expected.trim() !== '')
          .map(t => ({
            name:       t.name || '',
            target:     t.target,
            expression: t.expression || '',
            operator:   t.operator,
            expected:   t.expected,
          })),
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
        // 保存成功後にスナップショットを更新して isDirty をリセット
        takeSnapshot()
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
        <CollectionSidebar 
          onSelectNode={handleSelectNode}
          selectedNodeId={selectedNode?.id}
          onNewRequest={handleNewRequest}
        />
      {:else if sidebarTab === 'history'}
        <HistorySection 
          onViewAllHistory={handleViewAllHistory}
          onSelectEntry={handleSelectHistoryEntry}
        />
      {/if}
    </div>
  </div>

  <main class="main-content">
    <header class="app-header">
      <h1>API Client</h1>
    </header>

    <!-- ブレッドクラム + 未保存インジケーター（常に表示してレイアウト固定） -->
    <div class="breadcrumb-bar">
      <div class="breadcrumb">
        {#if breadcrumb.length > 0}
          {#each breadcrumb as crumb, i}
            {#if i > 0}
              <span class="breadcrumb-sep">/</span>
            {/if}
            <span class="breadcrumb-item crumb-{crumb.type}">{crumb.label}</span>
          {/each}
          <!-- 選択解除ボタン -->
          <button class="clear-btn" on:click={handleNew} title="選択を解除して新規リクエスト">
            ×
          </button>
        {:else}
          <span class="breadcrumb-item crumb-new">New Request</span>
        {/if}
      </div>
      {#if isDirty}
        <span class="dirty-badge" title="未保存の変更があります">● 未保存</span>
      {/if}
    </div>

    <section class="request-section">
      <RequestEditor
        bind:method
        bind:url
        bind:requestBody
        bind:headers
        bind:queryParams
        bind:auth
        bind:tests
        bind:timeoutMs
        {loading}
        onSend={sendRequest}
        onSave={handleSave}
        onNew={handleNew}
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
  onClose={() => { showSaveModal = false; saveModalInitialCollectionId = null }}
  onSubmit={handleSaveSubmit}
  {collections}
  currentCollection={null}
  initialCollectionId={saveModalInitialCollectionId}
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
    background: var(--color-bg);
  }

  .sidebar-container {
    width: 320px;
    height: 100vh;
    background: var(--color-surface);
    border-right: 1px solid var(--color-border);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .sidebar-tabs {
    display: flex;
    border-bottom: 1px solid var(--color-border);
    flex-shrink: 0;
  }

  .sidebar-tab {
    flex: 1;
    padding: 0.75rem 1rem;
    border: none;
    background: none;
    color: var(--color-text-muted);
    font-size: 0.9rem;
    font-weight: 500;
    font-family: inherit;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.15s;
  }

  .sidebar-tab:hover {
    color: var(--color-text);
    background: var(--color-surface-2);
  }

  .sidebar-tab.active {
    color: var(--color-accent);
    border-bottom-color: var(--color-accent);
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
    background: var(--color-bg);
  }

  .app-header h1 {
    font-size: 1rem;
    font-weight: 600;
    color: var(--color-text-muted);
    margin: 0 0 1rem 0;
    letter-spacing: 0.02em;
  }

  .request-section {
    border: 1px solid var(--color-border);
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

  .breadcrumb-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 0.625rem;
    padding: 0 0.25rem;
    min-height: 24px;
  }

  .breadcrumb {
    display: flex;
    align-items: center;
    gap: 5px;
    flex-wrap: wrap;
  }

  .breadcrumb-sep {
    color: var(--color-text-dim);
    font-size: 0.8rem;
    user-select: none;
  }

  .breadcrumb-item {
    font-size: 0.8rem;
    font-weight: 500;
    color: var(--color-text-muted);
  }

  .crumb-collection {
    color: var(--color-text-muted);
  }

  .crumb-folder {
    color: #f59e0b;
    opacity: 0.9;
  }

  .crumb-request {
    color: var(--color-text);
    font-weight: 600;
  }

  .crumb-new {
    color: var(--color-text-dim);
    font-style: italic;
  }

  .clear-btn {
    background: none;
    border: none;
    color: var(--color-text-dim);
    font-size: 0.875rem;
    cursor: pointer;
    padding: 0 4px;
    line-height: 1;
    border-radius: 3px;
    transition: color 0.15s, background 0.15s;
    font-family: inherit;
  }

  .clear-btn:hover {
    color: var(--color-text);
    background: var(--color-surface-3);
  }

  .dirty-badge {
    font-size: 0.75rem;
    font-weight: 600;
    color: #f59e0b;
    letter-spacing: 0.02em;
    animation: pulse 2s ease-in-out infinite;
  }

  @keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
  }
</style>
