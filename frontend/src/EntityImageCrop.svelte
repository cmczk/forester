<script lang="ts">
  import { onDestroy } from 'svelte';
  import { m } from './paraglide/messages.js';

  type Crop = { x: number; y: number; size: number };
  type Dimensions = { width: number; height: number };
  type Handle = { name: string; x: -1 | 0 | 1; y: -1 | 0 | 1 };
  const handles: readonly Handle[] = [
    { name: 'nw', x: -1, y: -1 }, { name: 'n', x: 0, y: -1 }, { name: 'ne', x: 1, y: -1 },
    { name: 'w', x: -1, y: 0 }, { name: 'e', x: 1, y: 0 },
    { name: 'sw', x: -1, y: 1 }, { name: 's', x: 0, y: 1 }, { name: 'se', x: 1, y: 1 },
  ];
  const previewSide = 480;
  const instanceID = $props.id();
  const titleID = `${instanceID}-crop-title`;
  const helpID = `${instanceID}-crop-help`;

  let dialog: HTMLDialogElement;
  let stage = $state<HTMLDivElement>();
  let image = $state<HTMLImageElement>();
  let moveButton = $state<HTMLButtonElement>();
  let request = $state.raw<{ url: string; resolve: (result?: string) => void }>();
  let dimensions = $state.raw<Dimensions>();
  let crop = $state.raw<Crop>();
  let failed = $state(false);
  let drag: { pointerID: number; x: number; y: number; crop: Crop; scaleX: number; scaleY: number; handle?: Handle } | undefined;

  export function choose(file: File): Promise<string | undefined> {
    return new Promise((resolve) => {
      request = { url: URL.createObjectURL(file), resolve };
      dimensions = undefined;
      crop = undefined;
      failed = false;
      dialog.showModal();
    });
  }

  function finish(result?: string) {
    const active = request;
    if (!active) return;
    request = undefined;
    drag = undefined;
    if (dialog?.open) dialog.close();
    URL.revokeObjectURL(active.url);
    active.resolve(result);
  }

  onDestroy(() => finish());

  function imageLoaded() {
    if (!image) return;
    const { naturalWidth: width, naturalHeight: height } = image;
    if (!width || !height) {
      failed = true;
      return;
    }
    dimensions = { width, height };
    const size = Math.min(width, height);
    crop = { x: (width - size) / 2, y: (height - size) / 2, size };
  }

  function clamp(value: number, min: number, max: number) {
    return Math.max(min, Math.min(value, max));
  }

  function positionCrop(area: Crop, bounds: Dimensions): Crop {
    return {
      ...area,
      x: clamp(area.x, 0, bounds.width - area.size),
      y: clamp(area.y, 0, bounds.height - area.size),
    };
  }

  function sizeCrop(area: Crop, bounds: Dimensions, handle: Handle, dx: number, dy: number): Crop {
    const { x, y, size } = area;
    const horizontal = handle.x * dx;
    const vertical = handle.y * dy;
    const delta = handle.x && handle.y ? (horizontal + vertical) / 2 : horizontal + vertical;
    const roomX = handle.x < 0 ? x + size : handle.x > 0 ? bounds.width - x : bounds.width;
    const roomY = handle.y < 0 ? y + size : handle.y > 0 ? bounds.height - y : bounds.height;
    const max = Math.min(roomX, roomY);
    const adjusted = clamp(size + delta, Math.min(16, max), max);
    return positionCrop({
      x: x + (size - adjusted) * (1 - handle.x) / 2,
      y: y + (size - adjusted) * (1 - handle.y) / 2,
      size: adjusted,
    }, bounds);
  }

  function startDrag(event: PointerEvent & { currentTarget: HTMLDivElement }) {
    if (!crop || !dimensions || !stage || drag || event.button !== 0) return;
    const bounds = stage.getBoundingClientRect();
    if (!bounds.width || !bounds.height) return;
    const name = event.target instanceof HTMLElement ? event.target.dataset.handle : undefined;
    drag = {
      pointerID: event.pointerId,
      x: event.clientX,
      y: event.clientY,
      crop,
      scaleX: dimensions.width / bounds.width,
      scaleY: dimensions.height / bounds.height,
      handle: handles.find((handle) => handle.name === name),
    };
    event.preventDefault();
    moveButton?.focus({ preventScroll: true });
    event.currentTarget.setPointerCapture(event.pointerId);
  }

  function moveDrag(event: PointerEvent) {
    if (!drag || !dimensions || drag.pointerID !== event.pointerId) return;
    const dx = (event.clientX - drag.x) * drag.scaleX;
    const dy = (event.clientY - drag.y) * drag.scaleY;
    const start = drag.crop;
    crop = drag.handle ? sizeCrop(start, dimensions, drag.handle, dx, dy)
      : positionCrop({ ...start, x: start.x + dx, y: start.y + dy }, dimensions);
  }

  function endDrag(event: PointerEvent) {
    if (drag?.pointerID === event.pointerId) drag = undefined;
  }

  function adjustCrop(event: KeyboardEvent) {
    if (!crop || !dimensions || event.isComposing || event.altKey || event.ctrlKey || event.metaKey) return;
    const max = Math.min(dimensions.width, dimensions.height);
    const step = Math.max(1, max * (event.shiftKey ? 0.05 : 0.01));
    const { x, y, size } = crop;
    switch (event.key) {
      case 'ArrowLeft': crop = positionCrop({ x: x - step, y, size }, dimensions); break;
      case 'ArrowRight': crop = positionCrop({ x: x + step, y, size }, dimensions); break;
      case 'ArrowUp': crop = positionCrop({ x, y: y - step, size }, dimensions); break;
      case 'ArrowDown': crop = positionCrop({ x, y: y + step, size }, dimensions); break;
      case '+':
      case '=':
      case '-': {
        const adjusted = clamp(size + (event.key === '-' ? -step : step), Math.min(16, max), max);
        const offset = (size - adjusted) / 2;
        crop = positionCrop({ x: x + offset, y: y + offset, size: adjusted }, dimensions);
        break;
      }
      default: return;
    }
    event.preventDefault();
  }

  function applyCrop() {
    if (!crop || !image?.complete || failed) return;
    try {
      const { x, y, size } = crop;
      const side = Math.max(1, Math.min(previewSide, Math.round(size)));
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = side;
      const context = canvas.getContext('2d');
      if (!context) throw new Error();
      context.imageSmoothingQuality = 'high';
      context.drawImage(image, x, y, size, size, 0, 0, side, side);
      finish(canvas.toDataURL('image/png'));
    } catch {
      failed = true;
    }
  }
</script>

<dialog class="image-crop-dialog" bind:this={dialog} aria-labelledby={titleID}
  onclose={() => { if (!dialog.open) finish(); }}>
  <h2 id={titleID}>{m.entity_image_crop_title()}</h2>
  {#if request}
    {@const width = dimensions?.width ?? 1}
    {@const height = dimensions?.height ?? 1}
    <div class="crop-stage" bind:this={stage} hidden={failed}
      style:--image-ratio={width / height}
      style:--crop-left={`${(crop?.x ?? 0) / width * 100}%`}
      style:--crop-top={`${(crop?.y ?? 0) / height * 100}%`}
      style:--crop-width={`${(crop?.size ?? 0) / width * 100}%`}
      style:--crop-height={`${(crop?.size ?? 0) / height * 100}%`}>
      <div class="crop-background">
        <img src={request.url} alt={m.entity_image()} draggable="false" bind:this={image}
          onload={imageLoaded} onerror={() => { failed = true; }} />
        {#if crop}<div class="crop-shade" aria-hidden="true"></div>{/if}
      </div>
      {#if crop}
        <div class="crop-selection" role="presentation" onpointerdown={startDrag} onpointermove={moveDrag}
          onpointerup={endDrag} onpointercancel={endDrag} onlostpointercapture={endDrag}>
          <button type="button" class="crop-move" bind:this={moveButton} aria-label={m.entity_image_crop_area()}
            aria-describedby={helpID} onkeydown={adjustCrop}></button>
          {#each handles as { name, x, y } (name)}
            <span class={`crop-handle ${name}`} data-handle={name} aria-hidden="true"
              style:left={`${(x + 1) * 50}%`} style:top={`${(y + 1) * 50}%`}></span>
          {/each}
        </div>
      {/if}
    </div>
    {#if failed}
      <p class="error" role="alert">{m.entity_image_load_failed()}</p>
    {:else if crop}
      <p class="crop-help" id={helpID}>{m.entity_image_crop_controls()}</p>
    {:else}
      <p class="empty" role="status">{m.entity_image_loading()}</p>
    {/if}
  {/if}
  <div class="dialog-actions">
    <button class="secondary" type="button" onclick={() => finish()}>{m.cancel()}</button>
    <button class="primary" type="button" disabled={!crop || failed} onclick={applyCrop}>{m.apply()}</button>
  </div>
</dialog>

<style>
  .image-crop-dialog { width: min(760px, calc(100% - 32px)); }
  .crop-stage {
    position: relative;
    width: min(100%, calc(min(52dvh, 27rem) * var(--image-ratio)));
    aspect-ratio: var(--image-ratio);
    margin-inline: auto;
  }
  .crop-background, .crop-move, img { position: absolute; inset: 0; width: 100%; height: 100%; }
  .crop-background { overflow: hidden; background: var(--inset); }
  img { object-fit: contain; }
  .crop-shade, .crop-selection {
    position: absolute;
    left: var(--crop-left);
    top: var(--crop-top);
    width: var(--crop-width);
    height: var(--crop-height);
  }
  .crop-shade { box-shadow: 0 0 0 100vmax #0009; }
  .crop-selection { touch-action: none; }
  .crop-move {
    padding: 0;
    border: 1px solid #fff;
    background: transparent;
    cursor: move;
  }
  .crop-move:focus-visible { outline-offset: -3px; }
  .crop-handle {
    position: absolute;
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    transform: translate(-50%, -50%);
  }
  .crop-handle::after {
    content: '';
    width: 8px;
    height: 8px;
    border: 1px solid #141814;
    background: #fff;
  }
  .nw, .se { cursor: nwse-resize; }
  .ne, .sw { cursor: nesw-resize; }
  .n, .s { cursor: ns-resize; }
  .w, .e { cursor: ew-resize; }
  .crop-help { margin: 14px 0 0; color: var(--muted); font-size: .875rem; }
</style>
