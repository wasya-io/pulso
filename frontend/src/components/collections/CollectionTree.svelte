<script>
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import { dragState } from './dragState.js';
  import TreeNode from './TreeNode.svelte';
  import FolderModal from './FolderModal.svelte';

  export let collection;
  export let onSelectNode = (node) => {};
  export let selectedNodeId = null;

  let showFolderModal = false;
  let parentNodeId = '';

  // ルートエリアへのドロップ状態
  let rootDropActive = false;

  // moveNode 後の最新ノードツリーを取得するため Store を購読
  $: storeState = $collectionStore;

  async function handleCreateFolder(name) {
    const collectionId = collection.id;
    try {
      await collectionStore.createFolder(collectionId, parentNodeId, name);
      showFolderModal = false;
    } catch (error) {
      console.error('[CollectionTree] Failed to create folder:', error);
    }
  }

  function handleAddFolderToNode(nodeId) {
    parentNodeId = nodeId;
    showFolderModal = true;
  }

  // ツリーを走査して targetId の親ノードIDを返す（ルート直下は ''）
  function findParentId(nodes, targetId, parentId = '') {
    for (const node of nodes) {
      if (node.id === targetId) return parentId;
      if (node.type === 'folder' && node.children?.length) {
        const found = findParentId(node.children, targetId, node.id);
        if (found !== null) return found;
      }
    }
    return null;
  }

  // 指定した parentId 直下のノードリストを返す（ルートは ''）
  function getChildren(nodes, parentId) {
    if (parentId === '') return nodes;
    const find = (list) => {
      for (const n of list) {
        if (n.id === parentId) return n.children || [];
        if (n.type === 'folder' && n.children?.length) {
          const found = find(n.children);
          if (found !== null) return found;
        }
      }
      return null;
    };
    return find(nodes) || [];
  }

  /**
   * TreeNode から bubbling してくるドロップイベントを処理する。
   *
   * 'into'   → MoveNode（フォルダの中へ）
   * 'before' / 'after' → 同じ親なら ReorderNodes、
   *                       異なる親なら MoveNode → ReorderNodes
   */
  async function handleDrop({ draggedId, targetId, position }) {
    const collectionId = collection.id;
    const allNodes = collection.nodes || [];

    if (position === 'into') {
      // フォルダの中に入れる（末尾追加）
      if (draggedId !== targetId) {
        await collectionStore.moveNode(collectionId, draggedId, targetId);
      }
      return;
    }

    // before / after: ターゲットと同じ親に並べる
    const targetParentId = findParentId(allNodes, targetId) ?? '';
    const draggedParentId = findParentId(allNodes, draggedId) ?? '';

    const isSameParent = draggedParentId === targetParentId;

    // まず異なる親ならMoveNodeで移動（末尾追加）
    if (!isSameParent) {
      await collectionStore.moveNode(collectionId, draggedId, targetParentId);
    }

    // moveNode が loadCollection を呼んだ後の最新ノードツリーを使用
    const latestNodes = storeState.currentCollection?.nodes || allNodes;
    const siblings = getChildren(latestNodes, targetParentId);

    // ドラッグしたノードを除外してターゲット位置に挿入
    const without = siblings.filter(n => n.id !== draggedId);
    const targetIdx = without.findIndex(n => n.id === targetId);
    if (targetIdx === -1) return; // ターゲットが見つからない（削除済みなど）

    const insertAt = position === 'before' ? targetIdx : targetIdx + 1;
    without.splice(insertAt, 0, { id: draggedId });

    const newOrder = without.map(n => n.id);
    await collectionStore.reorderNodes(collectionId, targetParentId, newOrder);
  }

  // ルートエリアへのドロップ（ノード間の空白部分）
  function handleRootDragOver(event) {
    const state = $dragState;
    if (!state) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
    rootDropActive = true;
  }

  function handleRootDragLeave() {
    rootDropActive = false;
  }

  async function handleRootDrop(event) {
    event.preventDefault();
    const state = $dragState;
    rootDropActive = false;
    if (!state) return;
    dragState.set(null);
    // ルート（newParentId = ''）に移動
    try {
      await collectionStore.moveNode(collection.id, state.nodeId, '');
    } catch (e) {
      console.error('[CollectionTree] root drop moveNode error:', e);
    }
  }
</script>

<!-- ルートエリア全体をドロップターゲットにする -->
<div
  class="tree"
  class:root-drop-active={rootDropActive}
  on:dragover={handleRootDragOver}
  on:dragleave={handleRootDragLeave}
  on:drop={handleRootDrop}
>
  <div class="tree-nodes">
    {#if collection.nodes && collection.nodes.length > 0}
      {#each collection.nodes as node (node.id)}
        <TreeNode
          {node}
          collectionId={collection.id}
          {selectedNodeId}
          onSelect={onSelectNode}
          onAddFolder={handleAddFolderToNode}
          onDrop={handleDrop}
        />
      {/each}
    {:else}
      <div class="empty">
        <p>フォルダやリクエストがありません</p>
        <p class="hint">コレクションを右クリックしてフォルダを作成</p>
      </div>
    {/if}
  </div>
</div>

<FolderModal
  isOpen={showFolderModal}
  onClose={() => showFolderModal = false}
  onSubmit={handleCreateFolder}
/>

<style>
  .tree {
    display: flex;
    flex-direction: column;
    min-height: 40px; /* ノードがなくてもドロップできる領域を確保 */
  }

  .tree.root-drop-active {
    background: rgba(99, 102, 241, 0.05);
    border-radius: 4px;
    outline: 1px dashed var(--color-accent);
    outline-offset: -2px;
  }

  .tree-nodes {
    padding: 0.25rem 0;
  }

  .empty {
    padding: 2rem 1rem;
    text-align: center;
    color: #666;
    font-size: 0.75rem;
  }

  .empty .hint {
    margin-top: 0.5rem;
    color: #555;
  }
</style>
