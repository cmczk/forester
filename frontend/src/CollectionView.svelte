<script lang="ts">
  import { m } from './paraglide/messages.js';
  import FilePlus from '@lucide/svelte/icons/file-plus';
  import FileText from '@lucide/svelte/icons/file-text';
  import FolderPlus from '@lucide/svelte/icons/folder-plus';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import LibraryBig from '@lucide/svelte/icons/library-big';
  import type { createItemDrag } from './itemDrag';
  import { rowKey, type TreeRow } from './workspaceTree';

  let { collectionID, itemDrag, items, disabled, onCreateWork, onCreateCollection, onOpen, onItemMenu }: {
    collectionID: string;
    itemDrag: ReturnType<typeof createItemDrag>;
    items: (TreeRow & { title: string })[];
    disabled: boolean;
    onCreateWork: () => void;
    onCreateCollection: () => void;
    onOpen: (row: TreeRow) => void;
    onItemMenu: (event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLButtonElement }, row: TreeRow) => void;
  } = $props();
</script>

<section class="collection-view" data-item-scroll aria-label={m.collection_contents()}
  {...itemDrag.target({ section: 'text', containerID: collectionID }, disabled)}>
  <div class="collection-actions">
    <button class="secondary" type="button" onclick={onCreateWork} {disabled}>
      <FilePlus size={16} aria-hidden="true" /> {m.create_work()}
    </button>
    <button class="secondary" type="button" onclick={onCreateCollection} {disabled}>
      <FolderPlus size={16} aria-hidden="true" /> {m.create_collection()}
    </button>
  </div>
  {#if items.length}
    <ul>
      {#each items as item (rowKey(item))}
        {@const Icon = item.folder ? LibraryBig : FileText}
        <li>
          <button type="button" class="open-item" onclick={() => onOpen(item)} {disabled}
            {...itemDrag.row({ section: 'text', id: item.id, parentID: collectionID, folder: item.folder }, disabled)}
            aria-haspopup="menu" oncontextmenu={(event) => onItemMenu(event, item)} onkeydown={(event) => onItemMenu(event, item)}>
            <GripVertical class="item-grip" size={16} aria-hidden="true" />
            <Icon size={16} aria-hidden="true" />
            <span>{item.title}</span>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <p>{m.empty_collection()}</p>
  {/if}
</section>

<style>
  .collection-view { min-height: 0; overflow: auto; padding: 18px clamp(16px, 3vw, 36px); }
  .collection-view[data-item-drop='inside'] { box-shadow: inset 0 0 0 2px var(--accent); background: var(--surface-hover); }
  .collection-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 20px; }
  .collection-actions > button { display: inline-flex; align-items: center; gap: 6px; min-height: var(--floating-control-height); }
  .collection-actions > button > :global(svg) { flex-shrink: 0; margin-inline-start: -3px; }
  ul { max-width: 56rem; margin: 0; padding: 0; list-style: none; }
  li { border-block-end: 1px solid var(--border); }
  .open-item[data-item-drop='before'] { box-shadow: inset 0 2px var(--accent); }
  .open-item[data-item-drop='after'] { box-shadow: inset 0 -2px var(--accent); }
  .open-item[data-item-drop='inside'] { box-shadow: inset 0 0 0 2px var(--accent); background: var(--surface-hover); }
  .open-item {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 44px;
    padding: 6px 8px;
    border: 0;
    color: inherit;
    background: transparent;
    text-align: left;
  }
  .open-item:hover:enabled { background: var(--surface-hover); }
  .open-item[data-item-draggable] { cursor: grab; user-select: none; }
  .open-item[data-item-dragging] { opacity: .6; cursor: grabbing; }
  .open-item :global(.item-grip) { touch-action: none; }
  .open-item :global(svg) { flex-shrink: 0; color: var(--muted); }
  .open-item span { overflow-wrap: anywhere; }
  p { color: var(--muted); font-size: .875rem; }
</style>
