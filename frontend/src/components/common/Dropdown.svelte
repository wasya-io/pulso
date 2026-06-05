<script>
  export let options = []; // Array<{ label: string, value: any }>
  export let value = null;
  export let placeholder = 'Select...';
  export let disabled = false;

  let isOpen = false;

  function toggle() {
    if (!disabled) {
      isOpen = !isOpen;
    }
  }

  function select(option) {
    value = option.value;
    isOpen = false;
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
    border: 1px solid #D1D5DB;
    border-radius: 4px;
    background: white;
    text-align: left;
    cursor: pointer;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .dropdown-toggle:hover:not(:disabled) {
    border-color: #5B21B6;
  }

  .dropdown-toggle:disabled {
    background: #F3F4F6;
    cursor: not-allowed;
  }

  .arrow {
    font-size: 10px;
    color: #6B7280;
  }

  .dropdown-menu {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    margin-top: 4px;
    background: white;
    border: 1px solid #D1D5DB;
    border-radius: 4px;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
    max-height: 200px;
    overflow-y: auto;
    z-index: 100;
  }

  .dropdown-item {
    width: 100%;
    padding: 8px 12px;
    border: none;
    background: white;
    text-align: left;
    cursor: pointer;
  }

  .dropdown-item:hover {
    background: #F3F4F6;
  }

  .dropdown-item.selected {
    background: #EDE9FE;
    color: #5B21B6;
  }
</style>
