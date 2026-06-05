<script>
  /**
   * 右クリックで表示する汎用コンテキストメニュー。
   *
   * items: Array<{ label: string, icon?: string, danger?: boolean, action: () => void }>
   */
  export let isOpen = false;
  export let x = 0;
  export let y = 0;
  export let items = [];
  export let onClose = () => {};

  let menuElement;

  // メニューが画面外にはみ出さないように位置を補正する
  $: adjustedX = clampPosition(x, menuElement?.offsetWidth || 0, typeof window !== 'undefined' ? window.innerWidth : 0);
  $: adjustedY = clampPosition(y, menuElement?.offsetHeight || 0, typeof window !== 'undefined' ? window.innerHeight : 0);

  function clampPosition(pos, size, max) {
    if (!max || !size) return pos;
    if (pos + size > max) {
      return Math.max(0, max - size - 4);
    }
    return pos;
  }

  function handleItemClick(item) {
    onClose();
    item.action();
  }

  // メニュー外をクリック（または別の場所を右クリック）したら閉じる
  function clickOutside(node) {
    const handle = (event) => {
      if (node && !node.contains(event.target)) {
        onClose();
      }
    };

    // mousedown / contextmenu の両方を捕捉して確実に閉じる
    document.addEventListener('mousedown', handle, true);
    document.addEventListener('contextmenu', handle, true);

    const handleKeydown = (event) => {
      if (event.key === 'Escape') {
        onClose();
      }
    };
    document.addEventListener('keydown', handleKeydown, true);

    return {
      destroy() {
        document.removeEventListener('mousedown', handle, true);
        document.removeEventListener('contextmenu', handle, true);
        document.removeEventListener('keydown', handleKeydown, true);
      }
    };
  }
</script>

{#if isOpen}
  <div
    class="context-menu"
    bind:this={menuElement}
    style="left: {adjustedX}px; top: {adjustedY}px;"
    use:clickOutside
    role="menu"
  >
    {#each items as item}
      <button
        class="context-menu-item"
        class:danger={item.danger}
        on:click={() => handleItemClick(item)}
        role="menuitem"
        type="button"
      >
        {#if item.icon}
          <span class="item-icon">{item.icon}</span>
        {/if}
        <span class="item-label">{item.label}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .context-menu {
    position: fixed;
    min-width: 180px;
    background: #1e1e1e;
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
    padding: 0.25rem;
    z-index: 1000;
  }

  .context-menu-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    width: 100%;
    padding: 0.5rem 0.75rem;
    border: none;
    background: none;
    color: #e0e0e0;
    font-size: 0.875rem;
    text-align: left;
    cursor: pointer;
    border-radius: 4px;
    transition: background 0.15s;
  }

  .context-menu-item:hover {
    background: #2a2a2a;
  }

  .context-menu-item.danger {
    color: #ef4444;
  }

  .context-menu-item.danger:hover {
    background: rgba(239, 68, 68, 0.12);
  }

  .item-icon {
    font-size: 0.875rem;
    width: 1.25rem;
    text-align: center;
    flex-shrink: 0;
  }

  .item-label {
    flex: 1;
  }
</style>
