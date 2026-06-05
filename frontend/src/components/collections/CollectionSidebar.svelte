<script>
  import { onMount } from 'svelte';
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import Button from '../common/Button.svelte';
  import CollectionTree from './CollectionTree.svelte';
  import CollectionModal from './CollectionModal.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';

  export let onSelectNode = (collectionId, node) => {};

  let collections = [];
  let currentCollection = null;
  let loading = false;
  let showCollectionModal = false;
  let showConfirmDialog = false;
  let deleteTargetId = null;
  let selectedCollectionId = null;

  // Store の購読
  collectionStore.subscribe(state => {
    collections = state.collections;
    currentCollection = state.currentCollection;
    loading = state.loading;
  });

  onMount(async () => {
    await collectionStore.loadCollections();
  });

  async function handleSelectCollection(collectionId) {
    console.log('[CollectionSidebar] Selecting collection:', collectionId);
    selectedCollectionId = collectionId;
    await collectionStore.loadCollection(collectionId);
  }

  function handleNewCollection() {
    showCollectionModal = true;
  }

  async function handleCreateCollection(name) {
    console.log('[CollectionSidebar] Creating collection:', name);
    try {
      const result = await collectionStore.createCollection(name);
      console.log('[CollectionSidebar] Collection created:', result);
      showCollectionModal = false;
      selectedCollectionId = result.id;
      await collectionStore.loadCollection(result.id);
    } catch (error) {
      console.error('[CollectionSidebar] Failed to create collection:', error);
      alert('コレクションの作成に失敗しました: ' + error.message);
    }
  }

  async function handleDeleteCollection(collectionId) {
    console.log('[CollectionSidebar] Delete button clicked for:', collectionId);
    deleteTargetId = collectionId;
    showConfirmDialog = true;
  }

  async function confirmDelete() {
    console.log('[CollectionSidebar] Proceeding with deletion of:', deleteTargetId);
    showConfirmDialog = false;
    
    try {
      await collectionStore.deleteCollection(deleteTargetId);
      console.log('[CollectionSidebar] Collection deleted successfully');
      
      if (selectedCollectionId === deleteTargetId) {
        selectedCollectionId = null;
        currentCollection = null;
      }
      
      deleteTargetId = null;
    } catch (error) {
      console.error('[CollectionSidebar] Failed to delete collection:', error);
      deleteTargetId = null;
    }
  }

  function cancelDelete() {
    console.log('[CollectionSidebar] Deletion cancelled');
    showConfirmDialog = false;
    deleteTargetId = null;
  }

  function handleNodeSelect(node) {
    onSelectNode(selectedCollectionId, node);
  }
</script>

<div class="sidebar">
  <div class="sidebar-header">
    <h2>Collections</h2>
    <Button size="small" on:click={handleNewCollection}>
      + New
    </Button>
  </div>

  <div class="collection-list">
    {#if loading && collections.length === 0}
      <div class="loading">読み込み中...</div>
    {:else if collections.length === 0}
      <div class="empty">
        <p>コレクションがありません</p>
        <p class="hint">「+ New」をクリックして作成</p>
      </div>
    {:else}
      {#each collections as collection}
        <div 
          class="collection-item"
          class:active={selectedCollectionId === (collection.id || collection.ID)}
          role="button"
          tabindex="0"
        >
          <span 
            class="collection-name"
            on:click={() => handleSelectCollection(collection.id || collection.ID)}
            on:keydown={(e) => e.key === 'Enter' && handleSelectCollection(collection.id || collection.ID)}
            role="button"
            tabindex="0"
          >
            {collection.name || collection.Name || 'Unnamed'}
          </span>
          <button 
            class="delete-btn"
            on:click={(e) => {
              e.stopPropagation();
              handleDeleteCollection(collection.id || collection.ID);
            }}
            type="button"
            title="削除"
            aria-label="削除"
          >
            ×
          </button>
        </div>
      {/each}
    {/if}
  </div>

  {#if currentCollection}
    <div class="tree-container">
      <CollectionTree 
        collection={currentCollection}
        onSelectNode={handleNodeSelect}
      />
    </div>
  {/if}
</div>

<CollectionModal
  isOpen={showCollectionModal}
  onClose={() => showCollectionModal = false}
  onSubmit={handleCreateCollection}
/>

<ConfirmDialog
  isOpen={showConfirmDialog}
  title="コレクションの削除"
  message="このコレクションを削除してもよろしいですか？"
  onConfirm={confirmDelete}
  onCancel={cancelDelete}
/>

<style>
  .sidebar {
    width: 300px;
    height: 100vh;
    background: #252525;
    border-right: 1px solid #3a3a3a;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .sidebar-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem;
    border-bottom: 1px solid #3a3a3a;
  }

  .sidebar-header h2 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: #e0e0e0;
  }

  .collection-list {
    border-bottom: 1px solid #3a3a3a;
    max-height: 200px;
    overflow-y: auto;
  }

  .loading,
  .empty {
    padding: 1rem;
    text-align: center;
    color: #999;
    font-size: 0.875rem;
  }

  .empty .hint {
    font-size: 0.75rem;
    color: #666;
    margin-top: 0.5rem;
  }

  .collection-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.75rem 1rem;
    cursor: pointer;
    transition: background 0.2s;
    border-bottom: 1px solid #2a2a2a;
  }

  .collection-item:hover {
    background: #2a2a2a;
  }

  .collection-item.active {
    background: #3a3a3a;
    border-left: 3px solid #6366f1;
  }

  .collection-name {
    flex: 1;
    font-size: 0.875rem;
    color: #e0e0e0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }

  .delete-btn {
    background: none;
    border: none;
    color: #999;
    font-size: 1.25rem;
    cursor: pointer;
    padding: 0.25rem 0.5rem;
    line-height: 1;
    opacity: 0;
    transition: all 0.2s;
    z-index: 10;
    position: relative;
    flex-shrink: 0;
  }

  .collection-item:hover .delete-btn {
    opacity: 1;
  }

  .delete-btn:hover {
    color: #ef4444;
    transform: scale(1.2);
  }

  .delete-btn:active {
    transform: scale(0.95);
  }

  .tree-container {
    flex: 1;
    overflow-y: auto;
    padding: 0.5rem 0;
  }

  /* スクロールバーのスタイル */
  .collection-list::-webkit-scrollbar,
  .tree-container::-webkit-scrollbar {
    width: 8px;
  }

  .collection-list::-webkit-scrollbar-track,
  .tree-container::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .collection-list::-webkit-scrollbar-thumb,
  .tree-container::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 4px;
  }

  .collection-list::-webkit-scrollbar-thumb:hover,
  .tree-container::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
