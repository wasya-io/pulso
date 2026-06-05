<script>
  export let value = '';
  export let placeholder = '';
  export let type = 'text';
  export let disabled = false;
  export let readonly = false;
</script>

{#if type === 'text'}
  <input
    type="text"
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
{:else if type === 'password'}
  <input
    type="password"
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
{:else if type === 'email'}
  <input
    type="email"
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
{:else if type === 'number'}
  <input
    type="number"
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
{:else}
  <input
    type="text"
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
{/if}

<style>
  .input {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    font-size: 14px;
    background: #1e1e1e;
    color: #e0e0e0;
  }

  .input:focus {
    outline: none;
    border-color: #6366f1;
    box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
  }

  .input:disabled {
    background: #2a2a2a;
    cursor: not-allowed;
    opacity: 0.6;
  }

  .input::placeholder {
    color: #666;
  }
</style>
