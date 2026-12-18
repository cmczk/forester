<script lang="ts">
  import type { Character } from '../bindings/changeme/internal/project';
  import { m } from './paraglide/messages.js';

  let { character, disabled, onEdit }: {
    character: Character;
    disabled: boolean;
    onEdit: (field: 'shortDescription' | 'description', value: string) => void;
  } = $props();
</script>

<div class="character-details">
  <section class="character-section" aria-labelledby="character-general-information">
    <h2 id="character-general-information">{m.character_general_information()}</h2>
    <div class="field">
      <label for="character-short-description">{m.character_short_description()}</label>
      <input id="character-short-description" type="text" value={character.shortDescription ?? ''}
        placeholder={m.character_short_description_hint()} autocomplete="off" {disabled}
        oninput={(event) => onEdit('shortDescription', event.currentTarget.value)} />
    </div>
    <div class="field">
      <label for="character-description">{m.character_detailed_description()}</label>
      <textarea id="character-description" rows="8" value={character.description ?? ''} {disabled}
        oninput={(event) => onEdit('description', event.currentTarget.value)}></textarea>
    </div>
  </section>
</div>

<style>
  .character-details {
    display: grid;
    align-content: start;
    gap: 16px;
    min-height: 0;
    overflow: auto;
    padding: 20px clamp(16px, 3vw, 36px) 28px;
  }
  .character-section {
    display: grid;
    gap: 16px;
    max-width: 56rem;
    padding: clamp(14px, 2vw, 24px);
    border: 1px solid var(--border);
    background: var(--surface);
  }
  h2 { margin: 0; font-size: 1.125rem; text-transform: uppercase; }
  .field { display: grid; gap: 6px; min-width: 0; }
  label { margin: 0; font-size: .875rem; font-weight: 600; }
  input, textarea {
    width: 100%;
    min-height: var(--control-height);
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 0;
    color: inherit;
    background: var(--inset);
    font: inherit;
    line-height: 1.5;
  }
  input::placeholder { color: var(--muted); }
  input:focus, textarea:focus { border-color: var(--accent); outline: none; }
  textarea { resize: vertical; }
</style>
