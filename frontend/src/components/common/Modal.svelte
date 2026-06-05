<script>
  export let isOpen = false;
  export let title = '';
  export let onClose = () => {};
  export let size = 'medium'; // 'small', 'medium', 'large'
</script>

{#if isOpen}
  <div class="modal-overlay" on:click={onClose} on:keydown={(e) => e.key === 'Escape' && onClose()} role="button" tabindex="-1">
    <div class="modal-content" class:small={size === 'small'} class:medium={size === 'medium'} class:large={size === 'large'} on:click|stopPropagation on:keydown|stopPropagation role="dialog" aria-modal="true">
      <div class="modal-header">
        <h2>{title}</h2>
        <button class="close-btn" on:click={onClose}>&times;</button>
      </div>
      <div class="modal-body">
        <slot />
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.75);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-content {
    background: #2a2a2a;
    border: 1px solid #3a3a3a;
    border-radius: 8px;
    width: 90%;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5);
  }

  .modal-content.small {
    max-width: 400px;
  }

  .modal-content.medium {
    max-width: 600px;
  }

  .modal-content.large {
    max-width: 900px;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 24px;
    border-bottom: 1px solid #3a3a3a;
    flex-shrink: 0;
  }

  .modal-header h2 {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
    color: #e0e0e0;
  }

  .close-btn {
    background: none;
    border: none;
    font-size: 28px;
    cursor: pointer;
    color: #999;
    line-height: 1;
    padding: 0;
  }

  .close-btn:hover {
    color: #e0e0e0;
  }

  .modal-body {
    padding: 24px;
    overflow-y: auto;
    flex: 1;
    min-height: 0;
  }

  /* スクロールバーのスタイル */
  .modal-body::-webkit-scrollbar {
    width: 8px;
  }

  .modal-body::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .modal-body::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 4px;
  }

  .modal-body::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
