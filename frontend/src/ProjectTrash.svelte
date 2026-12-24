<script module lang="ts">
  import type FileText from '@lucide/svelte/icons/file-text';

  export type TrashItemRef = { kind: string; id: string };
  export type TrashMenuEvent<T extends HTMLElement = HTMLButtonElement> = (MouseEvent | KeyboardEvent) & { currentTarget: T };
  export const renameShortcut = 'F2';
  export const deleteShortcut = 'Delete';
  type ItemMenuAction = {
    value: string;
    label: string;
    icon: typeof FileText;
    opensDialog?: boolean;
    run: () => void;
  };
  type ItemMenuActions = {
    onRename?: () => void;
    onDuplicate?: () => void | Promise<void>;
    onExport?: () => Promise<void>;
    showDeleteShortcut?: boolean;
    extraActions?: readonly ItemMenuAction[];
  };

  // Each kind identifies one source whose handlers update its items before the workspace saves.
  export type TrashSource = {
    kind: string;
    items: readonly { id: string; title: string; trashed?: boolean }[];
    icon: typeof FileText;
    menuLabel: string;
    deleteTitle: (title: string) => string;
    deleteDescription: string;
    isNested?: (id: string) => boolean;
    children?: (id: string) => readonly TrashItemRef[];
    moveToTrash: (id: string) => void;
    restore: (id: string) => void;
    deletePermanently: (id: string) => void;
  };
  type TrashEntry = { source: TrashSource; item: TrashSource['items'][number] };
</script>

<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { tick, type Snippet } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import Copy from '@lucide/svelte/icons/copy';
  import Download from '@lucide/svelte/icons/download';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import Pencil from '@lucide/svelte/icons/pencil';
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import Trash from '@lucide/svelte/icons/trash';
  import PopupMenu from './PopupMenu.svelte';
  import type { createSectionDrag } from './itemDrag';
  import { nextSidebarRow } from './sidebarNavigation';

  let { sources, activeItem, sectionIcon: SectionIcon, sidebarCollapsed, sectionDrag, hidden, disabled, onOpen, onChange, onRestore,
    onFocusSidebar, onSectionMenu, children }: {
    sources: readonly TrashSource[];
    activeItem?: TrashItemRef;
    sectionIcon: typeof FileText;
    sidebarCollapsed: boolean;
    sectionDrag: ReturnType<typeof createSectionDrag<'trash'>>;
    hidden: boolean;
    disabled: boolean;
    onOpen: (target: TrashItemRef) => void;
    onChange: () => void;
    onRestore: (target: TrashItemRef) => Promise<void>;
    onFocusSidebar: () => void;
    onSectionMenu: (event: TrashMenuEvent) => void;
    children: Snippet<[Snippet]>;
  } = $props();

  const moveAction = { value: 'trash', label: m.move_to_trash(), icon: Trash } as const;
  const renameAction = { value: 'rename', label: m.rename(), icon: Pencil, shortcut: renameShortcut } as const;
  const duplicateAction = { value: 'duplicate', label: m.duplicate(), icon: Copy } as const;
  const exportAction = { value: 'export', label: m.export_menu(), icon: Download, opensDialog: true } as const;
  const deleteAction = { value: 'delete', label: m.delete(), icon: Trash, destructive: true, opensDialog: true } as const;
  const trashActions = [
    { value: 'restore', label: m.restore(), icon: RotateCcw },
    deleteAction,
  ] as const;
  let entries = $derived(sources.flatMap((source) => source.items.flatMap((item) =>
    item.trashed && !source.isNested?.(item.id) ? [{ source, item }] : [])));
  let expanded = $state(false);
  const expandedFolders = new SvelteSet<string>();
  let heading: HTMLButtonElement;
  let list: HTMLElement;
  let deleteDialog: HTMLDialogElement;
  let contextMenu = $state.raw<ItemMenuActions & {
    target: TrashItemRef;
    trigger: HTMLElement;
    x: number;
    y: number;
  }>();
  let deleteTarget = $state.raw<TrashItemRef | 'all'>();
  let menuEntry = $derived(contextMenu && actionableEntry(contextMenu.target));
  let itemActions = $derived([
    ...(contextMenu?.extraActions ?? []),
    ...(contextMenu?.onRename ? [renameAction] : []),
    ...(contextMenu?.onDuplicate ? [duplicateAction] : []),
    ...(contextMenu?.onExport ? [exportAction] : []),
    { ...moveAction, separatorBefore: !!(contextMenu?.extraActions?.length || contextMenu?.onRename || contextMenu?.onDuplicate || contextMenu?.onExport) },
    contextMenu?.showDeleteShortcut ? { ...deleteAction, shortcut: deleteShortcut } : deleteAction,
  ]);
  let deletingAll = $derived(deleteTarget === 'all');
  let deleteEntry = $derived(deleteTarget && deleteTarget !== 'all' ? actionableEntry(deleteTarget) : undefined);
  let deletionEntries = $derived(deletingAll ? entries : deleteEntry ? [deleteEntry] : []);

  function findEntry({ kind, id }: TrashItemRef): TrashEntry | undefined {
    const source = sources.find((source) => source.kind === kind);
    const item = source?.items.find((item) => item.id === id);
    return source && item ? { source, item } : undefined;
  }

  function actionableEntry(target: TrashItemRef) {
    const entry = findEntry(target);
    if (entry && !entry.source.isNested?.(target.id)) return entry;
  }

  function entryKey(kind: string, id: string) {
    return JSON.stringify([kind, id]);
  }

  export function isOpen() {
    return !!menuEntry || !!deleteDialog?.open;
  }

  export function showMenu(event: TrashMenuEvent<HTMLElement>, target: TrashItemRef, actions?: ItemMenuActions) {
    if (event instanceof KeyboardEvent && event.key === renameShortcut && actions?.onRename &&
        !event.ctrlKey && !event.metaKey && !event.altKey && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      if (event.repeat || disabled) return;
      const entry = actionableEntry(target);
      if (entry && !entry.item.trashed) actions.onRename();
      return;
    }
    if (event instanceof KeyboardEvent && event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')) return;
    event.preventDefault();
    if (disabled || !actionableEntry(target)) return;
    const trigger = event.currentTarget;
    const rect = trigger.getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    contextMenu = { target, trigger, x: atPointer ? event.clientX : rect.left, y: atPointer ? event.clientY : rect.bottom, ...actions };
  }

  function dismissMenu(restoreFocus: boolean) {
    const trigger = contextMenu?.trigger;
    contextMenu = undefined;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  function rootRows() {
    return Array.from(list.querySelectorAll<HTMLButtonElement>('button[data-trash-root]'));
  }

  async function chooseAction(action: string) {
    if (!contextMenu || !menuEntry || disabled) return;
    const { target, onRename, onDuplicate, onExport, extraActions } = contextMenu;
    const { source, item } = menuEntry;
    dismissMenu(action !== 'rename');
    if (action === 'rename') {
      if (!item.trashed) onRename?.();
      return;
    }
    if (action === 'duplicate') {
      if (!item.trashed) await onDuplicate?.();
      return;
    }
    if (action === 'export') {
      if (!item.trashed) await onExport?.();
      return;
    }
    if (action === 'trash') {
      if (item.trashed) return;
      source.moveToTrash(item.id);
      expanded = true;
      onChange();
      await tick();
      if (sidebarCollapsed || hidden) onFocusSidebar();
      else rootRows().find((row) => row.dataset.trashKind === target.kind && row.dataset.trashId === target.id)?.focus();
      return;
    }
    if (action === 'restore') await restoreItem(target);
    else if (action === 'delete') await confirmDeletion(target);
    else if (!item.trashed) extraActions?.find(({ value }) => value === action)?.run();
  }

  export async function confirmDeletion(target: TrashItemRef | 'all') {
    if (disabled) return;
    deleteTarget = target;
    await tick();
    if (!disabled && deletionEntries.length) deleteDialog.showModal();
  }

  async function restoreItem(target: TrashItemRef) {
    const entry = actionableEntry(target);
    if (entry?.item.trashed) await restoreEntries([entry]);
  }

  async function restoreEntries(restoring: readonly TrashEntry[]) {
    const first = restoring[0];
    if (disabled || !first) return;
    for (const { source, item } of restoring) source.restore(item.id);
    onChange();
    await onRestore({ kind: first.source.kind, id: first.item.id });
  }

  function trashIndex({ kind, id }: TrashItemRef) {
    return entries.findIndex(({ source, item }) => source.kind === kind && item.id === id);
  }

  async function deleteItems(event: SubmitEvent) {
    event.preventDefault();
    if (disabled || !deletionEntries.length) return;
    const index = deleteTarget && deleteTarget !== 'all' ? trashIndex(deleteTarget) : 0;
    for (const { source, item } of deletionEntries) source.deletePermanently(item.id);
    deleteDialog.close();
    onChange();
    await tick();
    if (index < 0) {
      onFocusSidebar();
      return;
    }
    const rows = rootRows();
    (rows[index] ?? rows.at(-1) ?? heading).focus({ preventScroll: true });
  }
</script>

{#snippet trashRow({ source, item }: TrashEntry, root: boolean)}
  {@const target = { kind: source.kind, id: item.id }}
  {@const key = entryKey(target.kind, target.id)}
  {@const folderExpanded = expandedFolders.has(key)}
  <li>
    <div class="trash-row">
      <button type="button" class="item-button" data-trash-root={root ? '' : undefined}
        data-trash-kind={target.kind} data-trash-id={target.id} title={item.title} {disabled}
        aria-current={activeItem?.kind === target.kind && activeItem.id === target.id ? 'true' : undefined}
        aria-haspopup={root ? 'menu' : undefined} aria-expanded={source.children ? folderExpanded : undefined}
        onclick={(event) => {
          dismissMenu(false);
          onOpen(target);
          if (source.children) {
            if (folderExpanded) expandedFolders.delete(key);
            else expandedFolders.add(key);
          }
          event.currentTarget.focus({ preventScroll: true });
        }} oncontextmenu={(event) => showMenu(event, target)}
        onkeydown={(event) => { showMenu(event, target); nextSidebarRow(event)?.focus(); }}>
        <source.icon size={16} aria-hidden="true" />
        <span class="item-name">{item.title}</span>
        {#if source.children}<ChevronRight class="item-caret" size={14} aria-hidden="true" />{/if}
      </button>
      {#if root}
        <button type="button" class="icon-button" title={m.restore()} aria-label={m.restore_item({ title: item.title })} {disabled}
          onclick={() => restoreItem(target)}>
          <RotateCcw size={16} aria-hidden="true" />
        </button>
        <button type="button" class="icon-button delete-button" title={m.delete()} aria-label={m.delete_item({ title: item.title })} {disabled}
          onclick={() => confirmDeletion(target)}>
          <Trash size={16} aria-hidden="true" />
        </button>
      {/if}
    </div>
    {#if folderExpanded && source.children}
      <ul class="item-children">
        {#each source.children(item.id) as child (entryKey(child.kind, child.id))}
          {@const entry = findEntry(child)}
          {#if entry}{@render trashRow(entry, false)}{/if}
        {/each}
      </ul>
    {/if}
  </li>
{/snippet}

{#snippet section()}
  <section aria-labelledby="trash-heading" {hidden}>
    <div class="texts-header" {...sectionDrag.target('trash', disabled)}>
      <button class="texts-toggle" id="trash-heading" type="button" data-ripple-parent aria-expanded={expanded} bind:this={heading}
        aria-controls="trash-list" aria-haspopup="menu" oncontextmenu={onSectionMenu} onkeydown={onSectionMenu}
        {...sectionDrag.source('trash', disabled)}
        onclick={() => { expanded = !expanded; }}>
        <SectionIcon size={16} aria-hidden="true" />
        <span>{m.trash()}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
      </button>
      <div class="texts-actions">
        <button class="icon-button" type="button" title={m.restore_all()} aria-label={m.restore_all()}
          disabled={disabled || !entries.length} onclick={() => restoreEntries(entries)}>
          <RotateCcw size={20} aria-hidden="true" />
        </button>
        <button class="icon-button" type="button" title={m.delete_all()} aria-label={m.delete_all()}
          disabled={disabled || !entries.length} onclick={() => confirmDeletion('all')}>
          <Trash size={20} aria-hidden="true" />
        </button>
      </div>
    </div>
    <nav id="trash-list" aria-labelledby="trash-heading" hidden={!expanded} bind:this={list}>
      {#if entries.length}
        <ul class="item-list">
          {#each entries as entry (entryKey(entry.source.kind, entry.item.id))}
            {@render trashRow(entry, true)}
          {/each}
        </ul>
      {:else}
        <p class="empty-trash">{m.trash_empty()}</p>
      {/if}
    </nav>
  </section>
{/snippet}

{@render children(section)}

{#if contextMenu && menuEntry}
  {#key contextMenu}
    <PopupMenu id="item-context-menu" label={menuEntry.source.menuLabel}
      items={menuEntry.item.trashed ? trashActions : itemActions}
      origin={contextMenu} onChoose={chooseAction} onDismiss={dismissMenu} />
  {/key}
{/if}

<dialog bind:this={deleteDialog} aria-labelledby="delete-item-title" aria-describedby="delete-item-description">
  <form onsubmit={deleteItems}>
    <h2 id="delete-item-title">
      {#if deletingAll}{m.delete_all_confirm()}{:else}{deleteEntry?.source.deleteTitle(deleteEntry.item.title)}{/if}
    </h2>
    <p id="delete-item-description">
      {deletingAll ? m.delete_all_description() : deleteEntry?.source.deleteDescription}
    </p>
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => deleteDialog.close()}>{m.cancel()}</button>
      <button class="danger" type="submit" disabled={disabled || !deletionEntries.length}>{deletingAll ? m.delete_all() : m.delete()}</button>
    </div>
  </form>
</dialog>

<style>
  .trash-row { display: flex; align-items: center; gap: 2px; }
  .trash-row .item-button { flex: 1; padding-inline-end: 4px; }
  .trash-row .item-button[aria-current='true'] {
    box-shadow: inset 2px 0 var(--accent);
    color: var(--accent);
    background: var(--surface-hover);
  }
  .item-children { margin: 2px 0 4px 17px; padding: 0; border-inline-start: 1px solid var(--border); list-style: none; }
  .item-button[aria-expanded='true'] :global(.item-caret) { transform: rotate(90deg); }
  .trash-row .icon-button {
    flex: none;
    width: 30px;
    height: 30px;
    border: 0;
    color: var(--muted);
    background: transparent;
  }
  .trash-row .icon-button:hover:enabled { color: var(--accent); background: var(--surface-hover); }
  .trash-row .delete-button:hover:enabled { color: #f5b8af; }
  .empty-trash { margin: 0 0 0 8px; padding: 6px 10px; color: var(--muted); font-size: .8rem; }
  #delete-item-title { overflow-wrap: anywhere; }
</style>
