<script>
  export let value = '';
  export let placeholder = '';
  export let type = 'text';
  export let disabled = false;
  export let readonly = false;
</script>

<input
  {type}
  {placeholder}
  {disabled}
  {readonly}
  bind:value
  class="input"
  on:input
  on:change
  on:focus
  on:blur
  on:keydown
/>

<style>
  .input {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid #D1D5DB;
    border-radius: 4px;
    font-size: 14px;
    background: white;
    color: #111827;
  }

  .input:focus {
    outline: none;
    border-color: #5B21B6;
    box-shadow: 0 0 0 3px rgba(91, 33, 182, 0.1);
  }

  .input:disabled {
    background: #F3F4F6;
    cursor: not-allowed;
  }

  .input::placeholder {
    color: #9CA3AF;
  }
</style>
