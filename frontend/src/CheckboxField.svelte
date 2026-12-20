<script lang="ts">
  import Check from '@lucide/svelte/icons/check';

  let { label, checked = $bindable(false), disabled = false }: {
    label: string;
    checked?: boolean;
    disabled?: boolean;
  } = $props();
</script>

<label class="checkbox-field" class:disabled>
  <input type="checkbox" bind:checked {disabled} />
  <span class="checkbox-mark" aria-hidden="true">
    <Check size={18} strokeWidth={2.5} />
  </span>
  <span class="checkbox-label">{label}</span>
</label>

<style>
  .checkbox-field {
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
    margin: 18px 0 0;
    font-weight: 600;
  }
  .checkbox-label { min-width: 0; overflow-wrap: anywhere; }
  input:focus-visible + .checkbox-mark {
    outline: 2px solid var(--accent);
    outline-offset: 3px;
  }
  .checkbox-field.disabled { opacity: .55; }
  .checkbox-field input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }
  .checkbox-field input:disabled { cursor: default; }
  .checkbox-mark {
    display: grid;
    place-items: center;
    flex: none;
    width: 24px;
    height: 24px;
    border: 1px solid var(--border-hover);
    background: var(--surface);
  }
  .checkbox-mark :global(svg) { visibility: hidden; }
  input:checked + .checkbox-mark {
    border-color: var(--accent);
    color: #17241a;
    background: var(--accent);
  }
  input:checked + .checkbox-mark :global(svg) { visibility: visible; }
  @media (forced-colors: active) {
    input:checked + .checkbox-mark {
      forced-color-adjust: none;
      border-color: Highlight;
      color: HighlightText;
      background: Highlight;
    }
  }
</style>
