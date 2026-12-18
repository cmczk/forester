<script lang="ts">
  import { m } from './paraglide/messages.js';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import Plus from '@lucide/svelte/icons/plus';
  import type { Text } from '../bindings/changeme/internal/project';
  import type { createItemDrag } from './itemDrag';

  let { collectionID, itemDrag, texts, disabled, onCreate, onOpen, onTextMenu }: {
    collectionID: string;
    itemDrag: ReturnType<typeof createItemDrag>;
    texts: Text[];
    disabled: boolean;
    onCreate: () => void;
    onOpen: (id: string) => void;
    onTextMenu: (event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLButtonElement }, id: string) => void;
  } = $props();
</script>

<section class="collection-view" data-item-scroll aria-label={m.collection_contents()}
  {...itemDrag.target({ section: 'text', containerID: collectionID }, disabled)}>
  <div class="collection-actions">
    <button class="secondary" type="button" onclick={onCreate} {disabled}>
      <Plus size={16} aria-hidden="true" /> {m.create_work()}
    </button>
  </div>
  {#if texts.length}
    <ul>
      {#each texts as text (text.id)}
        <li>
          <button type="button" class="open-text" onclick={() => onOpen(text.id)} {disabled}
            {...itemDrag.row({ section: 'text', id: text.id, parentID: collectionID, folder: false }, disabled)}
            aria-haspopup="menu" oncontextmenu={(event) => onTextMenu(event, text.id)} onkeydown={(event) => onTextMenu(event, text.id)}>
            <GripVertical class="item-grip" size={16} aria-hidden="true" />
            <span>{text.title}</span>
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
  .collection-actions { display: flex; margin-bottom: 20px; }
  .collection-actions > button { display: inline-flex; align-items: center; gap: 6px; min-height: var(--floating-control-height); }
  .collection-actions > button > :global(svg) { flex-shrink: 0; margin-inline-start: -3px; }
  ul { max-width: 56rem; margin: 0; padding: 0; list-style: none; }
  li { border-block-end: 1px solid var(--border); }
  .open-text[data-item-drop='before'] { box-shadow: inset 0 2px var(--accent); }
  .open-text[data-item-drop='after'] { box-shadow: inset 0 -2px var(--accent); }
  .open-text {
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
  .open-text:hover:enabled { background: var(--surface-hover); }
  .open-text[data-item-draggable] { cursor: grab; user-select: none; }
  .open-text[data-item-dragging] { opacity: .6; cursor: grabbing; }
  .open-text :global(.item-grip) { touch-action: none; }
  .open-text :global(svg) { flex-shrink: 0; color: var(--muted); }
  .open-text span { overflow-wrap: anywhere; }
  p { color: var(--muted); font-size: .875rem; }
</style>
