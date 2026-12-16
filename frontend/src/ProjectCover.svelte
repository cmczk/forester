<script lang="ts">
  import type { Snippet } from 'svelte';
  import { ProjectService } from '../bindings/changeme/internal/desktop';

  let { path, title, preview = $bindable(), disabled, onOpen, empty }: {
    path: string;
    title: string;
    preview?: string;
    disabled: boolean;
    onOpen: () => void;
    empty: Snippet;
  } = $props();

  let failedPreview = $state('');

  $effect(() => {
    if (preview !== undefined) return;
    let active = true;
    void ProjectService.CoverPreview(path).then((loadedPreview) => {
      if (active) preview = loadedPreview;
    }).catch((error) => {
      if (active) {
        preview = '';
        console.warn('Не удалось загрузить обложку проекта', error);
      }
    });
    return () => { active = false; };
  });
</script>

<div class="project-cover">
  {#if preview && preview !== failedPreview}
    <button class="project-cover-open" type="button" {disabled} onclick={onOpen} aria-haspopup="dialog"
      aria-label={`Показать обложку проекта «${title}»`} title="Показать обложку">
      <img src={preview} alt="" draggable="false" onerror={() => { failedPreview = preview ?? ''; }} />
    </button>
  {:else if preview === ''}
    {@render empty()}
  {/if}
</div>
