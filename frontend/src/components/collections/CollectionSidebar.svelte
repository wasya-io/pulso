<script>
  import { onMount } from 'svelte';
  import { collectionStore } from '../../services/stores/collectionStore.js';
  import Button from '../common/Button.svelte';
  import CollectionTree from './CollectionTree.svelte';
  import CollectionModal from './CollectionModal.svelte';
  import FolderModal from './FolderModal.svelte';
  import ConfirmDialog from '../common/ConfirmDialog.svelte';
  import ContextMenu from '../common/ContextMenu.svelte';

  export let onSelectNode = (collectionId, node) => {};

  let collections = [];
  let currentCollection = null;
  let loading = false;
  let showCollectionModal = false;
  let showConfirmDialog = false;
  let deleteTargetId = null;
  let selectedCollectionId = null;

  // コンテキストメニューの状態
  let showContextMenu = false;
  let contextMenuX = 0;
  let contextMenuY = 0;
  let contextMenuItems = [];

  // フォルダ作成モーダルの状態
  let showFolderModal = false;
  let folderTargetCollectionId = null;

  // Store の購読
  collectionStore.subscribe(state => {
    collections = state.collections;
    loading = state.loading;

    const prev = currentCollection;
    currentCollection = state.currentCollection;

    // Save などで外部から currentCollection が変わった場合のみ selectedCollectionId を同期
    // （手動クリックによるトグルは handleSelectCollection で直接管理する）
    if (currentCollection && currentCollection.id !== prev?.id) {
      selectedCollectionId = currentCollection.id;
    }
    if (!currentCollection && prev) {
      // clearCurrentCollection 以外の外部リセットに対応
      selectedCollectionId = null;
    }
  });

  onMount(async () => {
    await collectionStore.loadCollections();
  });

  async function handleSelectCollection(collectionId) {
    // 既に選択済みのコレクションをクリックしたら折りたたむ
    if (selectedCollectionId === collectionId) {
      selectedCollectionId = null;
      collectionStore.clearCurrentCollection();
      return;
    }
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

  // コレクションを右クリックしてコンテキストメニューを表示
  function handleContextMenu(event, collectionId) {
    event.preventDefault();
    contextMenuX = event.clientX;
    contextMenuY = event.clientY;
    contextMenuItems = [
      {
        label: 'フォルダを作成',
        icon: '📁',
        action: () => openFolderModal(collectionId),
      },
      {
        label: '削除',
        icon: '🗑️',
        danger: true,
        action: () => handleDeleteCollection(collectionId),
      },
    ];
    showContextMenu = true;
  }

  function closeContextMenu() {
    showContextMenu = false;
  }

  // フォルダ作成モーダルを開く（コレクション直下に作成）
  async function openFolderModal(collectionId) {
    console.log('[CollectionSidebar] openFolderModal called: collectionId=', collectionId);
    folderTargetCollectionId = collectionId;
    selectedCollectionId = collectionId;
    if ((currentCollection?.id || currentCollection?.ID) !== collectionId) {
      console.log('[CollectionSidebar] Loading collection before opening modal...');
      await collectionStore.loadCollection(collectionId);
    }
    console.log('[CollectionSidebar] Opening FolderModal. folderTargetCollectionId=', folderTargetCollectionId);
    showFolderModal = true;
  }

  async function handleCreateFolder(name) {
    const collectionId = folderTargetCollectionId;
    // parentID を空文字列にすることでコレクション直下（ルート）に作成される
    console.log('[CollectionSidebar] Creating folder at root:', { collectionId, name });
    try {
      await collectionStore.createFolder(collectionId, '', name);
      console.log('[CollectionSidebar] Folder created successfully');
      showFolderModal = false;
      folderTargetCollectionId = null;
    } catch (error) {
      console.error('[CollectionSidebar] Failed to create folder:', error);
    }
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
          class:active={selectedCollectionId === collection.id}
          role="button"
          tabindex="0"
          on:contextmenu={(e) => handleContextMenu(e, collection.id)}
        >
          <span 
            class="collection-name"
            on:click={() => handleSelectCollection(collection.id)}
            on:keydown={(e) => e.key === 'Enter' && handleSelectCollection(collection.id)}
            role="button"
            tabindex="0"
          >
            {collection.name || 'Unnamed'}
          </span>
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

<FolderModal
  isOpen={showFolderModal}
  onClose={() => { showFolderModal = false; folderTargetCollectionId = null; }}
  onSubmit={handleCreateFolder}
/>

<ContextMenu
  isOpen={showContextMenu}
  x={contextMenuX}
  y={contextMenuY}
  items={contextMenuItems}
  onClose={closeContextMenu}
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
    flex: 1;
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
