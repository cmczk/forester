<script module lang="ts">
  import type { UploadedEntityImage } from '../bindings/changeme/internal/desktop';

  export const imageFormSection = 'image';
  export type EntityImageEntry = { id: string; preview?: string };
  export type EntityImageUpload = UploadedEntityImage & { primaryPreview?: string };
  export type ImageTarget = 'primary' | 'gallery';
</script>

<script lang="ts">
  import type User from '@lucide/svelte/icons/user';
  import ChevronLeft from '@lucide/svelte/icons/chevron-left';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import Expand from '@lucide/svelte/icons/expand';
  import ImageIcon from '@lucide/svelte/icons/image';
  import ImagePlus from '@lucide/svelte/icons/image-plus';
  import X from '@lucide/svelte/icons/x';
  import { onDestroy, tick } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import { ProjectService } from '../bindings/changeme/internal/desktop';
  import { m } from './paraglide/messages.js';
  import EntityImageCrop from './EntityImageCrop.svelte';
  import ImageViewer from './ImageViewer.svelte';

  let { icon: Icon, title, path, primary, images, disabled = false, loading = $bindable(false), onUpload, onRemove }: {
    icon: typeof User;
    title: string;
    path: string;
    primary?: EntityImageEntry;
    images: readonly EntityImageEntry[];
    disabled?: boolean;
    loading?: boolean;
    onUpload?: (uploads: readonly EntityImageUpload[], target: ImageTarget) => void;
    onRemove?: (id: string, target: ImageTarget) => void;
  } = $props();

  const instanceID = $props.id();
  const galleryHeadingID = `${instanceID}-gallery-title`;
  const deleteDialogID = `${instanceID}-delete-image`;
  const maxImageBytes = 20 * 1024 * 1024;
  const savedPreviews = new SvelteMap<string, string>();
  const savedPrimaryPreviews = new SvelteMap<string, string>();
  const requestedPreviews = new Set<string>();
  let selectedID = $state('');
  const selectedIndex = $derived(Math.max(0, images.findIndex(({ id }) => id === selectedID)));
  const selected = $derived(images[selectedIndex]);
  const displayedImage = $derived(selected && previewOf(selected));
  const primaryImage = $derived(primary && (savedPrimaryPreviews.get(primary.id) ?? primary.preview));
  const imageLabel = $derived(title.trim() ? m.entity_image_alt({ title }) : m.entity_image());
  let uploadErrors = $state<string[]>([]);
  let uploadTarget: ImageTarget = 'primary';
  let removal: { id: string; target: ImageTarget } | undefined;
  let fileInput = $state<HTMLInputElement>();
  let deleteDialog = $state<HTMLDialogElement>();
  let viewer: ReturnType<typeof ImageViewer>;
  let cropDialog = $state<ReturnType<typeof EntityImageCrop>>();
  let thumbnailList = $state<HTMLDivElement>();
  let addPrimaryButton = $state<HTMLButtonElement>();
  let addGalleryButton = $state<HTMLButtonElement>();
  let mounted = true;
  onDestroy(() => { mounted = false; });

  $effect(() => {
    if (primary) loadPreview(primary, true);
    if (selected) loadPreview(selected);
    if (!selected || !thumbnailList) return;
    const list = thumbnailList;
    void tick().then(() => {
      const current = list.querySelector<HTMLButtonElement>('[aria-pressed="true"]');
      if (!current) return;
      const start = current.offsetLeft;
      const end = start + current.offsetWidth;
      if (start < list.scrollLeft) list.scrollLeft = start;
      else if (end > list.scrollLeft + list.clientWidth) list.scrollLeft = end - list.clientWidth;
    });
  });

  function previewOf(image: EntityImageEntry) {
    return savedPreviews.get(image.id) ?? image.preview;
  }

  function loadPreview(image: EntityImageEntry, forPrimary = false) {
    const { id, preview } = image;
    const requestID = forPrimary ? `primary:${id}` : id;
    if (preview || requestedPreviews.has(requestID)) return;
    requestedPreviews.add(requestID);
    const cache = forPrimary ? savedPrimaryPreviews : savedPreviews;
    const request = forPrimary ? ProjectService.EntityPrimaryImagePreview(path, id) : ProjectService.EntityImagePreview(path, id);
    void request.then((url) => {
      if (mounted) cache.set(id, url);
    }).catch(() => {
      if (mounted) cache.set(id, '');
    });
  }

  function observeThumbnail(node: HTMLElement, image: EntityImageEntry) {
    if (image.preview || requestedPreviews.has(image.id)) return;
    const observer = new IntersectionObserver((entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return;
      observer.disconnect();
      loadPreview(image);
    });
    observer.observe(node);
    return { destroy: () => observer.disconnect() };
  }

  function step(direction: -1 | 1) {
    const image = images[(selectedIndex + direction + images.length) % images.length];
    selectedID = image.id;
    return image;
  }

  function chooseFile(target: ImageTarget, multiple = true) {
    if (!fileInput) return;
    uploadTarget = target;
    fileInput.multiple = multiple;
    fileInput.click();
  }

  function readImageFile(file: File) {
    if (file.size > maxImageBytes) throw new Error(m.native_image_file_too_large());
    const reader = new FileReader();
    return new Promise<string>((resolve, reject) => {
      reader.onload = () => resolve(String(reader.result).split(',', 2)[1] ?? '');
      reader.onerror = reject;
      reader.onabort = reject;
      reader.readAsDataURL(file);
    });
  }

  async function importImages(event: Event & { currentTarget: HTMLInputElement }) {
    const input = event.currentTarget;
    const files = Array.from(input.files ?? []).slice(0, input.multiple ? undefined : 1);
    input.value = '';
    if (!files.length || !onUpload || disabled || loading) return;
    const target = uploadTarget;
    const uploaded: EntityImageUpload[] = [];
    const failures: string[] = [];
    let committed = false;
    uploadErrors = [];
    loading = true;
    try {
      for (const file of files) {
        if (!mounted || disabled) return;
        try {
          const original = await readImageFile(file);
          if (!mounted || disabled) return;
          uploaded.push(await ProjectService.PrepareEntityImage(path, original));
        } catch (error) {
          const reason = error instanceof Error ? error.message : m.native_image_read_failed();
          failures.push(`${file.name} (${reason})`);
          continue;
        }
        if (target === 'primary' && uploaded.length === 1) {
          if (!mounted || disabled) return;
          const crop = await cropDialog?.choose(file);
          if (!crop || !mounted || disabled) return;
          try {
            await ProjectService.SetEntityImagePrimaryPreview(path, uploaded[0].id, crop.split(',', 2)[1] ?? '');
            uploaded[0].primaryPreview = crop;
          } catch (error) {
            const reason = error instanceof Error ? error.message : m.native_image_read_failed();
            if (mounted) uploadErrors = [...failures, `${file.name} (${reason})`];
            return;
          }
        }
      }
      if (!mounted || disabled) return;
      uploadErrors = failures;
      const current = target === 'primary' ? uploaded[0] : uploaded.at(-1);
      if (current) {
        onUpload(uploaded, target);
        selectedID = current.id;
        committed = true;
      }
    } finally {
      if (mounted) loading = false;
      if (!committed && uploaded.length) {
        await ProjectService.DiscardEntityImages(path, uploaded.map(({ id }) => id)).catch(console.warn);
      }
    }
  }

  function showDeleteDialog(event: MouseEvent & { currentTarget: HTMLButtonElement }, id: string, target: ImageTarget) {
    removal = { id, target };
    event.currentTarget.focus({ preventScroll: true });
    deleteDialog?.showModal();
  }

  async function deleteImage() {
    if (!deleteDialog?.open || !removal || disabled || loading) return;
    const { id, target } = removal;
    deleteDialog.close();
    uploadErrors = [];
    if (target === 'gallery') selectedID = (images[selectedIndex + 1] ?? images[selectedIndex - 1])?.id ?? '';
    onRemove?.(id, target);
    await tick();
    const focusTarget = target === 'primary' ? addPrimaryButton
      : thumbnailList?.querySelector<HTMLButtonElement>('[aria-pressed="true"]') ?? addGalleryButton ?? addPrimaryButton;
    focusTarget?.focus({ preventScroll: true });
  }

  function showImage(image: EntityImageEntry) {
    void viewer.show(title.trim() || m.entity_image(), imageLabel, () => ProjectService.EntityImageOriginal(path, image.id));
  }
</script>

{#if onUpload}
  <input type="file" accept=".jpg,.jpeg,.png,.gif,.webp,image/jpeg,image/png,image/gif,image/webp" hidden
    bind:this={fileInput} onchange={importImages} disabled={disabled || loading} />
{/if}

{#if primary || onUpload}
  <div class="item-image image-control">
    <div class="image-card primary-image" aria-busy={loading || (!!primary && primaryImage === undefined)}>
      {#if primary}
        {@const primaryID = primary.id}
        {#if primaryImage}
          <img src={primaryImage} alt={imageLabel} draggable="false" onerror={() => { savedPrimaryPreviews.set(primaryID, ''); }} />
        {:else}
          <div class="image-placeholder"><ImageIcon size={48} strokeWidth={1.5} aria-hidden="true" /></div>
        {/if}
        {#if onUpload}
          <button class="replace-image" type="button" disabled={disabled || loading} onclick={() => chooseFile('primary', false)}>
            <span>{m.replace_entity_image()}</span>
          </button>
        {/if}
        {#if onRemove}
          <button class="remove-image" type="button" aria-label={m.remove_entity_image()} title={m.remove_entity_image()}
            aria-haspopup="dialog" aria-controls={deleteDialogID} disabled={disabled || loading}
            onclick={(event) => showDeleteDialog(event, primaryID, 'primary')}>
            <X size={18} aria-hidden="true" />
          </button>
        {/if}
      {:else}
        <button class="add-image image-placeholder" type="button" bind:this={addPrimaryButton} disabled={disabled || loading}
          onclick={() => chooseFile('primary')} data-ripple>
          <Icon size={48} strokeWidth={1.5} aria-hidden="true" />
          <span>{m.add_entity_image()}</span>
        </button>
      {/if}
    </div>
  </div>
{/if}

{#if selected || (primary && onUpload)}
  <details class="item-gallery entity-section image-gallery" aria-labelledby={galleryHeadingID} open>
    <summary data-ripple>
      <h2 id={galleryHeadingID}>{m.form_images()}<ChevronRight class="section-caret" size={18} aria-hidden="true" /></h2>
    </summary>
    <div class="image-gallery-content">
      {#if selected}
        {@const activeImage = selected}
        <div class="image-card gallery-preview" aria-busy={loading || displayedImage === undefined}>
          {#if displayedImage}
            <button class="expand-image" type="button" aria-haspopup="dialog" aria-label={m.show_entity_image()}
              title={m.show_entity_image()} onclick={() => showImage(activeImage)}>
              <img src={displayedImage} alt={imageLabel} draggable="false" onerror={() => { savedPreviews.set(activeImage.id, ''); }} />
              <span class="expand-cue"><Expand size={24} aria-hidden="true" /></span>
            </button>
          {:else}
            <div class="image-placeholder"><ImageIcon size={48} strokeWidth={1.5} aria-hidden="true" /></div>
          {/if}
          {#if onRemove}
            <button class="remove-image" type="button" aria-label={m.remove_entity_image()} title={m.remove_entity_image()}
              aria-haspopup="dialog" aria-controls={deleteDialogID} disabled={disabled || loading}
              onclick={(event) => showDeleteDialog(event, activeImage.id, 'gallery')}>
              <X size={18} aria-hidden="true" />
            </button>
          {/if}
          <button class="image-arrow previous-image" type="button" disabled={images.length < 2}
            aria-label={m.previous_entity_image()} title={m.previous_entity_image()} onclick={() => step(-1)}>
            <ChevronLeft size={20} aria-hidden="true" />
          </button>
          <button class="image-arrow next-image" type="button" disabled={images.length < 2}
            aria-label={m.next_entity_image()} title={m.next_entity_image()} onclick={() => step(1)}>
            <ChevronRight size={20} aria-hidden="true" />
          </button>
        </div>
      {/if}
      <div class="image-strip">
        {#if selected}
          <div class="image-thumbnails" bind:this={thumbnailList}>
            {#each images as image, index (image.id)}
              {@const label = m.entity_image_number({ number: index + 1 })}
              {@const thumbnail = previewOf(image)}
              <button type="button" class="image-thumbnail" aria-label={label} title={label}
                aria-pressed={image.id === selected.id} onclick={() => { selectedID = image.id; }}
                use:observeThumbnail={image}>
                {#if thumbnail}
                  <img src={thumbnail} alt="" draggable="false" />
                {:else}
                  <ImageIcon size={20} aria-hidden="true" />
                {/if}
              </button>
            {/each}
          </div>
        {/if}
        {#if onUpload}
          <button class="secondary add-more-image" type="button" bind:this={addGalleryButton}
            aria-label={m.add_another_entity_image()} title={m.add_another_entity_image()}
            disabled={disabled || loading} onclick={() => chooseFile('gallery')}>
            <ImagePlus size={24} aria-hidden="true" />
          </button>
        {/if}
      </div>
    </div>
  </details>
{/if}

{#if uploadErrors.length}
  <div class="item-gallery image-feedback" role="alert">
    {#each uploadErrors as error}
      <p>{m.entity_image_import_failed({ error })}</p>
    {/each}
  </div>
{:else if primaryImage === '' || displayedImage === ''}
  <p class="item-gallery image-feedback" role="status">{m.entity_image_load_failed()}</p>
{/if}

<ImageViewer bind:this={viewer} expanded closeLabel={m.close_entity_image()} loadingLabel={m.entity_image_loading()}
  errorLabel={m.entity_image_load_failed()} onStep={images.length > 1 ? (direction) => showImage(step(direction)) : undefined} />

{#if onUpload}
  <EntityImageCrop bind:this={cropDialog} />
{/if}

{#if onRemove && (primary || selected)}
  <dialog id={deleteDialogID} bind:this={deleteDialog} aria-labelledby={`${deleteDialogID}-title`}
    aria-describedby={`${deleteDialogID}-description`}>
    <h2 id={`${deleteDialogID}-title`}>{m.delete_entity_image_confirm()}</h2>
    <p id={`${deleteDialogID}-description`}>{m.delete_entity_image_description()}</p>
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => deleteDialog?.close()}>{m.cancel()}</button>
      <button class="danger" type="button" disabled={disabled || loading} onclick={deleteImage}>{m.delete()}</button>
    </div>
  </dialog>
{/if}

<style>
  .image-control { min-width: 0; }
  .image-gallery-content {
    --thumbnail-size: clamp(3rem, 9cqw, 4rem);
    display: grid;
    gap: 8px;
    padding: 0 var(--section-padding) var(--section-padding);
  }
  .image-strip { display: flex; align-items: flex-start; gap: 8px; min-width: 0; }
  .image-thumbnails {
    position: relative;
    display: flex;
    gap: 8px;
    min-width: 0;
    overflow-x: auto;
    overscroll-behavior-x: contain;
  }
  .image-thumbnail, .add-more-image {
    display: grid;
    place-items: center;
    width: var(--thumbnail-size);
    height: var(--thumbnail-size);
    flex: none;
    padding: 0;
  }
  .image-thumbnail {
    position: relative;
    overflow: hidden;
    border: 2px solid var(--border);
    color: var(--muted);
    background: var(--inset);
  }
  .image-thumbnail:hover { border-color: var(--border-hover); }
  .image-thumbnail[aria-pressed="true"] { border-color: var(--accent); }
  .image-thumbnail:focus-visible { outline-offset: -2px; }
  .image-thumbnail img { object-fit: cover; }
  .add-more-image { color: var(--accent); min-height: 0; }
  .image-card {
    position: relative;
    aspect-ratio: 1;
    border: 1px solid var(--border);
    background: var(--inset);
  }
  .gallery-preview { width: 100%; aspect-ratio: 16 / 9; min-height: 12rem; max-height: 28rem; overflow: clip; }
  img, .image-placeholder, .replace-image, .expand-image, .expand-cue {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  img { object-fit: contain; }
  .expand-image { padding: 0; border: 0; background: transparent; cursor: zoom-in; }
  .expand-cue {
    display: grid;
    place-items: center;
    color: #fff;
    background: #080d0a55;
    opacity: 0;
  }
  .expand-image:is(:hover, :focus-visible) .expand-cue { opacity: 1; }
  .image-placeholder {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 12px;
    padding: 14px;
    border: 0;
    color: var(--accent);
    background: var(--surface);
    font-size: .875rem;
    font-weight: 620;
    text-align: center;
  }
  .add-image, .replace-image { text-transform: uppercase; }
  .image-card:has(.add-image:hover:enabled, .add-image:focus-visible) { border-color: var(--border-hover); }
  .add-image:hover:enabled, .add-image:focus-visible { background: var(--surface-hover); }
  .image-card button:focus-visible { outline-offset: -2px; }
  .gallery-preview:has(> .expand-image:focus-visible) { outline: 2px solid var(--accent); }
  .gallery-preview > .expand-image:focus-visible { outline: none; }
  .replace-image {
    display: grid;
    place-items: center;
    padding: 12px;
    border: 0;
    color: #fff;
    background: #080d0a73;
    font-size: .875rem;
    font-weight: 620;
    text-align: center;
    text-shadow: 0 1px 3px #000b;
  }
  .remove-image, .image-arrow {
    position: absolute;
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    padding: 0;
    border: 1px solid var(--border);
    color: inherit;
    background: var(--surface);
  }
  .remove-image { inset-block-start: 6px; inset-inline-end: 6px; }
  .image-arrow { inset-block-start: 50%; transform: translateY(-50%); }
  .previous-image { inset-inline-start: 6px; }
  .next-image { inset-inline-end: 6px; }
  :is(.remove-image, .image-arrow):is(:hover:enabled, :focus-visible) {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  .image-feedback { margin: 0; color: var(--muted); font-size: .875rem; overflow-wrap: anywhere; }
  .image-feedback p { margin: 0; }
  .image-feedback p + p { margin-top: 4px; }
  [role="alert"] { color: #f5b8af; }

  @media (hover: hover) and (pointer: fine) {
    .image-card:not(:hover, :has(:focus-visible)) :is(.replace-image, .remove-image) { opacity: 0; }
  }
</style>
