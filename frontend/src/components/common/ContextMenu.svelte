<script>
  import { FolderPlus, Trash2, FilePlus } from 'lucide-svelte';

  /**
   * 右クリックで表示する汎用コンテキストメニュー。
   *
   * items: Array<{ label: string, icon?: 'folder-plus'|'trash', danger?: boolean, action: () => void }>
   */
  export let isOpen = false;
  export let x = 0;
  export let y = 0;
  export let items = [];
  export let onClose = () => {};

  let menuElement;

  $: adjustedX = clamp(x, menuElement?.offsetWidth || 160, typeof window !== 'undefined' ? window.innerWidth : 9999);
  $: adjustedY = clamp(y, menuElement?.offsetHeight || 80, typeof window !== 'undefined' ? window.innerHeight : 9999);

  function clamp(pos, size, max) {
    if (!max || !size) return pos;
    return pos + size > max ? Math.max(0, max - size - 4) : pos;
  }

  function handleItemClick(item) {
    onClose();
    item.action();
  }

  function clickOutside(node) {
    const handle = (event) => {
      if (node && !node.contains(event.target)) onClose();
    };
    const handleKey = (event) => {
      if (event.key === 'Escape') onClose();
    };
    // click（左クリック確定後）で外側クリックを検知して閉じる
    // contextmenu は除外（右クリックで開いた直後に document の contextmenu が伝播して即閉じるため）
    document.addEventListener('click', handle, false);
    document.addEventListener('keydown', handleKey, false);
    return {
      destroy() {
        document.removeEventListener('click', handle, false);
        document.removeEventListener('keydown', handleKey, false);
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
        <span class="item-icon">
          {#if item.icon === 'folder-plus'}
            <FolderPlus size={13} />
          {:else if item.icon === 'file-plus'}
            <FilePlus size={13} />
          {:else if item.icon === 'trash'}
            <Trash2 size={13} />
          {/if}
        </span>
        <span class="item-label">{item.label}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .context-menu {
    position: fixed;
    min-width: 172px;
    background: var(--color-surface-2);
    border: 1px solid var(--color-border-2);
    border-radius: 6px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
    padding: 3px;
    z-index: 1000;
  }

  .context-menu-item {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 7px 12px;
    border: none;
    background: none;
    color: var(--color-text);
    font-size: 0.9rem;
    font-family: inherit;
    text-align: left;
    cursor: pointer;
    border-radius: 4px;
    transition: background 0.12s;
  }

  .context-menu-item:hover {
    background: var(--color-surface-3);
  }

  .context-menu-item.danger {
    color: #f87171;
  }

  .context-menu-item.danger:hover {
    background: rgba(239, 68, 68, 0.1);
  }

  .item-icon {
    width: 16px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    opacity: 0.8;
  }

  .item-label {
    flex: 1;
  }
</style>
