<script>
  /**
   * QueryTab - Query Parameters 編集タブ
   */
  import KeyValueEditor from '../common/KeyValueEditor.svelte';

  export let queryParams = [];
  export let loading = false;
  export let onChange = (queryParams) => {};

  function handleChange(updatedQueryParams) {
    onChange(updatedQueryParams);
  }
</script>

<div class="query-tab">
  <div class="tab-header">
    <h3>Query Parameters</h3>
    <p class="description">URLクエリパラメータを追加・編集します</p>
  </div>
  
  <div class="tab-content">
    <KeyValueEditor
      items={queryParams}
      showEnabled={true}
      showSecret={false}
      {loading}
      onChange={handleChange}
    />
  </div>
</div>

<style>
  .query-tab {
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
</style>
