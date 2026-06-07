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
    font-family: inherit;
    transition: all 0.2s;
  }

  .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .btn-small {
    padding: 4px 12px;
    font-size: 13px;
  }

  .btn-medium {
    padding: 8px 18px;
    font-size: 15px;
  }

  .btn-large {
    padding: 12px 26px;
    font-size: 16px;
  }

  .btn-primary {
    background: #6366f1;
    color: white;
  }

  .btn-primary:hover:not(:disabled) {
    background: #4f46e5;
  }

  .btn-secondary {
    background: #3a3a3a;
    color: #e0e0e0;
    border: 1px solid #4a4a4a;
  }

  .btn-secondary:hover:not(:disabled) {
    background: #4a4a4a;
  }

  .btn-danger {
    background: #ef4444;
    color: white;
  }

  .btn-danger:hover:not(:disabled) {
    background: #dc2626;
  }
</style>
