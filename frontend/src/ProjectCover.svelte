<script lang="ts">
  import { onMount } from 'svelte';
  import ImagePlus from '@lucide/svelte/icons/image-plus';
  import Pencil from '@lucide/svelte/icons/pencil';
  import { ProjectService } from '../bindings/changeme/internal/desktop';

  let { path, title, busy, onChange }: {
    path: string;
    title: string;
    busy: boolean;
    onChange: (path: string) => Promise<string>;
  } = $props();

  let preview = $state('');
  let loading = $state(true);
  let label = $derived(preview ? 'Изменить обложку' : 'Добавить обложку');

  onMount(async () => {
    try {
      preview = await ProjectService.CoverPreview(path);
    } catch (error) {
      console.warn('Не удалось загрузить обложку проекта', error);
    } finally {
      loading = false;
    }
  });

  async function changeCover() {
    if (busy || loading) return;
    const updated = await onChange(path);
    if (updated) preview = updated;
  }
</script>

<div class="project-cover" class:has-cover={!!preview}>
  {#if preview}
    <img src={preview} alt="" draggable="false" onerror={() => { preview = ''; }} />
  {/if}
  <button type="button" class="cover-action" class:icon-button={preview} title={preview ? label : undefined}
    aria-label={`${label} проекта «${title}»`} aria-disabled={busy || loading}
    onclick={changeCover}>
    {#if preview}
      <Pencil size={16} aria-hidden="true" />
    {:else}
      <ImagePlus size={20} aria-hidden="true" />
      {label}
    {/if}
  </button>
</div>
