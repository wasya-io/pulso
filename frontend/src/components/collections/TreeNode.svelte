<script>
  import ContextMenu from '../common/ContextMenu.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';
  import { collectionStore } from '../../services/stores/collectionStore.js';

  export let node;
  export let collectionId;
  export let level = 0;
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
        { label: 'サブフォルダを作成', icon: '📁', action: () => { showContextMenu = false; onAddFolder(node.id); } },
        { label: '削除', icon: '🗑️', danger: true, action: handleDeleteRequest },
      ]
    : [
        { label: '削除', icon: '🗑️', danger: true, action: handleDeleteRequest },
      ];

  $: indent = level * 16;
  $: hasChildren = node.children && node.children.length > 0;
  $: icon = node.type === 'folder' ? (expanded ? '📂' : '📁') : '📄';
  $: confirmMessage = node.type === 'folder'
    ? `フォルダ「${node.name}」を削除しますか？\n中のリクエストもすべて削除されます。`
    : `リクエスト「${node.name}」を削除しますか？`;
</script>

<div class="node">
  <div 
    class="node-content"
    class:folder={node.type === 'folder'}
    class:request={node.type === 'request'}
    style="padding-left: {indent + 12}px"
    on:click={handleClick}
    on:keydown={(e) => e.key === 'Enter' && handleClick()}
    on:contextmenu={handleContextMenu}
    role="button"
    tabindex="0"
  >
    <span class="node-icon">{icon}</span>
    <span class="node-name">{node.name}</span>
  </div>

  {#if expanded && hasChildren}
    <div class="node-children">
      {#each node.children as child (child.id)}
        <svelte:self
          node={child}
          {collectionId}
          level={level + 1}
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
  .node-content {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    cursor: pointer;
    transition: background 0.2s;
    user-select: none;
  }

  .node-content:hover {
    background: #2a2a2a;
  }

  .node-content.request:hover {
    background: #3a3a3a;
  }

  .node-icon {
    font-size: 0.875rem;
    flex-shrink: 0;
  }

  .node-name {
    flex: 1;
    font-size: 0.875rem;
    color: #e0e0e0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .node-children {
    /* 子ノード用のコンテナ */
  }
</style>
