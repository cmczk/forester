<script lang="ts">
  import type { Character } from '../bindings/changeme/internal/project';
  import { m } from './paraglide/messages.js';

  let { character, disabled = false, readOnly = false, onEdit }: {
    character: Character;
    disabled?: boolean;
    readOnly?: boolean;
    onEdit?: (field: 'shortDescription' | 'description', value: string) => void;
  } = $props();
  const fieldPrefix = $derived(readOnly ? 'trash-character' : 'character');
</script>

<div class="character-details">
  <section class="character-section" aria-labelledby={`${fieldPrefix}-general-information`}>
    <h2 id={`${fieldPrefix}-general-information`}>{m.character_general_information()}</h2>
    <div class="floating-field">
      <input class="floating-control" id={`${fieldPrefix}-short-description`} type="text" value={character.shortDescription ?? ''}
        placeholder={readOnly ? ' ' : m.character_short_description_hint()} autocomplete="off" {disabled} readonly={readOnly}
        oninput={(event) => onEdit?.('shortDescription', event.currentTarget.value)} />
      <label class="floating-label" for={`${fieldPrefix}-short-description`}>{m.character_short_description()}</label>
    </div>
    <div class="floating-field">
      <textarea class="floating-control" id={`${fieldPrefix}-description`} rows="8" value={character.description ?? ''} placeholder=" "
        {disabled} readonly={readOnly} oninput={(event) => onEdit?.('description', event.currentTarget.value)}></textarea>
      <label class="floating-label" for={`${fieldPrefix}-description`}>{m.character_detailed_description()}</label>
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
