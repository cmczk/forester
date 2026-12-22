<script lang="ts">
  import { tick, type Snippet } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import User from '@lucide/svelte/icons/user';
  import Users from '@lucide/svelte/icons/users';
  import { ProjectService } from '../bindings/changeme/internal/desktop';
  import type { CharacterCanvasPosition as Point } from '../bindings/changeme/internal/project';
  import { m } from './paraglide/messages.js';

  type Portrait = { id: string; preview?: string };
  type CharacterNode = { id: string; name: string; position?: Point | null; portrait?: Portrait };
  type Drag = {
    id: string;
    button: HTMLButtonElement;
    pointerId: number;
    start: Point;
    offset: Point;
    origin: Point;
    position?: Point;
  };

  let { characters, path, disabled, messages, onOpen, onMove }: {
    characters: CharacterNode[];
    path: string;
    disabled: boolean;
    messages: Snippet;
    onOpen: (id: string) => void;
    onMove: (id: string, position: Point) => void;
  } = $props();

  const padding = 24;
  const nodeWidth = 124;
  const nodeHeight = 132;
  const columnStep = nodeWidth + 20;
  const rowStep = nodeHeight + 20;
  const previews = new SvelteMap<string, string>();
  const requested = new Set<string>();
  const directions: Record<string, Point> = {
    ArrowLeft: { x: -1, y: 0 }, ArrowRight: { x: 1, y: 0 },
    ArrowUp: { x: 0, y: -1 }, ArrowDown: { x: 0, y: 1 },
  };

  let world = $state<HTMLUListElement>();
  let viewportWidth = $state(0);
  let columns = $derived(Math.max(1, Math.floor((viewportWidth - 2 * padding + columnStep - nodeWidth) / columnStep)));
  let nodes = $derived(characters.map((character, index) => ({
    ...character,
    position: character.position ? {
      x: Math.max(padding, character.position.x),
      y: Math.max(padding, character.position.y),
    } : {
      x: padding + (index % columns) * columnStep,
      y: padding + Math.floor(index / columns) * rowStep,
    },
  })));
  let width = $derived(nodes.reduce((max, { position }) => Math.max(max, position.x + nodeWidth + padding), 0));
  let height = $derived(nodes.reduce((max, { position }) => Math.max(max, position.y + nodeHeight + padding), 0));
  let drag = $state.raw<Drag>();
  let draggedButton: HTMLButtonElement | undefined;

  function observePortrait(element: HTMLElement, portrait: Portrait | undefined) {
    if (!portrait || portrait.preview || requested.has(portrait.id)) return;
    const observer = new IntersectionObserver((entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return;
      observer.disconnect();
      if (requested.has(portrait.id)) return;
      requested.add(portrait.id);
      void ProjectService.EntityPrimaryImagePreview(path, portrait.id).then(
        (url) => previews.set(portrait.id, url),
        () => previews.set(portrait.id, ''),
      );
    });
    observer.observe(element);
    return { destroy: () => observer.disconnect() };
  }

  function clampPosition(world: HTMLUListElement, x: number, y: number): Point {
    return {
      x: Math.max(padding, Math.min(Math.round(x), world.clientWidth - nodeWidth - padding)),
      y: Math.max(padding, Math.min(Math.round(y), world.clientHeight - nodeHeight - padding)),
    };
  }

  function startDrag(event: PointerEvent & { currentTarget: HTMLButtonElement }, id: string, position: Point) {
    if (!world || disabled || drag || event.button !== 0 || !event.isPrimary) return;
    const button = event.currentTarget;
    const { left, top } = world.getBoundingClientRect();
    draggedButton = undefined;
    drag = {
      id, button, pointerId: event.pointerId, origin: position,
      start: { x: event.clientX, y: event.clientY },
      offset: { x: event.clientX - left - position.x, y: event.clientY - top - position.y },
    };
    button.setPointerCapture(event.pointerId);
  }

  function moveDrag(event: PointerEvent) {
    if (!world || disabled || !drag || drag.pointerId !== event.pointerId) return;
    if (!drag.position && Math.hypot(event.clientX - drag.start.x, event.clientY - drag.start.y) < 5) return;
    draggedButton = drag.button;
    const { left, top } = world.getBoundingClientRect();
    drag = { ...drag, position: clampPosition(world, event.clientX - left - drag.offset.x, event.clientY - top - drag.offset.y) };
  }

  function finishDrag(event?: PointerEvent) {
    if (!drag || (event && drag.pointerId !== event.pointerId)) return;
    const { button, pointerId } = drag;
    drag = undefined;
    if (button.hasPointerCapture(pointerId)) button.releasePointerCapture(pointerId);
  }

  function drop(event: PointerEvent) {
    if (event.button !== 0 || drag?.pointerId !== event.pointerId) return;
    moveDrag(event);
    const { id, position, origin } = drag;
    finishDrag(event);
    if (!disabled && position && (position.x !== origin.x || position.y !== origin.y)) onMove(id, position);
  }

  function open(event: MouseEvent & { currentTarget: HTMLButtonElement }, id: string) {
    if (event.detail && draggedButton === event.currentTarget) {
      draggedButton = undefined;
      return;
    }
    onOpen(id);
  }

  async function handleKey(event: KeyboardEvent & { currentTarget: HTMLButtonElement }, id: string, origin: Point) {
    if (event.key === 'Escape' && drag) {
      finishDrag();
      return;
    }
    const direction = directions[event.key];
    if (!world || disabled || drag || !direction || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    const position = clampPosition(world, origin.x + direction.x * 12, origin.y + direction.y * 12);
    if (position.x === origin.x && position.y === origin.y) return;
    const button = event.currentTarget;
    onMove(id, position);
    await tick();
    button.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }
</script>

<svelte:window onpointermovecapture={moveDrag} onpointerupcapture={drop} onpointercancelcapture={finishDrag}
  onblur={() => finishDrag()} />

<header class="canvas-header">
  <h1 id="characters-title">{m.characters()}</h1>
  {@render messages()}
</header>

<div class="canvas" bind:clientWidth={viewportWidth}>
  {#if nodes.length}
    <ul class="world" bind:this={world} style:--world-width={`${width}px`} style:--world-height={`${height}px`}
      style:--node-width={`${nodeWidth}px`} style:--node-height={`${nodeHeight}px`} role="list">
      {#each nodes as node (node.id)}
        {@const position = drag?.id === node.id ? drag.position ?? node.position : node.position}
        {@const portrait = node.portrait}
        <li class="node" class:pressed={drag?.id === node.id} class:dragging={drag?.id === node.id && !!drag.position}
          style:left={`${position.x}px`} style:top={`${position.y}px`}>
          <button type="button" {disabled} title={node.name} aria-keyshortcuts="ArrowLeft ArrowRight ArrowUp ArrowDown"
            onpointerdown={(event) => startDrag(event, node.id, node.position)} onlostpointercapture={finishDrag}
            onclick={(event) => open(event, node.id)} onkeydown={(event) => handleKey(event, node.id, node.position)}>
            {#key portrait?.id}
              {@const url = portrait && (previews.get(portrait.id) ?? portrait.preview)}
              <span class="portrait" data-ripple-surface use:observePortrait={portrait}>
                {#if url && portrait}
                  <img src={url} alt="" draggable="false" onerror={() => previews.set(portrait.id, '')} />
                {:else}
                  <User size={36} strokeWidth={1.5} aria-hidden="true" />
                {/if}
              </span>
            {/key}
            <span class="name">{node.name}</span>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <div class="empty">
      <Users size={32} strokeWidth={1.5} aria-hidden="true" />
      <p>{m.no_characters()}</p>
    </div>
  {/if}
</div>

<style>
  .canvas-header {
    padding: 14px clamp(16px, 3vw, 36px);
    border-bottom: 1px solid var(--border);
  }
  h1 { margin: 0; font-size: 1.3rem; line-height: 1.25; letter-spacing: -.025em; }
  .canvas-header :global(.error) { margin: 10px 0 0; }
  .canvas {
    isolation: isolate;
    overflow: auto;
    overscroll-behavior: contain;
    background: var(--canvas) radial-gradient(circle, var(--border) 1px, transparent 1px) 0 0 / 22px 22px;
  }
  .world {
    position: relative;
    width: max(100%, var(--world-width));
    height: max(100%, var(--world-height));
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .node { position: absolute; width: var(--node-width); height: var(--node-height); }
  .node:focus-within, .node:hover { z-index: 1; }
  .node.dragging { z-index: 2; }
  .node button {
    display: grid;
    justify-items: center;
    gap: 8px;
    width: 100%;
    padding: 0;
    border: 0;
    color: inherit;
    background: transparent;
    touch-action: none;
    user-select: none;
    cursor: grab;
  }
  .dragging button { cursor: grabbing; }
  .node button:disabled { cursor: default; }
  .node button:focus-visible { outline: none; }
  .portrait {
    position: relative;
    display: grid;
    place-items: center;
    width: 84px;
    height: 84px;
    overflow: hidden;
    border: 2px solid var(--border-hover);
    border-radius: 50%;
    background: var(--surface);
    color: var(--accent);
  }
  .node:not(.pressed) button:focus-visible .portrait { outline: 2px solid var(--accent); outline-offset: 3px; }
  .portrait img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  .name {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    font-size: .875rem;
    line-height: 1.25;
    overflow-wrap: anywhere;
  }
  .empty { display: grid; place-content: center; justify-items: center; min-height: 100%; color: var(--muted); }
  .empty :global(svg) { color: var(--accent); }
  .empty p { margin: 12px 0 0; }
</style>
