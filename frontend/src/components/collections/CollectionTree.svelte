<script>
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import TreeNode from './TreeNode.svelte';
  import FolderModal from './FolderModal.svelte';

  export let collection;
  export let onSelectNode = (node) => {};

  let showFolderModal = false;
  let parentNodeId = '';

  // デバッグ: collection の構造を確認
  $: console.log('[CollectionTree] collection updated:', {
    id: collection?.id,
    keys: collection ? Object.keys(collection) : [],
    nodesCount: collection?.nodes?.length ?? 0,
    nodes: collection?.nodes,
  });

  async function handleCreateFolder(name) {
    const collectionId = collection.id;
    console.log('[CollectionTree] Creating folder:', { collectionId, parentId: parentNodeId, name });
    try {
      await collectionStore.createFolder(collectionId, parentNodeId, name);
      console.log('[CollectionTree] Folder created');
      showFolderModal = false;
    } catch (error) {
      console.error('[CollectionTree] Failed to create folder:', error);
    }
  }

  function handleAddFolderToNode(nodeId) {
    parentNodeId = nodeId;
    showFolderModal = true;
  }
</script>

<div class="tree">
  <div class="tree-nodes">
    {#if collection.nodes && collection.nodes.length > 0}
      {#each collection.nodes as node (node.id)}
        <TreeNode 
          {node}
          collectionId={collection.id}
          onSelect={onSelectNode}
          onAddFolder={handleAddFolderToNode}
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
