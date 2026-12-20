<script lang="ts" generics="Value extends string | number">
  import { m } from './paraglide/messages.js';
  import Check from '@lucide/svelte/icons/check';
  import { onMount, tick } from 'svelte';

  let { id, label, items, origin, anchor, alignRight = false, width, selected, searchLabel, status, emptyLabel = m.no_results(),
    compact = false, swatches = false, onChoose, onDismiss }: {
    id: string;
    label: string;
    items: readonly { value: Value; label: string; lang?: string; title?: string; destructive?: boolean; icon?: typeof Check;
      separatorBefore?: boolean; opensDialog?: boolean; shortcut?: string; checked?: boolean; color?: string }[];
    origin: { x: number; y: number };
    anchor?: HTMLElement;
    alignRight?: boolean;
    width?: number;
    selected?: Value;
    searchLabel?: string;
    status?: string;
    emptyLabel?: string;
    compact?: boolean;
    swatches?: boolean;
    onChoose: (value: Value) => void;
    onDismiss: (restoreFocus: boolean) => void;
  } = $props();

  let menu: HTMLDivElement;
  let searchInput = $state<HTMLInputElement>();
  let query = $state('');
  const searchID = $derived(`${id}-search`);
  let searchText = $derived(query.trim().toLocaleLowerCase());
  let filteredItems = $derived(searchText ? items.filter((item) => item.label.toLocaleLowerCase().includes(searchText)) : items);
  let position = $state({ left: 8, top: 8 });
  let positioned = $state(false);

  function positionMenu() {
    const margin = 8;
    const height = menu.offsetHeight;
    const menuWidth = menu.getBoundingClientRect().width;
    const anchorBounds = anchor?.getBoundingClientRect();
    let left = origin.x;
    if (anchorBounds && swatches) left = anchorBounds.left + (anchorBounds.width - menuWidth) / 2;
    else if (anchorBounds && alignRight) left = anchorBounds.right - menuWidth;
    let top = origin.y;
    if (top + height > window.innerHeight - margin && anchorBounds && anchorBounds.top >= height + margin) {
      top = anchorBounds.top - height - 4;
    }
    position = {
      left: Math.max(margin, Math.min(left, window.innerWidth - menuWidth - margin)),
      top: Math.max(margin, Math.min(top, window.innerHeight - height - margin)),
    };
    positioned = true;
  }

  onMount(() => {
    positionMenu();
    const observer = new ResizeObserver(positionMenu);
    observer.observe(menu);
    void tick().then(() => {
      const first = searchInput ?? menu?.querySelector<HTMLButtonElement>('[role="menuitemradio"][aria-checked="true"]') ?? menu?.querySelector('button');
      first?.focus({ preventScroll: true });
      if (compact) first?.scrollIntoView({ block: 'nearest' });
    });
    return () => observer.disconnect();
  });

  function dismissOutside(event: PointerEvent) {
    if (event.target instanceof Node && !menu.contains(event.target) && !anchor?.contains(event.target)) {
      onDismiss(false);
    }
  }

  function navigate(event: KeyboardEvent) {
    if (event.isComposing) return;
    if (event.key === 'Escape' || event.key === 'Tab') {
      if (event.key === 'Escape') event.preventDefault();
      onDismiss(true);
      return;
    }
    const items = Array.from(menu.querySelectorAll('button'));
    if (searchLabel && event.target === searchInput) {
      if (event.key === 'Enter' && searchText && filteredItems[0]) {
        event.preventDefault();
        onChoose(filteredItems[0].value);
        return;
      }
      if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
    }
    const current = items.findIndex((item) => item === document.activeElement);
    if (searchLabel && current === 0 && event.key === 'ArrowUp') {
      event.preventDefault();
      searchInput?.focus();
      return;
    }
    if (items.length === 0) return;
    let next: number;
    const key = swatches ? ({ ArrowRight: 'ArrowDown', ArrowLeft: 'ArrowUp' }[event.key] ?? event.key) : event.key;
    switch (key) {
      case 'ArrowDown': next = (current + 1) % items.length; break;
      case 'ArrowUp': next = (Math.max(0, current) + items.length - 1) % items.length; break;
      case 'Home': next = 0; break;
      case 'End': next = items.length - 1; break;
      default: return;
    }
    event.preventDefault();
    items[next]?.focus({ preventScroll: true });
    if (searchLabel || compact) items[next]?.scrollIntoView({ block: 'nearest' });
  }
</script>

<svelte:window onpointerdown={dismissOutside} onkeydown={navigate} onresize={() => onDismiss(false)}
  onscroll={() => onDismiss(false)} onblur={() => onDismiss(false)} />

<div class="popup-menu" class:searchable={searchLabel} class:compact class:swatches {id} role={searchLabel ? 'dialog' : 'menu'}
  aria-label={label} aria-orientation={swatches ? 'horizontal' : undefined} bind:this={menu}
  style:width={width === undefined ? undefined : `min(${width}px, calc(100vw - 16px))`}
  style:left={`${position.left}px`} style:top={`${position.top}px`} style:visibility={positioned ? 'visible' : 'hidden'}>
  {#if searchLabel}
    <div class="floating-field">
      <input class="floating-control" id={searchID} type="search" placeholder=" " bind:this={searchInput} bind:value={query} />
      <label class="floating-label" for={searchID}>{searchLabel}</label>
    </div>
  {/if}
  <div class="popup-items" role={searchLabel ? 'menu' : undefined} aria-label={searchLabel ? label : undefined}>
    {#each filteredItems as item, index (item.value)}
      {@const radio = selected !== undefined && !item.opensDialog}
      {#if index > 0 && item.separatorBefore}<hr />{/if}
      <button type="button" role={item.checked !== undefined ? 'menuitemcheckbox' : radio ? 'menuitemradio' : 'menuitem'} tabindex="-1"
        aria-checked={item.checked ?? (radio ? selected === item.value : undefined)}
        aria-haspopup={item.opensDialog ? 'dialog' : undefined} aria-keyshortcuts={item.shortcut}
        aria-label={swatches ? item.label : undefined} title={swatches ? item.label : item.title} class:destructive={item.destructive}
        onclick={() => onChoose(item.value)}>
        {#if swatches}
          <span class="swatch" style:background={item.color} aria-hidden="true"></span>
        {:else}
          {#if item.icon}<item.icon class="item-icon" size={16} aria-hidden="true" />{/if}
          <span class="item-label" lang={item.lang}>{item.label}</span>
          {#if item.shortcut}<kbd aria-hidden="true">{item.shortcut}</kbd>{/if}
          {#if item.checked ?? (selected === item.value)}<Check size={14} aria-hidden="true" />{/if}
        {/if}
      </button>
    {/each}
  </div>
  {#if searchLabel && (status || filteredItems.length === 0)}
    <p role="status">{status || emptyLabel}</p>
  {/if}
</div>

<style>
  .popup-menu {
    position: fixed;
    z-index: 4;
    width: min(216px, calc(100vw - 16px));
    max-height: calc(100vh - 16px);
    overflow: auto;
    border: 1px solid var(--border);
    background: var(--surface);
    box-shadow: 0 8px 26px #0007;
  }
  .searchable {
    display: flex;
    flex-direction: column;
    width: min(250px, calc(100vw - 16px));
    max-height: min(360px, calc(100dvh - 16px));
    overflow: hidden;
  }
  .popup-menu:has(:global(.item-icon)) { width: min(248px, calc(100vw - 16px)); }
  .compact {
    width: min(96px, calc(100vw - 16px));
    max-height: min(320px, calc(100dvh - 16px));
  }
  .searchable .popup-items {
    overflow: auto;
    overscroll-behavior: contain;
  }
  .floating-field {
    --field-padding-inline: 8px;
    flex-shrink: 0;
    margin: 4px;
  }
  input { font-size: .875rem; }
  p {
    margin: 0;
    padding: 7px 10px;
    color: var(--muted);
    font-size: .875rem;
  }
  hr {
    margin: 4px 6px;
    border: 0;
    border-top: 1px solid var(--border);
  }
  button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 36px;
    padding: 7px 14px;
    border: 0;
    color: inherit;
    background: transparent;
    text-align: left;
    font-size: .875rem;
  }
  .item-label { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  kbd { color: var(--muted); font: inherit; font-size: .75rem; }
  button :global(svg) { flex-shrink: 0; }
  button[role='menuitemcheckbox'] :global(.item-icon) { color: var(--accent); }
  button:hover, button:focus-visible { background: var(--surface-hover); }
  button[role='menuitemradio'][aria-checked='true'] { color: var(--accent); background: var(--surface-hover); }
  button:focus-visible { outline-offset: -2px; }
  .destructive { color: #f5b8af; }
  .swatches { width: max-content; max-width: calc(100vw - 16px); }
  .swatches .popup-items { display: flex; flex-wrap: wrap; gap: 2px; padding: 5px; }
  .swatches button { display: grid; place-items: center; width: 32px; min-height: 32px; padding: 0; border-radius: 50%; }
  .swatch { width: 20px; height: 20px; border-radius: 50%; }
  .swatches [aria-checked='true'] .swatch { outline: 1px solid #edf2eb; outline-offset: 2px; }
  .swatches button:focus-visible { outline-offset: -1px; }
</style>
