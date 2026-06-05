<script>
  /**
   * SettingsTab - リクエスト設定タブ
   */
  import Input from '../common/Input.svelte';

  export let timeoutMs = 0; // 0 = Use Default
  export let onChange = (timeout) => {};
  export let loading = false;

  let useCustomTimeout = timeoutMs > 0;
  let customTimeoutValue = timeoutMs > 0 ? timeoutMs : 30000;

  $: if (useCustomTimeout) {
    onChange(customTimeoutValue);
  } else {
    onChange(0);
  }

  function handleRadioChange(e) {
    useCustomTimeout = e.target.value === 'custom';
  }

  function handleTimeoutInput(e) {
    const value = parseInt(e.target.value, 10);
    if (!isNaN(value) && value > 0) {
      customTimeoutValue = value;
    }
  }
</script>

<div class="settings-tab">
  <div class="tab-header">
    <h3>Request Settings</h3>
    <p class="description">リクエストのタイムアウトやその他の設定</p>
  </div>

  <div class="settings-content">
    <!-- Timeout Settings -->
    <div class="setting-group">
      <h4>Timeout</h4>
      <p class="setting-description">
        リクエストのタイムアウト時間を設定します。デフォルトの場合、フォルダ → コレクション → システムデフォルト（30秒）の順に継承されます。
      </p>

      <div class="radio-group">
        <label class="radio-label">
          <input
            type="radio"
            name="timeout-mode"
            value="default"
            checked={!useCustomTimeout}
            on:change={handleRadioChange}
            disabled={loading}
          />
          <span>Use Default</span>
        </label>
        <label class="radio-label">
          <input
            type="radio"
            name="timeout-mode"
            value="custom"
            checked={useCustomTimeout}
            on:change={handleRadioChange}
            disabled={loading}
          />
          <span>Custom Timeout</span>
        </label>
      </div>

      {#if useCustomTimeout}
        <div class="custom-timeout-input">
          <Input
            type="number"
            bind:value={customTimeoutValue}
            on:input={handleTimeoutInput}
            placeholder="30000"
            disabled={loading}
            min="1"
            max="300000"
          />
          <span class="unit">ms</span>
        </div>
        <p class="hint">有効範囲: 1〜300000 ミリ秒（1ms〜5分）</p>
      {:else}
        <p class="hint">
          デフォルト値が適用されます（階層的に継承）
        </p>
      {/if}
    </div>
  </div>
</div>

<style>
  .settings-tab {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow-y: auto;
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

  .settings-content {
    padding: 1rem;
  }

  .setting-group {
    margin-bottom: 2rem;
  }

  .setting-group h4 {
    margin: 0 0 0.5rem 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: #e0e0e0;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .setting-description {
    margin: 0 0 1rem 0;
    font-size: 0.875rem;
    color: #999;
    line-height: 1.5;
  }

  .radio-group {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    margin-bottom: 1rem;
  }

  .radio-label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
    font-size: 0.875rem;
    color: #e0e0e0;
  }

  .radio-label input[type="radio"] {
    cursor: pointer;
  }

  .radio-label input[type="radio"]:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  .custom-timeout-input {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    max-width: 300px;
  }

  .unit {
    font-size: 0.875rem;
    color: #999;
    font-weight: 500;
  }

  .hint {
    margin: 0.5rem 0 0 0;
    font-size: 0.75rem;
    color: #666;
    font-style: italic;
  }
</style>
