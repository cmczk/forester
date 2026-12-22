<script lang="ts">
  import { onDestroy, untrack, type Snippet } from 'svelte';
  import Maximize from '@lucide/svelte/icons/maximize';
  import Minus from '@lucide/svelte/icons/minus';
  import Plus from '@lucide/svelte/icons/plus';
  import { m } from './paraglide/messages.js';
  import { getLocale } from './paraglide/runtime.js';
  import PopupMenu from './PopupMenu.svelte';
  import CanvasMarquee from './CanvasMarquee.svelte';
  import { selectInRect, selectionModifier, selectionRect, toggleSelection, translatePositions,
    type CanvasPositions, type Point, type Rect } from './canvasSelection';

  type Item = Rect & { id: string };
  type Resize = { cursor: string; apply: (dx: number, dy: number) => void };
  type Motion = { kind: 'pan'; origin: Point }
    | { kind: 'marquee'; base: ReadonlySet<string>; rect?: Rect }
    | { kind: 'toggle' }
    | { kind: 'move'; id: string; origins: CanvasPositions; positions?: CanvasPositions }
    | { kind: 'resize'; resize: Resize };
  type Gesture = Motion & { target: HTMLElement; pointerId: number; start: Point };
  type ItemPointer = PointerEvent & { currentTarget: HTMLElement };

  let { title, titleID, label, disabled, locked = false, items, add, onMove, onViewChange, messages, empty, overlay, children }: {
    title: string;
    titleID: string;
    label: string;
    disabled: boolean;
    locked?: boolean;
    items: readonly Item[];
    add: { label: string; icon: typeof Maximize; width: number; height: number; run: (position: Point) => void; opensDialog?: boolean };
    onMove: (positions: CanvasPositions) => void;
    onViewChange?: (restoreFocus: boolean) => void;
    messages: Snippet;
    empty: Snippet;
    overlay?: Snippet;
    children: Snippet;
  } = $props();

  const minZoom = .1;
  const maxZoom = 2.5;
  const fitShortcut = 'F';
  const wheelIdleDelay = 140;
  const dragThreshold = 4;
  const zoomFormat = new Intl.NumberFormat(getLocale(), { maximumFractionDigits: 2 });
  const directions: Record<string, Point> = {
    ArrowLeft: { x: -1, y: 0 }, ArrowRight: { x: 1, y: 0 },
    ArrowUp: { x: 0, y: -1 }, ArrowDown: { x: 0, y: 1 },
  };

  let canvas: HTMLCanvasElement;
  let board: HTMLDivElement;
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
  let spaceHeld = $state(false);
  let releasedClick: { id: string; touch: boolean } | undefined;
  let clickedID: string | undefined;
  let canvasMenu = $state.raw<{ origin: Point; point: Point }>();
  let selection = $state.raw<ReadonlySet<string>>(new Set());

  let marquee = $derived(gesture?.kind === 'marquee' ? gesture.rect : undefined);
  let selectedIDs = $derived.by(() => {
    if (marquee && gesture?.kind === 'marquee') {
      return selectInRect(gesture.base, items, { ...worldPoint(marquee), width: marquee.width / view.zoom, height: marquee.height / view.zoom });
    }
    return new Set(items.filter(({ id }) => selection.has(id)).map(({ id }) => id));
  });
  let gestureCursor = $derived(gesture?.kind === 'resize' ? gesture.resize.cursor
    : gesture?.kind === 'move' || gesture?.kind === 'pan' ? 'grabbing' : spaceHeld ? 'grab' : undefined);

  export const canvasState = {
    get view() { return view; },
    get width() { return boardWidth; },
    get height() { return boardHeight; },
    get busy() { return !!gesture; },
    get pressedID() { return gesture?.kind === 'move' ? gesture.id : undefined; },
    get positions() { return gesture?.kind === 'move' ? gesture.positions : undefined; },
    get selectedIDs() { return selectedIDs; },
  };

  $effect(() => {
    if (boardWidth && boardHeight && initialView) {
      initialView = false;
      untrack(fitItems);
    }
  });

  $effect(() => {
    if (canvas && boardWidth && boardHeight) drawGrid(canvas, boardWidth, boardHeight, ratio, view);
  });

  onDestroy(finishWheelZoom);

  function fitItems() {
    if (disabled || locked || gesture || !boardWidth || !boardHeight) return;
    if (canvasMenu) dismissCanvasMenu(true);
    onViewChange?.(true);
    finishWheelZoom();
    if (!items.length) {
      view = { x: boardWidth / 2, y: boardHeight / 2, zoom: 1 };
      return;
    }
    let left = Infinity;
    let top = Infinity;
    let right = -Infinity;
    let bottom = -Infinity;
    for (const { x, y, width, height } of items) {
      left = Math.min(left, x);
      top = Math.min(top, y);
      right = Math.max(right, x + width);
      bottom = Math.max(bottom, y + height);
    }
    const zoom = Math.min(1, boardWidth / (right - left + 112), boardHeight / (bottom - top + 112));
    view = { x: (boardWidth - (left + right) * zoom) / 2, y: (boardHeight - (top + bottom) * zoom) / 2, zoom };
  }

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

  function wheel(event: WheelEvent) {
    if (disabled || (event.target instanceof HTMLTextAreaElement && !event.ctrlKey && !event.metaKey)) return;
    event.preventDefault();
    if (gesture || locked) return;
    onViewChange?.(true);
    const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : event.deltaMode === WheelEvent.DOM_DELTA_PAGE ? 120 : 1;
    const delta = Math.max(-120, Math.min(120, event.deltaY * unit));
    if (!delta) return;
    pendingWheel = { delta: (pendingWheel?.delta ?? 0) + delta, x: event.clientX, y: event.clientY };
    wheelFrame ??= requestAnimationFrame(applyWheelZoom);
    clearTimeout(wheelIdleTimer);
    wheelIdleTimer = setTimeout(settleWheelZoom, wheelIdleDelay);
  }

  function applyWheelZoom() {
    wheelFrame = undefined;
    const input = pendingWheel;
    pendingWheel = undefined;
    if (!input || disabled || locked || gesture) return;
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

  export function finishWheelZoom() {
    if (wheelFrame !== undefined) cancelAnimationFrame(wheelFrame);
    wheelFrame = undefined;
    pendingWheel = undefined;
    clearTimeout(wheelIdleTimer);
    wheelBaseZoom = undefined;
  }

  export function useFitShortcut(event: KeyboardEvent) {
    if (disabled || locked || canvasMenu || event.defaultPrevented || event.isComposing || event.code !== `Key${fitShortcut}` ||
        event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    const target = event.target;
    if (target instanceof HTMLElement && (target.isContentEditable || target.closest('input, textarea, select, [role="menu"], dialog'))) return;
    event.preventDefault();
    if (!event.repeat) fitItems();
  }

  function zoomAt(requestedZoom: number, x = boardWidth / 2, y = boardHeight / 2) {
    if (disabled || locked || gesture) return;
    onViewChange?.(true);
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

  function canvasPoint(event: Pick<MouseEvent, 'clientX' | 'clientY'>): Point {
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
    if (disabled || locked || gesture) return;
    onViewChange?.(false);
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
      fitItems();
      return;
    }
    const { point } = canvasMenu;
    dismissCanvasMenu(false);
    addItem(point);
  }

  export function pointAt(event: Pick<MouseEvent, 'clientX' | 'clientY'>) {
    return worldPoint(canvasPoint(event));
  }

  export function selectOnly(id: string) {
    if (selectedIDs.size === 1 && selectedIDs.has(id)) return;
    onViewChange?.(false);
    selection = new Set([id]);
  }

  export function focusItem(id: string) {
    if (gesture || disabled) return;
    if (!selectedIDs.has(id)) selectOnly(id);
    const item = items.find((item) => item.id === id);
    if (item) revealItem(item);
  }

  export function revealItem({ x, y, width, height }: Rect) {
    const centerX = (x + width / 2) * view.zoom + view.x;
    const centerY = (y + height / 2) * view.zoom + view.y;
    if (centerX >= 0 && centerX <= boardWidth && centerY >= 0 && centerY <= boardHeight) return;
    finishWheelZoom();
    view = { ...view, x: view.x + boardWidth / 2 - centerX, y: view.y + boardHeight / 2 - centerY };
  }

  function itemOrigins(id?: string): CanvasPositions {
    const moving = id === undefined || selectedIDs.has(id) ? selectedIDs : new Set([id]);
    return new Map(items.filter(({ id }) => moving.has(id)).map(({ id, x, y }) => [id, { x, y }]));
  }

  function capture(event: ItemPointer, motion: Motion) {
    if (disabled || locked || gesture || !event.isPrimary) return false;
    finishWheelZoom();
    event.preventDefault();
    gesture = { ...motion, target: event.currentTarget, pointerId: event.pointerId, start: canvasPoint(event) };
    event.currentTarget.setPointerCapture(event.pointerId);
    return true;
  }

  function startBackground(event: ItemPointer) {
    if (event.button !== 0 && event.button !== 1) return;
    const pan = event.button === 1 || spaceHeld || event.pointerType === 'touch';
    const motion: Motion = pan ? { kind: 'pan', origin: view }
      : { kind: 'marquee', base: selectionModifier(event) ? selectedIDs : new Set() };
    if (!capture(event, motion)) return;
    onViewChange?.(false);
    event.currentTarget.focus({ preventScroll: true });
  }

  export function startItem(event: ItemPointer, id: string, resize?: Resize, editing = false) {
    if (event.button === 1 || (spaceHeld && event.button === 0)) {
      if (capture(event, { kind: 'pan', origin: view })) onViewChange?.(false);
      return;
    }
    if (event.button !== 0 || (editing && !resize)) return;
    const modifying = !editing && selectionModifier(event);
    const motion: Motion = modifying ? { kind: 'toggle' }
      : resize ? { kind: 'resize', resize } : { kind: 'move', id, origins: itemOrigins(id) };
    if (!capture(event, motion)) return;
    if (modifying) {
      onViewChange?.(false);
      selection = toggleSelection(selectedIDs, id);
    } else if (!selectedIDs.has(id)) selectOnly(id);
    if (!editing) event.currentTarget.focus({ preventScroll: true });
  }

  function moveGesture(event: PointerEvent) {
    if (!gesture || event.pointerId !== gesture.pointerId || disabled) return;
    const point = canvasPoint(event);
    const { kind, start } = gesture;
    const dx = point.x - start.x;
    const dy = point.y - start.y;
    if (kind === 'pan') {
      view = { ...view, x: gesture.origin.x + dx, y: gesture.origin.y + dy };
    } else if (kind === 'marquee' && (gesture.rect || Math.hypot(dx, dy) >= dragThreshold)) {
      gesture = { ...gesture, rect: selectionRect(start, point) };
    } else if (kind === 'resize') {
      gesture.resize.apply(Math.round(dx / view.zoom), Math.round(dy / view.zoom));
    } else if (kind === 'move' && (gesture.positions || Math.hypot(dx, dy) >= dragThreshold)) {
      gesture = { ...gesture, positions: translatePositions(gesture.origins, Math.round(dx / view.zoom), Math.round(dy / view.zoom)) };
    }
  }

  function releaseGesture(event: PointerEvent) {
    if (!gesture || gesture.pointerId !== event.pointerId) return;
    moveGesture(event);
    const finished = gesture;
    const touch = event.pointerType === 'touch';
    if (!disabled && finished.kind === 'marquee') {
      selection = finished.rect ? selectedIDs : finished.base;
      if (!finished.rect && !selectionModifier(event)) releasedClick = { id: '', touch };
    }
    if (!disabled && finished.kind === 'pan' && finished.target === canvas && touch &&
        view.x === finished.origin.x && view.y === finished.origin.y) {
      selection = new Set();
      releasedClick = { id: '', touch };
    }
    endGesture(event);
    if (!disabled && finished.kind === 'move') {
      if (finished.positions) onMove(finished.positions);
      else {
        selectOnly(finished.id);
        releasedClick = { id: finished.id, touch };
      }
    }
    if (!releasedClick) clickedID = undefined;
  }

  function clickBackground(event: MouseEvent) {
    if (event.detail && itemClicked(event, '')) addItem(pointAt(event));
  }

  export function itemClicked(event: MouseEvent, id: string, openOnTap = false) {
    if (disabled || locked) return false;
    const clicked = releasedClick?.id === id;
    const activate = event.detail === 0 || (clicked && ((openOnTap && releasedClick?.touch) || (event.detail === 2 && clickedID === id)));
    releasedClick = undefined;
    clickedID = clicked ? id : undefined;
    return activate;
  }

  function endGesture(event?: PointerEvent) {
    if (!gesture || (event && gesture.pointerId !== event.pointerId)) return;
    const { target, pointerId } = gesture;
    gesture = undefined;
    if (target.hasPointerCapture(pointerId)) target.releasePointerCapture(pointerId);
  }

  export function useMoveKey(event: KeyboardEvent, id?: string) {
    const direction = directions[event.key];
    if (disabled || locked || gesture || !direction || event.defaultPrevented || event.isComposing ||
        selectionModifier(event) || event.altKey) return;
    const origins = itemOrigins(id);
    if (!origins.size) return;
    event.preventDefault();
    const positions = translatePositions(origins, direction.x * 8, direction.y * 8);
    onMove(positions);
    const item = id && items.find((item) => item.id === id);
    const position = id && positions.get(id);
    if (item && position) revealItem({ ...item, ...position });
  }

  function handleCanvasKeys(event: KeyboardEvent) {
    if (disabled || locked || event.defaultPrevented || event.isComposing || !(event.target instanceof HTMLElement)) return;
    if (event.code === 'Space' && !selectionModifier(event) && !event.altKey &&
        (event.target === canvas || event.target === document.body)) {
      event.preventDefault();
      spaceHeld = true;
      return;
    }
    if (event.key === 'Escape' && gesture) {
      event.preventDefault();
      endGesture();
      return;
    }
    if (event.target !== canvas && (!board.contains(event.target) || !event.target.matches('[data-canvas-item]'))) return;
    if (event.key === 'Escape' && selectedIDs.size) {
      event.preventDefault();
      onViewChange?.(false);
      selection = new Set();
    } else if (!gesture && (event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && event.code === 'KeyA') {
      event.preventDefault();
      onViewChange?.(false);
      selection = new Set(items.map(({ id }) => id));
    } else if (event.target === canvas) useMoveKey(event);
  }

  function preparePointer(event: PointerEvent) {
    releasedClick = undefined;
    if (document.activeElement === zoomInput) zoomInput.blur();
    if (event.target !== canvas && !(event.target instanceof Element && event.target.closest('[data-canvas-item]'))) clickedID = undefined;
  }

  function addAtCenter() {
    if (!disabled && !locked && !gesture) addItem(worldPoint({ x: boardWidth / 2, y: boardHeight / 2 }), true);
  }

  function addItem(center: Point, avoidOverlap = false) {
    let x = Math.round(center.x - add.width / 2);
    let y = Math.round(center.y - add.height / 2);
    if (avoidOverlap) {
      const positions = new Set(items.map(({ x, y }) => `${x},${y}`));
      while (positions.has(`${x},${y}`)) {
        x += 24;
        y += 24;
      }
    }
    add.run({ x, y });
  }
</script>

<svelte:window onresize={() => { ratio = window.devicePixelRatio || 1; }}
  onpointermove={moveGesture} onpointerup={releaseGesture} onpointercancel={endGesture} onlostpointercapture={endGesture}
  onkeydown={handleCanvasKeys} onkeyup={(event) => { if (event.code === 'Space') spaceHeld = false; }}
  onblur={() => { spaceHeld = false; endGesture(); }} />

<header class="canvas-header">
  <h1 id={titleID}>{title}</h1>
  <div class="canvas-controls">
    <button class="primary icon-button add-item" type="button" title={add.label} aria-label={add.label}
      aria-haspopup={add.opensDialog ? 'dialog' : undefined} disabled={disabled || locked} onclick={addAtCenter}>
      <add.icon size={18} aria-hidden="true" />
    </button>
    <div class="zoom-controls" role="group" aria-label={m.canvas_zoom()}>
      <button type="button" class="icon-button" title={m.canvas_zoom_out()} aria-label={m.canvas_zoom_out()}
        disabled={disabled || locked || view.zoom <= minZoom} onclick={() => zoomAt(view.zoom / 1.25)}><Minus size={16} aria-hidden="true" /></button>
      <input type="text" inputmode="decimal" aria-label={m.canvas_zoom()} autocomplete="off" spellcheck="false"
        disabled={disabled || locked} bind:this={zoomInput} value={zoomDraft ?? zoomLabel} onfocus={(event) => event.currentTarget.select()}
        oninput={(event) => { zoomDraft = event.currentTarget.value; }} onblur={commitZoom} onkeydown={handleZoomKey} />
      <button type="button" class="icon-button" title={m.canvas_zoom_in()} aria-label={m.canvas_zoom_in()}
        disabled={disabled || locked || view.zoom >= maxZoom} onclick={() => zoomAt(view.zoom * 1.25)}><Plus size={16} aria-hidden="true" /></button>
    </div>
    <button type="button" class="icon-button fit-items" title={`${m.canvas_fit()} (${fitShortcut})`}
      aria-label={m.canvas_fit()} aria-keyshortcuts={fitShortcut}
      disabled={disabled || locked} onclick={fitItems}><Maximize size={16} aria-hidden="true" /></button>
  </div>
  {@render messages()}
</header>

<div class="board" bind:this={board} bind:clientWidth={boardWidth} bind:clientHeight={boardHeight}
  style:--gesture-cursor={gestureCursor} onwheel={wheel} onpointerdowncapture={preparePointer}>
  <canvas bind:this={canvas} tabindex={disabled ? -1 : 0} aria-label={label} aria-haspopup="menu"
    onpointerdown={startBackground} onclick={clickBackground} oncontextmenu={showCanvasMenu} onkeydown={showCanvasMenu}></canvas>
  {#if !items.length}<div class="empty-board">{@render empty()}</div>{/if}
  <div class="world" style:left={wheelBaseZoom === undefined ? `${view.x}px` : '0px'}
    style:top={wheelBaseZoom === undefined ? `${view.y}px` : '0px'}
    style:transform={wheelBaseZoom === undefined ? undefined : `translate(${view.x}px, ${view.y}px) scale(${view.zoom / wheelBaseZoom})`}>
    <div class="item-layer" style:zoom={wheelBaseZoom ?? view.zoom}>
      {@render children()}
    </div>
  </div>
  {#if marquee}<CanvasMarquee rect={marquee} />{/if}
  {@render overlay?.()}
</div>

{#if canvasMenu && !disabled}
  {#key canvasMenu}
    <PopupMenu id={`${titleID.replace(/-title$/, '')}-canvas-menu`} {label} origin={canvasMenu.origin}
      items={[
        { value: 'add', label: add.label, icon: add.icon, opensDialog: add.opensDialog },
        { value: 'fit', label: m.canvas_fit(), icon: Maximize, shortcut: fitShortcut },
      ]}
      onChoose={chooseCanvasAction} onDismiss={dismissCanvasMenu} />
  {/key}
{/if}

<style>
  .canvas-header {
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
  .canvas-header :global(.error) { flex-basis: 100%; margin: 0; }
  .canvas-controls, .zoom-controls { display: flex; align-items: center; gap: 6px; }
  .canvas-controls { flex-wrap: wrap; gap: 8px; }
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
  .canvas-controls .icon-button { width: 32px; height: 32px; min-height: 0; }
  .canvas-controls .icon-button:not(.primary) { color: var(--accent); background: var(--surface); }
  .zoom-controls button { border: 0; }
  .fit-items { border: 1px solid var(--border); }
  .canvas-controls .icon-button:not(.primary):hover:enabled { background: var(--surface-hover); }
  .board { isolation: isolate; position: relative; min-height: 0; overflow: hidden; overflow: clip; background: var(--canvas); }
  canvas, .empty-board { position: absolute; inset: 0; width: 100%; height: 100%; }
  canvas { display: block; cursor: var(--gesture-cursor, crosshair); touch-action: none; }
  .empty-board { display: grid; place-content: center; justify-items: center; padding: 24px; color: var(--muted); text-align: center; pointer-events: none; }
  .empty-board :global(svg) { color: var(--accent); }
  .empty-board :global(p) { max-width: 32ch; margin: 12px 0 0; font-size: .9rem; }
  .world { position: absolute; transform-origin: 0 0; pointer-events: none; }
  /* Lay out the items at the selected scale so text stays sharp. */
  .item-layer { position: relative; }
</style>
