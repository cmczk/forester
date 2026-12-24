<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { onMount, tick } from 'svelte';
  import Copy from '@lucide/svelte/icons/copy';
  import EllipsisVertical from '@lucide/svelte/icons/ellipsis-vertical';
  import EyeOff from '@lucide/svelte/icons/eye-off';
  import FileInput from '@lucide/svelte/icons/file-input';
  import FolderOpen from '@lucide/svelte/icons/folder-open';
  import ImageUp from '@lucide/svelte/icons/image-up';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import ListMinus from '@lucide/svelte/icons/list-minus';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Plus from '@lucide/svelte/icons/plus';
  import Settings from '@lucide/svelte/icons/settings';
  import Trash from '@lucide/svelte/icons/trash';
  import { Window } from '@wailsio/runtime';
  import { ProjectService, UserSettingsService, type OpenedProject, type RecentIdea, type RecentProject } from '../bindings/changeme/internal/desktop';
  import type { Project } from '../bindings/changeme/internal/project';
  import ImageViewer from './ImageViewer.svelte';
  import PopupMenu from './PopupMenu.svelte';
  import ProjectCover from './ProjectCover.svelte';
  import ProjectWorkspace from './ProjectWorkspace.svelte';
  import UserSettings from './UserSettings.svelte';
  import WindowTitleBar from './WindowTitleBar.svelte';
  import { applyLanguage } from './locale.svelte';
  import { getLocale } from './paraglide/runtime.js';

  function projectActions({ missing, coverPreview }: ProjectCard) {
    const removeFromRecentAction = { value: 'remove-from-recent', label: m.remove_from_recent(), icon: ListMinus } as const;
    if (missing) return [removeFromRecentAction] as const;
    return [
      { value: 'open', label: m.open_project(), icon: FileInput },
      { value: 'reveal', label: m.show_in_folder(), icon: FolderOpen },
      { value: 'rename', label: m.rename_project_menu(), icon: Pencil },
      ...(coverPreview === undefined ? [] : [{
        value: 'change-cover',
        label: coverPreview ? m.change_cover_menu() : m.add_cover_menu(),
        icon: ImageUp,
      }] as const),
      { value: 'duplicate', label: m.duplicate(), icon: Copy },
      { ...removeFromRecentAction, separatorBefore: true },
      { value: 'delete', label: m.delete_project_menu(), icon: Trash, destructive: true },
    ] as const;
  }
  type ProjectAction = ReturnType<typeof projectActions>[number]['value'];
  type ProjectCard = RecentProject & { coverPreview?: string };

  const appTitle = 'Forester';
  const appVersion = '0.1.0 Dev';
  let modificationDateFormat = $derived(new Intl.DateTimeFormat(getLocale(), {
    dateStyle: 'short',
    timeStyle: 'short',
  }));
  let settingsOpen = $state(false);
  let defaultSidebarOnRight = $state(false);
  let autoPairBrackets = $state(false);
  let typewriterSound = $state(false);
  let settingsButton = $state<HTMLButtonElement>();
  let defaultDirectory = $state('');
  let recent = $state<ProjectCard[]>([]);
  let randomIdeaHidden = $state(false);
  let randomIdea = $state<RecentIdea | null>(null);
  let ideaProject = $derived(randomIdea && recent.find((project) => project.path === randomIdea?.projectPath && !project.missing));
  let current = $state<OpenedProject | null>(null);
  let projectDirty = $state(false);
  let windowTitle = $derived(current
    ? `${projectDirty ? '*' : ''}${current.project.title} (${current.project.path}) \u2027 ${appTitle}`
    : appTitle);
  let windowTitleUpdate = Promise.resolve();
  let loading = $state(true);
  let busy = $state(false);
  let refreshingRecent = false;
  let recentError = $state('');
  let projectError = $state('');
  let formError = $state('');
  let title = $state('');
  let directory = $state('');
  let useDefaultDirectory = $state(true);
  let renameTarget = $state<Project | null>(null);
  let dialog: HTMLDialogElement;
  let titleInput: HTMLInputElement;
  let startScreen = $state<HTMLElement>();
  let heading = $state<HTMLHeadingElement>();
  let contextMenu = $state.raw<{ project: ProjectCard; trigger: HTMLButtonElement; x: number; y: number; dropdown: boolean } | null>(null);
  let startMenu = $state.raw<{ note: boolean; trigger: HTMLElement; x: number; y: number }>();
  let deleteTarget = $state<Project | null>(null);
  let deleteDialog: HTMLDialogElement;
  let deleteError = $state('');
  let coverViewer: ReturnType<typeof ImageViewer>;

  $effect(() => {
    const title = windowTitle;
    document.title = title;
    windowTitleUpdate = windowTitleUpdate
      .then(() => Window.SetTitle(title))
      .catch((error) => console.error(m.window_title_failed(), error));
  });

  onMount(async () => {
    const userSettings = await Promise.allSettled([
      UserSettingsService.Language().then(applyLanguage),
      UserSettingsService.DefaultSidebarOnRight().then((onRight) => { defaultSidebarOnRight = onRight; }),
      UserSettingsService.AutoPairBrackets().then((enabled) => { autoPairBrackets = enabled; }),
      UserSettingsService.TypewriterSound().then((enabled) => { typewriterSound = enabled; }),
      UserSettingsService.RandomIdeaHidden().then((hidden) => { randomIdeaHidden = hidden; }),
    ]);
    for (const result of userSettings) {
      if (result.status === 'rejected') console.error(m.settings_load_failed(), result.reason);
    }
    try {
      defaultDirectory = await ProjectService.DefaultDirectory();
      await loadRecent();
    } catch (error) {
      recentError = errorMessage(error);
    } finally {
      loading = false;
    }
  });

  $effect(() => {
    if (current || settingsOpen) return;
    const timer = window.setInterval(refreshRecent, 2000);
    return () => window.clearInterval(timer);
  });

  $effect(() => {
    if (loading || current) return;
    randomIdea = null;
    if (randomIdeaHidden) return;
    const available = recent.filter((project) => !project.missing);
    if (!available.length) return;
    let active = true;
    void ProjectService.RandomRecentIdea().then((idea) => {
      if (active) randomIdea = idea;
    }).catch(() => {
      if (active) randomIdea = null;
    });
    return () => { active = false; };
  });

  async function loadRecent() {
    try {
      recent = (await ProjectService.RecentProjects()) ?? [];
      recentError = '';
    } catch (error) {
      recentError = errorMessage(error);
    }
  }

  async function refreshRecent() {
    if (loading || busy || current || settingsOpen || refreshingRecent || recent.length === 0) return;
    const cards = recent;
    refreshingRecent = true;
    try {
      const projects = await ProjectService.RecentProjects();
      if (busy || current || cards !== recent || !projects) return;
      const byPath = new Map(projects.map((project) => [project.path, project]));
      for (const card of cards) {
        const project = byPath.get(card.path);
        if (project && project.missing !== card.missing) {
          card.missing = project.missing;
          card.modifiedAt = project.modifiedAt;
          card.coverPreview = undefined;
        }
      }
    } catch (error) {
      console.warn(m.recent_files_check_failed(), error);
    } finally {
      refreshingRecent = false;
    }
  }

  function errorMessage(error: unknown) {
    return error instanceof Error ? error.message : String(error);
  }

  function showSettings() {
    dismissContextMenu(false);
    dismissStartMenu(false);
    settingsOpen = true;
  }

  async function closeSettings() {
    settingsOpen = false;
    await tick();
    settingsButton?.focus({ preventScroll: true });
    void refreshRecent();
  }

  function refreshLanguage() {
    projectError = '';
    if (recentError) void loadRecent();
  }

  function showCreate() {
    projectError = '';
    formError = '';
    renameTarget = null;
    title = '';
    directory = defaultDirectory;
    useDefaultDirectory = true;
    dialog.showModal();
  }

  async function chooseDirectory() {
    busy = true;
    formError = '';
    try {
      const selected = await ProjectService.SelectDirectory(directory);
      if (selected) {
        directory = selected;
        useDefaultDirectory = false;
      }
    } catch (error) {
      formError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function submitProject(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    busy = true;
    formError = '';
    try {
      if (renameTarget) {
        const path = renameTarget.path;
        const renamed = await ProjectService.Rename(path, title);
        recent = renamed.recent ?? [];
        projectError = renamed.warning;
        dialog.close();
        await tick();
        heading?.focus();
      } else {
        const opened = await ProjectService.Create(title, useDefaultDirectory ? '' : directory);
        dialog.close();
        showProject(opened);
      }
    } catch (error) {
      formError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function openProject(path?: string) {
    if (busy) return;
    busy = true;
    projectError = '';
    try {
      const selected = path ?? await ProjectService.SelectProject();
      if (selected) showProject(await ProjectService.Open(selected));
    } catch (error) {
      if (path) await loadRecent();
      if (!path || !recent.some((project) => project.path === path && project.missing)) {
        projectError = errorMessage(error);
      }
    } finally {
      busy = false;
    }
  }

  async function changeCover(path: string) {
    if (busy) return;
    busy = true;
    projectError = '';
    try {
      const { preview, modifiedAt } = await ProjectService.SelectCover(path);
      const project = recent.find((item) => item.path === path);
      if (preview && project) {
        project.coverPreview = preview;
        project.modifiedAt = modifiedAt;
      }
    } catch (error) {
      projectError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function addCover(path: string, button: HTMLButtonElement) {
    const openButton = button.closest('.recent-card')?.querySelector<HTMLButtonElement>('.project-open');
    await changeCover(path);
    await tick();
    (button.isConnected ? button : openButton)?.focus({ preventScroll: true });
  }

  function showCover(project: ProjectCard) {
    if (busy) return;
    void coverViewer.show(project.title, m.cover_alt({ title: project.title }), () => ProjectService.CoverOriginal(project.path));
  }

  function showStartMenu(event: MouseEvent | KeyboardEvent) {
    const target = event.target;
    if (event.defaultPrevented || !startScreen || !(target instanceof Element) ||
        (!startScreen.contains(target) && !target.contains(startScreen)) ||
        target.closest('.recent-card, button, a, input, textarea, select, [contenteditable="true"]')) return;
    if (event instanceof KeyboardEvent && (event.isComposing ||
        (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')))) return;
    event.preventDefault();
    if (loading || busy) return;
    dismissContextMenu(false);
    const noteText = target.closest('.start-idea')?.querySelector<HTMLElement>('.start-idea-text');
    const trigger = noteText ?? startScreen;
    const bounds = (noteText ?? heading ?? startScreen).getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    startMenu = { note: !!noteText, trigger, x: atPointer ? event.clientX : bounds.left, y: atPointer ? event.clientY : bounds.bottom };
  }

  function dismissStartMenu(restoreFocus: boolean) {
    const trigger = startMenu?.trigger;
    startMenu = undefined;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  async function chooseStartMenuAction(action: 'hide' | 'random-idea') {
    if (!startMenu || busy) return;
    dismissStartMenu(action !== 'hide');
    if (action === 'hide') startScreen?.focus({ preventScroll: true });
    const hidden = action === 'hide' || !randomIdeaHidden;
    busy = true;
    projectError = '';
    try {
      await UserSettingsService.SetRandomIdeaHidden(hidden);
      randomIdeaHidden = hidden;
    } catch (error) {
      projectError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  function showContextMenu(project: ProjectCard, trigger: HTMLButtonElement, point?: MouseEvent, dropdown = false) {
    if (busy) return;
    dismissStartMenu(false);
    const rect = trigger.getBoundingClientRect();
    const atPointer = point && (point.clientX !== 0 || point.clientY !== 0);
    contextMenu = { project, trigger, dropdown, x: atPointer ? point.clientX : rect.left, y: atPointer ? point.clientY : rect.bottom };
  }

  function toggleProjectMenu(project: ProjectCard, trigger: HTMLButtonElement) {
    if (contextMenu?.dropdown && contextMenu.trigger === trigger) dismissContextMenu(true);
    else showContextMenu(project, trigger, undefined, true);
  }

  function dismissContextMenu(restoreFocus: boolean) {
    const trigger = contextMenu?.trigger;
    contextMenu = null;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  async function chooseProjectAction(action: ProjectAction) {
    if (!contextMenu || busy) return;
    const { project, trigger } = contextMenu;
    dismissContextMenu(true);

    switch (action) {
      case 'open':
        await openProject(project.path);
        break;
      case 'reveal':
        busy = true;
        projectError = '';
        try {
          await ProjectService.Reveal(project.path);
        } catch (error) {
          projectError = errorMessage(error);
        } finally {
          busy = false;
        }
        break;
      case 'rename':
        projectError = '';
        formError = '';
        renameTarget = project;
        title = project.title;
        await tick();
        dialog.showModal();
        titleInput.select();
        break;
      case 'change-cover':
        await changeCover(project.path);
        await tick();
        trigger.focus({ preventScroll: true });
        break;
      case 'duplicate':
        busy = true;
        projectError = '';
        try {
          projectError = await ProjectService.Duplicate(project.path);
          await loadRecent();
          await tick();
          heading?.focus();
        } catch (error) {
          projectError = errorMessage(error);
        } finally {
          busy = false;
        }
        break;
      case 'remove-from-recent':
        busy = true;
        projectError = '';
        try {
          await ProjectService.RemoveFromRecent(project.path);
          recent = recent.filter((item) => item.path !== project.path);
          await tick();
          heading?.focus();
        } catch (error) {
          projectError = errorMessage(error);
        } finally {
          busy = false;
        }
        break;
      case 'delete':
        projectError = '';
        deleteError = '';
        deleteTarget = project;
        await tick();
        deleteDialog.showModal();
        break;
    }
  }

  async function deleteProject(event: SubmitEvent) {
    event.preventDefault();
    if (!deleteTarget || busy) return;
    const { path } = deleteTarget;
    busy = true;
    deleteError = '';
    try {
      projectError = await ProjectService.Delete(path);
      recent = recent.filter((project) => project.path !== path);
      deleteDialog.close();
      await tick();
      heading?.focus();
    } catch (error) {
      deleteError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  function showProject(opened: OpenedProject) {
    dismissStartMenu(false);
    projectDirty = false;
    current = opened;
  }

  async function closeProject(quit: boolean) {
    await ProjectService.CloseProject(quit);
    if (quit) return;
    await loadRecent();
    current = null;
    await tick();
    heading?.focus();
  }
</script>

<WindowTitleBar title={windowTitle} />

{#if current}
  <ProjectWorkspace opened={current} {defaultSidebarOnRight} {autoPairBrackets} {typewriterSound} onClose={closeProject}
    onDirtyChange={(dirty) => { projectDirty = dirty; }} />
{:else if settingsOpen}
  <UserSettings onBack={closeSettings} onLanguageChange={refreshLanguage} {defaultSidebarOnRight} {autoPairBrackets} {typewriterSound}
    onDefaultSidebarOnRightChange={(onRight) => { defaultSidebarOnRight = onRight; }}
    onAutoPairBracketsChange={(enabled) => { autoPairBrackets = enabled; }}
    onTypewriterSoundChange={(enabled) => { typewriterSound = enabled; }} />
{:else}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users can open the start screen menu.) -->
  <main class="start-screen" bind:this={startScreen} tabindex="0" aria-labelledby="start-screen-title">
    <div class="page-heading">
      <h1 id="start-screen-title" bind:this={heading} tabindex="-1">{m.projects()}</h1>
      <div class="page-heading-actions">
        <button class="icon-button" type="button" title={m.create_project()} aria-label={m.create_project()}
          onclick={showCreate} disabled={loading || busy}>
          <Plus size={20} aria-hidden="true" />
        </button>
        <button class="icon-button" type="button" title={m.open_project()} aria-label={m.open_project()}
          onclick={() => openProject()} disabled={loading || busy}>
          <FolderOpen size={20} aria-hidden="true" />
        </button>
      </div>
    </div>

    {#if !randomIdeaHidden && randomIdea && ideaProject}
      <section class="start-idea" aria-labelledby="start-idea-title">
        <header class="start-idea-header">
          <h2 id="start-idea-title"><Lightbulb size={17} aria-hidden="true" /> {m.random_idea_note()}</h2>
          <p>{ideaProject.title}</p>
        </header>
        <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users can scroll longer notes.) -->
        <div class="start-idea-text" role="region" aria-label={m.idea_note()} tabindex="0">{randomIdea.text}</div>
      </section>
    {/if}

    <section aria-label={m.recent_projects()}>
      {#if projectError}<p class="error" role="alert">{projectError}</p>{/if}
      {#if recentError}<p class="error" role="alert">{recentError}</p>{/if}
      <ul class="project-grid" role="list">
        {#each recent as project (project.path)}
          {@const menuOpen = contextMenu?.project.path === project.path}
          {@const dropdownOpen = menuOpen && !!contextMenu?.dropdown}
          <li class="project-card recent-card" oncontextmenu={(event) => {
            event.preventDefault();
            const trigger = event.currentTarget.querySelector<HTMLButtonElement>('.project-open');
            if (trigger) showContextMenu(project, trigger, event);
          }}>
            {#if project.missing}
              <div class="project-cover" aria-hidden="true"></div>
            {:else}
              <ProjectCover path={project.path} title={project.title} bind:preview={project.coverPreview}
                disabled={busy} onOpen={() => showCover(project)}>
                {#snippet empty()}
                  <button class="project-cover-add secondary" type="button" disabled={busy}
                    onclick={(event) => addCover(project.path, event.currentTarget)}>
                    <ImageUp size={20} aria-hidden="true" />
                    <span>{m.add_cover()}</span>
                  </button>
                {/snippet}
              </ProjectCover>
            {/if}
            <button class="project-open" type="button" onclick={() => { if (!project.missing) void openProject(project.path); }} disabled={busy}
              aria-disabled={project.missing || undefined}
              aria-haspopup="menu" aria-expanded={menuOpen && !dropdownOpen}
              aria-controls={menuOpen && !dropdownOpen ? 'project-context-menu' : undefined}
              onkeydown={(event) => {
                if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) {
                  event.preventDefault();
                  showContextMenu(project, event.currentTarget);
                }
              }}>
              <span class="card-content">
                <span class="card-title" title={project.title}>{project.title}</span>
                <span class="card-path" title={project.path}>{project.path}</span>
              </span>
              {#if project.missing}
                <span class="card-modified">{m.file_missing()}</span>
              {:else if project.modifiedAt}
                <span class="card-modified">
                  {m.modified()}
                  <time datetime={project.modifiedAt}>{modificationDateFormat.format(new Date(project.modifiedAt))}</time>
                </span>
              {/if}
            </button>
            <button class="project-menu-trigger icon-button" type="button" title={m.project_actions()}
              aria-label={m.project_actions_for({ title: project.title })} aria-haspopup="menu" aria-expanded={dropdownOpen}
              aria-controls={dropdownOpen ? 'project-context-menu' : undefined} disabled={busy}
              onclick={(event) => toggleProjectMenu(project, event.currentTarget)}>
              <EllipsisVertical size={20} aria-hidden="true" />
            </button>
          </li>
        {/each}
      </ul>
      {#if loading}
        <p class="empty" role="status">{m.projects_loading()}</p>
      {/if}
    </section>
    <footer class="start-footer">
      <span class="app-version">{appTitle} {appVersion}</span>
      <button class="settings-button icon-button secondary" type="button" bind:this={settingsButton}
        title={m.settings()} aria-label={m.settings()} onclick={showSettings} disabled={loading || busy}>
        <Settings size={20} aria-hidden="true" />
      </button>
    </footer>
  </main>
  {#if contextMenu}
    {#key contextMenu}
      <PopupMenu id="project-context-menu" label={m.project_actions()} items={projectActions(contextMenu.project)} origin={contextMenu}
        anchor={contextMenu.dropdown ? contextMenu.trigger : undefined} alignRight={contextMenu.dropdown}
        onChoose={chooseProjectAction} onDismiss={dismissContextMenu} />
    {/key}
  {/if}
  {#if startMenu}
    {#key startMenu}
      <PopupMenu id={startMenu.note ? 'start-idea-menu' : 'start-screen-menu'}
        label={startMenu.note ? m.random_idea_note() : m.start_screen_sections()}
        items={startMenu.note ? [{ value: 'hide', label: m.hide(), icon: EyeOff }]
          : [{ value: 'random-idea', label: m.random_idea_note(), icon: Lightbulb, checked: !randomIdeaHidden }]}
        origin={startMenu} onChoose={chooseStartMenuAction} onDismiss={dismissStartMenu} />
    {/key}
  {/if}
{/if}

<svelte:body oncontextmenu={showStartMenu} />
<svelte:window onfocus={refreshRecent} onkeydown={showStartMenu} />

<dialog bind:this={dialog} aria-labelledby="project-form-title" oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={submitProject}>
    <h2 id="project-form-title">{renameTarget ? m.rename_project() : m.create_project()}</h2>
    <div class="form-fields">
      <div class="floating-field">
        <input class="floating-control" id="project-title" type="text" placeholder=" " bind:this={titleInput} bind:value={title}
          autocomplete="off" required disabled={busy}
          aria-describedby={renameTarget && formError ? 'project-form-error' : undefined} oninput={() => { formError = ''; }} />
        <label class="floating-label" for="project-title">{m.project_title()}</label>
      </div>
      {#if !renameTarget}
        <div class="directory-field">
          <div class="floating-field">
            <input class="floating-control" id="project-directory" type="text" placeholder=" " bind:value={directory} title={directory}
              autocomplete="off" autocapitalize="off" spellcheck="false" required disabled={busy}
              aria-describedby={formError ? 'project-form-error' : undefined}
              oninput={() => { useDefaultDirectory = false; formError = ''; }} />
            <label class="floating-label" for="project-directory">{m.project_folder()}</label>
          </div>
          <button class="secondary" type="button" onclick={chooseDirectory} disabled={busy} aria-label={m.choose_project_folder()}>
            {m.choose()}
          </button>
        </div>
      {/if}
    </div>

    {#if formError}<p id="project-form-error" class="error" role="alert">{formError}</p>{/if}
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => dialog.close()} disabled={busy}>{m.cancel()}</button>
      <button class="primary" type="submit"
        disabled={busy || !title.trim() || (!renameTarget && !directory.trim())}>
        {renameTarget ? m.rename() : m.create()}
      </button>
    </div>
  </form>
</dialog>

<ImageViewer bind:this={coverViewer} closeLabel={m.close_cover()} loadingLabel={m.cover_loading()} errorLabel={m.cover_display_failed()} />

<dialog bind:this={deleteDialog} aria-labelledby="delete-title" aria-describedby="delete-description"
  oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={deleteProject}>
    <h2 id="delete-title">{m.delete_project_confirm({ title: deleteTarget?.title ?? '' })}</h2>
    <p id="delete-description">{m.delete_project_description()}</p>
    <p class="delete-path">{deleteTarget?.path}</p>
    {#if deleteError}<p class="error" role="alert">{deleteError}</p>{/if}
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => deleteDialog.close()} disabled={busy}>{m.cancel()}</button>
      <button class="danger" type="submit" disabled={busy}>{m.delete()}</button>
    </div>
  </form>
</dialog>

<style>
  .start-screen {
    display: flex;
    flex-direction: column;
    min-height: calc(100dvh - var(--window-titlebar-height));
    padding-bottom: max(var(--page-top-padding), env(safe-area-inset-bottom));
  }
  .start-screen:focus-visible { outline: 1px solid var(--accent); outline-offset: -2px; }

  .start-idea {
    display: grid;
    gap: 10px;
    margin-bottom: 20px;
    padding: 14px 18px;
    border: 1px solid var(--border);
    background: var(--surface);
  }
  .start-idea-header { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 4px 16px; }
  .start-idea-header h2 { display: flex; align-items: center; gap: 8px; margin: 0; font-size: .9rem; }
  .start-idea-header h2 :global(svg) { flex-shrink: 0; color: var(--accent); }
  .start-idea-header p { margin: 0; color: var(--muted); font-size: .85rem; overflow-wrap: anywhere; }
  .start-idea-text { max-block-size: 9em; overflow: auto; line-height: 1.5; white-space: pre-wrap; overflow-wrap: anywhere; }
  .start-idea-text:focus-visible { outline: 1px solid var(--accent); outline-offset: 3px; }

  .start-footer {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    margin-top: auto;
    padding-top: 32px;
  }

  .app-version {
    color: color-mix(in srgb, var(--muted) 70%, var(--canvas));
    font-size: .875rem;
    line-height: 1.4;
  }
</style>
