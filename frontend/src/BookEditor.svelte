<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { Editor } from '@tiptap/core';
  import { FontFamily, TextStyle } from '@tiptap/extension-text-style';
  import StarterKit from '@tiptap/starter-kit';
  import { FontService } from '../bindings/changeme/internal/desktop';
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
  type Menu = 'paragraph' | 'font';
  const defaultFont = { value: '', label: 'Inter' };
  const genericFamilies = new Set(['serif', 'sans-serif', 'monospace', 'cursive', 'fantasy', 'system-ui']);

  let style = $state<ParagraphStyle>('paragraph');
  let styleLabel = $derived(paragraphStyles.find(({ value }) => value === style)?.label ?? paragraphStyles[0].label);
  let openMenu = $state<{ type: Menu; origin: { x: number; y: number } } | null>(null);
  let styleTrigger = $state<HTMLButtonElement>();
  let fontTrigger = $state<HTMLButtonElement>();
  let fontFamily = $state<string | undefined>(defaultFont.value);
  let fonts = $state.raw<{ value: string; label: string }[] | null>(null);
  let fontStatus = $state('');
  let loadingFonts = false;
  let fontItems = $derived([defaultFont, ...(fonts ?? [])]);
  let familyName = $derived(fontFamily && unquoteFontFamily(fontFamily));
  let selectedFont = $derived(fontItems.find(({ value, label }) => value === fontFamily || (value && label.toLowerCase() === familyName?.toLowerCase())));
  let fontLabel = $derived(selectedFont?.label ?? familyName ?? 'Разные шрифты');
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
      extensions: [StarterKit.configure({ link: false, heading: { levels: [1, 2, 3] } }), TextStyle, FontFamily],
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
    fontFamily = getFontFamily(editor);
    activeFormats = formats.filter(({ type }) => editor.isActive(type)).map(({ type }) => type);
    canUndo = editor.can().undo();
    canRedo = editor.can().redo();
  }

  function getFontFamily(editor: Editor): string | undefined {
    const { doc, selection, storedMarks, schema } = editor.state;
    const textStyle = schema.marks.textStyle;
    const familyOf = (marks: NonNullable<typeof storedMarks>): string => {
      const family: string = textStyle.isInSet(marks)?.attrs.fontFamily ?? defaultFont.value;
      return unquoteFontFamily(family).toLowerCase() === defaultFont.label.toLowerCase() ? defaultFont.value : family;
    };
    if (selection.empty) {
      return familyOf(storedMarks ?? selection.$from.marks());
    }

    let family: string | undefined;
    let mixed = false;
    doc.nodesBetween(selection.from, selection.to, (node) => {
      if (mixed) return false;
      if (node.isText) {
        const value = familyOf(node.marks);
        mixed = family !== undefined && family !== value;
        family = value;
      }
    });
    return mixed ? undefined : family ?? defaultFont.value;
  }

  function unquoteFontFamily(family: string): string {
    return family.replace(/^(?:"([^"]*)"|'([^']*)')$/, '$1$2');
  }

  function cssFontFamily(family: string): string {
    if (genericFamilies.has(family)) return family;
    const escaped = family.replace(/[\x00-\x1f\x7f"\\;{}]/g, (character) => `\\${character.charCodeAt(0).toString(16)} `);
    return `"${escaped}"`;
  }

  async function loadFonts() {
    loadingFonts = true;
    fontStatus = 'Загрузка шрифтов…';
    try {
      const families = await FontService.SystemFonts();
      fonts = (families ?? [])
        .filter((label) => label.toLowerCase() !== defaultFont.label.toLowerCase())
        .sort((a, b) => a.localeCompare(b))
        .map((label) => ({ value: cssFontFamily(label), label }));
      fontStatus = '';
    } catch {
      fontStatus = 'Не удалось загрузить системные шрифты';
    } finally {
      loadingFonts = false;
    }
  }

  function toggleMenu(type: Menu, trigger: HTMLButtonElement) {
    if (openMenu?.type === type) {
      dismissMenu(true);
      return;
    }
    const rect = trigger.getBoundingClientRect();
    openMenu = { type, origin: { x: rect.left, y: rect.bottom + 4 } };
    if (type === 'font' && fonts === null && !loadingFonts) void loadFonts();
  }

  function openWithArrow(event: KeyboardEvent, type: Menu, trigger: HTMLButtonElement) {
    if (openMenu?.type !== type && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      event.preventDefault();
      toggleMenu(type, trigger);
    }
  }

  function dismissMenu(restoreFocus: boolean) {
    const trigger = openMenu?.type === 'font' ? fontTrigger : styleTrigger;
    openMenu = null;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  function changeStyle(value: ParagraphStyle) {
    dismissMenu(false);
    const chain = editor?.chain().focus();
    if (value === 'paragraph') chain?.setParagraph().run();
    else chain?.setHeading({ level: value }).run();
  }

  function changeFont(value: string) {
    dismissMenu(false);
    const chain = editor?.chain().focus();
    if (value) chain?.setFontFamily(value).run();
    else chain?.unsetMark('textStyle').run();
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
    aria-expanded={openMenu?.type === 'paragraph'} aria-controls={openMenu?.type === 'paragraph' ? 'paragraph-style-menu' : undefined}
    aria-label={`Стиль абзаца — ${styleLabel}`} disabled={disabled || !editor}
    onmousedown={(event) => event.preventDefault()} onclick={(event) => toggleMenu('paragraph', event.currentTarget)}
    onkeydown={(event) => openWithArrow(event, 'paragraph', event.currentTarget)}>
    {styleLabel}<span class="style-caret" aria-hidden="true"></span>
  </button>
  <button type="button" class="style-trigger font-trigger" bind:this={fontTrigger} aria-haspopup="dialog"
    aria-expanded={openMenu?.type === 'font'} aria-controls={openMenu?.type === 'font' ? 'font-menu' : undefined}
    aria-label={`Шрифт — ${fontLabel}`} title={fontLabel} disabled={disabled || !editor}
    onmousedown={(event) => event.preventDefault()} onclick={(event) => toggleMenu('font', event.currentTarget)}
    onkeydown={(event) => openWithArrow(event, 'font', event.currentTarget)}>
    <span class="font-label">{fontLabel}</span><span class="style-caret" aria-hidden="true"></span>
  </button>
  <div class="tool-group" role="group" aria-label="Форматирование текста">
    {#each formats as format (format.type)}
      <button type="button" class={format.type} title={format.label} aria-label={format.label}
        aria-pressed={activeFormats.includes(format.type)} disabled={disabled || !editor}
        onmousedown={(event) => event.preventDefault()} onclick={() => editor && format.apply(editor)}>{format.symbol}</button>
    {/each}
  </div>
</div>

{#if openMenu?.type === 'paragraph' && !disabled}
  <PopupMenu id="paragraph-style-menu" label="Стиль абзаца" items={paragraphStyles} origin={openMenu.origin}
    anchor={styleTrigger} selected={style} onChoose={changeStyle} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'font' && !disabled}
  <PopupMenu id="font-menu" label="Шрифт" items={fontItems} origin={openMenu.origin}
    anchor={fontTrigger} selected={selectedFont?.value} searchLabel="Поиск шрифта" status={fontStatus}
    onChoose={changeFont} onDismiss={dismissMenu} />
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
  .editor-tools .font-trigger { min-width: 104px; max-width: 184px; }
  .font-label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .style-caret {
    flex-shrink: 0;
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
    font: 1.18rem/1.7 Inter, sans-serif;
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
