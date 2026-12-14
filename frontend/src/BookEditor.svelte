<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { Editor } from '@tiptap/core';
  import StarterKit from '@tiptap/starter-kit';
  import PopupMenu from './PopupMenu.svelte';

  let { html, onChange, disabled }: {
    html: string;
    onChange: (html: string) => void;
    disabled: boolean;
  } = $props();

  let surface: HTMLDivElement;
  let editor = $state.raw<Editor | null>(null);
  const paragraphStyles = [
    { value: 'paragraph', label: 'Обычный текст' },
    { value: 1, label: 'Заголовок 1' },
    { value: 2, label: 'Заголовок 2' },
    { value: 3, label: 'Заголовок 3' },
  ] as const;
  type ParagraphStyle = typeof paragraphStyles[number]['value'];

  let style = $state<ParagraphStyle>('paragraph');
  let styleLabel = $derived(paragraphStyles.find(({ value }) => value === style)?.label ?? paragraphStyles[0].label);
  let styleOrigin = $state<{ x: number; y: number } | null>(null);
  let styleTrigger = $state<HTMLButtonElement>();
  let canUndo = $state(false);
  let canRedo = $state(false);
  let activeFormats = $state<string[]>([]);

  const formats = [
    { type: 'bold', label: 'Полужирный', symbol: 'Ж', apply: (editor: Editor) => editor.chain().focus().toggleBold().run() },
    { type: 'italic', label: 'Курсив', symbol: 'К', apply: (editor: Editor) => editor.chain().focus().toggleItalic().run() },
    { type: 'underline', label: 'Подчёркивание', symbol: 'П', apply: (editor: Editor) => editor.chain().focus().toggleUnderline().run() },
    { type: 'bulletList', label: 'Маркированный список', symbol: '•≡', apply: (editor: Editor) => editor.chain().focus().toggleBulletList().run() },
    { type: 'orderedList', label: 'Нумерованный список', symbol: '1≡', apply: (editor: Editor) => editor.chain().focus().toggleOrderedList().run() },
  ];

  onMount(() => {
    const instance = new Editor({
      element: surface,
      extensions: [StarterKit.configure({ link: false, heading: { levels: [1, 2, 3] } })],
      content: html,
      editorProps: {
        attributes: { role: 'textbox', 'aria-multiline': 'true', 'aria-label': 'Текст книги', spellcheck: 'true' },
      },
      onCreate: ({ editor }) => updateToolbar(editor),
      onTransaction: ({ editor }) => untrack(() => updateToolbar(editor)),
      onUpdate: ({ editor }) => onChange(editor.getHTML()),
    });
    editor = instance;
    return () => instance.destroy();
  });

  $effect(() => {
    const instance = editor;
    const editable = !disabled;
    if (instance && instance.isEditable !== editable) {
      untrack(() => instance.setEditable(editable, false));
    }
  });

  function updateToolbar(editor: Editor) {
    style = editor.isActive('heading') ? editor.getAttributes('heading').level : 'paragraph';
    activeFormats = formats.filter(({ type }) => editor.isActive(type)).map(({ type }) => type);
    canUndo = editor.can().undo();
    canRedo = editor.can().redo();
  }

  function toggleStyleMenu() {
    if (styleOrigin) {
      dismissStyleMenu(true);
    } else if (styleTrigger) {
      const rect = styleTrigger.getBoundingClientRect();
      styleOrigin = { x: rect.left, y: rect.bottom + 4 };
    }
  }

  function dismissStyleMenu(restoreFocus: boolean) {
    styleOrigin = null;
    if (restoreFocus) styleTrigger?.focus({ preventScroll: true });
  }

  function changeStyle(value: ParagraphStyle) {
    dismissStyleMenu(false);
    const chain = editor?.chain().focus();
    if (value === 'paragraph') chain?.setParagraph().run();
    else chain?.setHeading({ level: value }).run();
  }
</script>

<div class="editor-tools">
  <div class="tool-group" role="group" aria-label="История правок">
    <button type="button" title="Отменить" aria-label="Отменить" disabled={disabled || !canUndo}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor?.chain().focus().undo().run()}>↶</button>
    <button type="button" title="Повторить" aria-label="Повторить" disabled={disabled || !canRedo}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor?.chain().focus().redo().run()}>↷</button>
  </div>
  <button type="button" class="style-trigger" bind:this={styleTrigger} aria-haspopup="menu"
    aria-expanded={styleOrigin !== null} aria-controls={styleOrigin ? 'paragraph-style-menu' : undefined}
    aria-label={`Стиль абзаца — ${styleLabel}`} disabled={disabled || !editor}
    onmousedown={(event) => event.preventDefault()} onclick={toggleStyleMenu}
    onkeydown={(event) => {
      if (!styleOrigin && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
        event.preventDefault();
        toggleStyleMenu();
      }
    }}>
    {styleLabel}<span class="style-caret" aria-hidden="true"></span>
  </button>
  <div class="tool-group" role="group" aria-label="Форматирование текста">
    {#each formats as format (format.type)}
      <button type="button" class={format.type} title={format.label} aria-label={format.label}
        aria-pressed={activeFormats.includes(format.type)} disabled={disabled || !editor}
        onmousedown={(event) => event.preventDefault()} onclick={() => editor && format.apply(editor)}>{format.symbol}</button>
    {/each}
  </div>
</div>

{#if styleOrigin && !disabled}
  <PopupMenu id="paragraph-style-menu" label="Стиль абзаца" items={paragraphStyles} origin={styleOrigin}
    anchor={styleTrigger} selected={style} onChoose={changeStyle} onDismiss={dismissStyleMenu} />
{/if}

<div class="writing-page" bind:this={surface}></div>

<style>
  .editor-tools {
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 8px max(16px, calc((100% - 800px) / 2));
    border-bottom: 1px solid var(--border);
    background: var(--inset);
  }
  .tool-group { display: flex; gap: 2px; }
  .editor-tools button {
    min-width: 34px;
    height: 34px;
    border: 1px solid transparent;
    border-radius: 0;
    color: inherit;
    background: transparent;
    font: inherit;
  }
  .editor-tools button:hover:enabled, .editor-tools button[aria-pressed='true'] {
    border-color: var(--border);
    background: var(--surface-hover);
  }
  .editor-tools .style-trigger {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-width: 154px;
    padding: 0 10px;
    border-color: var(--border);
    background: var(--surface);
    font-size: .875rem;
  }
  .editor-tools .style-trigger:hover:enabled, .editor-tools .style-trigger[aria-expanded='true'] {
    border-color: var(--border-hover);
    background: var(--surface-hover);
  }
  .style-caret {
    width: 7px;
    height: 7px;
    margin-bottom: 3px;
    border: solid var(--accent);
    border-width: 0 1px 1px 0;
    transform: rotate(45deg);
  }
  .style-trigger[aria-expanded='true'] .style-caret { margin: 3px 0 0; transform: rotate(225deg); }
  .editor-tools .bold { font-weight: 750; }
  .editor-tools .italic { font-style: italic; }
  .editor-tools .underline { text-decoration: underline; text-underline-offset: .15em; }
  .writing-page {
    width: min(800px, calc(100% - 40px));
    min-height: calc(100% - 94px);
    margin: 24px auto 40px;
    border: 1px solid var(--border);
    background: var(--surface);
  }
  .writing-page :global(.tiptap) {
    min-height: max(360px, calc(100dvh - 260px));
    padding: clamp(24px, 5vw, 64px) clamp(20px, 6vw, 72px);
    outline: none;
    overflow-wrap: anywhere;
    font: 1.18rem/1.7 Georgia, 'Times New Roman', serif;
  }
  .writing-page:focus-within { border-color: var(--border-hover); }
  .writing-page :global(.tiptap > :first-child) { margin-top: 0; }
  .writing-page :global(.tiptap > p:only-child:has(> br.ProseMirror-trailingBreak:only-child))::before {
    content: 'Начните писать…';
    float: left;
    height: 0;
    color: var(--muted);
    pointer-events: none;
  }
  .writing-page :global(.tiptap :is(h1, h2, h3)) { line-height: 1.2; letter-spacing: normal; }
  .writing-page :global(.tiptap h1) { font-size: 1.8em; }
  .writing-page :global(.tiptap h2) { font-size: 1.5em; }
  .writing-page :global(.tiptap h3) { font-size: 1.2em; }
</style>
