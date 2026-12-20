<script lang="ts">
  import { onDestroy, tick, untrack, type Snippet } from 'svelte';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import Maximize from '@lucide/svelte/icons/maximize';
  import Minus from '@lucide/svelte/icons/minus';
  import Palette from '@lucide/svelte/icons/palette';
  import Plus from '@lucide/svelte/icons/plus';
  import StickyNotePlus from '@lucide/svelte/icons/sticky-note-plus';
  import { IdeaNoteColor, type IdeaNote } from '../bindings/changeme/internal/project';
  import { m } from './paraglide/messages.js';
  import { getLocale } from './paraglide/runtime.js';
  import PopupMenu from './PopupMenu.svelte';
  import { deleteShortcut, type TrashMenuEvent } from './ProjectTrash.svelte';

  type Point = { x: number; y: number };
  type Geometry = Point & { width: number; height: number };
  type Edge = -1 | 0 | 1;
  type Edges = { x: Edge; y: Edge };
  type Motion = { kind: 'pan'; origin: Point }
    | { kind: 'move'; note: IdeaNote; origin: Geometry; moved: boolean }
    | { kind: 'resize'; note: IdeaNote; origin: Geometry; edges: Edges };
  type Gesture = Motion & { pointerId: number; start: Point };
  type NotePointerEvent = PointerEvent & { currentTarget: HTMLDivElement };

  let { notes, disabled, onCreate, onEdit, onDelete, onMenu, messages }: {
    notes: readonly IdeaNote[];
    disabled: boolean;
    onCreate: (geometry: Geometry) => string;
    onEdit: (note: IdeaNote, changes: Partial<Omit<IdeaNote, 'id' | 'trashed'>>) => void;
    onDelete: (id: string) => void;
    onMenu: (event: TrashMenuEvent<HTMLElement>, note: IdeaNote) => void;
    messages: Snippet;
  } = $props();

  const defaultSize = { width: 280, height: 184 };
  const minSize = { width: 144, height: 96 };
  const minZoom = .1;
  const maxZoom = 2.5;
  const fitShortcut = 'F';
  const wheelIdleDelay = 140;
  const paletteButtonSize = 32;
  const paletteItems = [
    { value: IdeaNoteColor.IdeaNoteColorDefault, label: m.idea_note_color_default, color: 'var(--accent)' },
    { value: IdeaNoteColor.IdeaNoteColorRose, label: m.idea_note_color_rose, color: '#d48e8a' },
    { value: IdeaNoteColor.IdeaNoteColorCopper, label: m.idea_note_color_copper, color: '#d4a080' },
    { value: IdeaNoteColor.IdeaNoteColorAmber, label: m.idea_note_color_amber, color: '#d4b578' },
    { value: IdeaNoteColor.IdeaNoteColorMoss, label: m.idea_note_color_moss, color: '#a8bf80' },
    { value: IdeaNoteColor.IdeaNoteColorTeal, label: m.idea_note_color_teal, color: '#82bbb3' },
    { value: IdeaNoteColor.IdeaNoteColorLilac, label: m.idea_note_color_lilac, color: '#b7a0ce' },
  ];
  const defaultColor = IdeaNoteColor.IdeaNoteColorDefault;
  const zoomFormat = new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 2 });
  let canvas: HTMLCanvasElement;
  let gridTile: HTMLCanvasElement | undefined;
  let zoomInput: HTMLInputElement;
  let boardWidth = $state(0);
  let boardHeight = $state(0);
  let ratio = $state(window.devicePixelRatio || 1);
  let view = $state({ x: 0, y: 0, zoom: 1 });
  let wheelBaseZoom = $state<number>();
  let wheelFrame: number | undefined;
  let wheelIdleTimer: ReturnType<typeof setTimeout>;
  let pendingWheel: (Point & { delta: number }) | undefined;
  let zoomDraft = $state<string>();
  let zoomLabel = $derived(`${zoomFormat.format(view.zoom * 100)}%`);
  let initialView = true;
  let gesture = $state.raw<Gesture>();
  let releasedNoteID = '';
  let clickedNoteID = '';
  let canvasMenu = $state.raw<{ origin: Point; point: Point }>();
  let paletteButton = $state<HTMLButtonElement>();
  let paletteMenu = $state.raw<{ id: string; origin: Point }>();
  let selected = $state('');
  let editing = $state('');
  let selectedNote = $derived(notes.find((note) => note.id === selected));
  let palettePosition = $derived(!disabled && selectedNote ? notePalettePosition(selectedNote) : undefined);
  let gestureCursor = $derived(gesture?.kind === 'resize' ? resizeCursor(gesture.edges) : gesture ? 'grabbing' : undefined);

  const directions: Record<string, Point> = {
    ArrowLeft: { x: -1, y: 0 }, ArrowRight: { x: 1, y: 0 }, ArrowUp: { x: 0, y: -1 }, ArrowDown: { x: 0, y: 1 },
  };

  $effect(() => {
    if (boardWidth && boardHeight && initialView) {
      initialView = false;
      untrack(fitNotes);
    }
  });

  $effect(() => {
    if (canvas && boardWidth && boardHeight) drawGrid(canvas, boardWidth, boardHeight, ratio, view);
  });

  onDestroy(finishWheelZoom);

  function drawGrid(canvas: HTMLCanvasElement, width: number, height: number, ratio: number, { x, y, zoom }: typeof view) {
    const pixelWidth = Math.round(width * ratio);
    const pixelHeight = Math.round(height * ratio);
    if (canvas.width !== pixelWidth) canvas.width = pixelWidth;
    if (canvas.height !== pixelHeight) canvas.height = pixelHeight;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    ctx.setTransform(pixelWidth / width, 0, 0, pixelHeight / height, 0, 0);
    ctx.clearRect(0, 0, width, height);

    let spacing = 24 * zoom;
    while (spacing < 12) spacing *= 2;
    const radius = Math.max(.65, Math.min(1.2, zoom));
    const tile = gridTile ??= document.createElement('canvas');
    const tileSize = Math.ceil(spacing * ratio);
    if (tile.width !== tileSize) tile.width = tileSize;
    if (tile.height !== tileSize) tile.height = tileSize;
    const tileContext = tile.getContext('2d');
    if (!tileContext) return;
    const tileScale = tileSize / spacing;
    const tileCenter = spacing / 2;
    tileContext.setTransform(tileScale, 0, 0, tileScale, 0, 0);
    tileContext.clearRect(0, 0, spacing, spacing);
    tileContext.fillStyle = 'rgba(152, 185, 157, .28)';
    tileContext.beginPath();
    tileContext.arc(tileCenter, tileCenter, radius, 0, Math.PI * 2);
    tileContext.fill();

    const pattern = ctx.createPattern(tile, 'repeat');
    if (!pattern) return;
    const scale = 1 / tileScale;
    pattern.setTransform(new DOMMatrix([scale, 0, 0, scale, x % spacing - tileCenter, y % spacing - tileCenter]));
    ctx.fillStyle = pattern;
    ctx.fillRect(0, 0, width, height);
  }

  function fitNotes() {
    if (disabled || gesture || !boardWidth || !boardHeight) return;
    if (canvasMenu) dismissCanvasMenu(true);
    if (paletteMenu) dismissPalette(true);
    finishWheelZoom();
    if (!notes.length) {
      view = { x: boardWidth / 2, y: boardHeight / 2, zoom: 1 };
      return;
    }
    let left = Infinity;
    let top = Infinity;
    let right = -Infinity;
    let bottom = -Infinity;
    for (const note of notes) {
      left = Math.min(left, note.x);
      top = Math.min(top, note.y);
      right = Math.max(right, note.x + note.width);
      bottom = Math.max(bottom, note.y + note.height);
    }
    const zoom = Math.min(1, boardWidth / (right - left + 112), boardHeight / (bottom - top + 112));
    view = { x: (boardWidth - (left + right) * zoom) / 2, y: (boardHeight - (top + bottom) * zoom) / 2, zoom };
  }

  export function useFitShortcut(event: KeyboardEvent) {
    if (disabled || event.defaultPrevented || event.isComposing || event.code !== `Key${fitShortcut}` ||
        event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    const target = event.target;
    if (target instanceof HTMLElement && (target.isContentEditable || target.matches('input, textarea, select'))) return;
    event.preventDefault();
    if (!event.repeat) fitNotes();
  }

  function zoomAt(requestedZoom: number, x = boardWidth / 2, y = boardHeight / 2) {
    if (gesture) return;
    if (paletteMenu) dismissPalette(true);
    finishWheelZoom();
    view = viewAtZoom(requestedZoom, x, y);
  }

  function viewAtZoom(requestedZoom: number, x: number, y: number) {
    const zoom = Math.max(Math.min(minZoom, view.zoom), Math.min(maxZoom, requestedZoom));
    if (zoom === view.zoom) return view;
    const scale = zoom / view.zoom;
    return { x: x - (x - view.x) * scale, y: y - (y - view.y) * scale, zoom };
  }

  function commitZoom() {
    const value = zoomDraft?.trim();
    zoomDraft = undefined;
    if (disabled || !value || !/^\d+(?:[.,]\d+)?\s*%?$/.test(value)) return;
    const percent = Number.parseFloat(value.replace(',', '.'));
    if (Number.isFinite(percent)) zoomAt(percent / 100);
  }

  function handleZoomKey(event: KeyboardEvent & { currentTarget: HTMLInputElement }) {
    if (event.isComposing || (event.key !== 'Enter' && event.key !== 'Escape')) return;
    event.preventDefault();
    if (event.key === 'Escape') zoomDraft = undefined;
    event.currentTarget.blur();
  }

  function canvasPoint(event: MouseEvent): Point {
    const bounds = canvas.getBoundingClientRect();
    return { x: event.clientX - bounds.left, y: event.clientY - bounds.top };
  }

  function worldPoint({ x, y }: Point): Point {
    return { x: (x - view.x) / view.zoom, y: (y - view.y) / view.zoom };
  }

  function showCanvasMenu(event: MouseEvent | KeyboardEvent) {
    if (event instanceof KeyboardEvent && (event.isComposing ||
        (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')))) return;
    event.preventDefault();
    if (disabled || gesture) return;
    dismissPalette(false);
    finishWheelZoom();
    const bounds = canvas.getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    const origin = atPointer ? { x: event.clientX, y: event.clientY }
      : { x: bounds.left + bounds.width / 2, y: bounds.top + bounds.height / 2 };
    canvasMenu = { origin, point: worldPoint({ x: origin.x - bounds.left, y: origin.y - bounds.top }) };
  }

  function dismissCanvasMenu(restoreFocus: boolean) {
    canvasMenu = undefined;
    if (restoreFocus) canvas.focus({ preventScroll: true });
  }

  function chooseCanvasAction(action: 'add' | 'fit') {
    if (!canvasMenu) return;
    if (action === 'fit') {
      fitNotes();
      return;
    }
    const { point } = canvasMenu;
    dismissCanvasMenu(false);
    create(point);
  }

  function notePalettePosition(note: IdeaNote): Point | undefined {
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

  function togglePalette(event: MouseEvent & { currentTarget: HTMLButtonElement }, note: IdeaNote) {
    if (paletteMenu) {
      dismissPalette(true);
      return;
    }
    finishWheelZoom();
    const button = event.currentTarget;
    button.focus({ preventScroll: true });
    const bounds = button.getBoundingClientRect();
    paletteMenu = { id: note.id, origin: { x: bounds.left, y: bounds.bottom + 4 } };
  }

  function dismissPalette(restoreFocus: boolean) {
    paletteMenu = undefined;
    if (restoreFocus) paletteButton?.focus({ preventScroll: true });
  }

  function chooseNoteColor(color: IdeaNoteColor) {
    if (selectedNote && (selectedNote.color ?? defaultColor) !== color) onEdit(selectedNote, { color });
    dismissPalette(true);
  }

  function wheel(event: WheelEvent) {
    if (disabled || (event.target instanceof HTMLTextAreaElement && !event.ctrlKey && !event.metaKey)) return;
    event.preventDefault();
    if (paletteMenu) dismissPalette(true);
    const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : event.deltaMode === WheelEvent.DOM_DELTA_PAGE ? 120 : 1;
    const delta = Math.max(-120, Math.min(120, event.deltaY * unit));
    if (!delta || gesture) return;
    pendingWheel = { delta: (pendingWheel?.delta ?? 0) + delta, x: event.clientX, y: event.clientY };
    wheelFrame ??= requestAnimationFrame(applyWheelZoom);
    clearTimeout(wheelIdleTimer);
    wheelIdleTimer = setTimeout(settleWheelZoom, wheelIdleDelay);
  }

  function applyWheelZoom() {
    wheelFrame = undefined;
    const input = pendingWheel;
    pendingWheel = undefined;
    if (!input || disabled || gesture) return;
    const bounds = canvas.getBoundingClientRect();
    const next = viewAtZoom(view.zoom * Math.exp(-input.delta * .004), input.x - bounds.left, input.y - bounds.top);
    if (next === view) return;
    // Keep the text layout stable during the gesture and render it at full detail when scrolling stops.
    wheelBaseZoom ??= view.zoom;
    view = next;
  }

  function settleWheelZoom() {
    if (wheelFrame !== undefined) {
      cancelAnimationFrame(wheelFrame);
      applyWheelZoom();
    }
    finishWheelZoom();
  }

  function finishWheelZoom() {
    if (wheelFrame !== undefined) cancelAnimationFrame(wheelFrame);
    wheelFrame = undefined;
    pendingWheel = undefined;
    clearTimeout(wheelIdleTimer);
    wheelBaseZoom = undefined;
  }

  async function edit(id: string) {
    if (disabled) return;
    dismissPalette(false);
    selected = editing = id;
    await tick();
    document.getElementById(`idea-editor-${id}`)?.focus({ preventScroll: true });
  }

  function create(point?: Point) {
    if (disabled || gesture) return;
    const { width, height } = defaultSize;
    const center = point ?? worldPoint({ x: boardWidth / 2, y: boardHeight / 2 });
    let x = Math.round(center.x - width / 2);
    let y = Math.round(center.y - height / 2);
    if (!point) {
      const positions = new Set(notes.map((note) => `${note.x},${note.y}`));
      while (positions.has(`${x},${y}`)) {
        x += 24;
        y += 24;
      }
    }
    void edit(onCreate({ x, y, width, height }));
  }

  function capture(event: PointerEvent & { currentTarget: HTMLElement }, motion: Motion) {
    if (disabled || gesture || !event.isPrimary) return false;
    finishWheelZoom();
    event.preventDefault();
    gesture = { ...motion, pointerId: event.pointerId, start: { x: event.clientX, y: event.clientY } };
    event.currentTarget.setPointerCapture(event.pointerId);
    return true;
  }

  function startPan(event: PointerEvent & { currentTarget: HTMLCanvasElement }) {
    if (event.button !== 0 && event.button !== 1) return;
    if (capture(event, { kind: 'pan', origin: { x: view.x, y: view.y } })) {
      event.currentTarget.focus({ preventScroll: true });
      selected = '';
    }
  }

  function noteEdges(event: NotePointerEvent): Edges {
    const bounds = event.currentTarget.getBoundingClientRect();
    const margin = event.pointerType === 'touch' ? 12 : 7;
    const horizontal = Math.min(margin, bounds.width / 4);
    const vertical = Math.min(margin, bounds.height / 4);
    return {
      x: event.clientX - bounds.left <= horizontal ? -1 : bounds.right - event.clientX <= horizontal ? 1 : 0,
      y: event.clientY - bounds.top <= vertical ? -1 : bounds.bottom - event.clientY <= vertical ? 1 : 0,
    };
  }

  function resizeCursor({ x, y }: Edges) {
    if (x && y) return x === y ? 'nwse-resize' : 'nesw-resize';
    return x ? 'ew-resize' : y ? 'ns-resize' : '';
  }

  function updateNoteCursor(event: NotePointerEvent) {
    if (!disabled && !gesture) event.currentTarget.style.setProperty('--edge-cursor', resizeCursor(noteEdges(event)));
  }

  function startNoteGesture(event: NotePointerEvent, note: IdeaNote) {
    if (event.button !== 0) return;
    releasedNoteID = '';
    const edges = noteEdges(event);
    const resizing = edges.x !== 0 || edges.y !== 0;
    const isEditing = editing === note.id;
    if (isEditing && !resizing) return;
    const { x, y, width, height } = note;
    const origin = { x, y, width, height };
    const motion: Motion = resizing ? { kind: 'resize', note, origin, edges } : { kind: 'move', note, origin, moved: false };
    if (capture(event, motion) && !isEditing) event.currentTarget.focus({ preventScroll: true });
  }

  function moveGesture(event: PointerEvent) {
    if (!gesture || event.pointerId !== gesture.pointerId || disabled) return;
    const { kind, start, origin } = gesture;
    const dx = event.clientX - start.x;
    const dy = event.clientY - start.y;
    if (kind === 'pan') {
      view = { ...view, x: origin.x + dx, y: origin.y + dy };
      return;
    }
    const offsetX = Math.round(dx / view.zoom);
    const offsetY = Math.round(dy / view.zoom);
    if (kind === 'resize') resizeNote(gesture.note, gesture.origin, gesture.edges, offsetX, offsetY);
    else if (gesture.moved || Math.hypot(dx, dy) >= 4) {
      gesture.moved = true;
      onEdit(gesture.note, { x: origin.x + offsetX, y: origin.y + offsetY });
    }
  }

  function releaseGesture(event: PointerEvent) {
    const finished = gesture;
    if (!finished || finished.pointerId !== event.pointerId) return;
    moveGesture(event);
    endGesture(event);
    if (finished.kind === 'move' && !finished.moved) releasedNoteID = finished.note.id;
    else clickedNoteID = '';
  }

  function clickNote(event: MouseEvent, id: string) {
    if (disabled || editing === id) return;
    if (event.detail === 0) {
      void edit(id);
      return;
    }
    // Pointer capture can dispatch a click after a drag or resize.
    const clicked = releasedNoteID === id;
    const doubleClick = clicked && event.detail === 2 && clickedNoteID === id;
    releasedNoteID = '';
    clickedNoteID = clicked ? id : '';
    if (doubleClick) void edit(id);
  }

  function endGesture(event: PointerEvent) {
    if (gesture?.pointerId === event.pointerId) gesture = undefined;
  }

  function resizeNote(note: IdeaNote, origin: Geometry, edges: Edges, dx: number, dy: number) {
    const width = edges.x ? Math.max(Math.min(minSize.width, origin.width), origin.width + dx * edges.x) : origin.width;
    const height = edges.y ? Math.max(Math.min(minSize.height, origin.height), origin.height + dy * edges.y) : origin.height;
    onEdit(note, {
      x: origin.x + (edges.x < 0 ? origin.width - width : 0),
      y: origin.y + (edges.y < 0 ? origin.height - height : 0),
      width, height,
    });
  }

  function handleKeys(event: KeyboardEvent & { currentTarget: HTMLDivElement }, note: IdeaNote) {
    onMenu(event, note);
    if (disabled || gesture || event.defaultPrevented || event.isComposing || event.target !== event.currentTarget ||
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
    const direction = directions[event.key];
    if (!direction) return;
    event.preventDefault();
    const dx = direction.x * 8;
    const dy = direction.y * 8;
    if (event.shiftKey) resizeNote(note, note, { x: 1, y: 1 }, dx, dy);
    else onEdit(note, { x: note.x + dx, y: note.y + dy });
  }

  function selectNote(note: IdeaNote) {
    if (selected !== note.id) dismissPalette(false);
    selected = note.id;
    if (gesture) return;
    const centerX = (note.x + note.width / 2) * view.zoom + view.x;
    const centerY = (note.y + note.height / 2) * view.zoom + view.y;
    if (centerX < 0 || centerX > boardWidth || centerY < 0 || centerY > boardHeight) {
      view = { ...view, x: view.x + boardWidth / 2 - centerX, y: view.y + boardHeight / 2 - centerY };
    }
  }

  async function finishEditing(event: KeyboardEvent, id: string) {
    if (event.key !== 'Escape' || event.isComposing) return;
    event.preventDefault();
    editing = '';
    await tick();
    document.getElementById(`idea-note-${id}`)?.focus({ preventScroll: true });
  }
</script>

<svelte:window onresize={() => { ratio = window.devicePixelRatio || 1; }}
  onpointermove={moveGesture} onpointerup={releaseGesture} onpointercancel={endGesture} onlostpointercapture={endGesture} />

<header class="ideas-header">
  <h1 id="ideas-title">{m.ideas()}</h1>
  <div class="ideas-controls">
    <button class="primary icon-button add-note" type="button" title={m.add_idea_note()} aria-label={m.add_idea_note()}
      {disabled} onclick={() => create()}>
      <StickyNotePlus size={18} aria-hidden="true" />
    </button>
    <div class="zoom-controls" role="group" aria-label={m.ideas_zoom()}>
      <button type="button" class="icon-button" title={m.ideas_zoom_out()} aria-label={m.ideas_zoom_out()}
        disabled={disabled || view.zoom <= minZoom} onclick={() => zoomAt(view.zoom / 1.25)}><Minus size={16} aria-hidden="true" /></button>
      <input type="text" inputmode="decimal" aria-label={m.ideas_zoom()} autocomplete="off" spellcheck="false"
        {disabled} bind:this={zoomInput} value={zoomDraft ?? zoomLabel} onfocus={(event) => event.currentTarget.select()}
        oninput={(event) => { zoomDraft = event.currentTarget.value; }} onblur={commitZoom} onkeydown={handleZoomKey} />
      <button type="button" class="icon-button" title={m.ideas_zoom_in()} aria-label={m.ideas_zoom_in()}
        disabled={disabled || view.zoom >= maxZoom} onclick={() => zoomAt(view.zoom * 1.25)}><Plus size={16} aria-hidden="true" /></button>
    </div>
    <button type="button" class="icon-button fit-notes" title={`${m.ideas_fit()} (${fitShortcut})`}
      aria-label={m.ideas_fit()} aria-keyshortcuts={fitShortcut}
      {disabled} onclick={fitNotes}><Maximize size={16} aria-hidden="true" /></button>
  </div>
  {@render messages()}
</header>

<div class="board" bind:clientWidth={boardWidth} bind:clientHeight={boardHeight} style:--gesture-cursor={gestureCursor} onwheel={wheel}
  onpointerdowncapture={() => { if (document.activeElement === zoomInput) zoomInput.blur(); }}>
  <canvas bind:this={canvas} tabindex={disabled ? -1 : 0} aria-label={m.ideas_canvas()} aria-haspopup="menu"
    onpointerdown={startPan} ondblclick={(event) => create(worldPoint(canvasPoint(event)))}
    oncontextmenu={showCanvasMenu} onkeydown={showCanvasMenu}></canvas>
  {#if !notes.length}
    <div class="empty-board">
      <Lightbulb size={32} strokeWidth={1.5} aria-hidden="true" />
      <p>{m.ideas_empty()}</p>
    </div>
  {/if}
  <div class="world" style:left={wheelBaseZoom === undefined ? `${view.x}px` : '0px'}
    style:top={wheelBaseZoom === undefined ? `${view.y}px` : '0px'}
    style:transform={wheelBaseZoom === undefined ? undefined : `translate(${view.x}px, ${view.y}px) scale(${view.zoom / wheelBaseZoom})`}>
    <div class="note-layer" style:zoom={wheelBaseZoom ?? view.zoom}>
      {#each notes as note (note.id)}
        {@const isEditing = editing === note.id}
        {@const noteColor = note.color && paletteItems.find((item) => item.value === note.color)?.color}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex (Only the button state is in the tab order.) -->
        <div id={`idea-note-${note.id}`} class="note" class:selected={selected === note.id} class:editing={isEditing} class:colored={!!noteColor}
          role={isEditing ? 'group' : 'button'} tabindex={isEditing || disabled ? -1 : 0} aria-disabled={disabled || undefined}
          aria-label={isEditing || !note.text.trim() ? m.idea_note() : undefined}
          aria-keyshortcuts={isEditing || disabled ? undefined : deleteShortcut}
          onfocus={() => selectNote(note)} oncontextmenu={(event) => onMenu(event, note)} onkeydown={(event) => handleKeys(event, note)}
          onclick={(event) => clickNote(event, note.id)}
          onpointerdown={(event) => startNoteGesture(event, note)} onpointermove={updateNoteCursor}
          style:left={`${note.x}px`} style:top={`${note.y}px`} style:width={`${note.width}px`} style:height={`${note.height}px`}
          style:--note-color={noteColor || undefined}>
          {#if isEditing}
            <textarea id={`idea-editor-${note.id}`} aria-label={m.idea_note()}
              value={note.text} {disabled} oninput={(event) => onEdit(note, { text: event.currentTarget.value })}
              onblur={() => { if (editing === note.id) editing = ''; }} onkeydown={(event) => finishEditing(event, note.id)}></textarea>
          {:else}
            <div class="note-text">{note.text}</div>
          {/if}
        </div>
        {#if selected === note.id && palettePosition}
          <button type="button" class="icon-button note-palette" bind:this={paletteButton}
            title={m.idea_note_color()} aria-label={m.idea_note_color()} aria-haspopup="menu" aria-expanded={paletteMenu?.id === note.id}
            aria-controls={paletteMenu?.id === note.id ? 'idea-note-palette' : undefined}
            style:left={`${palettePosition.x}px`} style:top={`${palettePosition.y}px`} style:--palette-size={`${paletteButtonSize}px`}
            style:transform={`scale(${1 / view.zoom})`} onclick={(event) => togglePalette(event, note)}>
            <Palette size={16} aria-hidden="true" />
          </button>
        {/if}
      {/each}
    </div>
  </div>
</div>

{#if paletteMenu && palettePosition && selectedNote?.id === paletteMenu.id}
  <PopupMenu id="idea-note-palette" label={m.idea_note_color()} origin={paletteMenu.origin} anchor={paletteButton} swatches
    items={paletteItems.map((item) => ({ ...item, label: item.label() }))} selected={selectedNote.color ?? defaultColor}
    onChoose={chooseNoteColor} onDismiss={dismissPalette} />
{/if}

{#if canvasMenu && !disabled}
  {#key canvasMenu}
    <PopupMenu id="ideas-canvas-menu" label={m.ideas_canvas()} origin={canvasMenu.origin}
      items={[
        { value: 'add', label: m.add_idea_note(), icon: StickyNotePlus },
        { value: 'fit', label: m.ideas_fit(), icon: Maximize, shortcut: fitShortcut },
      ]}
      onChoose={chooseCanvasAction} onDismiss={dismissCanvasMenu} />
  {/key}
{/if}

<style>
  .ideas-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px 24px;
    padding: 14px clamp(16px, 3vw, 36px);
    border-bottom: 1px solid var(--border);
    background: var(--canvas);
  }
  h1 { margin: 0; font-size: 1.3rem; line-height: 1.25; letter-spacing: -.025em; }
  .ideas-header :global(.error) { flex-basis: 100%; margin: 0; }
  .ideas-controls, .zoom-controls { display: flex; align-items: center; gap: 6px; }
  .ideas-controls { flex-wrap: wrap; gap: 8px; }
  .zoom-controls { gap: 0; border: 1px solid var(--border); background: var(--surface); }
  .zoom-controls input {
    align-self: stretch;
    width: 62px;
    min-width: 0;
    padding: 0 4px;
    border: 0;
    border-inline: 1px solid var(--border);
    background: var(--inset);
    color: inherit;
    text-align: center;
    font-size: .8rem;
    font-variant-numeric: tabular-nums;
  }
  .zoom-controls input:focus-visible { outline-offset: -2px; }
  .ideas-controls .icon-button { width: 32px; height: 32px; min-height: 0; }
  .ideas-controls .icon-button:not(.primary) { color: var(--accent); background: var(--surface); }
  .zoom-controls button { border: 0; }
  .fit-notes { border: 1px solid var(--border); }
  .ideas-controls .icon-button:not(.primary):hover:enabled { background: var(--surface-hover); }
  .board { position: relative; min-height: 0; overflow: hidden; overflow: clip; background: var(--canvas); }
  canvas, .empty-board { position: absolute; inset: 0; width: 100%; height: 100%; }
  canvas { display: block; cursor: var(--gesture-cursor, grab); touch-action: none; }
  .empty-board { display: grid; place-content: center; justify-items: center; padding: 24px; color: var(--muted); text-align: center; pointer-events: none; }
  .empty-board :global(svg) { color: var(--accent); }
  .empty-board p { max-width: 32ch; margin: 12px 0 0; font-size: .9rem; }
  .world { position: absolute; transform-origin: 0 0; pointer-events: none; }
  /* Lay out the notes at the selected scale so their text stays sharp. */
  .note-layer { position: relative; }
  .note {
    position: absolute;
    background: var(--note-background, var(--surface));
    border: 1px solid var(--note-border, var(--border-hover));
    box-shadow: 0 5px 16px #0004;
    pointer-events: auto;
    cursor: var(--gesture-cursor, var(--edge-cursor, grab));
  }
  .note[aria-disabled='true'] { cursor: default; }
  .note.editing { cursor: var(--gesture-cursor, var(--edge-cursor, text)); }
  .note.colored {
    --note-background: color-mix(in srgb, var(--canvas), var(--note-color) 16%);
    --note-border: color-mix(in srgb, var(--canvas), var(--note-color) 68%);
  }
  .note.selected, .note:focus-within { z-index: 1; border-color: var(--note-color, var(--accent)); }
  .note:focus-visible { outline: 1px solid var(--note-color, var(--accent)); outline-offset: 2px; }
  .note-palette {
    position: absolute;
    z-index: 2;
    width: var(--palette-size);
    height: var(--palette-size);
    border: 1px solid var(--border);
    color: var(--accent);
    background: var(--surface);
    box-shadow: 0 4px 12px #0005;
    pointer-events: auto;
    transform-origin: top left;
  }
  .note-palette:is(:hover, [aria-expanded='true']) { border-color: var(--border-hover); background: var(--surface-hover); }
  .note:not(.editing) { touch-action: none; user-select: none; }
  .note-text, textarea {
    display: block;
    width: 100%;
    height: 100%;
    padding: 10px 13px;
    border: 0;
    color: inherit;
    background: transparent;
    font: inherit;
    font-size: .925rem;
    line-height: 1.5;
    text-align: start;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .note-text { overflow: hidden; }
  textarea { resize: none; outline: none; overscroll-behavior: contain; cursor: inherit; }
</style>
