<script lang="ts">
  import { onMount, tick } from 'svelte';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import { UserSettingsService } from '../bindings/changeme/internal/desktop';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import { applyLanguage } from './locale.svelte';
  import { m } from './paraglide/messages.js';
  import { getLocale, type Locale } from './paraglide/runtime.js';

  let { onBack, onLanguageChange }: { onBack: () => void; onLanguageChange: () => void } = $props();
  const languages = [
    { value: 'en', label: 'English', lang: 'en' },
    { value: 'ru', label: 'Русский', lang: 'ru' },
    { value: 'be', label: 'Беларуская', lang: 'be' },
    { value: 'pl', label: 'Polski', lang: 'pl' },
  ] as const;
  let heading: HTMLHeadingElement;
  let languageMenu: { focus: () => void };
  let saving = $state(false);
  let saveFailed = $state(false);

  onMount(() => heading.focus());

  async function changeLanguage(language: Locale) {
    if (saving || language === getLocale()) return;

    saving = true;
    saveFailed = false;
    try {
      await UserSettingsService.SetLanguage(language);
      applyLanguage(language);
      onLanguageChange();
    } catch (error) {
      saveFailed = true;
      console.error(m.language_save_failed(), error);
    } finally {
      saving = false;
      await tick();
      languageMenu.focus();
    }
  }
</script>

<main>
  <button class="back secondary" type="button" disabled={saving} onclick={onBack}>
    <ArrowLeft size={18} aria-hidden="true" />
    {m.back_to_projects()}
  </button>
  <div class="page-heading">
    <h1 bind:this={heading} tabindex="-1">{m.settings()}</h1>
  </div>
  <div class="setting">
    <label for="interface-language">{m.language()}</label>
    <div class="language-choice">
      <ChoiceMenu bind:this={languageMenu} id="interface-language" label={m.language()} placeholder={m.language()}
        items={languages} value={getLocale()} disabled={saving} floatingLabel={false} fullWidth alignRight onChoose={changeLanguage} />
    </div>
  </div>
  {#if saveFailed}<p class="error" role="alert">{m.language_save_failed()}</p>{/if}
</main>

<style>
  .back {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 24px;
  }

  .setting {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 16px;
    border: 1px solid var(--border);
    background: var(--surface);
  }

  .setting > label {
    font-size: .875rem;
    font-weight: 650;
  }

  .language-choice {
    width: min(100%, 190px);
  }
</style>
