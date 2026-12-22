<script lang="ts">
  import { tick, type Snippet } from 'svelte';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import Palette from '@lucide/svelte/icons/palette';
  import StickyNotePlus from '@lucide/svelte/icons/sticky-note-plus';
  import type { IdeaNote, IdeaNoteColor } from '../bindings/changeme/internal/project';
  import { m } from './paraglide/messages.js';
  import PopupMenu from './PopupMenu.svelte';
  import ProjectCanvas from './ProjectCanvas.svelte';
  import { noteEdges, resizeCursor, resizeNoteRect } from './canvasResize';
  import type { CanvasPositions, Point, Rect as Geometry } from './canvasSelection';
  import { deleteShortcut, type TrashMenuEvent } from './ProjectTrash.svelte';
  import { defaultNoteColor as defaultColor, noteColorStyle, notePalette } from './noteColors';

  type NotePointerEvent = PointerEvent & { currentTarget: HTMLDivElement };

  let { notes, disabled, onCreate, onEdit, onMove, onDelete, onMenu, messages }: {
    notes: readonly IdeaNote[];
    disabled: boolean;
    onCreate: (geometry: Geometry) => string;
    onEdit: (note: IdeaNote, changes: Partial<Omit<IdeaNote, 'id' | 'trashed'>>) => void;
    onMove: (positions: CanvasPositions) => void;
    onDelete: (id: string) => void;
    onMenu: (event: TrashMenuEvent<HTMLElement>, note: IdeaNote) => void;
    messages: Snippet;
  } = $props();

  const defaultSize = { width: 280, height: 184 };
  const paletteButtonSize = 32;
  const resizeDirections: Record<string, Point> = {
    ArrowLeft: { x: -8, y: 0 }, ArrowRight: { x: 8, y: 0 },
    ArrowUp: { x: 0, y: -8 }, ArrowDown: { x: 0, y: 8 },
  };
  let canvas = $state<ReturnType<typeof ProjectCanvas>>();
  let editing = $state('');
  let paletteButton = $state<HTMLButtonElement>();
  let paletteMenu = $state.raw<{ id: string; origin: Point }>();
  let selectedIDs = $derived(canvas?.canvasState.selectedIDs);
  let selectedNote = $derived(selectedIDs?.size === 1 ? notes.find((note) => selectedIDs?.has(note.id)) : undefined);
  let palettePosition = $derived(!disabled && selectedNote && !canvas?.canvasState.busy ? notePalettePosition(selectedNote) : undefined);

  export function useFitShortcut(event: KeyboardEvent) {
    if (!paletteMenu) canvas?.useFitShortcut(event);
  }

  function notePalettePosition(note: IdeaNote): Point | undefined {
    if (!canvas) return;
    const { view, width: boardWidth, height: boardHeight } = canvas.canvasState;
    const margin = 6;
    const left = view.x + note.x * view.zoom;
    const top = view.y + note.y * view.zoom;
    const width = note.width * view.zoom;
    if (left + width <= 0 || left >= boardWidth || top + note.height * view.zoom <= 0 || top >= boardHeight) return;
    const x = Math.max(margin, Math.min(left + (width - paletteButtonSize) / 2, boardWidth - paletteButtonSize - margin));
    const above = top - paletteButtonSize - margin;
    const y = above >= margin ? above : Math.max(margin, Math.min(top + margin, boardHeight - paletteButtonSize - margin));
    // Keep the button in the note layer's tab order and position it in the zoomed layer's coordinates.
    return { x: (x - view.x) / view.zoom, y: (y - view.y) / view.zoom };
  }

  function togglePalette(event: MouseEvent & { currentTarget: HTMLButtonElement }) {
    if (paletteMenu) {
      dismissPalette(true);
      return;
    }
    canvas?.finishWheelZoom();
    const button = event.currentTarget;
    button.focus({ preventScroll: true });
    const bounds = button.getBoundingClientRect();
    if (selectedNote) paletteMenu = { id: selectedNote.id, origin: { x: bounds.left, y: bounds.bottom + 4 } };
  }

  function dismissPalette(restoreFocus: boolean) {
    paletteMenu = undefined;
    if (restoreFocus) paletteButton?.focus({ preventScroll: true });
  }

  function chooseNoteColor(color: IdeaNoteColor) {
    if (selectedNote && (selectedNote.color ?? defaultColor) !== color) onEdit(selectedNote, { color });
    dismissPalette(true);
  }

  async function edit(id: string) {
    if (disabled) return;
    dismissPalette(false);
    canvas?.selectOnly(id);
    editing = id;
    await tick();
    document.getElementById(`idea-editor-${id}`)?.focus({ preventScroll: true });
  }

  function create(position: Point) {
    void edit(onCreate({ ...position, ...defaultSize }));
  }

  function resizeEdges(event: NotePointerEvent, id: string) {
    return selectedIDs && selectedIDs.size > 1 && selectedIDs.has(id) ? { x: 0, y: 0 } as const : noteEdges(event);
  }

  function updateNoteCursor(event: NotePointerEvent, id: string) {
    if (!disabled && !canvas?.canvasState.busy) event.currentTarget.style.setProperty('--edge-cursor', resizeCursor(resizeEdges(event, id)));
  }

  function startNoteGesture(event: NotePointerEvent, note: IdeaNote) {
    const edges = resizeEdges(event, note.id);
    const { x, y, width, height } = note;
    const resize = edges.x || edges.y ? {
      cursor: resizeCursor(edges),
      apply: (dx: number, dy: number) => onEdit(note, resizeNoteRect({ x, y, width, height }, edges, dx, dy)),
    } : undefined;
    canvas?.startItem(event, note.id, resize, editing === note.id);
  }

  function handleKeys(event: KeyboardEvent & { currentTarget: HTMLDivElement }, note: IdeaNote) {
    onMenu(event, note);
    if (disabled || canvas?.canvasState.busy || event.defaultPrevented || event.isComposing || event.target !== event.currentTarget ||
        event.altKey || event.ctrlKey || event.metaKey) return;
    if (event.key === deleteShortcut && !event.shiftKey && editing !== note.id) {
      event.preventDefault();
      if (!event.repeat) onDelete(note.id);
      return;
    }
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      void edit(note.id);
      return;
    }
    const direction = resizeDirections[event.key];
    if (event.shiftKey && direction) {
      event.preventDefault();
      onEdit(note, resizeNoteRect(note, { x: 1, y: 1 }, direction.x, direction.y));
    } else canvas?.useMoveKey(event, note.id);
  }

  async function finishEditing(event: KeyboardEvent, id: string) {
    if (event.key !== 'Escape' || event.isComposing) return;
    event.preventDefault();
    editing = '';
    await tick();
    document.getElementById(`idea-note-${id}`)?.focus({ preventScroll: true });
  }
</script>

<ProjectCanvas bind:this={canvas} title={m.ideas()} titleID="ideas-title" label={m.ideas_canvas()} {disabled} items={notes}
  add={{ label: m.add_idea_note(), icon: StickyNotePlus, ...defaultSize, run: create }} {onMove} {messages}
  onViewChange={(restoreFocus) => { if (paletteMenu) dismissPalette(restoreFocus); }}>
  {#snippet empty()}
    <Lightbulb size={32} strokeWidth={1.5} aria-hidden="true" />
    <p>{m.ideas_empty()}</p>
  {/snippet}
  {#snippet children()}
    {#each notes as note (note.id)}
      {@const isEditing = editing === note.id}
      {@const noteColor = noteColorStyle(note.color)}
      {@const position = canvas?.canvasState.positions?.get(note.id) ?? note}
      <!-- svelte-ignore a11y_no_noninteractive_tabindex (Only the button state is in the tab order.) -->
      <div id={`idea-note-${note.id}`} class="canvas-note note" class:selected={selectedIDs?.has(note.id) ?? false} class:editing={isEditing} class:colored={!!noteColor}
        role={isEditing ? 'group' : 'button'} tabindex={isEditing || disabled ? -1 : 0} aria-disabled={disabled || undefined}
        aria-pressed={isEditing ? undefined : selectedIDs?.has(note.id) ?? false}
        aria-label={isEditing || !note.text.trim() ? m.idea_note() : undefined}
        aria-keyshortcuts={isEditing || disabled ? undefined : deleteShortcut}
        data-canvas-item={isEditing ? undefined : ''} onfocus={() => canvas?.focusItem(note.id)} oncontextmenu={(event) => onMenu(event, note)} onkeydown={(event) => handleKeys(event, note)}
        onclick={(event) => { if (!isEditing && canvas?.itemClicked(event, note.id)) void edit(note.id); }}
        onpointerdown={(event) => startNoteGesture(event, note)} onpointermove={(event) => updateNoteCursor(event, note.id)}
        style:left={`${position.x}px`} style:top={`${position.y}px`} style:width={`${note.width}px`} style:height={`${note.height}px`}
          style:--note-color={noteColor}>
        {#if isEditing}
          <textarea class="canvas-note-text" id={`idea-editor-${note.id}`} aria-label={m.idea_note()}
            value={note.text} {disabled} oninput={(event) => onEdit(note, { text: event.currentTarget.value })}
            onblur={() => { if (editing === note.id) editing = ''; }} onkeydown={(event) => finishEditing(event, note.id)}></textarea>
        {:else}
          <div class="canvas-note-text note-text">{note.text}</div>
        {/if}
      </div>
      {#if selectedNote?.id === note.id && palettePosition}
        <button type="button" class="icon-button canvas-note-button note-palette" class:colored={!!noteColor} bind:this={paletteButton}
          title={m.idea_note_color()} aria-label={m.idea_note_color()} aria-haspopup="menu" aria-expanded={paletteMenu?.id === note.id}
          aria-controls={paletteMenu?.id === note.id ? 'idea-note-palette' : undefined}
          style:left={`${palettePosition.x}px`} style:top={`${palettePosition.y}px`} style:--palette-size={`${paletteButtonSize}px`}
          style:--note-color={noteColor} style:transform={`scale(${1 / (canvas?.canvasState.view.zoom ?? 1)})`} onclick={(event) => togglePalette(event)}>
          <Palette size={16} aria-hidden="true" />
        </button>
      {/if}
    {/each}
  {/snippet}
</ProjectCanvas>

{#if paletteMenu && palettePosition && selectedNote?.id === paletteMenu.id}
  <PopupMenu id="idea-note-palette" label={m.idea_note_color()} origin={paletteMenu.origin} anchor={paletteButton} swatches
    items={notePalette.map((item) => ({ ...item, label: item.label() }))} selected={selectedNote.color ?? defaultColor}
    onChoose={chooseNoteColor} onDismiss={dismissPalette} />
{/if}

<style>
  .note {
    position: absolute;
    pointer-events: auto;
    cursor: var(--gesture-cursor, var(--edge-cursor, grab));
  }
  .note[aria-disabled='true'] { cursor: default; }
  .note.editing { cursor: var(--gesture-cursor, var(--edge-cursor, text)); }
  .note.selected, .note:focus-within { z-index: 1; }
  .note.selected { border-color: var(--note-color, var(--accent)); }
  .note:is(.selected, :focus-visible) { outline: 1px solid var(--note-color, var(--accent)); outline-offset: 2px; }
  .note-palette {
    position: absolute;
    z-index: 2;
    width: var(--palette-size);
    height: var(--palette-size);
    transform-origin: top left;
  }
  .note:not(.editing) { touch-action: none; user-select: none; }
  .note-text { overflow: hidden; }
  textarea { resize: none; outline: none; overscroll-behavior: contain; cursor: inherit; }
</style>
