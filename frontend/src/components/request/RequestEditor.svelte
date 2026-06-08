<script>
  /**
   * RequestEditor - リクエスト編集コンポーネント（タブ形式）
   */
  import HeadersTab from './HeadersTab.svelte';
  import QueryTab from './QueryTab.svelte';
  import AuthTab from './AuthTab.svelte';
  import SettingsTab from './SettingsTab.svelte';
  import TestsTab from './TestsTab.svelte';
  import Button from '../common/Button.svelte';
  import JsonEditor from '../common/JsonEditor.svelte';
  import EnvVarInput from '../common/EnvVarInput.svelte';

  export let method = 'GET';
  export let url = '';
  export let requestBody = '';
  export let headers = [];
  export let queryParams = [];
  export let auth = { type: 'none', token: '', username: '', password: '' };
  export let tests = [];
  export let onSend = () => {};
  export let onSave = () => {};
  export let onNew = () => {};
  export let loading = false;
  export let timeoutMs = 0; // 0 = use default

  $: disabled = loading;

  const methods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'];
  let activeTab = 'body';

  function handleMethodChange(e) {
    method = e.target.value;
  }

  function handleUrlChange(e) {
    url = e.target.value;
  }

  function handleBodyChange(e) {
    requestBody = e.target.value;
  }

  function handleHeadersChange(updatedHeaders) {
    headers = updatedHeaders;
  }

  function handleQueryChange(updatedQueryParams) {
    queryParams = updatedQueryParams;
  }

  function handleAuthChange(updatedAuth) {
    auth = updatedAuth;
  }

  function handleTestsChange(updatedTests) {
    tests = updatedTests;
  }

  function handleTimeoutChange(timeout) {
    timeoutMs = timeout;
  }

  function handleSend() {
    onSend();
  }

  function handleSave() {
    onSave();
  }

  function setActiveTab(tab) {
    activeTab = tab;
  }

  // メソッドごとのカラークラス
  const methodColors = {
    GET:     'method-get',
    POST:    'method-post',
    PUT:     'method-put',
    PATCH:   'method-patch',
    DELETE:  'method-delete',
    HEAD:    'method-head',
    OPTIONS: 'method-options',
  };
  $: methodClass = methodColors[method] || 'method-get';
</script>

<div class="request-editor">
  <!-- URL バー -->
  <div class="request-bar">
    <select bind:value={method} on:change={handleMethodChange} class="method-select method-badge {methodClass}" disabled={loading}>
      {#each methods as m}
        <option value={m}>{m}</option>
      {/each}
    </select>
    <EnvVarInput
      value={url}
      placeholder="Enter request URL"
      {disabled}
      inputClass="url-input"
      onKeydown={(e) => e.key === 'Enter' && !loading && handleSend()}
      on:change={(e) => { url = e.detail; handleUrlChange({ target: { value: e.detail } }); }}
    />
    <Button variant="secondary" size="medium" on:click={() => onNew()} disabled={loading}>
      New
    </Button>
    <Button variant="secondary" size="medium" on:click={handleSave} disabled={loading}>
      Save
    </Button>
    <button class="send-btn" on:click={handleSend} disabled={loading}>
      {#if loading}
        <span class="spinner"></span>
        <span>Sending...</span>
      {:else}
        Send
      {/if}
    </button>
  </div>

  <!-- タブナビゲーション -->
  <div class="tabs">
    <button
      class="tab"
      class:active={activeTab === 'body'}
      disabled={loading}
      on:click={() => setActiveTab('body')}
    >
      Body
    </button>
    <button
      class="tab"
      class:active={activeTab === 'headers'}
      disabled={loading}
      on:click={() => setActiveTab('headers')}
    >
      Headers
      {#if headers.length > 0}
        <span class="badge">{headers.length}</span>
      {/if}
    </button>
    <button
      class="tab"
      class:active={activeTab === 'query'}
      disabled={loading}
      on:click={() => setActiveTab('query')}
    >
      Query
      {#if queryParams.length > 0}
        <span class="badge">{queryParams.length}</span>
      {/if}
    </button>
    <button
      class="tab"
      class:active={activeTab === 'auth'}
      disabled={loading}
      on:click={() => setActiveTab('auth')}
    >
      Auth
      {#if auth.type !== 'none'}
        <span class="badge">●</span>
      {/if}
    </button>
    <button
      class="tab"
      class:active={activeTab === 'settings'}
      disabled={loading}
      on:click={() => setActiveTab('settings')}
    >
      Settings
      {#if timeoutMs > 0}
        <span class="badge">●</span>
      {/if}
    </button>
    <button
      class="tab"
      class:active={activeTab === 'tests'}
      disabled={loading}
      on:click={() => setActiveTab('tests')}
    >
      Tests
      {#if tests.length > 0}
        <span class="badge">{tests.length}</span>
      {/if}
    </button>
  </div>

  <!-- タブコンテンツ -->
  <div class="tab-content">
    {#if loading}
      <div class="loading-overlay">
        <div class="loading-spinner"></div>
        <p class="loading-text">Sending request...</p>
      </div>
    {/if}
    
    {#if activeTab === 'body'}
      <div class="body-tab">
        <JsonEditor
          bind:value={requestBody}
          {disabled}
          on:change={(e) => handleBodyChange({ target: { value: e.detail } })}
        />
      </div>
    {:else if activeTab === 'headers'}
      <HeadersTab
        {headers}
        {loading}
        onChange={handleHeadersChange}
      />
    {:else if activeTab === 'query'}
      <QueryTab
        {queryParams}
        {loading}
        onChange={handleQueryChange}
      />
    {:else if activeTab === 'auth'}
      <AuthTab
        {auth}
        {loading}
        onChange={handleAuthChange}
      />
    {:else if activeTab === 'settings'}
      <SettingsTab
        {timeoutMs}
        {loading}
        onChange={handleTimeoutChange}
      />
    {:else if activeTab === 'tests'}
      <TestsTab
        {tests}
        {loading}
        onChange={handleTestsChange}
      />
    {/if}
  </div>
</div>

<style>
  .request-editor {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #1e1e1e;
  }

  .request-bar {
    display: flex;
    gap: 0.5rem;
    padding: 1rem;
    border-bottom: 1px solid #3a3a3a;
    align-items: center;
  }

  /* EnvVarInput の wrapper が flex:1 を取れるように */
  :global(.request-bar .env-input-wrapper) {
    flex: 1;
  }

  /* EnvVarInput 内部の input に url スタイルを適用 */
  :global(.request-bar .url-input) {
    width: 100%;
    padding: 0.5rem 0.875rem;
    border: 1px solid var(--color-border, #3a3a3a);
    border-radius: 6px;
    background: var(--color-surface-2, #2a2a2a);
    color: var(--color-text, #e0e0e0);
    font-size: 0.9rem;
    font-family: inherit;
    outline: none;
    transition: border-color 0.15s;
    box-sizing: border-box;
  }

  :global(.request-bar .url-input:focus) {
    border-color: var(--color-accent, #6366f1);
  }

  /* URL 欄に環境変数が含まれるときのハイライト */
  :global(.request-bar .url-input.has-env-var) {
    border-color: rgba(245, 158, 11, 0.6);
  }

  .method-select {
    padding: 0.5rem 0.875rem;
    border: 1px solid var(--color-border, #3a3a3a);
    border-radius: 6px;
    background: var(--color-surface-2, #2a2a2a);
    font-weight: 700;
    font-size: 0.8rem;
    font-family: inherit;
    cursor: pointer;
    letter-spacing: 0.04em;
    min-width: 88px;
    appearance: none;
    -webkit-appearance: none;
    text-align: center;
  }

  /* メソッドカラー */
  .method-badge.method-get    { color: var(--method-get,     #22c55e); border-color: var(--method-get,     #22c55e); background: rgba(34, 197, 94, 0.08); }
  .method-badge.method-post   { color: var(--method-post,    #f59e0b); border-color: var(--method-post,    #f59e0b); background: rgba(245,158, 11, 0.08); }
  .method-badge.method-put    { color: var(--method-put,     #3b82f6); border-color: var(--method-put,     #3b82f6); background: rgba(59,130,246, 0.08); }
  .method-badge.method-patch  { color: var(--method-patch,   #8b5cf6); border-color: var(--method-patch,   #8b5cf6); background: rgba(139, 92,246, 0.08); }
  .method-badge.method-delete { color: var(--method-delete,  #ef4444); border-color: var(--method-delete,  #ef4444); background: rgba(239, 68, 68, 0.08); }
  .method-badge.method-head,
  .method-badge.method-options { color: var(--color-text-muted, #8b949e); }

  .url-input {
    flex: 1;
    padding: 0.5rem 0.875rem;
    border: 1px solid var(--color-border, #3a3a3a);
    border-radius: 6px;
    background: var(--color-surface-2, #2a2a2a);
    color: var(--color-text, #e0e0e0);
    font-size: 0.9rem;
    font-family: inherit;
    outline: none;
    transition: border-color 0.15s;
  }

  .url-input:focus {
    border-color: var(--color-accent, #6366f1);
  }

  .send-btn {
    padding: 0.5rem 1.375rem;
    border: none;
    border-radius: 6px;
    background: var(--color-accent, #6366f1);
    color: white;
    font-weight: 600;
    font-size: 0.9rem;
    font-family: inherit;
    cursor: pointer;
    transition: background 0.15s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .send-btn:hover:not(:disabled) {
    background: var(--color-accent-hover, #4f46e5);
  }

  .send-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .spinner {
    width: 14px;
    height: 14px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: white;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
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
    font-size: 0.9rem;
    font-weight: 500;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-family: inherit;
  }

  .tab:hover:not(:disabled) {
    color: #e0e0e0;
    background: #2a2a2a;
  }

  .tab:disabled {
    opacity: 0.5;
    cursor: not-allowed;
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

  .tab.active .badge {
    background: #6366f1;
    color: white;
  }

  .tab-content {
    flex: 1;
    overflow-y: auto;
    position: relative;
  }

  .loading-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(30, 30, 30, 0.9);
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    gap: 1rem;
    z-index: 100;
    backdrop-filter: blur(2px);
  }

  .loading-spinner {
    width: 48px;
    height: 48px;
    border: 4px solid rgba(99, 102, 241, 0.2);
    border-top-color: #6366f1;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  .loading-text {
    color: #e0e0e0;
    font-size: 0.875rem;
    font-weight: 500;
    margin: 0;
  }

  .body-tab {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow: hidden;
  }
</style>
