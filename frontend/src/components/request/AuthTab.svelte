<script>
  /**
   * AuthTab - 認証設定タブ
   */
  import Dropdown from '../common/Dropdown.svelte';
  import Input from '../common/Input.svelte';

  export let auth = { type: 'none', token: '', username: '', password: '' };
  export let loading = false;
  export let onChange = (auth) => {};

  const authTypes = [
    { value: 'none', label: 'No Auth' },
    { value: 'bearer', label: 'Bearer Token' },
    { value: 'basic', label: 'Basic Auth' }
  ];

  function handleTypeChange(newType) {
    const updated = {
      type: newType,
      token: auth.token || '',
      username: auth.username || '',
      password: auth.password || ''
    };
    onChange(updated);
  }

  function handleTokenChange(e) {
    onChange({ ...auth, token: e.target.value });
  }

  function handleUsernameChange(e) {
    onChange({ ...auth, username: e.target.value });
  }

  function handlePasswordChange(e) {
    onChange({ ...auth, password: e.target.value });
  }
</script>

<div class="auth-tab">
  <div class="tab-header">
    <h3>Authorization</h3>
    <p class="description">認証方式を選択し、必要な認証情報を入力します</p>
  </div>
  
  <div class="tab-content">
    <div class="form-group">
      <label for="auth-type">Type</label>
      <Dropdown
        id="auth-type"
        disabled={loading}
        options={authTypes}
        value={auth.type || 'none'}
        onChange={handleTypeChange}
      />
    </div>

    {#if auth.type === 'bearer'}
      <div class="form-group">
        <label for="bearer-token">Bearer Token</label>
        <Input
          id="bearer-token"
          type="password"
          placeholder="Enter bearer token"
          value={auth.token || ''}
          disabled={loading}
          on:input={handleTokenChange}
        />
      </div>
    {:else if auth.type === 'basic'}
      <div class="form-group">
        <label for="basic-username">Username</label>
        <Input
          id="basic-username"
          type="text"
          placeholder="Enter username"
          value={auth.username || ''}
          disabled={loading}
          on:input={handleUsernameChange}
        />
      </div>
      <div class="form-group">
        <label for="basic-password">Password</label>
        <Input
          id="basic-password"
          type="password"
          placeholder="Enter password"
          value={auth.password || ''}
          disabled={loading}
          on:input={handlePasswordChange}
        />
      </div>
    {/if}
  </div>
</div>

<style>
  .auth-tab {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #1e1e1e;
  }

  .tab-header {
    padding: 1rem;
    border-bottom: 1px solid #3a3a3a;
  }

  .tab-header h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1rem;
    font-weight: 600;
    color: #e0e0e0;
  }

  .tab-header .description {
    margin: 0;
    font-size: 0.875rem;
    color: #999;
  }

  .tab-content {
    flex: 1;
    overflow-y: auto;
    padding: 1rem;
  }

  .form-group {
    margin-bottom: 1rem;
  }

  .form-group label {
    display: block;
    margin-bottom: 0.5rem;
    font-size: 0.875rem;
    font-weight: 500;
    color: #e0e0e0;
  }
</style>
