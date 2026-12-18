<script lang="ts">
  import { onMount } from 'svelte';
  import Copy from '@lucide/svelte/icons/copy';
  import Minus from '@lucide/svelte/icons/minus';
  import Square from '@lucide/svelte/icons/square';
  import X from '@lucide/svelte/icons/x';
  import { Events, Window } from '@wailsio/runtime';
  import { m } from './paraglide/messages.js';

  let { title }: { title: string } = $props();
  let maximised = $state<boolean>();
  let sizeAction = $derived(maximised ? m.window_restore() : m.window_maximize());

  onMount(() => {
    const stopMaximise = Events.On(Events.Types.Common.WindowMaximise, () => { maximised = true; });
    const stopRestore = Events.On(Events.Types.Common.WindowUnMaximise, () => { maximised = false; });
    void Window.IsMaximised().then((value) => { maximised ??= value; }).catch(reportWindowError);

    return () => {
      stopMaximise();
      stopRestore();
    };
  });

  function reportWindowError(error: unknown) {
    console.error(m.window_action_failed(), error);
  }
</script>

<header class="titlebar" class:maximised>
  <div class="window-title" {title}>{title}</div>
  <div class="window-controls">
    <button type="button" title={m.window_minimize()} aria-label={m.window_minimize()}
      onclick={() => Window.Minimise().catch(reportWindowError)}>
      <Minus size={15} aria-hidden="true" />
    </button>
    <button type="button" title={sizeAction} aria-label={sizeAction}
      onclick={() => Window.ToggleMaximise().catch(reportWindowError)}>
      {#if maximised}
        <Copy size={14} aria-hidden="true" />
      {:else}
        <Square size={13} aria-hidden="true" />
      {/if}
    </button>
    <button class="close" type="button" title={m.window_close()} aria-label={m.window_close()}
      onclick={() => Window.Close().catch(reportWindowError)}>
      <X size={16} aria-hidden="true" />
    </button>
  </div>
</header>

<style>
  .titlebar {
    --wails-draggable: drag;
    position: sticky;
    top: 0;
    z-index: 5;
    display: flex;
    align-items: center;
    height: var(--window-titlebar-height);
    padding-inline-start: 14px;
    border-bottom: 1px solid var(--border);
    background: var(--inset);
    user-select: none;
  }

  .titlebar:not(.maximised)::after {
    position: fixed;
    inset: 0;
    border: 1px solid var(--border);
    pointer-events: none;
    content: '';
  }

  .window-title {
    flex: 1;
    min-width: 0;
    padding-inline-end: 10px;
    overflow: hidden;
    color: var(--muted);
    font-size: .8125rem;
    font-weight: 550;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .window-controls {
    --wails-draggable: no-drag;
    display: flex;
    align-self: stretch;
  }

  .window-controls button {
    display: grid;
    place-items: center;
    width: 42px;
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
  }

  .window-controls button:hover { background: var(--surface-hover); }
  .window-controls button.close:hover { background: #882f29; }
  .window-controls button:focus-visible { outline-offset: -3px; }
</style>
