<script lang="ts">
  import ChevronLeft from '@lucide/svelte/icons/chevron-left';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import X from '@lucide/svelte/icons/x';
  import { m } from './paraglide/messages.js';

  let { closeLabel, loadingLabel, errorLabel, expanded = false, onStep }: {
    closeLabel: string;
    loadingLabel: string;
    errorLabel: string;
    expanded?: boolean;
    onStep?: (direction: -1 | 1) => void;
  } = $props();

  const instanceID = $props.id();
  const headingID = `${instanceID}-viewer-title`;
  let dialog: HTMLDialogElement;
  let image = $state.raw<{ title: string; alt: string; source?: string; error?: string }>();

  export async function show(title: string, alt: string, load: () => Promise<string>) {
    const target = dialog;
    const request = { title, alt };
    image = request;
    if (!target.open) target.showModal();
    try {
      const source = await load();
      if (target.isConnected && target.open && image === request) image = { ...request, source };
    } catch (error) {
      if (target.isConnected && target.open && image === request) {
        image = { ...request, error: error instanceof Error ? error.message : String(error) };
      }
    }
  }

  function navigate(event: KeyboardEvent) {
    if (!onStep || event.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
    event.preventDefault();
    onStep(event.key === 'ArrowLeft' ? -1 : 1);
  }
</script>

<dialog class="cover-dialog" class:expanded bind:this={dialog} aria-labelledby={headingID} onkeydown={navigate}
  aria-keyshortcuts={onStep ? 'ArrowLeft ArrowRight' : undefined}
  onclose={() => { if (!dialog.open) image = undefined; }}>
  <div class="cover-dialog-heading">
    <h2 id={headingID}>{image?.title}</h2>
    <button class="icon-button" type="button" aria-label={closeLabel} onclick={() => dialog.close()}>
      <X size={20} aria-hidden="true" />
    </button>
  </div>
  {#if image?.source}
    <img src={image.source} alt={image.alt} draggable="false"
      onerror={() => { if (image) image = { title: image.title, alt: image.alt, error: errorLabel }; }} />
  {:else if image?.error}
    <p class="error" role="alert">{image.error}</p>
  {:else if image}
    <p class="empty" role="status">{loadingLabel}</p>
  {/if}
  {#if onStep}
    <button class="viewer-arrow previous" type="button" aria-label={m.previous_entity_image()}
      title={m.previous_entity_image()} onclick={() => onStep?.(-1)}>
      <ChevronLeft size={24} aria-hidden="true" />
    </button>
    <button class="viewer-arrow next" type="button" aria-label={m.next_entity_image()}
      title={m.next_entity_image()} onclick={() => onStep?.(1)}>
      <ChevronRight size={24} aria-hidden="true" />
    </button>
  {/if}
</dialog>

<style>
  .expanded[open] {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    margin: 0;
  }
  .expanded img {
    width: 100%;
    height: 100%;
    max-height: none;
  }
  .viewer-arrow {
    position: absolute;
    inset-block-start: 50%;
    transform: translateY(-50%);
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    padding: 0;
    border: 1px solid var(--border);
    color: inherit;
    background: var(--surface);
  }
  .viewer-arrow:is(:hover, :focus-visible) {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  .previous { inset-inline-start: 12px; }
  .next { inset-inline-end: 12px; }
</style>
