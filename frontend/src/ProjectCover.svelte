<script lang="ts">
  import type { Snippet } from 'svelte';
  import { ProjectService } from '../bindings/changeme/internal/desktop';

  let { path, preview = $bindable(), empty }: {
    path: string;
    preview?: string;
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
    <img src={preview} alt="" draggable="false" onerror={() => { failedPreview = preview ?? ''; }} />
  {:else if preview === ''}
    {@render empty()}
  {/if}
</div>
