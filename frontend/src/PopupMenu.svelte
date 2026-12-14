<script lang="ts" generics="Value extends string | number">
  import { onMount, tick } from 'svelte';

  let { id, label, items, origin, anchor, selected, onChoose, onDismiss }: {
    id: string;
    label: string;
    items: readonly { value: Value; label: string; destructive?: boolean }[];
    origin: { x: number; y: number };
    anchor?: HTMLElement;
    selected?: Value;
    onChoose: (value: Value) => void;
    onDismiss: (restoreFocus: boolean) => void;
  } = $props();

  let menu: HTMLDivElement;
  let position = $state({ left: 8, top: 8 });
  let positioned = $state(false);

  onMount(async () => {
    const margin = 8;
    const height = menu.offsetHeight;
    const anchorTop = anchor?.getBoundingClientRect().top;
    let top = origin.y;
    if (top + height > window.innerHeight - margin && anchorTop !== undefined && anchorTop >= height + margin) {
      top = anchorTop - height - 4;
    }
    position = {
      left: Math.max(margin, Math.min(origin.x, window.innerWidth - menu.offsetWidth - margin)),
      top: Math.max(margin, Math.min(top, window.innerHeight - height - margin)),
    };
    positioned = true;
    await tick();
    (menu?.querySelector<HTMLButtonElement>('[aria-checked="true"]') ?? menu?.querySelector('button'))?.focus({ preventScroll: true });
  });

  function dismissOutside(event: PointerEvent) {
    if (event.target instanceof Node && !menu.contains(event.target) && !anchor?.contains(event.target)) {
      onDismiss(false);
    }
  }

  function navigate(event: KeyboardEvent) {
    if (event.key === 'Escape' || event.key === 'Tab') {
      if (event.key === 'Escape') event.preventDefault();
      onDismiss(true);
      return;
    }
    const items = Array.from(menu.querySelectorAll('button'));
    const current = items.findIndex((item) => item === document.activeElement);
    let next: number;
    switch (event.key) {
      case 'ArrowDown': next = (current + 1) % items.length; break;
      case 'ArrowUp': next = (Math.max(0, current) + items.length - 1) % items.length; break;
      case 'Home': next = 0; break;
      case 'End': next = items.length - 1; break;
      default: return;
    }
    event.preventDefault();
    items[next]?.focus({ preventScroll: true });
  }
</script>

<svelte:window onpointerdown={dismissOutside} onkeydown={navigate} onresize={() => onDismiss(false)}
  onscroll={() => onDismiss(false)} onblur={() => onDismiss(false)} />

<div class="popup-menu" {id} role="menu" aria-label={label} bind:this={menu}
  style:left={`${position.left}px`} style:top={`${position.top}px`} style:visibility={positioned ? 'visible' : 'hidden'}>
  {#each items as item (item.value)}
    <button type="button" role={selected === undefined ? 'menuitem' : 'menuitemradio'} tabindex="-1"
      aria-checked={selected === undefined ? undefined : selected === item.value} class:destructive={item.destructive}
      onclick={() => onChoose(item.value)}>
      {item.label}
      {#if selected === item.value}<span aria-hidden="true">✓</span>{/if}
    </button>
  {/each}
</div>

<style>
  .popup-menu {
    position: fixed;
    z-index: 4;
    width: min(216px, calc(100vw - 16px));
    max-height: calc(100vh - 16px);
    padding: 4px;
    overflow: auto;
    border: 1px solid var(--border);
    background: var(--surface);
    box-shadow: 0 8px 26px #0007;
  }
  button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    min-height: 36px;
    padding: 7px 10px;
    border: 0;
    color: inherit;
    background: transparent;
    text-align: left;
    font-size: .875rem;
  }
  button:hover, button:focus-visible { background: var(--surface-hover); }
  button[aria-checked='true'] { color: var(--accent); background: var(--surface-hover); }
  button:focus-visible { outline-offset: -2px; }
  .destructive { color: #f5b8af; }
</style>
