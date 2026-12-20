<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { tick } from 'svelte';
  import FolderOpen from '@lucide/svelte/icons/folder-open';
  import { ProjectService, type ExportFormat } from '../bindings/changeme/internal/desktop';
  import type { Text } from '../bindings/changeme/internal/project';
  import CheckboxField from './CheckboxField.svelte';
  import ChoiceMenu from './ChoiceMenu.svelte';

  let { projectPath }: { projectPath: string } = $props();

  let dialog: HTMLDialogElement;
  let filenameInput = $state<HTMLInputElement>();
  let warningClose = $state<HTMLButtonElement>();
  let text = $state.raw<Text>();
  let formats = $state.raw<ExportFormat[]>([]);
  let formatItems = $derived(formats.map(({ id, label, extension }) => ({ value: id, label: `${label} (${extension})` })));
  let formatID = $state('');
  let directory = $state('');
  let filename = $state('');
  let reveal = $state(false);
  let busy = $state(false);
  let error = $state('');
  let warning = $state('');
  let overwriteRequired = $state(false);
  let canExport = $derived(!!(formatID && directory.trim() && filename.trim() && !busy && !warning));
  let extension = $derived(formats.find((format) => format.id === formatID)?.extension ?? '');
  let outputName = $derived(filename.trim().toLowerCase().endsWith(extension) ? filename.trim() : filename.trim() + extension);

  export function isOpen() {
    return dialog?.open;
  }

  export function close() {
    if (busy) return false;
    dialog.close();
    return true;
  }

  export async function show(item: Text) {
    text = item;
    formats = [];
    formatID = '';
    directory = '';
    filename = '';
    reveal = false;
    warning = '';
    resetFeedback();
    busy = true;
    dialog.showModal();
    try {
      const options = await ProjectService.TextExportOptions(projectPath, item.title);
      formats = options.formats ?? [];
      formatID = formats[0]?.id ?? '';
      directory = options.directory;
      filename = options.filename;
    } catch (reason) {
      error = errorMessage(reason);
    } finally {
      busy = false;
    }
    if (!error) {
      await tick();
      filenameInput?.focus({ preventScroll: true });
    }
  }

  function resetFeedback() {
    error = '';
    overwriteRequired = false;
  }

  function errorMessage(reason: unknown) {
    return reason instanceof Error ? reason.message : String(reason);
  }

  async function chooseDirectory() {
    busy = true;
    error = '';
    try {
      const selected = await ProjectService.SelectExportDirectory(directory);
      if (selected) {
        directory = selected;
        resetFeedback();
      }
    } catch (reason) {
      error = errorMessage(reason);
    } finally {
      busy = false;
    }
  }

  async function exportText(overwrite = false) {
    if (!canExport || !text) return;
    resetFeedback();
    busy = true;
    try {
      const result = await ProjectService.ExportText($state.snapshot(text), formatID, directory, filename, overwrite, reveal);
      if (!result.written) overwriteRequired = true;
      else if (result.warning) warning = result.warning;
      else dialog.close();
    } catch (reason) {
      error = errorMessage(reason);
    } finally {
      busy = false;
    }
    if (warning) {
      await tick();
      warningClose?.focus({ preventScroll: true });
    } else if (overwriteRequired) {
      await tick();
      filenameInput?.focus({ preventScroll: true });
    }
  }
</script>

<dialog bind:this={dialog} aria-labelledby="export-dialog-title" aria-describedby="export-text-title"
  oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={(event) => { event.preventDefault(); void exportText(); }}>
    <h2 id="export-dialog-title">{m.export_work()}</h2>
    <p id="export-text-title">{text?.title}</p>
    {#if warning}
      <p class="error" role="alert">{warning}</p>
      <div class="dialog-actions">
        <button class="primary" type="button" bind:this={warningClose} onclick={close}>{m.close()}</button>
      </div>
    {:else}
      <div class="form-fields">
        <ChoiceMenu id="export-format" label={m.export_format()} placeholder={m.choose_export_format()} items={formatItems}
          value={formatID} disabled={busy || !formats.length} fullWidth onChoose={(id) => { formatID = id; resetFeedback(); }} />
        <div class="directory-field">
          <div class="floating-field">
            <input class="floating-control" id="export-directory" type="text" placeholder=" " bind:value={directory}
              oninput={resetFeedback} disabled={busy} autocomplete="off" required />
            <label class="floating-label" for="export-directory">{m.export_directory()}</label>
          </div>
          <button class="secondary icon-button" type="button" aria-label={m.choose_folder()} title={m.choose_folder()} disabled={busy} onclick={chooseDirectory}>
            <FolderOpen size={18} aria-hidden="true" />
          </button>
        </div>
        <div class="floating-field">
          <input class="floating-control" id="export-filename" type="text" placeholder=" " bind:this={filenameInput} bind:value={filename}
            oninput={resetFeedback} disabled={busy} autocomplete="off" required />
          <label class="floating-label" for="export-filename">{m.export_filename()}</label>
        </div>
      </div>
      <CheckboxField label={m.reveal_after_export()} bind:checked={reveal} disabled={busy} />
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      {#if overwriteRequired}<p class="error" role="alert">{m.overwrite_export_confirm({ filename: outputName })}</p>{/if}
      <div class="dialog-actions">
        <button class="secondary" type="button" disabled={busy} onclick={close}>{m.cancel()}</button>
        {#if overwriteRequired}
          <button class="danger" type="button" disabled={!canExport} onclick={() => exportText(true)}>{m.replace_file()}</button>
        {:else}
          <button class="primary" type="submit" disabled={!canExport}>{m.export()}</button>
        {/if}
      </div>
    {/if}
  </form>
</dialog>

<style>
  h2 { margin-bottom: 8px; }
  #export-text-title { margin: 0 0 16px; color: var(--muted); overflow-wrap: anywhere; }
</style>
