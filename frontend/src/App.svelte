<script lang="ts">
  import { onMount, tick } from 'svelte';
  import Copy from '@lucide/svelte/icons/copy';
  import EllipsisVertical from '@lucide/svelte/icons/ellipsis-vertical';
  import FileInput from '@lucide/svelte/icons/file-input';
  import FolderOpen from '@lucide/svelte/icons/folder-open';
  import ImageUp from '@lucide/svelte/icons/image-up';
  import ListMinus from '@lucide/svelte/icons/list-minus';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Plus from '@lucide/svelte/icons/plus';
  import Trash from '@lucide/svelte/icons/trash';
  import X from '@lucide/svelte/icons/x';
  import { Window } from '@wailsio/runtime';
  import { ProjectService, type OpenedProject, type RecentProject } from '../bindings/changeme/internal/desktop';
  import type { Project } from '../bindings/changeme/internal/project';
  import PopupMenu from './PopupMenu.svelte';
  import ProjectCover from './ProjectCover.svelte';
  import ProjectWorkspace from './ProjectWorkspace.svelte';

  const removeFromRecentAction = { value: 'remove-from-recent', label: 'Убрать из списка', icon: ListMinus } as const;

  function projectActions({ missing, coverPreview }: ProjectCard) {
    if (missing) return [removeFromRecentAction] as const;
    return [
      { value: 'open', label: 'Открыть проект', icon: FileInput },
      { value: 'reveal', label: 'Показать в папке', icon: FolderOpen },
      { value: 'rename', label: 'Переименовать проект…', icon: Pencil },
      ...(coverPreview === undefined ? [] : [{
        value: 'change-cover',
        label: coverPreview ? 'Заменить обложку…' : 'Добавить обложку…',
        icon: ImageUp,
      }] as const),
      { value: 'duplicate', label: 'Дублировать', icon: Copy },
      { ...removeFromRecentAction, separatorBefore: true },
      { value: 'delete', label: 'Удалить проект…', icon: Trash, destructive: true },
    ] as const;
  }
  type ProjectAction = ReturnType<typeof projectActions>[number]['value'];
  type ProjectCard = RecentProject & { coverPreview?: string };

  const appTitle = 'Forester';
  const appVersion = '0.1.0 Dev';
  const modificationDateFormat = new Intl.DateTimeFormat('ru-RU', {
    dateStyle: 'short',
    timeStyle: 'short',
  });
  let defaultDirectory = $state('');
  let recent = $state<ProjectCard[]>([]);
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
  let heading = $state<HTMLHeadingElement>();
  let contextMenu = $state.raw<{ project: ProjectCard; trigger: HTMLButtonElement; x: number; y: number; dropdown: boolean } | null>(null);
  let deleteTarget = $state<Project | null>(null);
  let deleteDialog: HTMLDialogElement;
  let deleteError = $state('');
  let coverDialog: HTMLDialogElement;
  let coverViewer = $state.raw<{ title: string; source?: string; error?: string } | null>(null);

  $effect(() => {
    const title = windowTitle;
    document.title = title;
    windowTitleUpdate = windowTitleUpdate
      .then(() => Window.SetTitle(title))
      .catch((error) => console.error('Не удалось изменить заголовок окна', error));
  });

  onMount(async () => {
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
    if (current) return;
    const timer = window.setInterval(refreshRecent, 2000);
    return () => window.clearInterval(timer);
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
    if (loading || busy || current || refreshingRecent || recent.length === 0) return;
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
      console.warn('Не удалось проверить файлы недавних проектов', error);
    } finally {
      refreshingRecent = false;
    }
  }

  function errorMessage(error: unknown) {
    return error instanceof Error ? error.message : String(error);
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

  async function showCover(project: ProjectCard) {
    if (busy || coverDialog.open) return;
    const request = { title: project.title };
    coverViewer = request;
    coverDialog.showModal();
    try {
      const source = await ProjectService.CoverOriginal(project.path);
      if (coverDialog.open && coverViewer === request) coverViewer = { ...request, source };
    } catch (error) {
      if (coverDialog.open && coverViewer === request) coverViewer = { ...request, error: errorMessage(error) };
    }
  }

  function showContextMenu(project: ProjectCard, trigger: HTMLButtonElement, point?: MouseEvent, dropdown = false) {
    if (busy) return;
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

{#if current}
  <ProjectWorkspace opened={current} onClose={closeProject} onDirtyChange={(dirty) => { projectDirty = dirty; }} />
{:else}
  <main class="start-screen">
    <div class="page-heading">
      <h1 bind:this={heading} tabindex="-1">Проекты</h1>
      <div class="page-heading-actions">
        <button class="icon-button" type="button" title="Создать проект" aria-label="Создать проект"
          onclick={showCreate} disabled={loading || busy}>
          <Plus size={20} aria-hidden="true" />
        </button>
        <button class="icon-button" type="button" title="Открыть проект" aria-label="Открыть проект"
          onclick={() => openProject()} disabled={loading || busy}>
          <FolderOpen size={20} aria-hidden="true" />
        </button>
      </div>
    </div>

    <section aria-label="Недавние проекты">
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
                    <span>Добавить обложку</span>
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
                <span class="card-modified">Файл не найден</span>
              {:else if project.modifiedAt}
                <span class="card-modified">
                  Изменён
                  <time datetime={project.modifiedAt}>{modificationDateFormat.format(new Date(project.modifiedAt))}</time>
                </span>
              {/if}
            </button>
            <button class="project-menu-trigger icon-button" type="button" title="Действия с проектом"
              aria-label={`Действия с проектом «${project.title}»`} aria-haspopup="menu" aria-expanded={dropdownOpen}
              aria-controls={dropdownOpen ? 'project-context-menu' : undefined} disabled={busy}
              onclick={(event) => toggleProjectMenu(project, event.currentTarget)}>
              <EllipsisVertical size={20} aria-hidden="true" />
            </button>
          </li>
        {/each}
      </ul>
      {#if loading}
        <p class="empty" role="status">Загрузка проектов…</p>
      {/if}
    </section>
    <footer class="app-version">{appTitle} {appVersion}</footer>
  </main>
  {#if contextMenu}
    {#key contextMenu}
      <PopupMenu id="project-context-menu" label="Действия с проектом" items={projectActions(contextMenu.project)} origin={contextMenu}
        anchor={contextMenu.dropdown ? contextMenu.trigger : undefined} alignRight={contextMenu.dropdown}
        onChoose={chooseProjectAction} onDismiss={dismissContextMenu} />
    {/key}
  {/if}
{/if}

<svelte:window onfocus={refreshRecent} />

<dialog bind:this={dialog} aria-labelledby="project-form-title" oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={submitProject}>
    <h2 id="project-form-title">{renameTarget ? 'Переименовать проект' : 'Создать проект'}</h2>
    <label for="project-title">Название проекта</label>
    <input id="project-title" type="text" bind:this={titleInput} bind:value={title} autocomplete="off" required disabled={busy}
      aria-describedby={renameTarget && formError ? 'project-form-error' : undefined} oninput={() => { formError = ''; }} />

    {#if !renameTarget}
      <label for="project-directory">Папка проекта</label>
      <div class="directory-field">
        <input id="project-directory" type="text" bind:value={directory} title={directory}
          autocomplete="off" autocapitalize="off" spellcheck="false" required disabled={busy}
          aria-describedby={formError ? 'project-form-error' : undefined}
          oninput={() => { useDefaultDirectory = false; formError = ''; }} />
        <button class="secondary" type="button" onclick={chooseDirectory} disabled={busy} aria-label="Выбрать папку проекта">
          Выбрать…
        </button>
      </div>
    {/if}

    {#if formError}<p id="project-form-error" class="error" role="alert">{formError}</p>{/if}
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => dialog.close()} disabled={busy}>Отмена</button>
      <button class="primary" type="submit"
        disabled={busy || !title.trim() || (!renameTarget && !directory.trim())}>
        {renameTarget ? 'Переименовать' : 'Создать'}
      </button>
    </div>
  </form>
</dialog>

<dialog class="cover-dialog" bind:this={coverDialog} aria-labelledby="cover-dialog-title"
  onclose={() => { if (!coverDialog.open) coverViewer = null; }}>
  <div class="cover-dialog-heading">
    <h2 id="cover-dialog-title">{coverViewer?.title}</h2>
    <button class="icon-button" type="button" aria-label="Закрыть обложку" onclick={() => coverDialog.close()}>
      <X size={20} aria-hidden="true" />
    </button>
  </div>
  {#if coverViewer?.source}
    <img src={coverViewer.source} alt={`Обложка проекта «${coverViewer.title}»`}
      onerror={() => {
        if (coverViewer) coverViewer = { title: coverViewer.title, error: 'Не удалось показать оригинал обложки.' };
      }} />
  {:else if coverViewer?.error}
    <p class="error" role="alert">{coverViewer.error}</p>
  {:else if coverViewer}
    <p class="empty" role="status">Загрузка обложки…</p>
  {/if}
</dialog>

<dialog bind:this={deleteDialog} aria-labelledby="delete-title" aria-describedby="delete-description"
  oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={deleteProject}>
    <h2 id="delete-title">Удалить проект «{deleteTarget?.title}»?</h2>
    <p id="delete-description">Файл будет безвозвратно удалён с диска.</p>
    <p class="delete-path">{deleteTarget?.path}</p>
    {#if deleteError}<p class="error" role="alert">{deleteError}</p>{/if}
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => deleteDialog.close()} disabled={busy}>Отмена</button>
      <button class="danger" type="submit" disabled={busy}>Удалить</button>
    </div>
  </form>
</dialog>

<style>
  .start-screen {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    min-height: 100dvh;
    padding-bottom: max(var(--page-top-padding), env(safe-area-inset-bottom));
  }

  .app-version {
    margin-top: auto;
    padding-top: 32px;
    color: color-mix(in srgb, var(--muted) 70%, var(--canvas));
    font-size: .875rem;
    line-height: 1.4;
  }
</style>
