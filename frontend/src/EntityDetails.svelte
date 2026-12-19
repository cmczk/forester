<script module lang="ts">
  import { m } from './paraglide/messages.js';

  const characterTextareaRows = 2;
  const characterSections = [
    {
      id: 'appearance',
      title: m.character_appearance,
      fields: [
        { field: 'apparentAge', label: m.character_apparent_age },
        { field: 'heightAndBuild', label: m.character_height_and_build },
        { field: 'faceAndEyes', label: m.character_face_and_eyes },
        { field: 'hair', label: m.character_hair },
        { field: 'distinguishingFeatures', label: m.character_distinguishing_features },
        { field: 'clothingAndAccessories', label: m.character_clothing_and_accessories },
        { field: 'postureAndGait', label: m.character_posture_and_gait },
      ],
    },
    {
      id: 'motivation-and-development',
      title: m.character_motivation_and_development,
      fields: [
        { field: 'goal', label: m.character_goal },
        { field: 'desire', label: m.character_desire },
        { field: 'flaw', label: m.character_flaw },
        { field: 'need', label: m.character_need },
      ],
    },
    {
      id: 'conflicts',
      title: m.character_conflicts,
      fields: [
        { field: 'internalConflict', label: m.character_internal_conflict },
        { field: 'externalConflict', label: m.character_external_conflict },
        { field: 'environmentalConflict', label: m.character_environmental_conflict },
        { field: 'relationshipConflict', label: m.character_relationship_conflict },
      ],
    },
  ] as const;

  export type EntityTextareaField = 'description' | typeof characterSections[number]['fields'][number]['field'];
  export type EntityField = 'shortDescription' | EntityTextareaField;
</script>

<script lang="ts">
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import type { Snippet } from 'svelte';
  import type { Character } from '../bindings/changeme/internal/project';

  let { entity, disabled = false, readOnly = false, onEdit, onResize }: {
    entity: Character | { title: string; shortDescription?: string; description?: string };
    disabled?: boolean;
    readOnly?: boolean;
    onEdit?: (field: EntityField, value: string) => void;
    onResize?: (field: EntityTextareaField, height: number) => void;
  } = $props();
  const fieldPrefix = $derived(`${readOnly ? 'trash-' : ''}${'name' in entity ? 'character' : 'entity'}`);

  function savedHeight(field: EntityTextareaField) {
    const height = 'name' in entity ? entity.fieldHeights?.[field] : undefined;
    return height !== undefined && Number.isSafeInteger(height) && height > 0 ? `${height}px` : undefined;
  }

  function observeResize(node: HTMLTextAreaElement, field: EntityTextareaField) {
    if (!onResize) return;
    const observer = new MutationObserver(() => {
      // The native resize handle sets an inline height when the user drags it.
      const height = Math.round(Number.parseFloat(node.style.height));
      if (!disabled && Number.isSafeInteger(height) && height > 0) onResize?.(field, height);
    });
    observer.observe(node, { attributes: true, attributeFilter: ['style'] });
    return { destroy: () => observer.disconnect() };
  }
</script>

{#snippet collapsibleSection(id: string, title: string, fields: Snippet)}
  {@const headingID = `${fieldPrefix}-${id}`}
  <details class="entity-section" aria-labelledby={headingID} open>
    <summary data-ripple>
      <h2 id={headingID}>{title}<ChevronRight class="section-caret" size={18} aria-hidden="true" /></h2>
    </summary>
    <div class="entity-fields">
      {@render fields()}
    </div>
  </details>
{/snippet}

{#snippet generalFields()}
  <div class="floating-field">
    <input class="floating-control" id={`${fieldPrefix}-short-description`} type="text" value={entity.shortDescription ?? ''}
      placeholder={readOnly ? ' ' : m.entity_short_description_hint()} autocomplete="off" {disabled} readonly={readOnly}
      oninput={(event) => onEdit?.('shortDescription', event.currentTarget.value)} />
    <label class="floating-label" for={`${fieldPrefix}-short-description`}>{m.entity_short_description()}</label>
  </div>
  <div class="floating-field">
    <textarea class="floating-control" id={`${fieldPrefix}-description`} rows={'name' in entity ? characterTextareaRows : 8}
      value={entity.description ?? ''} placeholder=" "
      style:--saved-field-height={savedHeight('description')} use:observeResize={'description'}
      {disabled} readonly={readOnly} oninput={(event) => onEdit?.('description', event.currentTarget.value)}></textarea>
    <label class="floating-label" for={`${fieldPrefix}-description`}>{m.entity_detailed_description()}</label>
  </div>
{/snippet}

<div class="entity-details">
  {@render collapsibleSection('general-information', m.entity_general_information(), generalFields)}
  {#if 'name' in entity}
    {@const character = entity}
    {#each characterSections as section (section.id)}
      {#snippet fields()}
        {#each section.fields as { field, label } (field)}
          {@const id = `${fieldPrefix}-${field}`}
          <div class="floating-field">
            <textarea class="floating-control" {id} rows={characterTextareaRows} value={character[field] ?? ''} placeholder=" "
              style:--saved-field-height={savedHeight(field)} use:observeResize={field}
              {disabled} readonly={readOnly} oninput={(event) => onEdit?.(field, event.currentTarget.value)}></textarea>
            <label class="floating-label" for={id}>{label()}</label>
          </div>
        {/each}
      {/snippet}
      {@render collapsibleSection(section.id, section.title(), fields)}
    {/each}
  {/if}
</div>

<style>
  textarea.floating-control { height: var(--saved-field-height, auto); }
  .entity-details {
    display: grid;
    align-content: start;
    gap: 16px;
    min-height: 0;
    overflow: auto;
    padding: 20px clamp(16px, 3vw, 36px) 28px;
    padding-inline-start: var(--workspace-form-inset, clamp(16px, 3vw, 36px));
  }
  .entity-section {
    --section-padding: clamp(14px, 2vw, 24px);
    max-width: 56rem;
    border: 1px solid var(--border);
    background: var(--surface);
  }
  summary { position: relative; display: block; padding: var(--section-padding); cursor: pointer; }
  summary::-webkit-details-marker { display: none; }
  summary:hover { background: var(--surface-hover); }
  summary:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
  h2 {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin: 0;
    font-size: 1.125rem;
    text-transform: uppercase;
  }
  h2 :global(.section-caret) { flex: none; }
  .entity-section[open] :global(.section-caret) { transform: rotate(90deg); }
  .entity-fields {
    display: grid;
    gap: 16px;
    padding: 0 var(--section-padding) var(--section-padding);
  }
</style>
