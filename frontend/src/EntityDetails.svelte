<script module lang="ts">
  import { m } from './paraglide/messages.js';

  const characterTextareaRows = 2;
  const generalSection = {
    id: 'general-information',
    title: m.entity_general_information,
    fields: [
      { field: 'shortDescription', label: m.entity_short_description },
      { field: 'description', label: m.entity_detailed_description },
    ],
  } as const;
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
  export type FormVisibilityScope = 'sections' | 'fields';
  type EntitySection = typeof generalSection | typeof characterSections[number];
</script>

<script lang="ts">
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import EyeOff from '@lucide/svelte/icons/eye-off';
  import type { Snippet } from 'svelte';
  import type { Character } from '../bindings/changeme/internal/project';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import { imageFormSection } from './EntityImage.svelte';
  import PopupMenu from './PopupMenu.svelte';

  let { entity, disabled = false, readOnly = false, hiddenSections = [], hiddenFields = [], image, hasPrimary = false, owner,
    onVisibilityChange, onEdit, onResize }: {
    entity: Character | { title: string; shortDescription?: string; description?: string };
    disabled?: boolean;
    readOnly?: boolean;
    hiddenSections?: readonly string[];
    hiddenFields?: readonly string[];
    image?: Snippet;
    hasPrimary?: boolean;
    owner?: { value: string; items: readonly { value: string; label: string }[]; onChoose: (value: string) => void };
    onVisibilityChange: (scope: FormVisibilityScope, hidden: string[]) => void;
    onEdit?: (field: EntityField, value: string) => void;
    onResize?: (field: EntityTextareaField, height: number) => void;
  } = $props();
  const character = $derived('name' in entity ? entity : undefined);
  const fieldPrefix = $derived(`${readOnly ? 'trash-' : ''}${character ? 'character' : 'entity'}`);
  const additionalSections = $derived(character ? characterSections : []);
  const availableSections: readonly EntitySection[] = $derived([generalSection, ...additionalSections]);
  const imageHidden = $derived(hiddenSections.includes(imageFormSection));
  let menu = $state.raw<{ x: number; y: number; trigger: HTMLElement; form: HTMLElement; section?: EntitySection }>();
  const menuID = $derived(`${fieldPrefix}-${menu?.section ? `${menu.section.id}-fields` : 'form-sections'}-menu`);
  const menuItems = $derived(menu?.section ? [
    ...(owner && menu.section === generalSection
      ? [{ value: 'owner', label: m.artifact_owner(), checked: !hiddenFields.includes('owner') }] : []),
    ...menu.section.fields.map(({ field, label }) => ({ value: field, label: label(), checked: !hiddenFields.includes(field) })),
    { value: 'hide', label: m.hide_section(), icon: EyeOff, separatorBefore: true },
  ] : [
    generalSection,
    ...(image ? [{ id: imageFormSection, title: m.form_images }] : []),
    ...additionalSections,
  ].map(({ id, title }) => ({ value: id, label: title(), checked: !hiddenSections.includes(id) })));

  function showMenu(event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLElement }) {
    const { target, currentTarget: form } = event;
    if (disabled || event.defaultPrevented || !(target instanceof Element) ||
        target.closest('input, textarea, [contenteditable="true"]')) return;
    const sectionElement = target.closest<HTMLElement>('[data-form-section]');
    const section = availableSections.find(({ id }) => id === sectionElement?.dataset.formSection);
    if (!section && target !== form && !target.matches('.entity-form')) return;
    const trigger = sectionElement?.querySelector('summary') ?? form;
    if (event instanceof KeyboardEvent && (event.isComposing ||
        target !== trigger || (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')))) return;
    event.preventDefault();
    const rect = trigger.getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    menu = { section, form, trigger, x: atPointer ? event.clientX : rect.left, y: atPointer ? event.clientY : rect.top };
  }

  function dismissMenu(restoreFocus: boolean) {
    const trigger = menu?.trigger;
    menu = undefined;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  function chooseMenuItem(id: string) {
    if (!menu) return;
    const { section, form } = menu;
    if (id === 'hide' && section) {
      dismissMenu(false);
      form.focus({ preventScroll: true });
      onVisibilityChange('sections', [...hiddenSections, section.id]);
      return;
    }

    dismissMenu(true);
    const hidden = section ? hiddenFields : hiddenSections;
    onVisibilityChange(section ? 'fields' : 'sections',
      hidden.includes(id) ? hidden.filter((item) => item !== id) : [...hidden, id]);
  }

  function savedHeight(field: EntityTextareaField) {
    const height = character?.fieldHeights?.[field];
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

<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (The scrollable form handles context menus for its background and sections.) -->
<div class="entity-details item-image-container" role="region" aria-label={m.form_sections()} tabindex="0"
  aria-keyshortcuts="Shift+F10" aria-controls={menu && !menu.section ? menuID : undefined}
  oncontextmenu={showMenu} onkeydown={showMenu} onscroll={() => dismissMenu(false)}>
  <div class="entity-form" class:item-with-image={image && !imageHidden && (!readOnly || hasPrimary)}>
    {@render entitySection(generalSection)}
    {#if image && !imageHidden}
      {@render image()}
    {/if}
    {#each additionalSections as section (section.id)}
      {@render entitySection(section)}
    {/each}
  </div>
</div>

{#snippet entitySection(section: EntitySection)}
  {@const headingID = `${fieldPrefix}-${section.id}`}
  <details class="entity-section" data-form-section={section.id} aria-labelledby={headingID} hidden={hiddenSections.includes(section.id)} open>
    <summary data-ripple aria-keyshortcuts="Shift+F10" aria-haspopup="menu"
      aria-controls={menu?.section === section ? menuID : undefined}>
      <h2 id={headingID}>{section.title()}<ChevronRight class="section-caret" size={18} aria-hidden="true" /></h2>
    </summary>
    <div class="entity-fields">
      {#if owner && section === generalSection}
        <div hidden={hiddenFields.includes('owner')}>
          <ChoiceMenu id={`${fieldPrefix}-owner`} label={m.artifact_owner()} placeholder={m.artifact_owner_unspecified()}
            items={owner.items} value={owner.value} disabled={disabled || readOnly} fullWidth
            searchLabel={m.search_owners()} onChoose={owner.onChoose} />
        </div>
      {/if}
      {#each section.fields as { field, label } (field)}
        {@const id = `${fieldPrefix}-${field === 'shortDescription' ? 'short-description' : field}`}
        <div class="floating-field" hidden={hiddenFields.includes(field)}>
          {#if field === 'shortDescription'}
            <input class="floating-control" {id} type="text" value={entity.shortDescription ?? ''}
              placeholder={readOnly ? ' ' : m.entity_short_description_hint()} autocomplete="off" {disabled} readonly={readOnly}
              oninput={(event) => onEdit?.(field, event.currentTarget.value)} />
          {:else}
            <textarea class="floating-control" {id} rows={!character && field === 'description' ? 8 : characterTextareaRows}
              value={(field === 'description' ? entity.description : character?.[field]) ?? ''} placeholder=" "
              style:--saved-field-height={savedHeight(field)} use:observeResize={field}
              {disabled} readonly={readOnly} oninput={(event) => onEdit?.(field, event.currentTarget.value)}></textarea>
          {/if}
          <label class="floating-label" for={id}>{label()}</label>
        </div>
      {/each}
    </div>
  </details>
{/snippet}

{#if menu && !disabled}
  {#key menu}
    <PopupMenu id={menuID} label={menu.section?.title() ?? m.form_sections()} items={menuItems} origin={menu}
      onChoose={chooseMenuItem} onDismiss={dismissMenu} />
  {/key}
{/if}

<style>
  textarea.floating-control { height: var(--saved-field-height, auto); }
  .floating-field[hidden] { display: none; }
  .entity-details {
    min-height: 0;
    overflow: auto;
    padding: 20px clamp(16px, 3vw, 36px) 28px;
    padding-inline-start: var(--workspace-form-inset-start, clamp(16px, 3vw, 36px));
    padding-inline-end: var(--workspace-form-inset-end, clamp(16px, 3vw, 36px));
  }
  .entity-form {
    display: grid;
    gap: 16px;
    min-width: 0;
  }
  .entity-form:not(.item-with-image) { max-width: 56rem; }
  @container (width > 30rem) {
    /* Reserve space for the square image without sizing the section rows. */
    .entity-form.item-with-image {
      position: relative;
      align-content: start;
      min-height: var(--item-image-width);
    }
    .entity-form.item-with-image > :global(.item-image) {
      position: absolute;
      grid-column: 2 / 3;
      inset: 0 0 auto;
    }
  }
  .entity-fields {
    display: grid;
    gap: 16px;
    padding: 0 var(--section-padding) var(--section-padding);
  }
</style>
