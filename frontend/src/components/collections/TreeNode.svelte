<script>
  export let node;
  export let collectionId;
  export let level = 0;
  export let onSelect = (node) => {};
  export let onAddFolder = (nodeId) => {};

  let expanded = false;

  function handleClick() {
    if (node.Type === 'request') {
      onSelect(node);
    } else {
      expanded = !expanded;
    }
  }

  function handleAddFolder(e) {
    e.stopPropagation();
    onAddFolder(node.ID);
  }

  $: indent = level * 16;
  $: hasChildren = node.Children && node.Children.length > 0;
  $: icon = node.Type === 'folder' ? (expanded ? '📂' : '📁') : '📄';
</script>

<div class="node">
  <div 
    class="node-content"
    class:folder={node.Type === 'folder'}
    class:request={node.Type === 'request'}
    style="padding-left: {indent + 12}px"
    on:click={handleClick}
    on:keydown={(e) => e.key === 'Enter' && handleClick()}
    role="button"
    tabindex="0"
  >
    <span class="node-icon">{icon}</span>
    <span class="node-name">{node.Name}</span>
    
    {#if node.Type === 'folder'}
      <button 
        class="add-btn"
        on:click={handleAddFolder}
        title="サブフォルダを追加"
      >
        +
      </button>
    {/if}
  </div>

  {#if expanded && hasChildren}
    <div class="node-children">
      {#each node.Children as child (child.ID)}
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

  .add-btn {
    background: none;
    border: 1px solid #3a3a3a;
    color: #999;
    font-size: 0.875rem;
    cursor: pointer;
    padding: 0.125rem 0.5rem;
    border-radius: 3px;
    opacity: 0;
    transition: all 0.2s;
  }

  .node-content:hover .add-btn {
    opacity: 1;
  }

  .add-btn:hover {
    background: #3a3a3a;
    color: #6366f1;
    border-color: #6366f1;
  }

  .node-children {
    /* 子ノード用のコンテナ */
  }
</style>
