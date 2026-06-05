<script>
  import Modal from './Modal.svelte';
  import Button from './Button.svelte';

  export let isOpen = false;
  export let title = '確認';
  export let message = '';
  export let onConfirm = () => {};
  export let onCancel = () => {};

  function handleConfirm() {
    onConfirm();
  }

  function handleCancel() {
    onCancel();
  }
</script>

<Modal {isOpen} {title} onClose={handleCancel}>
  <div class="confirm-dialog">
    <p class="message">{message}</p>
    
    <div class="actions">
      <Button variant="secondary" on:click={handleCancel}>
        キャンセル
      </Button>
      <Button variant="danger" on:click={handleConfirm}>
        削除
      </Button>
    </div>
  </div>
</Modal>

<style>
  .confirm-dialog {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .message {
    margin: 0;
    font-size: 0.875rem;
    color: #e0e0e0;
    line-height: 1.6;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
  }
</style>
