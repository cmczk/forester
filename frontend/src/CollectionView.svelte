<script lang="ts">
  import { m } from './paraglide/messages.js';
  import FilePlus from '@lucide/svelte/icons/file-plus';
  import FileText from '@lucide/svelte/icons/file-text';
  import FolderPlus from '@lucide/svelte/icons/folder-plus';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import LibraryBig from '@lucide/svelte/icons/library-big';
  import type { Snippet } from 'svelte';
  import { imageFormSection } from './EntityImage.svelte';
  import PopupMenu from './PopupMenu.svelte';
  import type { createItemDrag } from './itemDrag';
  import { rowKey, type TreeRow } from './workspaceTree';

  let { collectionID, itemDrag, items, disabled, image, imageHidden, onToggleImage, onCreateWork, onCreateCollection, onOpen, onItemMenu }: {
    collectionID: string;
    itemDrag: ReturnType<typeof createItemDrag>;
    items: (TreeRow & { title: string })[];
    disabled: boolean;
    image: Snippet;
    imageHidden: boolean;
    onToggleImage: () => void;
    onCreateWork: () => void;
    onCreateCollection: () => void;
    onOpen: (row: TreeRow) => void;
    onItemMenu: (event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLButtonElement }, row: TreeRow) => void;
  } = $props();

  const menuID = 'collection-form-sections-menu';
  const menuItems = $derived([{ value: imageFormSection, label: m.form_images(), checked: !imageHidden }]);
  let menu = $state.raw<{ trigger: HTMLElement; x: number; y: number }>();

  function showMenu(event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLElement }) {
    const { target, currentTarget: trigger } = event;
    if (disabled || event.defaultPrevented || !(target instanceof Element) || target.closest('button, .item-image, .item-gallery')) return;
    if (event instanceof KeyboardEvent && (event.isComposing || target !== trigger ||
        (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')))) return;
    event.preventDefault();
    const rect = trigger.getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    menu = { trigger, x: atPointer ? event.clientX : rect.left, y: atPointer ? event.clientY : rect.top };
  }

  function dismissMenu(restoreFocus: boolean) {
    const trigger = menu?.trigger;
    menu = undefined;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (The collection background opens its view settings.) -->
<section class="collection-view item-image-container" data-item-scroll aria-label={m.collection_contents()} tabindex="0"
  aria-keyshortcuts="Shift+F10" aria-controls={menu ? menuID : undefined}
  oncontextmenu={showMenu} onkeydown={showMenu} onscroll={() => dismissMenu(false)}
  {...itemDrag.target({ section: 'text', containerID: collectionID }, disabled)}>
  <div class="collection-body" class:item-with-image={!imageHidden}>
    <div>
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
    </div>
    {#if !imageHidden}
      {@render image()}
    {/if}
  </div>
</section>

{#if menu && !disabled}
  {#key menu}
    <PopupMenu id={menuID} label={m.form_sections()} items={menuItems} origin={menu}
      onChoose={() => { dismissMenu(true); onToggleImage(); }} onDismiss={dismissMenu} />
  {/key}
{/if}

<style>
  .collection-view {
    min-height: 0;
    overflow: auto;
    padding: 18px clamp(16px, 3vw, 36px);
    padding-inline-start: var(--workspace-form-inset-start, clamp(16px, 3vw, 36px));
    padding-inline-end: var(--workspace-form-inset-end, clamp(16px, 3vw, 36px));
  }
  .collection-view[data-item-drop='inside'] { box-shadow: inset 0 0 0 2px var(--accent); background: var(--surface-hover); }
  .collection-body:not(.item-with-image) { max-width: 56rem; }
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
