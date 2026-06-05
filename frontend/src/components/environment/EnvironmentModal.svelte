<script>
  /**
   * EnvironmentModal - 環境作成・編集モーダル
   */
  import Modal from '../common/Modal.svelte';
  import Input from '../common/Input.svelte';
  import Button from '../common/Button.svelte';
  import KeyValueEditor from '../common/KeyValueEditor.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';

  export let isOpen = false;
  export let onClose = () => {};
  export let onSubmit = (name, variables) => {};
  export let onDelete = null; // 編集モードの場合のみ提供
  export let environment = null; // 編集モードの場合は既存の環境

  let name = '';
  let variables = [];
  let showDeleteConfirm = false;
  let errorMessage = ''; // エラーメッセージ

  // environment が変更されたら入力フィールドを更新
  $: if (environment) {
    name = environment.name || '';
    variables = (environment.variables || []).map(v => ({
      key: v.key || '',
      value: v.value || '',
      enabled: true,
      isSecret: v.isSecret || false
    }));
  } else {
    name = '';
    variables = [];
  }

  $: isEditMode = !!environment;

  function handleVariablesChange(updatedVariables) {
    variables = updatedVariables;
  }

  function handleSubmit() {
    if (!name.trim()) {
      // フォームバリデーションで対応
      return;
    }

    errorMessage = ''; // エラーメッセージをクリア
    onSubmit(name.trim(), variables);
  }

  function handleCancel() {
    resetForm();
    onClose();
  }

  function handleDeleteClick() {
    showDeleteConfirm = true;
  }

  function confirmDelete() {
    showDeleteConfirm = false;
    if (onDelete) {
      onDelete();
    }
    resetForm();
  }

  function cancelDelete() {
    showDeleteConfirm = false;
  }

  function resetForm() {
    name = '';
    variables = [];
    errorMessage = '';
  }

  // 外部からエラーを設定できるようにする
  export function setError(message) {
    errorMessage = message;
  }

</script>

<Modal {isOpen} title={isEditMode ? 'Edit Environment' : 'New Environment'} onClose={handleCancel}>
  <form on:submit|preventDefault={handleSubmit}>
    {#if errorMessage}
      <div class="error-message">
        {errorMessage}
      </div>
    {/if}
    
    <div class="form-group">
      <label for="environment-name">Environment Name</label>
      <Input
        id="environment-name"
        bind:value={name}
        placeholder="Enter environment name"
        type="text"
        required
      />
    </div>

    <div class="form-group">
      <label>Variables</label>
      <div class="variables-editor">
        <KeyValueEditor
          items={variables}
          showEnabled={false}
          showSecret={true}
          onChange={handleVariablesChange}
        />
      </div>
    </div>

    <div class="actions">
      <div class="left-actions">
        {#if isEditMode && onDelete}
          <Button variant="danger" type="button" on:click={handleDeleteClick}>
            Delete
          </Button>
        {/if}
      </div>
      <div class="right-actions">
        <Button variant="secondary" type="button" on:click={handleCancel}>
          Cancel
        </Button>
        <Button variant="primary" type="submit">
          {isEditMode ? 'Update' : 'Create'}
        </Button>
      </div>
    </div>
  </form>
</Modal>

<ConfirmDialog
  isOpen={showDeleteConfirm}
  title="環境の削除"
  message="この環境を削除してもよろしいですか？"
  onConfirm={confirmDelete}
  onCancel={cancelDelete}
/>

<style>
  .error-message {
    padding: 0.75rem;
    margin-bottom: 1rem;
    background: rgba(239, 68, 68, 0.1);
    border: 1px solid #ef4444;
    border-radius: 4px;
    color: #ef4444;
    font-size: 0.875rem;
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

  .variables-editor {
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    overflow: hidden;
    max-height: 300px;
    overflow-y: auto;
  }

  .actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 1.5rem;
  }

  .left-actions {
    display: flex;
    gap: 0.5rem;
  }

  .right-actions {
    display: flex;
    gap: 0.5rem;
  }

  /* スクロールバーのスタイル */
  .variables-editor::-webkit-scrollbar {
    width: 8px;
  }

  .variables-editor::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .variables-editor::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 4px;
  }

  .variables-editor::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
