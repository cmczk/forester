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
  import type { Character } from '../bindings/changeme/internal/project';
  import PopupMenu from './PopupMenu.svelte';

  let { entity, disabled = false, readOnly = false, hiddenSections = [], hiddenFields = [], onVisibilityChange, onEdit, onResize }: {
    entity: Character | { title: string; shortDescription?: string; description?: string };
    disabled?: boolean;
    readOnly?: boolean;
    hiddenSections?: readonly string[];
    hiddenFields?: readonly string[];
    onVisibilityChange: (scope: FormVisibilityScope, hidden: string[]) => void;
    onEdit?: (field: EntityField, value: string) => void;
    onResize?: (field: EntityTextareaField, height: number) => void;
  } = $props();
  const character = $derived('name' in entity ? entity : undefined);
  const fieldPrefix = $derived(`${readOnly ? 'trash-' : ''}${character ? 'character' : 'entity'}`);
  const availableSections: readonly EntitySection[] = $derived(character ? [generalSection, ...characterSections] : [generalSection]);
  let menu = $state.raw<{ x: number; y: number; trigger: HTMLElement; form: HTMLElement; section?: EntitySection }>();
  const menuID = $derived(`${fieldPrefix}-${menu?.section ? `${menu.section.id}-fields` : 'form-sections'}-menu`);
  const menuItems = $derived(menu?.section ? [
    ...menu.section.fields.map(({ field, label }) => ({ value: field, label: label(), checked: !hiddenFields.includes(field) })),
    { value: 'hide', label: m.hide_section(), icon: EyeOff, separatorBefore: true },
  ] : availableSections.map(({ id, title }) => ({ value: id, label: title(), checked: !hiddenSections.includes(id) })));

  function showMenu(event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLElement }) {
    const { target, currentTarget: form } = event;
    if (disabled || event.defaultPrevented || !(target instanceof Element) ||
        target.closest('input, textarea, [contenteditable="true"]')) return;
    const sectionElement = target.closest<HTMLElement>('[data-form-section]');
    const section = availableSections.find(({ id }) => id === sectionElement?.dataset.formSection);
    if (!section && target !== form) return;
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
<div class="entity-details" role="region" aria-label={m.form_sections()} tabindex="0"
  aria-keyshortcuts="Shift+F10" aria-controls={menu && !menu.section ? menuID : undefined}
  oncontextmenu={showMenu} onkeydown={showMenu} onscroll={() => dismissMenu(false)}>
  {#each availableSections as section (section.id)}
    {@const headingID = `${fieldPrefix}-${section.id}`}
    <details class="entity-section" data-form-section={section.id} aria-labelledby={headingID} hidden={hiddenSections.includes(section.id)} open>
      <summary data-ripple aria-keyshortcuts="Shift+F10" aria-haspopup="menu"
        aria-controls={menu?.section === section ? menuID : undefined}>
        <h2 id={headingID}>{section.title()}<ChevronRight class="section-caret" size={18} aria-hidden="true" /></h2>
      </summary>
      <div class="entity-fields">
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
  {/each}
</div>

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
