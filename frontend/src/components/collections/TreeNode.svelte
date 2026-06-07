<script>
  import { ChevronRight, ChevronDown } from 'lucide-svelte';
  import FolderIcon from '../common/icons/FolderIcon.svelte';
  import RequestIcon from '../common/icons/RequestIcon.svelte';
  import ContextMenu from '../common/ContextMenu.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import { dragState } from './dragState.js';

  export let node;
  export let collectionId;
  export let level = 0;
  export let selectedNodeId = null;
  export let onSelect = (node) => {};
  export let onAddFolder = (nodeId) => {};
  /**
   * ドロップ時に呼ばれるコールバック。
   * CollectionTree 側で親ノードの特定と moveNode を行う。
   * @param {{ draggedId: string, targetId: string, position: 'before'|'into'|'after' }} info
   */
  export let onDrop = (info) => {};

  let expanded = false;
  let rowElement;

  // コンテキストメニューの状態
  let showContextMenu = false;
  let contextMenuX = 0;
  let contextMenuY = 0;

  // 削除確認ダイアログの状態
  let showConfirm = false;

  // D&D 状態
  let dropIndicator = 'none'; // 'none' | 'before' | 'into' | 'after'
  let autoExpandTimer = null;

  // ---- クリック / コンテキストメニュー ----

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

  // ---- ドラッグ&ドロップ ----

  function handleDragStart(event) {
    event.stopPropagation();
    dragState.set({ nodeId: node.id, collectionId });
    event.dataTransfer.effectAllowed = 'move';
    if (rowElement) event.dataTransfer.setDragImage(rowElement, 16, 14);
  }

  function handleDragEnd() {
    dragState.set(null);
    dropIndicator = 'none';
    clearAutoExpand();
  }

  function calcDropPosition(event) {
    const rect = rowElement.getBoundingClientRect();
    const ratio = (event.clientY - rect.top) / rect.height;
    if (node.type === 'folder') {
      if (ratio < 0.25) return 'before';
      if (ratio > 0.75) return 'after';
      return 'into';
    }
    return ratio < 0.5 ? 'before' : 'after';
  }

  function handleDragOver(event) {
    const state = $dragState;
    if (!state || state.nodeId === node.id) return;
    event.preventDefault();
    event.stopPropagation();
    event.dataTransfer.dropEffect = 'move';
    const pos = calcDropPosition(event);
    dropIndicator = pos;

    // フォルダに into → 一定時間後に自動展開
    if (pos === 'into' && node.type === 'folder' && !expanded) {
      if (!autoExpandTimer) {
        autoExpandTimer = setTimeout(() => {
          expanded = true;
          autoExpandTimer = null;
        }, 600);
      }
    } else {
      clearAutoExpand();
    }
  }

  function handleDragLeave(event) {
    if (rowElement && rowElement.contains(event.relatedTarget)) return;
    dropIndicator = 'none';
    clearAutoExpand();
  }

  function handleDrop(event) {
    event.preventDefault();
    event.stopPropagation();
    const state = $dragState;
    const position = dropIndicator;
    dropIndicator = 'none';
    clearAutoExpand();

    if (!state || state.nodeId === node.id || position === 'none') return;

    dragState.set(null);
    onDrop({ draggedId: state.nodeId, targetId: node.id, position });
  }

  function clearAutoExpand() {
    if (autoExpandTimer) {
      clearTimeout(autoExpandTimer);
      autoExpandTimer = null;
    }
  }

  // ---- リアクティブ ----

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
  $: isDragging = $dragState?.nodeId === node.id;
</script>

<div class="node">
  {#if dropIndicator === 'before'}
    <div class="drop-line" style="margin-left: {indent + 8}px"></div>
  {/if}

  <div
    class="node-row"
    class:is-folder={node.type === 'folder'}
    class:is-request={node.type === 'request'}
    class:is-selected={isSelected}
    class:is-dragging={isDragging}
    class:drop-into={dropIndicator === 'into'}
    style="padding-left: {indent + 8}px"
    bind:this={rowElement}
    draggable="true"
    on:click={handleClick}
    on:keydown={(e) => e.key === 'Enter' && handleClick()}
    on:contextmenu={handleContextMenu}
    on:dragstart={handleDragStart}
    on:dragend={handleDragEnd}
    on:dragover={handleDragOver}
    on:dragleave={handleDragLeave}
    on:drop={handleDrop}
    role="button"
    tabindex="0"
  >
    <span class="chevron">
      {#if node.type === 'folder'}
        {#if expanded}
          <ChevronDown size={12} />
        {:else}
          <ChevronRight size={12} />
        {/if}
      {/if}
    </span>

    <span class="node-icon" class:folder-icon={node.type === 'folder'} class:request-icon={node.type === 'request'}>
      {#if node.type === 'folder'}
        <FolderIcon size={22} selected={expanded} />
      {:else}
        <RequestIcon size={22} selected={isSelected} />
      {/if}
    </span>

    <span class="node-name">{node.name}</span>
  </div>

  {#if dropIndicator === 'after'}
    <div class="drop-line" style="margin-left: {indent + 8}px"></div>
  {/if}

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
          {onDrop}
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
    gap: 5px;
    padding-top: 5px;
    padding-bottom: 5px;
    padding-right: 8px;
    cursor: grab;
    border-radius: 4px;
    margin: 1px 4px;
    transition: background 0.15s, opacity 0.15s;
    user-select: none;
    min-height: 32px;
  }

  .node-row:hover {
    background: var(--color-surface-3);
  }

  .node-row:active {
    cursor: grabbing;
  }

  .node-row:focus-visible {
    outline: 1px solid var(--color-accent);
    outline-offset: -1px;
  }

  .is-dragging {
    opacity: 0.35;
  }

  .drop-into {
    background: var(--color-accent-dim) !important;
    outline: 1px solid var(--color-accent);
    outline-offset: -1px;
    border-radius: 4px;
  }

  .is-selected {
    background: var(--color-accent-dim);
    box-shadow: inset 2px 0 0 var(--color-accent);
  }

  .is-selected .node-name {
    color: #a5b4fc;
    font-weight: 500;
  }

  /* ドロップ位置インジケーター線 */
  .drop-line {
    height: 2px;
    background: var(--color-accent);
    border-radius: 1px;
    margin: 0 4px;
    pointer-events: none;
    box-shadow: 0 0 4px var(--color-accent);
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

  .folder-icon { color: #f59e0b; }
  .request-icon { color: var(--color-text-muted); }

  .node-name {
    flex: 1;
    font-size: 0.9rem;
    color: var(--color-text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 400;
  }

  .is-request .node-name {
    color: var(--color-text-muted);
  }

  .node-children { /* 子ノード用コンテナ */ }
</style>
