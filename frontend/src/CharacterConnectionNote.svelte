<script lang="ts" module>
  import type { CharacterConnection } from '../bindings/changeme/internal/project';

  export type CharacterConnectionNoteChanges = Partial<Pick<CharacterConnection, 'text' | 'color' | 'width' | 'height'>>;
</script>

<script lang="ts">
  import { onMount } from 'svelte';
  import Palette from '@lucide/svelte/icons/palette';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import type { IdeaNoteColor } from '../bindings/changeme/internal/project';
  import { noteEdges, resizeCursor, resizeNoteRect, type Edges, type Size } from './canvasResize';
  import type { Point, Rect } from './canvasSelection';
  import { defaultNoteColor, noteColorStyle, notePalette } from './noteColors';
  import { m } from './paraglide/messages.js';
  import PopupMenu from './PopupMenu.svelte';

  type Resize = {
    target: HTMLDivElement;
    pointerId: number;
    start: Point;
    origin: Rect;
    edges: Edges;
    maximum: Size;
    rect: Rect;
  };
  type CardPointerEvent = PointerEvent & { currentTarget: HTMLDivElement };

  let { label, note, anchor, viewport, disabled, onEdit, onClose, onDelete }: {
    label: string;
    note: CharacterConnection;
    anchor: Point;
    viewport: Size;
    disabled: boolean;
    onEdit: (changes: CharacterConnectionNoteChanges) => void;
    onClose: (restoreFocus: boolean) => void;
    onDelete: () => void;
  } = $props();

  const margin = 8;
  const toolbarSize = 32;
  const toolbarGap = 6;
  const minTop = margin + toolbarSize + toolbarGap;
  const defaultSize = { width: 280, height: 164 };

  let editorRegion: HTMLElement;
  let editor: HTMLTextAreaElement;
  let paletteButton = $state<HTMLButtonElement>();
  let deleteDialog: HTMLDialogElement;
  let paletteOrigin = $state<{ x: number; y: number }>();
  let resize = $state.raw<Resize>();
  let offset = $state.raw<Point>({ x: 0, y: 0 });
  let hoverCursor = $state('');
  const rect = $derived.by(() => {
    if (resize) return resize.rect;
    const width = Math.min(note.width || defaultSize.width, Math.max(1, viewport.width - 2 * margin));
    const height = Math.min(note.height || defaultSize.height, Math.max(1, viewport.height - minTop - margin));
    return {
      x: Math.max(margin, Math.min(anchor.x - width / 2 + offset.x, viewport.width - width - margin)),
      y: Math.max(minTop, Math.min(anchor.y + offset.y, viewport.height - height - margin)),
      width, height,
    };
  });
  const cursor = $derived(disabled ? undefined : (resize ? resizeCursor(resize.edges) : hoverCursor) || undefined);
  const color = $derived(noteColorStyle(note.color));

  onMount(() => {
    editor.focus({ preventScroll: true });
  });

  function dismissOutside(event: PointerEvent) {
    if (resize || deleteDialog.open || !(event.target instanceof Element) || editorRegion.contains(event.target) ||
        event.target.closest('#character-connection-palette, .connection-marker')) return;
    onClose(false);
  }

  function dismissPalette(restoreFocus: boolean) {
    paletteOrigin = undefined;
    if (restoreFocus) paletteButton?.focus({ preventScroll: true });
  }

  function togglePalette() {
    if (paletteOrigin) dismissPalette(true);
    else if (paletteButton) {
      const { left, bottom } = paletteButton.getBoundingClientRect();
      paletteOrigin = { x: left, y: bottom + 4 };
    }
  }

  function chooseColor(color: IdeaNoteColor) {
    if ((note.color ?? defaultNoteColor) !== color) onEdit({ color });
    dismissPalette(true);
  }

  function startResize(event: CardPointerEvent) {
    if (disabled || resize || event.button !== 0 || !event.isPrimary) return;
    const edges = noteEdges(event);
    if (!edges.x && !edges.y) return;
    event.preventDefault();
    const target = event.currentTarget;
    const origin = rect;
    const availableWidth = edges.x < 0 ? origin.x + origin.width - margin : viewport.width - margin - origin.x;
    const availableHeight = edges.y < 0 ? origin.y + origin.height - minTop : viewport.height - margin - origin.y;
    const maximum = {
      width: Math.max(origin.width, Math.floor(availableWidth)),
      height: Math.max(origin.height, Math.floor(availableHeight)),
    };
    dismissPalette(false);
    resize = { target, pointerId: event.pointerId, start: { x: event.clientX, y: event.clientY }, origin, edges, maximum, rect: origin };
    target.setPointerCapture(event.pointerId);
  }

  function resizeAt(event: PointerEvent, drag: Resize) {
    return resizeNoteRect(drag.origin, drag.edges,
      Math.round(event.clientX - drag.start.x), Math.round(event.clientY - drag.start.y), drag.maximum);
  }

  function moveResize(event: PointerEvent) {
    if (disabled || resize?.pointerId !== event.pointerId) return;
    resize = { ...resize, rect: resizeAt(event, resize) };
  }

  function updateCursor(event: CardPointerEvent) {
    if (!disabled && !resize) hoverCursor = resizeCursor(noteEdges(event));
  }

  function cancelResize(event?: PointerEvent) {
    if (!resize || (event && resize.pointerId !== event.pointerId)) return;
    const { target, pointerId } = resize;
    resize = undefined;
    hoverCursor = '';
    if (target.hasPointerCapture(pointerId)) target.releasePointerCapture(pointerId);
  }

  function finishResize(event: PointerEvent) {
    if (!resize || resize.pointerId !== event.pointerId) return;
    const { x, y, width, height } = resizeAt(event, resize);
    const changes: CharacterConnectionNoteChanges = {};
    if (width !== resize.origin.width) changes.width = width;
    if (height !== resize.origin.height) changes.height = height;
    cancelResize(event);
    if (disabled || (changes.width === undefined && changes.height === undefined)) return;
    offset = { x: x - (anchor.x - width / 2), y: y - anchor.y };
    onEdit(changes);
  }

  function handleEscape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing || paletteOrigin || deleteDialog.open) return;
    event.preventDefault();
    if (resize) cancelResize();
    else onClose(true);
  }
</script>

<svelte:window onpointerdowncapture={dismissOutside} onkeydown={handleEscape} onblur={() => cancelResize()} onresize={() => cancelResize()}
  onpointermovecapture={moveResize} onpointerupcapture={finishResize} onpointercancelcapture={cancelResize} />

<section class="connection-editor" aria-label={label} bind:this={editorRegion}
  style:left={`${rect.x}px`} style:top={`${rect.y - toolbarSize - toolbarGap}px`}
  style:width={`${rect.width}px`} style:--toolbar-size={`${toolbarSize}px`} style:--toolbar-gap={`${toolbarGap}px`} style:--note-color={color}>
  <div class="connection-toolbar">
    <button type="button" class="icon-button canvas-note-button" class:colored={!!color} bind:this={paletteButton}
      title={m.idea_note_color()} aria-label={m.idea_note_color()}
      aria-haspopup="menu" aria-expanded={!!paletteOrigin} aria-controls={paletteOrigin ? 'character-connection-palette' : undefined}
      {disabled} onclick={togglePalette}>
      <Palette size={16} aria-hidden="true" />
    </button>
    <button type="button" class="icon-button canvas-note-button" class:colored={!!color}
      title={m.delete_character_connection()} aria-label={m.delete_character_connection()}
      aria-haspopup="dialog" {disabled} onclick={() => deleteDialog.showModal()}>
      <Trash2 size={16} aria-hidden="true" />
    </button>
  </div>
  <div class="canvas-note connection-card" role="group" class:colored={!!color} style:height={`${rect.height}px`} style:--resize-cursor={cursor}
    onpointerdowncapture={startResize} onpointermove={updateCursor} onlostpointercapture={cancelResize}
    onpointerleave={() => { hoverCursor = ''; }}>
    <textarea class="canvas-note-text" bind:this={editor} value={note.text} aria-label={m.character_connection_text()}
      placeholder={m.character_connection_text()} {disabled} oninput={(event) => onEdit({ text: event.currentTarget.value })}></textarea>
  </div>
</section>

{#if paletteOrigin}
  <PopupMenu id="character-connection-palette" label={m.idea_note_color()} origin={paletteOrigin} anchor={paletteButton} swatches
    items={notePalette.map((item) => ({ ...item, label: item.label() }))} selected={note.color ?? defaultNoteColor}
    onChoose={chooseColor} onDismiss={dismissPalette} />
{/if}

<dialog bind:this={deleteDialog} aria-labelledby="delete-character-connection-title">
  <h2 id="delete-character-connection-title">{m.delete_character_connection_confirm()}</h2>
  <div class="dialog-actions">
    <button type="button" class="secondary" onclick={() => deleteDialog.close()}>{m.cancel()}</button>
    <button type="button" class="danger" {disabled} onclick={() => { deleteDialog.close(); onDelete(); }}>{m.delete()}</button>
  </div>
</dialog>

<style>
  .connection-editor {
    position: absolute;
    z-index: 4;
    display: grid;
    gap: var(--toolbar-gap);
    pointer-events: none;
  }
  .connection-card {
    border-color: var(--note-color, var(--border-hover));
    cursor: var(--resize-cursor, text);
    pointer-events: auto;
    touch-action: none;
  }
  .connection-toolbar {
    display: flex;
    justify-content: center;
    gap: var(--toolbar-gap);
  }
  .connection-toolbar .icon-button {
    width: var(--toolbar-size);
    height: var(--toolbar-size);
  }
  textarea { resize: none; outline: none; overscroll-behavior: contain; cursor: inherit; }
  textarea::placeholder { color: var(--muted); }
</style>
