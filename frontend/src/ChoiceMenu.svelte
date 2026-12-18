<script lang="ts" generics="Value extends string | number">
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import PopupMenu from './PopupMenu.svelte';

  let { id, label, placeholder, items, value, disabled = false, floatingLabel = true, fullWidth = false, wide = false,
    alignRight = false, searchLabel, onChoose }: {
    id: string;
    label: string;
    placeholder: string;
    items: readonly { value: Value; label: string; lang?: string }[];
    value?: Value;
    disabled?: boolean;
    floatingLabel?: boolean;
    fullWidth?: boolean;
    wide?: boolean;
    alignRight?: boolean;
    searchLabel?: string;
    onChoose: (value: Value) => void;
  } = $props();

  let trigger = $state<HTMLButtonElement>();
  let origin = $state<{ x: number; y: number; width: number }>();
  const menuID = $derived(`${id}-menu`);
  const selectedItem = $derived(items.find((item) => item.value === value));
  const displayLabel = $derived(selectedItem?.label ?? placeholder);

  export function focus() {
    trigger?.focus({ preventScroll: true });
  }

  function openMenu() {
    if (!trigger) return;
    const bounds = trigger.getBoundingClientRect();
    origin = { x: bounds.left, y: bounds.bottom + 4, width: bounds.width };
  }

  function dismiss(restoreFocus: boolean) {
    origin = undefined;
    if (restoreFocus) focus();
  }

  function choose(value: Value) {
    dismiss(true);
    onChoose(value);
  }

  function handleKey(event: KeyboardEvent) {
    if (origin || (event.key !== 'ArrowDown' && event.key !== 'ArrowUp')) return;
    event.preventDefault();
    openMenu();
  }
</script>

<button type="button" class:floating-field={floatingLabel} class:floating-control={floatingLabel}
  class:plain={!floatingLabel} class:has-value={selectedItem !== undefined} data-label={floatingLabel ? label : undefined}
  class:full-width={fullWidth} class:wide {id} bind:this={trigger} {disabled}
  aria-label={displayLabel === label ? label : `${label} — ${displayLabel}`}
  aria-haspopup={searchLabel ? 'dialog' : 'menu'} aria-expanded={!!origin && !disabled}
  aria-controls={origin && !disabled ? menuID : undefined}
  onclick={() => origin ? dismiss(true) : openMenu()} onkeydown={handleKey}>
  <span class="choice-value" class:duplicate-label={floatingLabel && !selectedItem && displayLabel === label}
    lang={selectedItem?.lang}>{displayLabel}</span>
  {#if floatingLabel}<span class="floating-label" aria-hidden="true">{label}</span>{/if}
  <ChevronDown class="caret" size={14} aria-hidden="true" />
</button>

{#if origin && !disabled}
  <PopupMenu id={menuID} {label} {items} {origin} anchor={trigger} {alignRight} width={fullWidth || wide ? origin.width : undefined} selected={value}
    {searchLabel} onChoose={choose} onDismiss={dismiss} />
{/if}

<style>
  button {
    display: inline-grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 8px;
    width: auto;
    max-width: 100%;
    background: var(--surface);
    text-align: left;
    font-size: .875rem;
  }
  .plain {
    --floating-control-content-offset: 0px;
    min-width: 0;
    min-height: var(--control-height);
    padding: 6px 10px;
    border: 1px solid var(--border);
    color: inherit;
  }
  button:hover:enabled, button[aria-expanded='true'] {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  button :global(.caret) {
    grid-area: 1 / 2;
    transform: translateY(var(--floating-control-content-offset)) rotate(var(--caret-rotation, 0deg));
  }
  button[aria-expanded='true'] :global(.caret) { --caret-rotation: 180deg; }
  .floating-label {
    position: relative;
    inset: auto;
    inset-block-start: calc(-1px - var(--floating-control-padding-start));
    grid-area: 1 / 1;
    align-self: start;
  }
  /* Size the trigger for the label in its resting state. */
  .floating-control::before {
    content: attr(data-label);
    grid-area: 1 / 1;
    visibility: hidden;
    font-weight: 650;
    white-space: nowrap;
  }
  .choice-value { grid-area: 1 / 1; min-width: 0; overflow-wrap: anywhere; }
  .duplicate-label { visibility: hidden; }
  .floating-control:not(.has-value, :focus, [aria-expanded='true']) .choice-value { opacity: 0; }
  @media (prefers-reduced-motion: no-preference) {
    .choice-value { transition: opacity 160ms ease; }
  }
  .wide { width: clamp(12rem, 45%, 16rem); }
  .full-width { width: 100%; background: var(--inset); }
</style>
