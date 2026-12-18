<script lang="ts">
  import { m } from './paraglide/messages.js';
  import ArrowDown from '@lucide/svelte/icons/arrow-down';
  import ArrowUp from '@lucide/svelte/icons/arrow-up';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import Plus from '@lucide/svelte/icons/plus';
  import X from '@lucide/svelte/icons/x';
  import type { Text } from '../bindings/changeme/internal/project';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import type { createItemDrag } from './itemDrag';

  let { collectionID, itemDrag, texts, available, disabled, onCreate, onLink, onOpen, onMove, onRemove, onTextMenu }: {
    collectionID: string;
    itemDrag: ReturnType<typeof createItemDrag>;
    texts: Text[];
    available: { value: string; label: string }[];
    disabled: boolean;
    onCreate: () => void;
    onLink: (id: string) => void;
    onOpen: (id: string) => void;
    onMove: (id: string, offset: number) => void;
    onRemove: (id: string) => void;
    onTextMenu: (event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLButtonElement }, id: string) => void;
  } = $props();
</script>

<section class="collection-view" aria-label={m.collection_contents()}>
  <div class="collection-actions">
    <button class="secondary" type="button" onclick={onCreate} {disabled}>
      <Plus size={16} aria-hidden="true" /> {m.create_work()}
    </button>
    <ChoiceMenu id="add-existing-text" label={m.add_existing_work()} placeholder={m.add_existing_work()}
      items={available} searchLabel={m.search_works()} disabled={disabled || available.length === 0} onChoose={onLink} />
  </div>
  {#if texts.length}
    <ol>
      {#each texts as text, index (text.id)}
        <li {...itemDrag.target({ kind: 'text', id: text.id, collectionID }, disabled)}>
          <button type="button" class="open-text" onclick={() => onOpen(text.id)} {disabled} draggable={!disabled}
            ondragstart={(event) => itemDrag.start(event, { kind: 'text', id: text.id, collectionID })} ondragend={itemDrag.finish}
            aria-haspopup="menu" oncontextmenu={(event) => onTextMenu(event, text.id)} onkeydown={(event) => onTextMenu(event, text.id)}>
            <GripVertical size={16} aria-hidden="true" />
            <span>{text.title}</span>
          </button>
          <div class="row-actions">
            <button class="icon-button" type="button" onclick={() => onMove(text.id, -1)} disabled={disabled || index === 0}
              aria-label={m.move_up_work({ title: text.title })} title={m.move_up()}>
              <ArrowUp size={16} aria-hidden="true" />
            </button>
            <button class="icon-button" type="button" onclick={() => onMove(text.id, 1)} disabled={disabled || index === texts.length - 1}
              aria-label={m.move_down_work({ title: text.title })} title={m.move_down()}>
              <ArrowDown size={16} aria-hidden="true" />
            </button>
            <button class="icon-button" type="button" onclick={() => onRemove(text.id)} {disabled}
              aria-label={m.remove_work_from_collection({ title: text.title })} title={m.remove_from_collection()}>
              <X size={16} aria-hidden="true" />
            </button>
          </div>
        </li>
      {/each}
    </ol>
  {:else}
    <p>{m.empty_collection()}</p>
  {/if}
</section>

<style>
  .collection-view { min-height: 0; overflow: auto; padding: 18px clamp(16px, 3vw, 36px); }
  .collection-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 20px; }
  .collection-actions > button { display: inline-flex; align-items: center; gap: 6px; min-height: var(--floating-control-height); }
  /* The plus glyph has extra space inside its SVG viewBox. */
  .collection-actions > button > :global(svg) { flex-shrink: 0; margin-inline-start: -3px; }
  ol { max-width: 56rem; margin: 0; padding: 0; list-style: none; }
  li { display: flex; gap: 8px; align-items: center; min-height: 44px; border-block-end: 1px solid var(--border); }
  li[data-item-drop='before'] { box-shadow: inset 0 2px var(--accent); }
  li[data-item-drop='after'] { box-shadow: inset 0 -2px var(--accent); }
  button.open-text, .row-actions button {
    border: 0;
    color: inherit;
    background: transparent;
  }
  button.open-text:hover:enabled, .row-actions button:hover:enabled { background: var(--surface-hover); }
  .open-text {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
    min-height: 36px;
    padding: 6px 8px;
    text-align: left;
  }
  .open-text[draggable='true'] { cursor: grab; user-select: none; }
  .open-text :global(svg) { flex-shrink: 0; color: var(--muted); }
  .open-text span { overflow-wrap: anywhere; }
  .row-actions { display: flex; gap: 2px; }
  p { color: var(--muted); font-size: .875rem; }
</style>
