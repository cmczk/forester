<script lang="ts">
  import { tick, type Snippet } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import StickyNote from '@lucide/svelte/icons/sticky-note';
  import UserPlus from '@lucide/svelte/icons/user-plus';
  import User from '@lucide/svelte/icons/user';
  import Users from '@lucide/svelte/icons/users';
  import { ProjectService } from '../bindings/changeme/internal/desktop';
  import type { CharacterCanvasPosition as Point, CharacterConnection } from '../bindings/changeme/internal/project';
  import { connectionCurve, connectionPorts, type ConnectionPort } from './characterConnectionGeometry';
  import ProjectCanvas from './ProjectCanvas.svelte';
  import type { CanvasPositions } from './canvasSelection';
  import CharacterConnectionNote, { type CharacterConnectionNoteChanges } from './CharacterConnectionNote.svelte';
  import { noteColorStyle } from './noteColors';
  import { m } from './paraglide/messages.js';

  type Portrait = { id: string; preview?: string };
  type CharacterNode = {
    id: string; name: string; position?: Point | null; portrait?: Portrait; connections?: CharacterConnection[] | null;
  };
  type Endpoint = { id: string; port: ConnectionPort };
  type ConnectionDrag = { from: Endpoint; pointerId: number; start: Point; point?: Point; to?: Endpoint };

  let { characters, path, disabled, messages, onCreate, onOpen, onMove, onConnect, onEditConnection, onDeleteConnection }: {
    characters: CharacterNode[];
    path: string;
    disabled: boolean;
    messages: Snippet;
    onCreate: (position: Point) => void;
    onOpen: (id: string) => void;
    onMove: (positions: CanvasPositions) => void;
    onConnect: (sourceID: string, connection: CharacterConnection) => void;
    onEditConnection: (sourceID: string, targetID: string, changes: CharacterConnectionNoteChanges) => void;
    onDeleteConnection: (sourceID: string, targetID: string) => void;
  } = $props();

  const padding = 24;
  const nodeWidth = 124;
  const nodeHeight = 132;
  const portraitRadius = 42;
  const columnStep = nodeWidth + 20;
  const rowStep = nodeHeight + 20;
  const previews = new SvelteMap<string, string>();
  const requested = new Set<string>();

  let canvas = $state<ReturnType<typeof ProjectCanvas>>();
  let columns = $derived(Math.max(1, Math.floor(((canvas?.canvasState.width ?? 0) - 2 * padding + columnStep - nodeWidth) / columnStep)));
  let nodes = $derived(characters.map((character, index) => ({
    ...character,
    position: character.position ?? {
      x: padding + (index % columns) * columnStep,
      y: padding + Math.floor(index / columns) * rowStep,
    },
  })));
  let bounds = $derived(nodes.map(({ id, position }) => ({ id, ...position, width: nodeWidth, height: nodeHeight })));
  let displayedNodes = $derived(nodes.map((node) => {
    const position = canvas?.canvasState.positions?.get(node.id);
    return position ? { ...node, position } : node;
  }));
  let nodesByID = $derived(new Map(displayedNodes.map((node) => [node.id, node])));

  let connectionDrag = $state.raw<ConnectionDrag>();
  let connectionSource = $state.raw<Endpoint>();
  let suppressConnectionClick = false;
  let editingConnection = $state('');
  let connections = $derived(displayedNodes.flatMap((source) => (source.connections ?? []).flatMap((note) => {
    const target = nodesByID.get(note.targetId);
    const from = connectionPorts.find(({ side }) => side === note.fromSide);
    const to = connectionPorts.find(({ side }) => side === note.toSide);
    if (!target || !from || !to) return [];
    return [{
      key: connectionKey(source.id, target.id), source, target, note,
      color: noteColorStyle(note.color),
      ...connectionCurve(portPoint(source.position, from), from, portPoint(target.position, to), to),
    }];
  })));
  let activeConnection = $derived(connections.find(({ key }) => key === editingConnection));
  let pendingCurve = $derived.by(() => {
    if (!connectionDrag?.point) return;
    const source = nodesByID.get(connectionDrag.from.id);
    if (!source) return;
    const to = connectionDrag.to;
    const target = to && nodesByID.get(to.id);
    const end = target && to ? portPoint(target.position, to.port) : connectionDrag.point;
    return connectionCurve(portPoint(source.position, connectionDrag.from.port), connectionDrag.from.port, end, to?.port).path;
  });

  function portPoint(position: Point, port: ConnectionPort): Point {
    return { x: position.x + nodeWidth / 2 + port.x * portraitRadius, y: position.y + portraitRadius + port.y * portraitRadius };
  }

  function connectionKey(first: string, second: string) {
    return first < second ? `${first}-${second}` : `${second}-${first}`;
  }

  function portID({ id, port }: Endpoint) {
    return `connection-port-${id}-${port.side}`;
  }

  function targetAt(event: PointerEvent, sourceID: string): Endpoint | undefined {
    const element = document.elementFromPoint(event.clientX, event.clientY);
    const handle = element?.closest<HTMLElement>('.connection-port');
    const portrait = element?.closest('.portrait');
    const id = (handle ?? portrait)?.closest<HTMLElement>('[data-character-node]')?.dataset.characterNode;
    if (!id || id === sourceID) return;
    const port = connectionPorts.find(({ side }) => side === handle?.dataset.side);
    if (port) return { id, port };
    if (!portrait) return;
    const bounds = portrait.getBoundingClientRect();
    const x = event.clientX - bounds.left - bounds.width / 2;
    const y = event.clientY - bounds.top - bounds.height / 2;
    if (Math.hypot(x, y) > bounds.width / 2) return;
    const index = Math.abs(x) > Math.abs(y) ? (x > 0 ? 1 : 3) : (y > 0 ? 2 : 0);
    return { id, port: connectionPorts[index] };
  }

  function startConnection(event: PointerEvent & { currentTarget: HTMLButtonElement }, from: Endpoint) {
    if (!canvas || disabled || canvas.canvasState.busy || connectionDrag || event.button !== 0 || !event.isPrimary) return;
    canvas.finishWheelZoom();
    connectionDrag = { from, pointerId: event.pointerId, start: canvas.pointAt(event) };
    event.currentTarget.setPointerCapture(event.pointerId);
  }

  function moveConnection(event: PointerEvent) {
    if (!canvas || disabled || !connectionDrag || connectionDrag.pointerId !== event.pointerId) return;
    const point = canvas.pointAt(event);
    if (!connectionDrag.point && Math.hypot(point.x - connectionDrag.start.x, point.y - connectionDrag.start.y) * canvas.canvasState.view.zoom < 5) return;
    connectionSource = undefined;
    connectionDrag = { ...connectionDrag, point, to: targetAt(event, connectionDrag.from.id) };
  }

  function completeConnection(from: Endpoint, to: Endpoint) {
    if (disabled || from.id === to.id || !nodesByID.has(from.id) || !nodesByID.has(to.id)) return;
    onConnect(from.id, { targetId: to.id, fromSide: from.port.side, toSide: to.port.side, text: '' });
    editingConnection = connectionKey(from.id, to.id);
    connectionSource = undefined;
  }

  function choosePort(endpoint: Endpoint) {
    if (connectionSource && connectionSource.id !== endpoint.id) completeConnection(connectionSource, endpoint);
    else connectionSource = connectionSource?.id === endpoint.id && connectionSource.port === endpoint.port ? undefined : endpoint;
  }

  function dropConnection(event: PointerEvent) {
    if (event.button !== 0 || connectionDrag?.pointerId !== event.pointerId) return;
    moveConnection(event);
    const { from, point, to } = connectionDrag;
    connectionDrag = undefined;
    if (!point) return;
    suppressConnectionClick = true;
    if (to) completeConnection(from, to);
  }

  function cancelConnection(event?: PointerEvent) {
    if (event && connectionDrag?.pointerId !== event.pointerId) return;
    if (connectionDrag?.point) suppressConnectionClick = true;
    connectionDrag = undefined;
    connectionSource = undefined;
  }

  function resetConnectionClick(event: PointerEvent) {
    suppressConnectionClick = false;
    if (event.target instanceof Element && !event.target.closest('.connection-port')) connectionSource = undefined;
  }

  function preventConnectionClick(event: MouseEvent) {
    if (!suppressConnectionClick || !event.detail) return;
    suppressConnectionClick = false;
    event.preventDefault();
    event.stopPropagation();
  }

  async function closeConnection(restoreFocus: boolean) {
    const key = editingConnection;
    editingConnection = '';
    if (!restoreFocus) return;
    await tick();
    document.getElementById(`connection-marker-${key}`)?.focus({ preventScroll: true });
  }

  async function deleteConnection(sourceID: string, note: CharacterConnection) {
    onDeleteConnection(sourceID, note.targetId);
    await closeConnection(false);
    await tick();
    document.getElementById(`connection-port-${sourceID}-${note.fromSide}`)?.focus({ preventScroll: true });
  }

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

  export function useFitShortcut(event: KeyboardEvent) {
    canvas?.useFitShortcut(event);
  }
</script>

<svelte:window onpointerdowncapture={resetConnectionClick} onclickcapture={preventConnectionClick}
  onpointermovecapture={moveConnection} onpointerupcapture={dropConnection} onpointercancelcapture={cancelConnection}
  onblur={() => cancelConnection()}
  onkeydown={(event) => {
    if (event.key === 'Escape' && (connectionDrag || connectionSource)) {
      event.preventDefault();
      cancelConnection();
    }
  }} />

<ProjectCanvas bind:this={canvas} title={m.characters()} titleID="characters-title" label={m.characters_canvas()} {disabled}
  items={bounds} add={{ label: m.add_character(), icon: UserPlus, width: nodeWidth, height: nodeHeight, run: onCreate, opensDialog: true }}
  locked={!!connectionDrag} {onMove} {messages}>
  {#snippet empty()}
    <Users size={32} strokeWidth={1.5} aria-hidden="true" />
    <p>{m.no_characters()}</p>
  {/snippet}
  {#snippet children()}
    <svg class="connection-lines" aria-hidden="true">
      {#each connections as connection (connection.key)}
        <path d={connection.path} style:stroke={connection.color} />
      {/each}
      {#if pendingCurve}<path class="pending-line" d={pendingCurve} />{/if}
    </svg>
    {#each connections as connection (connection.key)}
      {@const label = m.character_connection({ first: connection.source.name, second: connection.target.name })}
      {#if editingConnection !== connection.key}
        <button type="button" class="connection-marker" id={`connection-marker-${connection.key}`} aria-label={label}
          title={connection.note.text.trim().split('\n', 1)[0].slice(0, 100) || label} {disabled}
          style:left={`${connection.midpoint.x}px`} style:top={`${connection.midpoint.y}px`} style:--note-color={connection.color}
          onfocus={() => canvas?.revealItem({ ...connection.midpoint, width: 0, height: 0 })}
          onclick={() => { editingConnection = connection.key; }}>
          <StickyNote size={15} aria-hidden="true" />
        </button>
      {/if}
    {/each}
    <ul class="character-nodes" role="list" style:--node-width={`${nodeWidth}px`} style:--node-height={`${nodeHeight}px`}
      style:--portrait-size={`${2 * portraitRadius}px`}>
      {#each displayedNodes as node (node.id)}
        {@const portrait = node.portrait}
        <li class="node" class:pressed={canvas?.canvasState.pressedID === node.id} class:dragging={canvas?.canvasState.positions?.has(node.id)}
          class:selected={canvas?.canvasState.selectedIDs.has(node.id) ?? false}
          data-character-node={node.id} style:left={`${node.position.x}px`} style:top={`${node.position.y}px`}>
          <button type="button" class="character-button" {disabled} title={node.name} aria-keyshortcuts="ArrowLeft ArrowRight ArrowUp ArrowDown"
            aria-pressed={canvas?.canvasState.selectedIDs.has(node.id) ?? false}
            data-canvas-item="" onfocus={() => canvas?.focusItem(node.id)}
            onpointerdown={(event) => canvas?.startItem(event, node.id)}
            onclick={(event) => { if (canvas?.itemClicked(event, node.id, true)) onOpen(node.id); }}
            onkeydown={(event) => canvas?.useMoveKey(event, node.id)}>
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
          {#each connectionPorts as port (port.side)}
            {@const endpoint = { id: node.id, port }}
            {@const label = m.character_connection_port({ name: node.name, side: port.label() })}
            {@const selected = connectionSource?.id === node.id && connectionSource.port === port}
            <button type="button" class="connection-port" id={portID(endpoint)} aria-pressed={selected}
              class:connecting={connectionDrag?.from.id === node.id && connectionDrag.from.port === port ||
                connectionDrag?.to?.id === node.id && connectionDrag.to.port === port}
              aria-label={label} title={label} data-side={port.side} {disabled}
              style:left={`${nodeWidth / 2 + port.x * portraitRadius}px`} style:top={`${portraitRadius + port.y * portraitRadius}px`}
              onpointerdown={(event) => startConnection(event, endpoint)} onlostpointercapture={cancelConnection}
              onfocus={() => {
                if (!connectionDrag) canvas?.revealItem({ ...node.position, width: nodeWidth, height: nodeHeight });
              }}
              onclick={() => choosePort(endpoint)}></button>
          {/each}
        </li>
      {/each}
    </ul>
  {/snippet}
  {#snippet overlay()}
    {#if activeConnection && canvas}
      {@const { key, source, target, note, midpoint } = activeConnection}
      {@const { view, width, height } = canvas.canvasState}
      {@const x = view.x + midpoint.x * view.zoom}
      {@const y = view.y + midpoint.y * view.zoom}
      {#key key}
        <CharacterConnectionNote label={m.character_connection({ first: source.name, second: target.name })}
          {note} {disabled} anchor={{ x, y }} viewport={{ width, height }}
          onEdit={(changes) => onEditConnection(source.id, target.id, changes)} onClose={closeConnection}
          onDelete={() => deleteConnection(source.id, note)} />
      {/key}
    {/if}
  {/snippet}
</ProjectCanvas>

<style>
  .connection-lines {
    position: absolute;
    top: 0;
    left: 0;
    width: 1px;
    height: 1px;
    overflow: visible;
    pointer-events: none;
  }
  .connection-lines path { fill: none; stroke: var(--accent); stroke-width: 2; }
  .connection-lines .pending-line { stroke-dasharray: 6 4; }
  .connection-marker {
    position: absolute;
    pointer-events: auto;
    z-index: 1;
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    padding: 0;
    transform: translate(-50%, -50%);
    border: 1px solid var(--note-color, var(--accent));
    color: var(--note-color, var(--accent));
    background: var(--surface);
  }
  .connection-marker:hover:enabled { background: var(--surface-hover); }
  .character-nodes {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 2;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .node { position: absolute; width: var(--node-width); height: var(--node-height); }
  .node:focus-within, .node:hover { z-index: 1; }
  .node.dragging { z-index: 2; }
  .character-button {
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
    cursor: var(--gesture-cursor, grab);
    pointer-events: none;
  }
  .portrait, .name { pointer-events: auto; }
  .dragging .character-button { cursor: grabbing; }
  .character-button:disabled { cursor: default; }
  .character-button:focus-visible { outline: none; }
  .portrait {
    position: relative;
    display: grid;
    place-items: center;
    width: var(--portrait-size);
    height: var(--portrait-size);
    overflow: hidden;
    border: 2px solid var(--border-hover);
    border-radius: 50%;
    background: var(--surface);
    color: var(--accent);
  }
  .node:not(.pressed) .character-button:focus-visible .portrait { outline: 2px solid var(--accent); outline-offset: 3px; }
  .node.selected .portrait { border-color: var(--accent); box-shadow: 0 0 0 2px var(--accent); }
  .portrait img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  .connection-port {
    position: absolute;
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    padding: 0;
    transform: translate(-50%, -50%);
    border: 0;
    border-radius: 50%;
    color: var(--accent);
    background: transparent;
    touch-action: none;
    pointer-events: auto;
    cursor: crosshair;
  }
  .connection-port::before {
    content: '';
    width: 9px;
    height: 9px;
    opacity: 0;
    border: 1px solid var(--accent);
    border-radius: 50%;
    background: var(--surface);
  }
  .node:hover .connection-port::before { opacity: 1; }
  .connection-port:is(:hover:enabled, :focus-visible, .connecting, [aria-pressed='true'])::before { background: var(--accent); }
  .connection-port:disabled { cursor: default; }
  .connection-port > :global(.button-ripple) { display: none; }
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
</style>
