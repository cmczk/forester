<script lang="ts" generics="Value extends string | number">
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import PopupMenu from './PopupMenu.svelte';

  let { id, label, placeholder, items, value, disabled = false, fullWidth = false, alignRight = false, searchLabel, onChoose }: {
    id: string;
    label: string;
    placeholder: string;
    items: readonly { value: Value; label: string; lang?: string }[];
    value?: Value;
    disabled?: boolean;
    fullWidth?: boolean;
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

<button type="button" class:full-width={fullWidth} {id} bind:this={trigger} {disabled}
  aria-label={displayLabel === label ? label : `${label} — ${displayLabel}`}
  aria-haspopup={searchLabel ? 'dialog' : 'menu'} aria-expanded={!!origin && !disabled}
  aria-controls={origin && !disabled ? menuID : undefined}
  onclick={() => origin ? dismiss(true) : openMenu()} onkeydown={handleKey}>
  <span lang={selectedItem?.lang}>{displayLabel}</span>
  <ChevronDown class="caret" size={14} aria-hidden="true" />
</button>

{#if origin && !disabled}
  <PopupMenu id={menuID} {label} {items} {origin} anchor={trigger} {alignRight} width={fullWidth ? origin.width : undefined} selected={value}
    {searchLabel} onChoose={choose} onDismiss={dismiss} />
{/if}

<style>
  button {
    display: inline-flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-width: 0;
    min-height: var(--control-height);
    padding: 6px 10px;
    border: 1px solid var(--border);
    color: inherit;
    background: var(--surface);
    text-align: left;
    font-size: .875rem;
  }
  button:hover:enabled, button[aria-expanded='true'] {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  button[aria-expanded='true'] :global(.caret) { transform: rotate(180deg); }
  .full-width { width: 100%; background: var(--inset); }
</style>
