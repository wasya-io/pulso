<script>
  /**
   * SaveRequestModal - リクエスト保存モーダル
   */
  import Modal from '../common/Modal.svelte';
  import Input from '../common/Input.svelte';
  import Dropdown from '../common/Dropdown.svelte';
  import Button from '../common/Button.svelte';

  export let isOpen = false;
  export let onClose = () => {};
  export let onSubmit = (name, collectionId, parentId) => {};
  export let collections = [];
  export let currentCollection = null;

  let name = '';
  let selectedCollectionId = currentCollection?.id || currentCollection?.ID || '';
  let selectedParentId = '';

  // collections が変更されたら selectedCollectionId を更新
  $: if (collections.length > 0 && !selectedCollectionId) {
    selectedCollectionId = collections[0].id || collections[0].ID;
  }

  // selectedCollectionId が変更されたら selectedParentId をリセット
  $: if (selectedCollectionId) {
    selectedParentId = '';
  }

  function handleSubmit() {
    if (!name.trim()) {
      alert('リクエスト名を入力してください');
      return;
    }

    if (!selectedCollectionId) {
      alert('コレクションを選択してください');
      return;
    }

    onSubmit(name.trim(), selectedCollectionId, selectedParentId);
    name = '';
    selectedParentId = '';
  }

  function handleCancel() {
    name = '';
    selectedParentId = '';
    onClose();
  }

  function getCollectionOptions() {
    return collections.map(col => ({
      label: col.name || col.Name || 'Unnamed',
      value: col.id || col.ID
    }));
  }

  function getFolderOptions() {
    if (!selectedCollectionId) return [];

    const collection = collections.find(
      col => (col.id || col.ID) === selectedCollectionId
    );

    if (!collection) return [{ label: 'Root', value: '' }];

    // ツリーからフォルダを抽出
    const folders = [{ label: 'Root', value: '' }];
    
    function extractFolders(nodes, prefix = '') {
      if (!nodes) return;
      nodes.forEach(node => {
        const nodeId = node.id || node.ID;
        const nodeName = node.name || node.Name || 'Unnamed';
        const nodeType = node.type || node.Type;
        
        if (nodeType === 'folder') {
          folders.push({
            label: prefix + nodeName,
            value: nodeId
          });
          
          if (node.children || node.Children) {
            extractFolders(node.children || node.Children, prefix + nodeName + ' / ');
          }
        }
      });
    }

    extractFolders(collection.nodes || collection.Nodes);

    return folders;
  }
</script>

<Modal {isOpen} title="Save Request" {onClose}>
  <form on:submit|preventDefault={handleSubmit}>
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
        options={getCollectionOptions()}
        bind:value={selectedCollectionId}
        placeholder="Select collection"
      />
    </div>

    <div class="form-group">
      <label for="folder">Folder (Optional)</label>
      <Dropdown
        id="folder"
        options={getFolderOptions()}
        bind:value={selectedParentId}
        placeholder="Select folder or leave as Root"
      />
    </div>

    <div class="actions">
      <Button variant="secondary" type="button" on:click={handleCancel}>
        Cancel
      </Button>
      <Button variant="primary" type="submit">
        Save
      </Button>
    </div>
  </form>
</Modal>

<style>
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
