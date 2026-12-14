<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { ProjectService, type OpenedProject } from '../bindings/changeme/internal/desktop';
  import type { Project } from '../bindings/changeme/internal/project';

  let defaultDirectory = $state('');
  let recent = $state<Project[]>([]);
  let current = $state<OpenedProject | null>(null);
  let loading = $state(true);
  let busy = $state(false);
  let recentError = $state('');
  let openError = $state('');
  let createError = $state('');
  let title = $state('');
  let directory = $state('');
  let dialog: HTMLDialogElement;
  let heading = $state<HTMLHeadingElement>();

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

  async function loadRecent() {
    try {
      recent = (await ProjectService.RecentProjects()) ?? [];
      recentError = '';
    } catch (error) {
      recentError = errorMessage(error);
    }
  }

  function errorMessage(error: unknown) {
    return error instanceof Error ? error.message : String(error);
  }

  function showCreate() {
    openError = '';
    createError = '';
    title = '';
    directory = defaultDirectory;
    dialog.showModal();
  }

  async function chooseDirectory() {
    busy = true;
    createError = '';
    try {
      const selected = await ProjectService.SelectDirectory(directory);
      if (selected) directory = selected;
    } catch (error) {
      createError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function createProject(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    busy = true;
    createError = '';
    try {
      const opened = await ProjectService.Create(title, directory);
      dialog.close();
      await showProject(opened);
    } catch (error) {
      createError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function openProject(path?: string) {
    busy = true;
    openError = '';
    try {
      const selected = path ?? await ProjectService.SelectProject();
      if (selected) await showProject(await ProjectService.Open(selected));
    } catch (error) {
      openError = errorMessage(error);
    } finally {
      busy = false;
    }
  }

  async function showProject(opened: OpenedProject) {
    current = opened;
    await tick();
    heading?.focus();
    await loadRecent();
  }

  async function showStart() {
    current = null;
    await tick();
    heading?.focus();
  }
</script>

<header class="topbar">
  <div class="topbar-content">
    <span class="brand-mark" aria-hidden="true"><span></span></span>
    <span class="wordmark">Forester</span>
  </div>
</header>

<main>
  {#if current}
    <button class="back" type="button" onclick={showStart}>
      <span aria-hidden="true">←</span> К проектам
    </button>
    <div class="project-details">
      <span class="project-icon" aria-hidden="true"><span class="file-icon"></span></span>
      <h1 bind:this={heading} tabindex="-1">{current.project.title}</h1>
      <p class="project-path">{current.project.path}</p>
    </div>
    {#if current.warning}<p class="error" role="alert">{current.warning}</p>{/if}
  {:else}
    <div class="page-heading">
      <h1 bind:this={heading} tabindex="-1">Проекты</h1>
      <button class="secondary" type="button" onclick={() => openProject()} disabled={loading || busy}>
        Открыть файл…
      </button>
    </div>

    <section aria-labelledby="recent-projects">
      <h2 id="recent-projects">Недавние проекты</h2>
      {#if openError}<p class="error" role="alert">{openError}</p>{/if}
      {#if recentError}<p class="error" role="alert">{recentError}</p>{/if}
      <ul class="project-grid" role="list">
        <li>
          <button class="project-card create-card" type="button" onclick={showCreate} disabled={loading || busy}>
            <span class="project-icon" aria-hidden="true"><span class="plus-icon"></span></span>
            <span class="card-title">Создать проект</span>
          </button>
        </li>
        {#each recent as project (project.path)}
          <li>
            <button class="project-card" type="button" onclick={() => openProject(project.path)} disabled={busy}>
              <span class="project-icon" aria-hidden="true"><span class="file-icon"></span></span>
              <span class="card-content">
                <span class="card-title" title={project.title}>{project.title}</span>
                <span class="card-path" title={project.path}>{project.path}</span>
              </span>
            </button>
          </li>
        {/each}
      </ul>
      {#if loading}
        <p class="empty" role="status">Загрузка проектов…</p>
      {:else if recent.length === 0 && !recentError}
        <p class="empty">Пока нет открытых проектов</p>
      {/if}
    </section>
  {/if}
</main>

<dialog bind:this={dialog} aria-labelledby="create-title" oncancel={(event) => { if (busy) event.preventDefault(); }}>
  <form onsubmit={createProject}>
    <h2 id="create-title">Создать проект</h2>
    <label for="project-title">Название проекта</label>
    <input id="project-title" type="text" bind:value={title} autocomplete="off" required />

    <label for="project-directory">Папка проекта</label>
    <div class="directory-field">
      <input id="project-directory" type="text" value={directory} title={directory} readonly />
      <button class="secondary" type="button" onclick={chooseDirectory} disabled={busy} aria-label="Выбрать папку проекта">
        Выбрать…
      </button>
    </div>

    {#if createError}<p class="error" role="alert">{createError}</p>{/if}
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => dialog.close()} disabled={busy}>Отмена</button>
      <button class="primary" type="submit" disabled={busy || !title.trim() || !directory}>Создать</button>
    </div>
  </form>
</dialog>
