<script module lang="ts">
  import type FileText from '@lucide/svelte/icons/file-text';
  import type { TrashItemRef } from './ProjectTrash.svelte';

  export type ProjectSearchResult = TrashItemRef & { title: string; path: string; icon: typeof FileText };

  function normalize(value: string) {
    return value.trim().toLocaleLowerCase().normalize('NFD')
      .replace(/(\p{Script=Latin})\p{M}+/gu, '$1').replace(/ł/g, 'l').normalize('NFC').replace(/\s+/gu, ' ');
  }

  function matchScore(title: string, query: string) {
    if (!query || title === query) return 0;
    if (title.startsWith(query)) return 1;
    if (title.includes(query)) return 2;

    const start = title.indexOf(query[0]);
    if (start === -1) return Infinity;
    let end = start;
    for (let index = 1; index < query.length; index++) {
      end = title.indexOf(query[index], end + 1);
      if (end === -1) return Infinity;
    }
    const gaps = end - start + 1 - query.length;
    return 3 + gaps;
  }
</script>

<script lang="ts">
  import Search from '@lucide/svelte/icons/search';
  import X from '@lucide/svelte/icons/x';
  import { tick } from 'svelte';
  import { m } from './paraglide/messages.js';
  import { getLocale } from './paraglide/runtime.js';

  let { onChoose }: { onChoose: (result: ProjectSearchResult) => void } = $props();

  let dialog: HTMLDialogElement;
  let input: HTMLInputElement;
  let list: HTMLUListElement;
  let entries = $state.raw<{ result: ProjectSearchResult; title: string }[]>([]);
  let query = $state('');
  let selected = $state(0);
  let matches = $derived.by(() => {
    const search = normalize(query);
    return entries.map(({ result, title }) => ({ result, score: matchScore(title, search) }))
      .filter(({ score }) => Number.isFinite(score)).sort((a, b) => a.score - b.score);
  });

  export async function show(results: ProjectSearchResult[]) {
    const collator = new Intl.Collator(getLocale(), { numeric: true, sensitivity: 'base' });
    entries = results.sort((a, b) => collator.compare(a.title, b.title) || collator.compare(a.path, b.path))
      .map((result) => ({ result, title: normalize(result.title) }));
    query = '';
    selected = 0;
    dialog.showModal();
    input.focus({ preventScroll: true });
    await tick();
    list.scrollTop = 0;
  }

  export function isOpen() {
    return dialog?.open;
  }

  export function close() {
    dialog.close();
  }

  function choose(result: ProjectSearchResult) {
    close();
    onChoose(result);
  }

  function updateQuery(event: Event & { currentTarget: HTMLInputElement }) {
    query = event.currentTarget.value;
    selected = 0;
    list.scrollTop = 0;
  }

  async function navigate(event: KeyboardEvent) {
    if (event.isComposing || event.shiftKey || event.altKey || event.ctrlKey || event.metaKey || !matches.length) return;
    if (event.key === 'Enter') {
      event.preventDefault();
      if (!event.repeat) choose(matches[selected].result);
      return;
    }
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
    event.preventDefault();
    const step = event.key === 'ArrowDown' ? 1 : -1;
    selected = (selected + step + matches.length) % matches.length;
    await tick();
    list.children[selected]?.scrollIntoView({ block: 'nearest' });
  }
</script>

<dialog class="project-search" bind:this={dialog} aria-label={m.project_search()}>
  <div class="search-bar">
    <Search size={20} aria-hidden="true" />
    <input type="text" bind:this={input} value={query} oninput={updateQuery} onkeydown={navigate}
      role="combobox" aria-label={m.project_search()} placeholder={m.project_search_placeholder()}
      aria-controls="project-search-results" aria-expanded="true" aria-autocomplete="list"
      aria-activedescendant={matches.length ? `project-search-option-${selected}` : undefined}
      autocomplete="off" spellcheck="false" />
    <button class="icon-button" type="button" aria-label={m.close()} title={m.close()} onclick={close}>
      <X size={18} aria-hidden="true" />
    </button>
  </div>
  <ul id="project-search-results" role="listbox" aria-label={m.project_search()} bind:this={list} hidden={!matches.length}>
    {#each matches as { result }, index (`${result.kind}:${result.id}`)}
      <li role="presentation">
        <button type="button" role="option" id={`project-search-option-${index}`} aria-selected={selected === index}
          tabindex="-1" onclick={() => choose(result)}>
          <result.icon size={18} aria-hidden="true" />
          <span class="result-text">
            <span class="result-title">{result.title}</span>
            <span class="result-path" title={result.path}>{result.path}</span>
          </span>
        </button>
      </li>
    {/each}
  </ul>
  {#if !matches.length}<p role="status">{m.no_results()}</p>{/if}
</dialog>

<style>
  .project-search {
    width: min(560px, calc(100% - 32px));
    max-height: min(520px, 82dvh);
    padding: 0;
  }
  .project-search[open] { display: flex; flex-direction: column; }
  .search-bar {
    display: flex;
    align-items: center;
    flex-shrink: 0;
    gap: 12px;
    padding: 8px 10px 8px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--inset);
  }
  .search-bar:focus-within { border-color: var(--border-hover); }
  .search-bar :global(svg) { flex-shrink: 0; }
  .search-bar > :global(svg) { color: var(--accent); }
  input {
    flex: 1;
    min-width: 0;
    padding: 10px 0;
    border: 0;
    outline: none;
    color: inherit;
    background: transparent;
  }
  input::placeholder { color: var(--muted); }
  .search-bar button { border: 0; color: var(--muted); background: transparent; }
  .search-bar button:hover { color: var(--accent); background: var(--surface-hover); }
  ul { min-height: 0; margin: 0; padding: 6px; list-style: none; overflow-y: auto; overscroll-behavior: contain; }
  li button {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 8px 12px;
    border: 0;
    color: inherit;
    background: transparent;
    text-align: start;
  }
  li button[aria-selected="true"], li button:hover { background: var(--surface-hover); }
  li button[aria-selected="true"] { box-shadow: inset 0 0 0 1px var(--border-hover); }
  li :global(svg) { flex-shrink: 0; color: var(--accent); }
  .result-text { display: grid; gap: 2px; min-width: 0; }
  .result-title { overflow-wrap: anywhere; }
  .result-path { overflow: hidden; color: var(--muted); font-size: .75rem; text-overflow: ellipsis; white-space: nowrap; }
  p { margin: 0; padding: 18px; color: var(--muted); }
</style>
