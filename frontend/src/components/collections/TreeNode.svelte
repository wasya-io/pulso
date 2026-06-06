<script>
  import { ChevronRight, ChevronDown } from 'lucide-svelte';
  import FolderIcon from '../common/icons/FolderIcon.svelte';
  import RequestIcon from '../common/icons/RequestIcon.svelte';
  import ContextMenu from '../common/ContextMenu.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';
  import { collectionStore } from '../../services/stores/collectionStore.js';

  export let node;
  export let collectionId;
  export let level = 0;
  export let selectedNodeId = null;  // 選択中ノード ID
  export let onSelect = (node) => {};
  export let onAddFolder = (nodeId) => {};

  let expanded = false;

  // コンテキストメニューの状態
  let showContextMenu = false;
  let contextMenuX = 0;
  let contextMenuY = 0;

  // 削除確認ダイアログの状態
  let showConfirm = false;

  function handleClick() {
    if (node.type === 'request') {
      onSelect(node);
    } else {
      expanded = !expanded;
    }
  }

  function handleContextMenu(event) {
    event.preventDefault();
    event.stopPropagation();
    contextMenuX = event.clientX;
    contextMenuY = event.clientY;
    showContextMenu = true;
  }

  function handleDeleteRequest() {
    showContextMenu = false;
    showConfirm = true;
  }

  async function confirmDelete() {
    showConfirm = false;
    try {
      await collectionStore.deleteNode(collectionId, node.id);
    } catch (error) {
      console.error('[TreeNode] Failed to delete node:', error);
    }
  }

  $: contextMenuItems = node.type === 'folder'
    ? [
        { label: 'サブフォルダを作成', icon: 'folder-plus', action: () => { showContextMenu = false; onAddFolder(node.id); } },
        { label: '削除', icon: 'trash', danger: true, action: handleDeleteRequest },
      ]
    : [
        { label: '削除', icon: 'trash', danger: true, action: handleDeleteRequest },
      ];

  $: indent = level * 14;
  $: hasChildren = node.children && node.children.length > 0;
  $: isSelected = node.type === 'request' && node.id === selectedNodeId;
  $: confirmMessage = node.type === 'folder'
    ? `フォルダ「${node.name}」を削除しますか？\n中のリクエストもすべて削除されます。`
    : `リクエスト「${node.name}」を削除しますか？`;
</script>

<div class="node">
  <div
    class="node-row"
    class:is-folder={node.type === 'folder'}
    class:is-request={node.type === 'request'}
    class:is-selected={isSelected}
    style="padding-left: {indent + 8}px"
    on:click={handleClick}
    on:keydown={(e) => e.key === 'Enter' && handleClick()}
    on:contextmenu={handleContextMenu}
    role="button"
    tabindex="0"
  >
    <!-- 展開インジケーター（フォルダのみ） -->
    <span class="chevron">
      {#if node.type === 'folder'}
        {#if expanded}
          <ChevronDown size={12} />
        {:else}
          <ChevronRight size={12} />
        {/if}
      {/if}
    </span>

    <!-- アイコン -->
    <span class="node-icon" class:folder-icon={node.type === 'folder'} class:request-icon={node.type === 'request'}>
      {#if node.type === 'folder'}
        <FolderIcon size={22} selected={expanded} />
      {:else}
        <RequestIcon size={22} selected={isSelected} />
      {/if}
    </span>

    <span class="node-name">{node.name}</span>
  </div>

  {#if expanded && hasChildren}
    <div class="node-children">
      {#each node.children as child (child.id)}
        <svelte:self
          node={child}
          {collectionId}
          level={level + 1}
          {selectedNodeId}
          {onSelect}
          {onAddFolder}
        />
      {/each}
    </div>
  {/if}
</div>

<ContextMenu
  isOpen={showContextMenu}
  x={contextMenuX}
  y={contextMenuY}
  items={contextMenuItems}
  onClose={() => showContextMenu = false}
/>

<ConfirmDialog
  isOpen={showConfirm}
  title="削除の確認"
  message={confirmMessage}
  onConfirm={confirmDelete}
  onCancel={() => showConfirm = false}
/>

<style>
  .node-row {
    display: flex;
    align-items: center;
    gap: 4px;
    padding-top: 4px;
    padding-bottom: 4px;
    padding-right: 8px;
    cursor: pointer;
    border-radius: 4px;
    margin: 1px 4px;
    transition: background 0.15s;
    user-select: none;
    min-height: 28px;
  }

  .node-row:hover {
    background: var(--color-surface-3);
  }

  .node-row:focus-visible {
    outline: 1px solid var(--color-accent);
    outline-offset: -1px;
  }

  .is-selected {
    background: var(--color-accent-dim);
    box-shadow: inset 2px 0 0 var(--color-accent); /* border-leftの代わりにbox-shadowでレイアウトに影響なし */
  }

  .is-selected .node-name {
    color: #a5b4fc;
    font-weight: 500;
  }

  .is-selected .request-icon {
    color: var(--color-accent);
  }

  .chevron {
    width: 14px;
    height: 14px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    color: var(--color-text-dim);
  }

  .node-icon {
    width: 22px;
    height: 22px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .folder-icon {
    color: #f59e0b;
  }

  .request-icon {
    color: var(--color-text-muted);
  }

  .node-name {
    flex: 1;
    font-size: 0.8125rem;
    color: var(--color-text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 400;
  }

  .is-request .node-name {
    color: var(--color-text-muted);
  }

  .node-children {
    /* 子ノード用のコンテナ */
  }
</style>
