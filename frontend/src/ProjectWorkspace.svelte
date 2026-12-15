<script lang="ts">
  import { flushSync, onMount, tick, untrack } from 'svelte';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import BookText from '@lucide/svelte/icons/book-text';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import PanelLeftClose from '@lucide/svelte/icons/panel-left-close';
  import PanelLeftOpen from '@lucide/svelte/icons/panel-left-open';
  import Plus from '@lucide/svelte/icons/plus';
  import SquareMinus from '@lucide/svelte/icons/square-minus';
  import SquarePlus from '@lucide/svelte/icons/square-plus';
  import { Events } from '@wailsio/runtime';
  import { ProjectService, type OpenedProject } from '../bindings/changeme/internal/desktop';
  import type { Book } from '../bindings/changeme/internal/project';
  import BookEditor, { type BookHeading } from './BookEditor.svelte';

  let { opened, onClose, onDirtyChange }: {
    opened: OpenedProject;
    onClose: (quit: boolean) => Promise<void>;
    onDirtyChange: (dirty: boolean) => void;
  } = $props();

  const project = untrack(() => opened);
  let books = $state<Book[]>(project.books ?? []);
  let activeID = $state(project.books?.[0]?.id ?? '');
  let activeBook = $derived(books.find((book) => book.id === activeID));
  const expandedBooks = new SvelteSet<string>();
  const bookHeadings = new SvelteMap<string, BookHeading[]>();
  let revision = project.revision;
  let edits = $state(0);
  let savedEdits = $state(0);
  let dirty = $derived(edits !== savedEdits);
  let saving = $state(false);
  let saveError = $state('');
  let saveTimer: ReturnType<typeof setTimeout>;
  let inFlight: Promise<boolean> | undefined;
  let leaving = $state(false);
  let quitAfterDiscard = false;

  const minSidebarWidth = 195;
  let workspaceWidth = $state(window.innerWidth);
  let sidebarWidth = $state(250);
  let sidebarCollapsed = $state(false);
  let sidebarToggleLabel = $derived(sidebarCollapsed ? 'Развернуть боковую панель' : 'Свернуть боковую панель');
  let maxSidebarWidth = $derived(Math.min(560, Math.max(minSidebarWidth, workspaceWidth - 360)));
  let visibleSidebarWidth = $derived(Math.min(sidebarWidth, maxSidebarWidth));
  let sidebarDrag = $state.raw<{ handle: HTMLElement; pointerId: number; startX: number; startWidth: number }>();

  const initialEditorZoom = project.editorZoom ?? 100;
  let editorZoom = $state(initialEditorZoom);
  let savedEditorZoom = initialEditorZoom;
  let zoomSave: Promise<void> | undefined;
  let zoomSaveError = $state('');
  let focusMode = $state(false);
  let showFocusHint = $state(false);
  let focusHintTimer: ReturnType<typeof setTimeout>;
  let panel = $state<HTMLElement>();
  let bookEditor = $state<ReturnType<typeof BookEditor>>();
  let addBookDialog: HTMLDialogElement;
  let discardDialog: HTMLDialogElement;
  let newBookTitle = $state('');
  let titleEdit = $state<{ book: Book; draft: string }>();
  let titleInput = $state<HTMLInputElement>();
  let titleButton = $state<HTMLButtonElement>();

  $effect(() => { onDirtyChange(dirty); });

  onMount(() => {
    const unsubscribe = Events.On('forester:close-requested', () => void leave(true));
    return () => {
      unsubscribe();
      clearTimeout(saveTimer);
      clearTimeout(focusHintTimer);
    };
  });

  function resizeSidebar(width: number) {
    sidebarWidth = Math.min(maxSidebarWidth, Math.max(minSidebarWidth, width));
  }

  function startSidebarDrag(event: PointerEvent & { currentTarget: HTMLElement }) {
    if (event.button !== 0 || !event.isPrimary || sidebarDrag) return;
    event.preventDefault();
    const handle = event.currentTarget;
    handle.setPointerCapture(event.pointerId);
    sidebarDrag = { handle, pointerId: event.pointerId, startX: event.clientX, startWidth: visibleSidebarWidth };
  }

  function moveSidebarDrag(event: PointerEvent) {
    if (sidebarDrag?.pointerId !== event.pointerId) return;
    if (!(event.buttons & 1)) {
      endSidebarDrag(event);
      return;
    }
    resizeSidebar(sidebarDrag.startWidth + event.clientX - sidebarDrag.startX);
  }

  function endSidebarDrag(event?: PointerEvent) {
    const drag = sidebarDrag;
    if (!drag || (event && event.pointerId !== drag.pointerId)) return;
    sidebarDrag = undefined;
    if (drag.handle.hasPointerCapture(drag.pointerId)) drag.handle.releasePointerCapture(drag.pointerId);
  }

  function toggleSidebar() {
    endSidebarDrag();
    sidebarCollapsed = !sidebarCollapsed;
  }

  function toggleFocusMode() {
    if (!activeBook || leaving || addBookDialog.open || discardDialog.open) return;
    commitTitleEdit();
    endSidebarDrag();
    bookEditor?.focusText();
    focusMode = !focusMode;
    showFocusHint = focusMode;
    clearTimeout(focusHintTimer);
    if (focusMode) focusHintTimer = setTimeout(() => { showFocusHint = false; }, 3000);
  }

  function useEditorShortcut(event: KeyboardEvent) {
    if (!activeBook || addBookDialog.open || discardDialog.open) return;
    if (bookEditor?.useZoomShortcut(event)) return;

    const exitWithEscape = event.key === 'Escape' && focusMode && !bookEditor?.isEnteringUnicode();
    if (event.key !== 'F12' && !exitWithEscape) return;
    if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey || event.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    if (!event.repeat) toggleFocusMode();
  }

  function resizeSidebarWithKey(event: KeyboardEvent) {
    let width: number;
    switch (event.key) {
      case 'ArrowLeft': width = visibleSidebarWidth - 16; break;
      case 'ArrowRight': width = visibleSidebarWidth + 16; break;
      case 'Home': width = minSidebarWidth; break;
      case 'End': width = maxSidebarWidth; break;
      default: return;
    }
    event.preventDefault();
    resizeSidebar(width);
  }

  function recordEdit() {
    edits += 1;
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => void save(), 1000);
  }

  function changeEditorZoom(value: number) {
    if (editorZoom === value) return;
    editorZoom = value;
    void saveEditorZoom();
  }

  function saveEditorZoom() {
    if (editorZoom === savedEditorZoom) return zoomSave;
    zoomSave ??= writeEditorZoom().finally(() => { zoomSave = undefined; });
    return zoomSave;
  }

  async function writeEditorZoom() {
    zoomSaveError = '';
    try {
      while (editorZoom !== savedEditorZoom) {
        const zoom = editorZoom;
        await ProjectService.SetEditorZoom(project.project.path, zoom);
        savedEditorZoom = zoom;
      }
    } catch (error) {
      zoomSaveError = `Не удалось сохранить масштаб. ${error instanceof Error ? error.message : String(error)}`;
    }
  }

  function editBook(id: string, html: string) {
    const book = books.find((book) => book.id === id);
    if (book && book.html !== html) {
      book.html = html;
      recordEdit();
    }
  }

  function save() {
    clearTimeout(saveTimer);
    inFlight ??= savePending().finally(() => { inFlight = undefined; });
    return inFlight;
  }

  async function savePending() {
    if (!dirty) return true;
    saving = true;
    saveError = '';
    try {
      while (dirty) {
        const savingEdits = edits;
        revision = await ProjectService.Save(project.project.path, revision, $state.snapshot(books));
        savedEdits = savingEdits;
      }
      return true;
    } catch (error) {
      saveError = error instanceof Error ? error.message : String(error);
      return false;
    } finally {
      saving = false;
    }
  }

  function selectBook(id: string) {
    if (activeID === id) return;
    commitTitleEdit();
    activeID = id;
    if (panel) panel.scrollTop = 0;
  }

  function toggleBook(id: string) {
    selectBook(id);
    if (expandedBooks.has(id)) expandedBooks.delete(id);
    else expandedBooks.add(id);
  }

  function updateBookHeadings(id: string, headings: BookHeading[]) {
    const previous = bookHeadings.get(id);
    if (previous?.length !== headings.length || headings.some(({ text, level }, index) => {
      return text !== previous[index].text || level !== previous[index].level;
    })) {
      bookHeadings.set(id, headings);
    }
  }

  async function openBookHeading(id: string, index: number) {
    selectBook(id);
    await tick();
    if (activeID === id && panel) bookEditor?.goToHeading(index, panel);
  }

  function navigateBooks(event: KeyboardEvent, index: number) {
    let target: number;
    switch (event.key) {
      case 'ArrowDown': target = (index + 1) % books.length; break;
      case 'ArrowUp': target = (index + books.length - 1) % books.length; break;
      case 'Home': target = 0; break;
      case 'End': target = books.length - 1; break;
      default: return;
    }
    event.preventDefault();
    selectBook(books[target].id);
    document.getElementById(`book-button-${books[target].id}`)?.focus();
  }

  function startTitleEdit(book: Book) {
    flushSync(() => { titleEdit = { book, draft: book.title }; });
    titleInput?.focus({ preventScroll: true });
    titleInput?.select();
  }

  function commitTitleEdit() {
    if (!titleEdit) return;
    const { book, draft } = titleEdit;
    titleEdit = undefined;
    const title = draft.trim();
    if (title && title !== book.title) {
      book.title = title;
      recordEdit();
    }
  }

  function commitOnOutsidePointer(event: PointerEvent) {
    if (titleEdit && event.target !== titleInput) commitTitleEdit();
  }

  async function handleTitleKey(event: KeyboardEvent) {
    if (event.isComposing || (event.key !== 'Enter' && event.key !== 'Escape')) return;
    event.preventDefault();
    if (event.key === 'Enter') commitTitleEdit();
    else titleEdit = undefined;
    await tick();
    titleButton?.focus({ preventScroll: true });
  }

  function showAddBook() {
    newBookTitle = '';
    addBookDialog.showModal();
  }

  function addBook(event: SubmitEvent) {
    event.preventDefault();
    const title = newBookTitle.trim();
    if (!title) return;
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    const id = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
    books.push({ id, title, html: '' });
    selectBook(id);
    recordEdit();
    addBookDialog.close();
  }

  async function leave(quit: boolean) {
    if (leaving || discardDialog.open) return;
    commitTitleEdit();
    leaving = true;
    try {
      if (await save()) {
        await saveEditorZoom();
        await onClose(quit);
      } else {
        quitAfterDiscard = quit;
        discardDialog.showModal();
      }
    } finally {
      leaving = false;
    }
  }

  async function discardAndLeave() {
    clearTimeout(saveTimer);
    leaving = true;
    discardDialog.close();
    try {
      await saveEditorZoom();
      await onClose(quitAfterDiscard);
    } finally {
      leaving = false;
    }
  }

  function useSaveShortcut(event: KeyboardEvent) {
    if ((event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && event.code === 'KeyS') {
      event.preventDefault();
      if (!leaving && !discardDialog.open) {
        commitTitleEdit();
        void save();
      }
    }
  }
</script>

<svelte:window onkeydowncapture={useEditorShortcut} onkeydown={useSaveShortcut} onpointerdowncapture={commitOnOutsidePointer}
  onpointermovecapture={moveSidebarDrag} onpointerupcapture={endSidebarDrag} onpointercancelcapture={endSidebarDrag}
  onblur={() => endSidebarDrag()} onresize={() => endSidebarDrag()} />

<div class="workspace" class:sidebar-collapsed={sidebarCollapsed} class:resizing={sidebarDrag !== undefined} class:focus-mode={focusMode}
  bind:clientWidth={workspaceWidth} style:--sidebar-width={`${visibleSidebarWidth}px`}>
  <aside class="sidebar" id="project-sidebar" aria-label="Проект" hidden={focusMode}>
    {#if !sidebarCollapsed}
      <div class="project-heading">
        <button class="back" type="button" aria-label="К проектам" onclick={() => leave(false)} disabled={leaving}>
          <ArrowLeft size={18} aria-hidden="true" />
        </button>
        <p class="project-name" title={project.project.path}>{project.project.title}</p>
      </div>
    {/if}

    <details class="sidebar-books" id="project-books" hidden={sidebarCollapsed} open>
      <summary id="books-heading">
        <SquarePlus class="books-expand" size={15} aria-hidden="true" />
        <SquareMinus class="books-collapse" size={15} aria-hidden="true" />
        Книги
      </summary>
      <nav aria-labelledby="books-heading">
        <ul class="book-list">
          {#each books as book, index (book.id)}
            {@const expanded = expandedBooks.has(book.id)}
            <li>
              <button type="button" class="book-button" id={`book-button-${book.id}`} aria-controls={`book-outline-${book.id}`}
                aria-expanded={expanded} aria-current={book.id === activeID ? 'true' : undefined} disabled={leaving}
                onclick={() => toggleBook(book.id)} onkeydown={(event) => navigateBooks(event, index)} title={book.title}>
                <BookText size={16} aria-hidden="true" />
                <span class="book-name">{book.title}</span>
                <ChevronRight class="book-caret" size={14} aria-hidden="true" />
              </button>
              <ul class="book-outline" id={`book-outline-${book.id}`} hidden={!expanded}>
                {#if expanded}
                  {#each bookHeadings.get(book.id) ?? [] as heading, headingIndex}
                    {@const label = heading.text || 'Заголовок без текста'}
                    <li>
                      <button type="button" class="heading-button" style:padding-inline-start={`${8 + (heading.level - 1) * 12}px`}
                        aria-label={`Заголовок ${heading.level}. ${label}`} disabled={leaving}
                        onclick={() => openBookHeading(book.id, headingIndex)}>{label}</button>
                    </li>
                  {:else}
                    <li class="empty-outline">В книге пока нет заголовков</li>
                  {/each}
                {/if}
              </ul>
            </li>
          {/each}
        </ul>
      </nav>
      <button class="new-book" type="button" onclick={showAddBook} disabled={leaving}>
        <Plus size={16} aria-hidden="true" /> Добавить книгу
      </button>
    </details>

    <button class="sidebar-toggle" type="button" aria-label={sidebarToggleLabel} title={sidebarToggleLabel} aria-controls="project-books"
      aria-expanded={!sidebarCollapsed} onclick={toggleSidebar}>
      {#if sidebarCollapsed}
        <PanelLeftOpen size={18} aria-hidden="true" />
      {:else}
        <PanelLeftClose size={18} aria-hidden="true" />
      {/if}
    </button>
  </aside>

  {#if !sidebarCollapsed && !focusMode}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (The separator supports keyboard resizing.) -->
    <div class="sidebar-resizer" role="separator" tabindex="0" aria-label="Ширина боковой панели"
      aria-controls="project-sidebar" aria-orientation="vertical" aria-valuemin={minSidebarWidth} aria-valuemax={maxSidebarWidth}
      aria-valuenow={Math.round(visibleSidebarWidth)} onpointerdown={startSidebarDrag}
      onlostpointercapture={endSidebarDrag} onkeydown={resizeSidebarWithKey}></div>
  {/if}

  {#if activeBook}
    <main class="writing-area">
      <header class="book-header" hidden={focusMode}>
        <h1>
          <span class="book-title-field">
            <span class="book-title-measure" aria-hidden="true">{titleEdit?.draft ?? activeBook.title}</span>
            {#if titleEdit}
              <input class="book-title-input" type="text" aria-label="Название книги" autocomplete="off"
                enterkeyhint="done" bind:this={titleInput} bind:value={titleEdit.draft} onblur={commitTitleEdit} onkeydown={handleTitleKey} />
            {:else}
              <button class="book-title-button" type="button" bind:this={titleButton} title={activeBook.title}
                aria-label={`Изменить название книги «${activeBook.title}»`} onclick={() => startTitleEdit(activeBook)} disabled={leaving}>
                {activeBook.title}
              </button>
            {/if}
          </span>
        </h1>
        <span class="save-status" role="status">{saving ? 'Сохранение…' : dirty ? 'Есть изменения' : 'Сохранено'}</span>
        {#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
        {#if zoomSaveError}<p class="error" role="alert">{zoomSaveError}</p>{/if}
        {#if project.warning}<p class="error" role="alert">{project.warning}</p>{/if}
      </header>
      <section class="writing-panel" id="book-text" aria-label={activeBook.title} bind:this={panel}>
        {#key activeBook.id}
          {@const book = activeBook}
          <BookEditor bind:this={bookEditor} html={book.html} onChange={(html) => editBook(book.id, html)}
            onHeadingsChange={(headings) => updateBookHeadings(book.id, headings)} disabled={leaving}
            bind:zoom={() => editorZoom, changeEditorZoom} {focusMode} onFocusMode={toggleFocusMode} />
        {/key}
      </section>
      <div class="focus-hint" role="status">
        {#if showFocusHint}<p>Чтобы выйти из режима фокуса, нажмите <kbd>F12</kbd> или <kbd>Escape</kbd></p>{/if}
      </div>
    </main>
  {/if}
</div>

<dialog bind:this={addBookDialog} aria-labelledby="book-dialog-title">
  <form onsubmit={addBook}>
    <h2 id="book-dialog-title">Добавить книгу</h2>
    <label for="book-title">Название книги</label>
    <input id="book-title" type="text" bind:value={newBookTitle} autocomplete="off" required />
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => addBookDialog.close()}>Отмена</button>
      <button class="primary" type="submit" disabled={!newBookTitle.trim()}>Добавить</button>
    </div>
  </form>
</dialog>

<dialog bind:this={discardDialog} aria-labelledby="discard-title">
  <h2 id="discard-title">Изменения не сохранены</h2>
  <p>{saveError}</p>
  <div class="dialog-actions">
    <button class="secondary" type="button" onclick={() => discardDialog.close()}>Вернуться в редактор</button>
    <button class="secondary" type="button" onclick={discardAndLeave}>Закрыть без сохранения</button>
  </div>
</dialog>

<style>
  .workspace {
    --sidebar-resizer-width: 10px;
    position: relative;
    display: grid;
    grid-template-columns: calc(var(--sidebar-width) - var(--sidebar-resizer-width)) var(--sidebar-resizer-width) minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
    height: 100dvh;
  }
  .sidebar-collapsed, .focus-mode { grid-template-columns: minmax(0, 1fr); }
  .sidebar {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    background: var(--inset);
  }
  .sidebar[hidden], .book-header[hidden] { display: none; }
  .sidebar-collapsed .sidebar {
    position: absolute;
    z-index: 2;
    inset-inline-start: 10px;
    inset-block-end: 20px;
    background: transparent;
  }
  .project-heading { display: flex; flex: none; align-items: center; gap: 12px; padding: 22px 16px 0; }
  .back, .sidebar-toggle {
    display: grid;
    flex-shrink: 0;
    place-items: center;
    width: 36px;
    height: 36px;
    padding: 0;
    border: 1px solid var(--border);
    color: var(--accent);
    background: var(--surface);
  }
  :is(.back, .sidebar-toggle):hover:enabled { border-color: var(--border-hover); background: var(--surface-hover); }
  .sidebar-toggle {
    align-self: flex-end;
    margin-block: auto 10px;
    margin-inline-end: 16px;
  }
  .sidebar-collapsed .sidebar-toggle { margin: 0; }
  .sidebar-resizer {
    display: grid;
    place-items: center;
    background: linear-gradient(var(--border), var(--border)) center / 1px 100% no-repeat var(--inset);
    cursor: col-resize;
    touch-action: none;
  }
  .sidebar-resizer::before {
    width: 3px;
    height: 24px;
    background: var(--border-hover);
    pointer-events: none;
    content: '';
  }
  .resizing .sidebar-resizer::before { background: var(--accent); }
  @media (hover: hover) {
    .sidebar-resizer:hover::before { background: var(--accent); }
  }
  .sidebar-resizer:focus-visible { outline: none; }
  .sidebar-resizer:focus-visible::before {
    outline: 1px solid var(--accent);
    outline-offset: 2px;
  }
  .resizing { cursor: col-resize; user-select: none; }
  .resizing :global(*) { cursor: inherit !important; }
  .project-name { min-width: 0; margin: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 720; }
  .sidebar-books { min-height: 0; overflow: auto; padding: 30px 16px 10px; }
  summary {
    display: flex;
    align-items: center;
    gap: 9px;
    margin: 0 0 12px;
    list-style: none;
    cursor: pointer;
    font-size: 0.9rem;
    font-weight: 680;
  }
  summary::-webkit-details-marker { display: none; }
  summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
  summary :global(svg) { flex-shrink: 0; color: var(--accent); }
  details[open] summary :global(.books-expand),
  details:not([open]) summary :global(.books-collapse) { display: none; }
  .book-list, .book-outline { padding: 0; border-left: 1px solid var(--border); list-style: none; }
  .book-list { display: grid; gap: 3px; margin: 0 0 0 8px; }
  .book-outline { margin: 2px 0 4px 17px; }
  .book-button, .new-book {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    min-height: 38px;
    padding: 7px 10px;
    border: 0;
    color: var(--muted);
    background: transparent;
    text-align: left;
    font-size: 0.875rem;
  }
  .book-button { width: 100%; padding-inline-end: 14px; }
  .book-button[aria-current='true'] {
    box-shadow: inset 2px 0 var(--accent);
    color: var(--accent);
    background: var(--surface-hover);
  }
  :is(.book-button, .heading-button, .new-book):hover:enabled { color: var(--accent); background: var(--surface-hover); }
  .book-name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  :is(.book-button, .new-book) :global(svg) { flex-shrink: 0; }
  .book-button[aria-expanded='true'] :global(.book-caret) { transform: rotate(90deg); }
  .heading-button, .empty-outline { padding: 6px 8px; color: var(--muted); font-size: 0.8rem; overflow-wrap: anywhere; }
  .heading-button { width: 100%; min-height: 30px; border: 0; background: transparent; text-align: left; }
  .new-book { width: 100%; margin-top: 8px; color: var(--accent); font-weight: 620; }
  .writing-area {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    max-width: none;
    min-height: 0;
    padding: 0;
  }
  .focus-mode .writing-area { grid-template-rows: minmax(0, 1fr); }
  .book-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px 24px;
    padding: 14px clamp(16px, 3vw, 36px);
    border-bottom: 1px solid var(--border);
  }
  .book-header h1 { flex: 1 1 200px; min-width: 0; font-size: 1.3rem; line-height: 1.25; letter-spacing: -.025em; }
  .book-title-field { position: relative; display: block; width: fit-content; min-width: min(4ch, 100%); max-width: 100%; }
  .book-title-button, .book-title-measure, .book-title-input {
    min-height: 36px;
    padding: 4px 8px;
    border: 1px solid transparent;
    letter-spacing: inherit;
  }
  .book-title-measure { display: block; padding-inline-end: 10px; overflow: hidden; white-space: pre; visibility: hidden; }
  .book-title-button, .book-title-input { position: absolute; inset: 0; width: 100%; height: 100%; }
  .book-title-button {
    color: inherit;
    background: transparent;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: pre;
  }
  .book-title-button:enabled { cursor: text; }
  .book-title-button:hover:enabled, .book-title-input { border-color: var(--border-hover); }
  .book-title-input:focus { border-color: var(--accent); outline: none; }
  .save-status { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .book-header .error { width: 100%; margin: 0; }
  .writing-panel { overflow: auto; }
  .focus-hint {
    position: absolute;
    z-index: 3;
    inset: 12px 16px auto;
    display: flex;
    justify-content: center;
    pointer-events: none;
  }
  .focus-hint p {
    margin: 0;
    padding: 8px 14px;
    border: 1px solid var(--border);
    background: var(--surface);
    font-size: .875rem;
    text-align: center;
  }
  .focus-hint kbd { color: var(--accent); }

  @media (max-width: 680px) {
    .workspace:not(.sidebar-collapsed, .focus-mode) { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr); }
    .workspace:not(.sidebar-collapsed, .focus-mode) .sidebar { max-height: 36vh; border-bottom: 1px solid var(--border); }
    .sidebar-resizer { display: none; }
    .project-heading { padding-top: 10px; }
    .sidebar-books { padding-block: 10px; }
    .book-button { min-height: 32px; }
    .new-book { min-height: 30px; margin-top: 4px; }
  }
</style>
