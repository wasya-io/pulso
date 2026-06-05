<script>
  export let options = []; // Array<{ label: string, value: any }>
  export let value = null;
  export let placeholder = 'Select...';
  export let disabled = false;
  export let onChange = (value) => {};

  let isOpen = false;

  function toggle() {
    if (!disabled) {
      isOpen = !isOpen;
    }
  }

  function select(option) {
    value = option.value;
    isOpen = false;
    onChange(value);
  }

  function getLabel() {
    const selected = options.find(opt => opt.value === value);
    return selected ? selected.label : placeholder;
  }
</script>

<div class="dropdown" class:disabled>
  <button class="dropdown-toggle" on:click={toggle} {disabled}>
    {getLabel()}
    <span class="arrow">▼</span>
  </button>
  {#if isOpen}
    <div class="dropdown-menu">
      {#each options as option}
        <button
          class="dropdown-item"
          class:selected={option.value === value}
          on:click={() => select(option)}
        >
          {option.label}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .dropdown {
    position: relative;
    width: 100%;
  }

  .dropdown-toggle {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    background: #1e1e1e;
    color: #e0e0e0;
    text-align: left;
    cursor: pointer;
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 0.875rem;
  }

  .dropdown-toggle:hover:not(:disabled) {
    border-color: #6366f1;
  }

  .dropdown-toggle:disabled {
    background: #2a2a2a;
    cursor: not-allowed;
    opacity: 0.6;
  }

  .arrow {
    font-size: 10px;
    color: #999;
  }

  .dropdown-menu {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    margin-top: 4px;
    background: #1e1e1e;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.3);
    max-height: 200px;
    overflow-y: auto;
    z-index: 100;
  }

  .dropdown-item {
    width: 100%;
    padding: 8px 12px;
    border: none;
    background: #1e1e1e;
    color: #e0e0e0;
    text-align: left;
    cursor: pointer;
    font-size: 0.875rem;
  }

  .dropdown-item:hover {
    background: #2a2a2a;
  }

  .dropdown-item.selected {
    background: #3a3a3a;
    color: #6366f1;
  }
</style>
