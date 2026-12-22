<script lang="ts">
  import { onMount } from 'svelte';
  import Palette from '@lucide/svelte/icons/palette';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import type { CharacterConnection, IdeaNoteColor } from '../bindings/changeme/internal/project';
  import { defaultNoteColor, noteColorStyle, notePalette } from './noteColors';
  import { m } from './paraglide/messages.js';
  import PopupMenu from './PopupMenu.svelte';

  let { label, note, left, top, width, disabled, onEdit, onClose, onDelete }: {
    label: string;
    note: CharacterConnection;
    left: number;
    top: number;
    width: number;
    disabled: boolean;
    onEdit: (changes: Partial<Pick<CharacterConnection, 'text' | 'color'>>) => void;
    onClose: (restoreFocus: boolean) => void;
    onDelete: () => void;
  } = $props();

  let editorRegion: HTMLElement;
  let editor: HTMLTextAreaElement;
  let paletteButton = $state<HTMLButtonElement>();
  let deleteDialog: HTMLDialogElement;
  let paletteOrigin = $state<{ x: number; y: number }>();
  const color = $derived(noteColorStyle(note.color));

  onMount(() => {
    editorRegion.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    editor.focus({ preventScroll: true });
  });

  function dismissOutside(event: PointerEvent) {
    if (deleteDialog.open || !(event.target instanceof Element) || editorRegion.contains(event.target) ||
        event.target.closest('#character-connection-palette, .connection-marker')) return;
    onClose(false);
  }

  function dismissPalette(restoreFocus: boolean) {
    paletteOrigin = undefined;
    if (restoreFocus) paletteButton?.focus({ preventScroll: true });
  }

  function togglePalette() {
    if (paletteOrigin) dismissPalette(true);
    else if (paletteButton) {
      const { left, bottom } = paletteButton.getBoundingClientRect();
      paletteOrigin = { x: left, y: bottom + 4 };
    }
  }

  function chooseColor(color: IdeaNoteColor) {
    if ((note.color ?? defaultNoteColor) !== color) onEdit({ color });
    dismissPalette(true);
  }

  function handleEscape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing || paletteOrigin || deleteDialog.open) return;
    event.preventDefault();
    onClose(true);
  }
</script>

<svelte:window onpointerdowncapture={dismissOutside} onkeydown={handleEscape} />

<section class="connection-editor" aria-label={label} bind:this={editorRegion}
  style:left={`${left}px`} style:top={`max(8px, calc(${top}px - var(--toolbar-size) - var(--toolbar-gap)))`}
  style:width={`${width}px`} style:--note-color={color}>
  <div class="connection-toolbar">
    <button type="button" class="icon-button" bind:this={paletteButton} title={m.idea_note_color()} aria-label={m.idea_note_color()}
      aria-haspopup="menu" aria-expanded={!!paletteOrigin} aria-controls={paletteOrigin ? 'character-connection-palette' : undefined}
      {disabled} onclick={togglePalette}>
      <Palette size={16} aria-hidden="true" />
    </button>
    <button type="button" class="icon-button" title={m.delete_character_connection()} aria-label={m.delete_character_connection()}
      aria-haspopup="dialog" {disabled} onclick={() => deleteDialog.showModal()}>
      <Trash2 size={16} aria-hidden="true" />
    </button>
  </div>
  <div class="canvas-note connection-card" class:colored={!!color}>
    <textarea class="canvas-note-text" bind:this={editor} value={note.text} aria-label={m.character_connection_text()}
      placeholder={m.character_connection_text()} {disabled} oninput={(event) => onEdit({ text: event.currentTarget.value })}></textarea>
  </div>
</section>

{#if paletteOrigin}
  <PopupMenu id="character-connection-palette" label={m.idea_note_color()} origin={paletteOrigin} anchor={paletteButton} swatches
    items={notePalette.map((item) => ({ ...item, label: item.label() }))} selected={note.color ?? defaultNoteColor}
    onChoose={chooseColor} onDismiss={dismissPalette} />
{/if}

<dialog bind:this={deleteDialog} aria-labelledby="delete-character-connection-title">
  <h2 id="delete-character-connection-title">{m.delete_character_connection_confirm()}</h2>
  <div class="dialog-actions">
    <button type="button" class="secondary" onclick={() => deleteDialog.close()}>{m.cancel()}</button>
    <button type="button" class="danger" {disabled} onclick={() => { deleteDialog.close(); onDelete(); }}>{m.delete()}</button>
  </div>
</dialog>

<style>
  .connection-editor {
    --toolbar-size: 32px;
    --toolbar-gap: 6px;
    position: absolute;
    z-index: 4;
    display: grid;
    gap: var(--toolbar-gap);
    pointer-events: none;
  }
  .connection-card {
    height: var(--connection-card-height);
    border-color: var(--note-color, var(--border-hover));
    pointer-events: auto;
  }
  .connection-toolbar {
    display: flex;
    justify-content: center;
    gap: var(--toolbar-gap);
  }
  .connection-toolbar .icon-button {
    width: var(--toolbar-size);
    height: var(--toolbar-size);
    border: 1px solid var(--border);
    color: var(--note-color, var(--accent));
    background: var(--surface);
    box-shadow: 0 4px 12px #0005;
    pointer-events: auto;
  }
  .connection-toolbar .icon-button:is(:hover:enabled, [aria-expanded='true']) {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  textarea { resize: none; outline: none; overscroll-behavior: contain; }
  textarea::placeholder { color: var(--muted); }
</style>
