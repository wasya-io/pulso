<script>
  export let variant = 'primary'; // 'primary' | 'secondary' | 'danger'
  export let size = 'medium'; // 'small' | 'medium' | 'large'
  export let disabled = false;
  export let type = 'button';
</script>

<button
  {type}
  {disabled}
  class="btn btn-{variant} btn-{size}"
  on:click
>
  <slot />
</button>

<style>
  .btn {
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-weight: 500;
    transition: all 0.2s;
  }

  .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .btn-small {
    padding: 4px 12px;
    font-size: 12px;
  }

  .btn-medium {
    padding: 8px 16px;
    font-size: 14px;
  }

  .btn-large {
    padding: 12px 24px;
    font-size: 16px;
  }

  .btn-primary {
    background: #5B21B6;
    color: white;
  }

  .btn-primary:hover:not(:disabled) {
    background: #6D28D9;
  }

  .btn-secondary {
    background: #6B7280;
    color: white;
  }

  .btn-secondary:hover:not(:disabled) {
    background: #4B5563;
  }

  .btn-danger {
    background: #DC2626;
    color: white;
  }

  .btn-danger:hover:not(:disabled) {
    background: #B91C1C;
  }
</style>
