<script module lang="ts">
  export type BookHeading = { text: string; level: number };
</script>

<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { Editor, Extension } from '@tiptap/core';
  import { FontFamily, FontSize, TextStyle } from '@tiptap/extension-text-style';
  import StarterKit from '@tiptap/starter-kit';
  import { FontService } from '../bindings/changeme/internal/desktop';
  import PopupMenu from './PopupMenu.svelte';

  let { html, onChange, onHeadingsChange, disabled }: {
    html: string;
    onChange: (html: string) => void;
    onHeadingsChange: (headings: BookHeading[]) => void;
    disabled: boolean;
  } = $props();

  let surface: HTMLDivElement;
  let toolbar: HTMLDivElement;
  let editor = $state.raw<Editor | null>(null);
  const modifier = /Mac|iP(hone|[oa]d)/.test(navigator.platform) ? 'Cmd' : 'Ctrl';
  const headingLevels = [1, 2, 3] as const;
  const paragraphStyles = [
    { value: 'paragraph' as const, label: 'Обычный текст', shortcut: 'Ctrl+0' },
    ...headingLevels.map((value) => ({ value, label: `Заголовок ${value}`, shortcut: `Ctrl+${value}` })),
  ];
  const paragraphMenuItems = paragraphStyles.map(({ value, label, shortcut }) => {
    const text = `${label} (${shortcut})`;
    return { value, label: text, title: text };
  });
  type ParagraphStyle = typeof paragraphStyles[number]['value'];
  type Menu = 'paragraph' | 'font' | 'size';
  type FontAttribute = 'fontFamily' | 'fontSize';
  const defaultFont = { value: '', label: 'Inter' };
  const genericFamilies = new Set(['serif', 'sans-serif', 'monospace', 'cursive', 'fantasy', 'system-ui']);
  const fontSizes = [8, 9, 10, 11, 12, 14, 16, 18, 20, 22, 24, 26, 28, 32, 36, 48, 72]
    .map((size) => ({ value: size, label: String(size) }));

  let style = $state<ParagraphStyle>('paragraph');
  let styleLabel = $derived(paragraphStyles.find(({ value }) => value === style)?.label ?? paragraphStyles[0].label);
  let openMenu = $state<{ type: Menu; origin: { x: number; y: number } } | null>(null);
  let styleTrigger = $state<HTMLButtonElement>();
  let fontTrigger = $state<HTMLButtonElement>();
  let sizeControl = $state<HTMLDivElement>();
  let sizeInput = $state<HTMLInputElement>();
  let fontFamily = $state<string | undefined>(defaultFont.value);
  let fontSize = $state<number>();
  let sizeDraft = $state<string>();
  let sizeLabel = $derived(fontSize === undefined ? '' : String(fontSize).replace('.', ','));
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
    { type: 'bold', label: 'Полужирный', symbol: 'Ж', shortcut: 'B', apply: (editor: Editor) => editor.chain().focus().toggleBold().run() },
    { type: 'italic', label: 'Курсив', symbol: 'К', shortcut: 'I', apply: (editor: Editor) => editor.chain().focus().toggleItalic().run() },
    { type: 'underline', label: 'Подчёркивание', symbol: 'П', shortcut: 'U', apply: (editor: Editor) => editor.chain().focus().toggleUnderline().run() },
    { type: 'strike', label: 'Зачёркивание', symbol: 'З', shortcut: 'Shift+S', apply: (editor: Editor) => editor.chain().focus().toggleStrike().run() },
    { type: 'bulletList', label: 'Маркированный список', symbol: '•≡', shortcut: 'Shift+8', apply: (editor: Editor) => editor.chain().focus().toggleBulletList().run() },
    { type: 'orderedList', label: 'Нумерованный список', symbol: '1≡', shortcut: 'Shift+7', apply: (editor: Editor) => editor.chain().focus().toggleOrderedList().run() },
  ];

  const paragraphStyleShortcuts = Extension.create({
    name: 'paragraphStyleShortcuts',
    addKeyboardShortcuts() {
      return {
        'Ctrl-0': () => this.editor.isEditable && this.editor.commands.setParagraph(),
        ...Object.fromEntries(headingLevels.map((level) => [
          `Ctrl-${level}`, () => this.editor.isEditable && this.editor.commands.setHeading({ level }),
        ])),
      };
    },
  });

  onMount(() => {
    const instance = new Editor({
      element: surface,
      extensions: [StarterKit.configure({ link: false, heading: { levels: [...headingLevels] } }), paragraphStyleShortcuts, TextStyle, FontFamily, FontSize],
      content: html,
      editorProps: {
        attributes: { role: 'textbox', 'aria-multiline': 'true', 'aria-label': 'Текст книги', spellcheck: 'true' },
      },
      onCreate: ({ editor }) => {
        updateToolbar(editor);
        reportHeadings(editor);
      },
      onTransaction: ({ editor }) => untrack(() => updateToolbar(editor)),
      onUpdate: ({ editor }) => {
        onChange(editor.getHTML());
        reportHeadings(editor);
      },
    });
    editor = instance;
    return () => instance.destroy();
  });

  function reportHeadings(editor: Editor) {
    const headings: BookHeading[] = [];
    editor.state.doc.descendants((node) => {
      if (node.type.name === 'heading') {
        const text = node.textBetween(0, node.content.size, ' ', ' ').replace(/\s+/g, ' ').trim();
        headings.push({ text, level: node.attrs.level });
      }
      return !node.isTextblock;
    });
    onHeadingsChange(headings);
  }

  export function goToHeading(index: number, panel: HTMLElement) {
    if (!editor || disabled) return;
    const heading = surface.querySelectorAll('h1, h2, h3, h4, h5, h6')[index];
    if (!heading) return;

    editor.commands.focus(editor.view.posAtDOM(heading, 0), { scrollIntoView: false });
    panel.scrollTop += heading.getBoundingClientRect().top - panel.getBoundingClientRect().top - toolbar.offsetHeight - 12;
  }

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
    fontSize = getFontSize(editor);
    activeFormats = formats.filter(({ type }) => editor.isActive(type)).map(({ type }) => type);
    canUndo = editor.can().undo();
    canRedo = editor.can().redo();
  }

  function caretTextStyle(editor: Editor): Partial<Record<FontAttribute, string | null>> {
    const { selection, storedMarks, schema } = editor.state;
    return schema.marks.textStyle.isInSet(storedMarks ?? selection.$from.marks())?.attrs ?? {};
  }

  function getFontFamily(editor: Editor): string | undefined {
    const { doc, selection, schema } = editor.state;
    const normalizeFamily = (family: string) => {
      return unquoteFontFamily(family).toLowerCase() === defaultFont.label.toLowerCase() ? defaultFont.value : family;
    };
    if (selection.empty) {
      return normalizeFamily(caretTextStyle(editor).fontFamily ?? defaultFont.value);
    }

    let family: string | undefined;
    let mixed = false;
    doc.nodesBetween(selection.from, selection.to, (node) => {
      if (mixed) return false;
      if (node.isText) {
        const value = normalizeFamily(schema.marks.textStyle.isInSet(node.marks)?.attrs.fontFamily ?? defaultFont.value);
        mixed = family !== undefined && family !== value;
        family = value;
      }
    });
    return mixed ? undefined : family ?? defaultFont.value;
  }

  function absoluteSizeInPoints(size: string | null | undefined): number | undefined {
    const absolute = size?.trim().match(/^(\d*\.?\d+)(pt|px)$/i);
    if (!absolute) return undefined;
    const amount = Number(absolute[1]);
    if (!Number.isFinite(amount)) return undefined;
    return absolute[2].toLowerCase() === 'pt' ? amount : Math.round(amount * 75) / 100;
  }

  function computedSizeInPoints(editor: Editor, node: Node | null): number {
    const element = node instanceof Element ? node : node?.parentElement ?? editor.view.dom;
    return Math.round(parseFloat(getComputedStyle(element).fontSize) * 75) / 100;
  }

  function getFontSize(editor: Editor): number | undefined {
    const { doc, selection, schema } = editor.state;
    const { $from: start, from, to } = selection;
    const block = start.depth ? editor.view.nodeDOM(start.before()) : editor.view.dom;
    if (selection.empty) {
      const size = caretTextStyle(editor).fontSize;
      const points = absoluteSizeInPoints(size);
      if (points !== undefined) return points;
      const node = size ? editor.view.domAtPos(from, start.parentOffset ? -1 : 1).node : block;
      return computedSizeInPoints(editor, node);
    }

    let size: number | undefined;
    let mixed = false;
    doc.nodesBetween(from, to, (node, pos) => {
      if (mixed) return false;
      if (node.isText) {
        const cssSize: string | null | undefined = schema.marks.textStyle.isInSet(node.marks)?.attrs.fontSize;
        const points = absoluteSizeInPoints(cssSize) ?? computedSizeInPoints(editor, editor.view.nodeDOM(pos));
        mixed = size !== undefined && size !== points;
        size = points;
      }
    });
    return mixed ? undefined : size ?? computedSizeInPoints(editor, block);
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

  function toggleMenu(type: Menu, trigger: HTMLElement) {
    if (openMenu?.type === type) {
      dismissMenu(true);
      return;
    }
    const rect = trigger.getBoundingClientRect();
    openMenu = { type, origin: { x: rect.left, y: rect.bottom + 4 } };
    if (type === 'font' && fonts === null && !loadingFonts) void loadFonts();
  }

  function openWithArrow(event: KeyboardEvent, type: Menu, trigger: HTMLElement) {
    if (openMenu?.type !== type && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
      event.preventDefault();
      toggleMenu(type, trigger);
    }
  }

  function dismissMenu(restoreFocus: boolean) {
    const trigger = openMenu?.type === 'size' ? sizeInput : openMenu?.type === 'font' ? fontTrigger : styleTrigger;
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
    applyFontAttribute('fontFamily', value || null);
  }

  function applyFontAttribute(attribute: FontAttribute, value: string | null, refocus = true) {
    if (!editor || disabled) return;
    const chain = editor.chain();
    if (refocus) chain.focus();

    if (editor.state.selection.empty) {
      const attributes = { fontFamily: null, fontSize: null, ...caretTextStyle(editor), [attribute]: value };
      if (attributes.fontFamily || attributes.fontSize) chain.setMark('textStyle', attributes).run();
      else chain.unsetMark('textStyle').run();
    } else {
      chain.setMark('textStyle', { [attribute]: value });
      if (value === null) chain.removeEmptyTextStyle();
      chain.run();
    }
  }

  function chooseSize(size: number) {
    sizeDraft = undefined;
    dismissMenu(false);
    applyFontAttribute('fontSize', `${size}pt`);
  }

  function commitSize(input: HTMLInputElement, refocus: boolean) {
    if (sizeDraft === undefined) {
      if (refocus) editor?.commands.focus();
      return;
    }

    const normalized = sizeDraft.trim().replace(',', '.');
    const size = Number(normalized);
    if (!/^(?:\d+(?:\.\d*)?|\.\d+)$/.test(normalized) || !Number.isFinite(size) || size <= 0) {
      if (refocus) {
        input.setCustomValidity('Введите положительный размер шрифта в пунктах');
        input.reportValidity();
      } else {
        sizeDraft = undefined;
      }
      return;
    }

    sizeDraft = undefined;
    applyFontAttribute('fontSize', `${size}pt`, refocus);
  }

  function handleSizeKey(event: KeyboardEvent, input: HTMLInputElement) {
    if (event.isComposing) return;
    if (event.key === 'Enter' || event.key === 'Escape') {
      event.preventDefault();
      if (event.key === 'Enter') commitSize(input, true);
      else {
        sizeDraft = undefined;
        input.setCustomValidity('');
        editor?.commands.focus();
      }
    } else if (sizeControl) {
      openWithArrow(event, 'size', sizeControl);
    }
  }
</script>

<div class="editor-tools" bind:this={toolbar}>
  <div class="tool-group" role="group" aria-label="История правок">
    <button type="button" title={`Отменить (${modifier}+Z)`} aria-label="Отменить" disabled={disabled || !canUndo}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor?.chain().focus().undo().run()}>↶</button>
    <button type="button" title={`Повторить (${modifier}+Shift+Z / ${modifier}+Y)`} aria-label="Повторить" disabled={disabled || !canRedo}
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
  <div class="font-size-control" bind:this={sizeControl}>
    <input type="text" class="font-size-input" aria-label="Размер шрифта, пт" title="Размер шрифта, пт"
      inputmode="decimal" enterkeyhint="done" autocomplete="off" placeholder="—" bind:this={sizeInput}
      value={sizeDraft ?? sizeLabel} disabled={disabled || !editor}
      onfocus={(event) => {
        if (openMenu?.type === 'size') dismissMenu(false);
        event.currentTarget.select();
      }}
      oninput={(event) => {
        event.currentTarget.setCustomValidity('');
        sizeDraft = event.currentTarget.value;
      }}
      onblur={(event) => {
        event.currentTarget.setCustomValidity('');
        if (openMenu?.type === 'size') sizeDraft = undefined;
        else commitSize(event.currentTarget, false);
      }}
      onkeydown={(event) => handleSizeKey(event, event.currentTarget)} />
    <button type="button" class="font-size-toggle" aria-label="Предложенные размеры шрифта" title="Предложенные размеры шрифта"
      aria-haspopup="menu" aria-expanded={openMenu?.type === 'size'} aria-controls={openMenu?.type === 'size' ? 'font-size-menu' : undefined}
      disabled={disabled || !editor} onmousedown={(event) => event.preventDefault()}
      onclick={() => sizeControl && toggleMenu('size', sizeControl)}
      onkeydown={(event) => sizeControl && openWithArrow(event, 'size', sizeControl)}>
      <span class="style-caret" aria-hidden="true"></span>
    </button>
  </div>
  <div class="tool-group" role="group" aria-label="Форматирование текста">
    {#each formats as format (format.type)}
      <button type="button" class={format.type} title={`${format.label} (${modifier}+${format.shortcut})`} aria-label={format.label}
        aria-pressed={activeFormats.includes(format.type)} disabled={disabled || !editor}
        onmousedown={(event) => event.preventDefault()} onclick={() => editor && format.apply(editor)}>{format.symbol}</button>
    {/each}
  </div>
</div>

{#if openMenu?.type === 'paragraph' && !disabled}
  <PopupMenu id="paragraph-style-menu" label="Стиль абзаца" items={paragraphMenuItems} origin={openMenu.origin}
    anchor={styleTrigger} selected={style} onChoose={changeStyle} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'font' && !disabled}
  <PopupMenu id="font-menu" label="Шрифт" items={fontItems} origin={openMenu.origin}
    anchor={fontTrigger} selected={selectedFont?.value} searchLabel="Поиск шрифта" status={fontStatus}
    onChoose={changeFont} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'size' && !disabled}
  <PopupMenu id="font-size-menu" label="Размер шрифта, пт" items={fontSizes} origin={openMenu.origin}
    anchor={sizeControl} selected={fontSize} compact onChoose={chooseSize} onDismiss={dismissMenu} />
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
  :is(.style-trigger, .font-size-toggle)[aria-expanded='true'] .style-caret { margin: 3px 0 0; transform: rotate(225deg); }
  .font-size-control {
    display: flex;
    height: 34px;
    border: 1px solid var(--border);
    background: var(--surface);
  }
  .font-size-control:focus-within { border-color: var(--border-hover); }
  .font-size-input { width: 58px; min-height: 0; padding: 0 6px; border: 0; background: transparent; font-size: .875rem; }
  .editor-tools .font-size-toggle {
    display: grid;
    place-items: center;
    min-width: 24px;
    height: auto;
    padding: 0 6px;
    border: 0;
    border-left: 1px solid var(--border);
  }
  .editor-tools .font-size-toggle[aria-expanded='true'] { background: var(--surface-hover); }
  .editor-tools .bold { font-weight: 750; }
  .editor-tools .italic { font-style: italic; }
  .editor-tools .underline { text-decoration: underline; text-underline-offset: .15em; }
  .editor-tools .strike { text-decoration: line-through; }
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
    font: 14pt/1.7 Inter, sans-serif;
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
  .writing-page :global(.tiptap h1) { font-size: 24pt; }
  .writing-page :global(.tiptap h2) { font-size: 20pt; }
  .writing-page :global(.tiptap h3) { font-size: 16pt; }
</style>
