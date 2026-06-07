<script>
  /**
   * SaveRequestModal - リクエスト保存モーダル
   */
  import Modal from '../common/Modal.svelte';
  import Input from '../common/Input.svelte';
  import Dropdown from '../common/Dropdown.svelte';
  import Button from '../common/Button.svelte';
  import { getCollection } from '../../api/collection.js';

  export let isOpen = false;
  export let onClose = () => {};
  export let onSubmit = (name, collectionId, parentId) => {};
  export let collections = [];
  export let currentCollection = null;
  export let initialCollectionId = null;  // コレクション右クリックからの初期選択

  let name = '';
  let selectedCollectionId = currentCollection?.id || initialCollectionId || '';
  let selectedParentId = '';
  let loadedCollection = null;
  let folderLoading = false;

  // collections または initialCollectionId が変わったら selectedCollectionId を初期化
  $: if (collections.length > 0 && !selectedCollectionId) {
    selectedCollectionId = initialCollectionId || collections[0].id;
  }
  // isOpen が true になったとき initialCollectionId を反映
  $: if (isOpen && initialCollectionId) {
    selectedCollectionId = initialCollectionId;
  }

  // selectedCollectionId が変わったらフォルダ一覧を再取得
  $: if (selectedCollectionId) {
    selectedParentId = '';
    loadFolders(selectedCollectionId);
  }

  async function loadFolders(collectionId) {
    folderLoading = true;
    try {
      const result = await getCollection(collectionId);
      loadedCollection = result.collection;
    } catch (error) {
      console.error('[SaveRequestModal] Failed to load collection:', error);
      loadedCollection = null;
    } finally {
      folderLoading = false;
    }
  }

  function handleSubmit() {
    if (!name.trim()) return;
    if (!selectedCollectionId) return;
    onSubmit(name.trim(), selectedCollectionId, selectedParentId);
    name = '';
    selectedParentId = '';
  }

  function handleCancel() {
    name = '';
    selectedParentId = '';
    onClose();
  }

  $: collectionOptions = collections.map(col => ({
    label: col.name || 'Unnamed',
    value: col.id,
  }));

  $: folderOptions = (() => {
    const options = [{ label: 'Root', value: '' }];
    if (!loadedCollection) return options;

    function extractFolders(nodes, prefix = '') {
      if (!nodes) return;
      for (const node of nodes) {
        if (node.type === 'folder') {
          options.push({ label: prefix + node.name, value: node.id });
          extractFolders(node.children, prefix + node.name + ' / ');
        }
      }
    }

    extractFolders(loadedCollection.nodes);
    return options;
  })();
</script>

<Modal {isOpen} title="Save Request" {onClose}>
  <div class="form-body">
    <div class="form-group">
      <label for="request-name">Request Name</label>
      <Input
        id="request-name"
        bind:value={name}
        placeholder="Enter request name"
        type="text"
      />
    </div>

    <div class="form-group">
      <label for="collection">Collection</label>
      <Dropdown
        id="collection"
        options={collectionOptions}
        bind:value={selectedCollectionId}
        placeholder="Select collection"
      />
    </div>

    <div class="form-group">
      <label for="folder">Folder (Optional)</label>
      <Dropdown
        id="folder"
        options={folderOptions}
        bind:value={selectedParentId}
        placeholder={folderLoading ? 'Loading...' : 'Select folder or leave as Root'}
        disabled={folderLoading}
      />
    </div>

    <div class="actions">
      <Button variant="secondary" type="button" on:click={handleCancel}>
        Cancel
      </Button>
      <Button variant="primary" type="button" on:click={handleSubmit}>
        Save
      </Button>
    </div>
  </div>
</Modal>

<style>
  .form-body {
    display: flex;
    flex-direction: column;
  }

  .form-group {
    margin-bottom: 1rem;
  }

  .form-group label {
    display: block;
    margin-bottom: 0.5rem;
    font-size: 0.875rem;
    font-weight: 500;
    color: #e0e0e0;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
    margin-top: 1.5rem;
  }
</style>
