<script lang="ts">
  import { ProjectService } from '../bindings/changeme/internal/desktop';

  let { path, updatedPreview }: {
    path: string;
    updatedPreview?: string;
  } = $props();

  let preview = $state('');

  $effect(() => {
    if (updatedPreview !== undefined) {
      preview = updatedPreview;
      return;
    }
    let active = true;
    void ProjectService.CoverPreview(path).then((loadedPreview) => {
      if (active) preview = loadedPreview;
    }).catch((error) => {
      if (active) console.warn('Не удалось загрузить обложку проекта', error);
    });
    return () => { active = false; };
  });
</script>

<div class="project-cover">
  {#if preview}
    <img src={preview} alt="" draggable="false" onerror={() => { preview = ''; }} />
  {/if}
</div>
