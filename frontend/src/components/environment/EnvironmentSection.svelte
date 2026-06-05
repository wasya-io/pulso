<script>
  /**
   * EnvironmentSection - 環境変数セクション（サイドバー用）
   */
  import { onMount } from 'svelte';
  import { environmentStore } from '../../services/stores/environmentStore.js';
  import Button from '../common/Button.svelte';
  import Dropdown from '../common/Dropdown.svelte';

  export let onNewEnvironment = () => {};
  export let onEditEnvironment = () => {};

  // Svelte の自動購読を使用
  $: storeState = $environmentStore;
  $: environments = storeState.environments || [];
  $: activeEnvironment = storeState.activeEnvironment;
  $: loading = storeState.loading;

  $: console.log('[EnvironmentSection] State updated:', { 
    environmentsCount: environments.length, 
    activeEnvironmentName: activeEnvironment?.name,
    environments: environments
  });

  onMount(async () => {
    console.log('[EnvironmentSection] onMount - loading environments');
    await environmentStore.loadEnvironments();
    await environmentStore.loadActiveEnvironment();
  });

  // リアクティブにドロップダウンオプションを生成
  $: environmentOptions = [
    { label: 'No Environment', value: '' },
    ...environments.map(env => ({
      label: env.name || 'Unnamed',
      value: env.id || ''
    }))
  ];

  // リアクティブに現在の環境IDを取得
  $: currentEnvironmentId = activeEnvironment 
    ? (activeEnvironment.id || '') 
    : '';

  async function handleEnvironmentChange(environmentId) {
    console.log('[EnvironmentSection] handleEnvironmentChange:', environmentId);
    if (environmentId === '') {
      // No Environment selected - could clear active environment
      return;
    }
    
    try {
      await environmentStore.setActiveEnvironment(environmentId);
    } catch (error) {
      console.error('[EnvironmentSection] Failed to set active environment:', error);
    }
  }

  function handleNewEnvironment() {
    console.log('[EnvironmentSection] handleNewEnvironment');
    onNewEnvironment();
  }

  function handleEditEnvironment() {
    console.log('[EnvironmentSection] handleEditEnvironment');
    if (!activeEnvironment) {
      // 環境が選択されていない場合は何もしない
      return;
    }
    onEditEnvironment(activeEnvironment);
  }
</script>

<div class="environment-section">
  <div class="section-header">
    <h3>Environment</h3>
  </div>

  <div class="section-content">
    {#if loading && environments.length === 0}
      <div class="loading">読み込み中...</div>
    {:else}
      <div class="environment-selector">
        <Dropdown
          options={environmentOptions}
          value={currentEnvironmentId}
          onChange={handleEnvironmentChange}
          placeholder="Select environment"
        />
      </div>

      <div class="actions">
        <Button 
          size="small" 
          variant="secondary" 
          on:click={handleEditEnvironment}
          disabled={!activeEnvironment}
        >
          Edit
        </Button>
        <Button size="small" on:click={handleNewEnvironment}>
          + New
        </Button>
      </div>
    {/if}
  </div>
</div>

<style>
  .environment-section {
    border-bottom: 1px solid #3a3a3a;
    padding: 1rem;
  }

  .section-header {
    margin-bottom: 0.75rem;
  }

  .section-header h3 {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: #e0e0e0;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .section-content {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .loading {
    padding: 0.5rem;
    text-align: center;
    color: #999;
    font-size: 0.875rem;
  }

  .environment-selector {
    width: 100%;
  }

  .actions {
    display: flex;
    gap: 0.5rem;
  }
</style>
