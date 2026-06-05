<script>
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import TreeNode from './TreeNode.svelte';
  import Button from '../common/Button.svelte';
  import FolderModal from './FolderModal.svelte';

  export let collection;
  export let onSelectNode = (node) => {};

  let showFolderModal = false;
  let parentNodeId = '';

  function handleNewFolder() {
    parentNodeId = collection.ID || collection.id; // コレクションルート
    showFolderModal = true;
  }

  async function handleCreateFolder(name) {
    const collectionId = collection.ID || collection.id;
    console.log('[CollectionTree] Creating folder:', { collectionId, parentId: parentNodeId, name });
    try {
      await collectionStore.createFolder(collectionId, parentNodeId, name);
      console.log('[CollectionTree] Folder created');
      showFolderModal = false;
    } catch (error) {
      console.error('[CollectionTree] Failed to create folder:', error);
      alert('フォルダの作成に失敗しました: ' + error.message);
    }
  }

  function handleAddFolderToNode(nodeId) {
    parentNodeId = nodeId;
    showFolderModal = true;
  }
</script>

<div class="tree">
  <div class="tree-header">
    <span class="tree-title">{collection.Name || collection.name || 'Unnamed'}</span>
    <Button size="small" on:click={handleNewFolder}>
      + Folder
    </Button>
  </div>

  <div class="tree-nodes">
    {#if collection.Nodes && collection.Nodes.length > 0}
      {#each collection.Nodes as node (node.ID || node.id)}
        <TreeNode 
          {node}
          collectionId={collection.ID || collection.id}
          onSelect={onSelectNode}
          onAddFolder={handleAddFolderToNode}
        />
      {/each}
    {:else}
      <div class="empty">
        <p>フォルダやリクエストがありません</p>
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

  .tree-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 1rem;
    background: #2a2a2a;
    border-bottom: 1px solid #3a3a3a;
  }

  .tree-title {
    font-size: 0.875rem;
    font-weight: 600;
    color: #e0e0e0;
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
</style>
