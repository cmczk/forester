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
    <div class="floating-field">
      <input class="floating-control" id="character-short-description" type="text" value={character.shortDescription ?? ''}
        placeholder={m.character_short_description_hint()} autocomplete="off" {disabled}
        oninput={(event) => onEdit('shortDescription', event.currentTarget.value)} />
      <label class="floating-label" for="character-short-description">{m.character_short_description()}</label>
    </div>
    <div class="floating-field">
      <textarea class="floating-control" id="character-description" rows="8" value={character.description ?? ''} placeholder=" " {disabled}
        oninput={(event) => onEdit('description', event.currentTarget.value)}></textarea>
      <label class="floating-label" for="character-description">{m.character_detailed_description()}</label>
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
</style>
