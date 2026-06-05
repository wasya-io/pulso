<script>
  import Modal from '../common/Modal.svelte';
  import Input from '../common/Input.svelte';
  import Button from '../common/Button.svelte';

  export let isOpen = false;
  export let onClose = () => {};
  export let onSubmit = (name) => {};

  let name = '';

  function handleSubmit() {
    if (name.trim()) {
      onSubmit(name.trim());
      name = '';
    }
  }

  function handleClose() {
    name = '';
    onClose();
  }

  function handleKeydown(e) {
    if (e.key === 'Enter') {
      handleSubmit();
    }
  }
</script>

<Modal {isOpen} title="新しいコレクション" onClose={handleClose}>
  <div class="form">
    <div class="form-group">
      <label for="collection-name">コレクション名</label>
      <Input
        id="collection-name"
        bind:value={name}
        placeholder="例: My API"
        on:keydown={handleKeydown}
      />
    </div>

    <div class="form-actions">
      <Button variant="secondary" on:click={handleClose}>
        キャンセル
      </Button>
      <Button on:click={handleSubmit} disabled={!name.trim()}>
        作成
      </Button>
    </div>
  </div>
</Modal>

<style>
  .form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .form-group label {
    font-size: 0.875rem;
    font-weight: 500;
    color: #e0e0e0;
  }

  .form-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
  }
</style>
