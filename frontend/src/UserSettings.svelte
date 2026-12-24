<script lang="ts">
  import { onMount, tick } from 'svelte';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import { UserSettingsService } from '../bindings/changeme/internal/desktop';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import { applyLanguage } from './locale.svelte';
  import { m } from './paraglide/messages.js';
  import { getLocale, type Locale } from './paraglide/runtime.js';

  let { onBack, onLanguageChange, defaultSidebarOnRight, onDefaultSidebarOnRightChange,
    autoPairBrackets, onAutoPairBracketsChange, typewriterSound, onTypewriterSoundChange }: {
    onBack: () => void;
    onLanguageChange: () => void;
    defaultSidebarOnRight: boolean;
    onDefaultSidebarOnRightChange: (onRight: boolean) => void;
    autoPairBrackets: boolean;
    onAutoPairBracketsChange: (enabled: boolean) => void;
    typewriterSound: boolean;
    onTypewriterSoundChange: (enabled: boolean) => void;
  } = $props();
  const languages = [
    { value: 'en', label: 'English', lang: 'en' },
    { value: 'ru', label: 'Русский', lang: 'ru' },
    { value: 'be', label: 'Беларуская', lang: 'be' },
    { value: 'pl', label: 'Polski', lang: 'pl' },
  ] as const;
  type SidebarPosition = 'left' | 'right';
  const sidebarPositions = $derived([
    { value: 'left', label: m.sidebar_position_left() },
    { value: 'right', label: m.sidebar_position_right() },
  ] as const);
  let heading: HTMLHeadingElement;
  let languageMenu: { focus: () => void };
  let sidebarPositionMenu: { focus: () => void };
  let saving = $state(false);
  let saveFailed = $state<'language' | 'sidebarPosition' | 'brackets' | 'typewriterSound'>();

  onMount(() => heading.focus());

  async function changeLanguage(language: Locale) {
    if (saving || language === getLocale()) return;

    saving = true;
    saveFailed = undefined;
    try {
      await UserSettingsService.SetLanguage(language);
      applyLanguage(language);
      onLanguageChange();
    } catch (error) {
      saveFailed = 'language';
      console.error(m.language_save_failed(), error);
    } finally {
      saving = false;
      await tick();
      languageMenu.focus();
    }
  }

  async function changeDefaultSidebarPosition(position: SidebarPosition) {
    const onRight = position === 'right';
    if (saving || onRight === defaultSidebarOnRight) return;

    saving = true;
    saveFailed = undefined;
    try {
      await UserSettingsService.SetDefaultSidebarOnRight(onRight);
      onDefaultSidebarOnRightChange(onRight);
    } catch (error) {
      saveFailed = 'sidebarPosition';
      console.error(m.default_sidebar_position_save_failed(), error);
    } finally {
      saving = false;
      await tick();
      sidebarPositionMenu.focus();
    }
  }

  async function toggleAutoPairBrackets() {
    if (saving) return;
    const enabled = !autoPairBrackets;
    saving = true;
    saveFailed = undefined;
    try {
      await UserSettingsService.SetAutoPairBrackets(enabled);
      onAutoPairBracketsChange(enabled);
    } catch (error) {
      saveFailed = 'brackets';
      console.error(m.auto_pair_brackets_save_failed(), error);
    } finally {
      saving = false;
    }
  }

  async function toggleTypewriterSound() {
    if (saving) return;
    const enabled = !typewriterSound;
    saving = true;
    saveFailed = undefined;
    try {
      await UserSettingsService.SetTypewriterSound(enabled);
      onTypewriterSoundChange(enabled);
    } catch (error) {
      saveFailed = 'typewriterSound';
      console.error(m.typewriter_sound_save_failed(), error);
    } finally {
      saving = false;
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
  <section aria-labelledby="general-settings-title">
    <h2 id="general-settings-title">{m.general_settings()}</h2>
    <div class="setting">
      <label for="interface-language">{m.language()}</label>
      <div class="setting-choice">
        <ChoiceMenu bind:this={languageMenu} id="interface-language" label={m.language()} placeholder={m.language()}
          items={languages} value={getLocale()} disabled={saving} floatingLabel={false} fullWidth alignRight onChoose={changeLanguage} />
      </div>
    </div>
    {#if saveFailed === 'language'}<p class="error" role="alert">{m.language_save_failed()}</p>{/if}
  </section>
  <section aria-labelledby="project-settings-title">
    <h2 id="project-settings-title">{m.projects()}</h2>
    <div class="setting">
      <label for="default-sidebar-position">{m.default_sidebar_position()}</label>
      <div class="setting-choice">
        <ChoiceMenu bind:this={sidebarPositionMenu} id="default-sidebar-position" label={m.default_sidebar_position()}
          placeholder={m.default_sidebar_position()} items={sidebarPositions} value={defaultSidebarOnRight ? 'right' : 'left'}
          disabled={saving} floatingLabel={false} fullWidth alignRight onChoose={changeDefaultSidebarPosition} />
      </div>
    </div>
    {#if saveFailed === 'sidebarPosition'}<p class="error" role="alert">{m.default_sidebar_position_save_failed()}</p>{/if}
  </section>
  <section aria-labelledby="editor-settings-title">
    <h2 id="editor-settings-title">{m.editor_settings()}</h2>
    <div class="setting">
      <label id="auto-pair-brackets-label" for="auto-pair-brackets">{m.auto_pair_brackets()}</label>
      <button id="auto-pair-brackets" class="switch" type="button" role="switch"
        aria-labelledby="auto-pair-brackets-label" aria-checked={autoPairBrackets} aria-disabled={saving}
        onclick={toggleAutoPairBrackets}></button>
    </div>
    {#if saveFailed === 'brackets'}<p class="error" role="alert">{m.auto_pair_brackets_save_failed()}</p>{/if}
    <div class="setting">
      <label id="typewriter-sound-label" for="typewriter-sound">{m.typewriter_sound()}</label>
      <button id="typewriter-sound" class="switch" type="button" role="switch"
        aria-labelledby="typewriter-sound-label" aria-checked={typewriterSound} aria-disabled={saving}
        onclick={toggleTypewriterSound}></button>
    </div>
    {#if saveFailed === 'typewriterSound'}<p class="error" role="alert">{m.typewriter_sound_save_failed()}</p>{/if}
  </section>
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
    min-height: calc(var(--control-height) + 34px);
    padding: 16px;
    border: 1px solid var(--border);
    background: var(--surface);
  }

  .setting > label {
    font-size: .875rem;
    font-weight: 650;
  }

  .setting ~ .setting { margin-top: 8px; }

  .setting-choice {
    width: min(100%, 190px);
  }

  section + section {
    margin-top: 32px;
  }

  section h2 {
    margin: 0 0 12px;
    font-size: 1.125rem;
  }

  .switch {
    display: flex;
    flex: none;
    align-items: center;
    width: 46px;
    height: 26px;
    margin-inline-start: auto;
    padding: 3px;
    border: 1px solid var(--border-hover);
    border-radius: 999px;
    background: var(--inset);
  }

  .switch::before {
    content: '';
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--muted);
  }

  .switch[aria-checked='true'] {
    justify-content: flex-end;
    border-color: var(--accent);
    background: var(--accent);
  }

  .switch[aria-checked='true']::before { background: var(--inset); }
  .switch[aria-disabled='true'] { opacity: .55; cursor: default; }
</style>
