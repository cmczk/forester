<script module lang="ts">
  export type TextHeading = { text: string; level: number };

  // Unicode paired brackets, plus less-than and greater-than sign forms.
  const bracketPairs = new Map<string, string>([
    '() [] {} <> ﹤﹥ ＜＞ ༺༻ ༼༽ ᚛᚜ ⁅⁆ ⁽⁾ ₍₎ ⌈⌉ ⌊⌋ 〈〉',
    '❨❩ ❪❫ ❬❭ ❮❯ ❰❱ ❲❳ ❴❵ ⟅⟆ ⟦⟧ ⟨⟩ ⟪⟫ ⟬⟭ ⟮⟯',
    '⦃⦄ ⦅⦆ ⦇⦈ ⦉⦊ ⦋⦌ ⦍⦐ ⦏⦎ ⦑⦒ ⦓⦔ ⦕⦖ ⦗⦘ ⧘⧙ ⧚⧛',
    '⧼⧽ ⸢⸣ ⸤⸥ ⸦⸧ ⸨⸩ ⹕⹖ ⹗⹘ ⹙⹚ ⹛⹜ 〈〉 《》 「」 『』',
    '【】 〔〕 〖〗 〘〙 〚〛 ﹙﹚ ﹛﹜ ﹝﹞ （） ［］ ｛｝ ｟｠ ｢｣',
  ].join(' ').split(' ').map(([opening, closing]) => [opening, closing]));
</script>

<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { getLocale } from './paraglide/runtime.js';
  import { onMount, tick, untrack } from 'svelte';
  import Bold from '@lucide/svelte/icons/bold';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Focus from '@lucide/svelte/icons/focus';
  import Italic from '@lucide/svelte/icons/italic';
  import LineHeight from '@lucide/svelte/icons/line-height';
  import List from '@lucide/svelte/icons/list';
  import ListOrdered from '@lucide/svelte/icons/list-ordered';
  import Redo2 from '@lucide/svelte/icons/redo-2';
  import Strikethrough from '@lucide/svelte/icons/strikethrough';
  import Underline from '@lucide/svelte/icons/underline';
  import Undo2 from '@lucide/svelte/icons/undo-2';
  import { Editor, Extension, InputRule, isTextSelection } from '@tiptap/core';
  import { FontFamily, FontSize, TextStyle } from '@tiptap/extension-text-style';
  import { Plugin, PluginKey, TextSelection } from '@tiptap/pm/state';
  import StarterKit from '@tiptap/starter-kit';
  import { FontService } from '../bindings/changeme/internal/desktop';
  import { applyParagraphSpacing, getParagraphSpacing, headingLineHeight, paragraphLineHeight,
    ParagraphSpacingExtension, type ParagraphSpacing } from './paragraphSpacing';
  import PopupMenu from './PopupMenu.svelte';
  import { createTypewriterAudio } from './typewriterAudio';

  let { html, onChange, onHeadingsChange, disabled: locked = false, readOnly = false, autoPairBrackets = false,
    typewriterSound = false, focusMode = false, onFocusMode, zoom = $bindable() }: {
    html: string;
    onChange?: (html: string) => void;
    onHeadingsChange?: (headings: TextHeading[]) => void;
    disabled?: boolean;
    readOnly?: boolean;
    autoPairBrackets?: boolean;
    typewriterSound?: boolean;
    focusMode?: boolean;
    onFocusMode?: () => void;
    zoom: number;
  } = $props();
  let disabled = $derived(locked || readOnly);
  let typewriterAudio: ReturnType<typeof createTypewriterAudio> | undefined;

  $effect(() => {
    if (disabled || !typewriterSound) return;
    const audio = createTypewriterAudio();
    typewriterAudio = audio;
    return () => {
      typewriterAudio = undefined;
      audio.destroy();
    };
  });

  let surface: HTMLDivElement;
  let toolbar: HTMLDivElement;
  let pageStack: HTMLDivElement;
  let pageFlow: HTMLDivElement;
  let editorCaret: HTMLDivElement;
  let restoreZoomViewport: (() => void) | undefined;
  let pageCount = $state(1);
  let editor = $state.raw<Editor | null>(null);
  let unicodeEntry = $state<{ hex: string; invalid: boolean; acceptOnRelease: boolean }>();
  const modifier = /Mac|iP(hone|[oa]d)/.test(navigator.platform) ? 'Cmd' : 'Ctrl';
  const headingLevels = [1, 2, 3] as const;
  const paragraphStyles = [
    { value: 'paragraph' as const, label: m.normal_text(), shortcut: 'Ctrl+0' },
    ...headingLevels.map((value) => ({ value, label: m.heading_level({ level: value }), shortcut: `Ctrl+${value}` })),
  ];
  const paragraphMenuItems = paragraphStyles.map(({ value, label, shortcut }) => {
    const text = `${label} (${shortcut})`;
    return { value, label: text, title: text };
  });
  type ParagraphStyle = typeof paragraphStyles[number]['value'];
  type Menu = 'zoom' | 'paragraph' | 'font' | 'size' | 'spacing';
  type FontAttribute = 'fontFamily' | 'fontSize';
  const defaultFont = { value: '', label: 'Inter' };
  const genericFamilies = new Set(['serif', 'sans-serif', 'monospace', 'cursive', 'fantasy', 'system-ui']);
  const fontSizes = [8, 9, 10, 11, 12, 14, 16, 18, 20, 22, 24, 26, 28, 32, 36, 48, 72]
    .map((size) => ({ value: size, label: String(size) }));
  const spacingItems = [
    { value: 1, label: m.single_spacing() },
    { value: 1.15, label: formatDecimal(1.15) },
    { value: 1.5, label: formatDecimal(1.5) },
    { value: 2, label: m.double_spacing() },
    { value: 'default', label: m.default_value(), separatorBefore: true },
    { value: 'custom', label: m.custom_spacing_menu(), separatorBefore: true, opensDialog: true },
  ] as const;
  const spacingFields = [
    { attribute: 'lineHeight', label: m.line_spacing(), min: 0.1, max: 10 },
    { attribute: 'marginTop', label: m.spacing_before(), min: 0, max: 500 },
    { attribute: 'marginBottom', label: m.spacing_after(), min: 0, max: 500 },
  ] as const;
  const zoomLevels = [50, 75, 90, 100, 125, 150, 200];
  const zoomItems = zoomLevels.map((value) => ({ value, label: `${value}%` }));

  let style = $state<ParagraphStyle>('paragraph');
  let styleLabel = $derived(paragraphStyles.find(({ value }) => value === style)?.label ?? paragraphStyles[0].label);
  let openMenu = $state<{ type: Menu; origin: { x: number; y: number } } | null>(null);
  let zoomTrigger = $state<HTMLButtonElement>();
  let styleTrigger = $state<HTMLButtonElement>();
  let fontTrigger = $state<HTMLButtonElement>();
  let sizeControl = $state<HTMLDivElement>();
  let sizeInput = $state<HTMLInputElement>();
  let spacingTrigger = $state<HTMLButtonElement>();
  let spacingDialog = $state<HTMLDialogElement>();
  let spacing = $state.raw<ReturnType<typeof getParagraphSpacing>>();
  let selectedSpacing = $derived(spacing?.defaultLineHeight ? 'default' : spacingItems.find(({ value }) => value === spacing?.lineHeight)?.value);
  let spacingDraft = $state({ lineHeight: '', marginTop: '', marginBottom: '' });
  let fontFamily = $state<string | undefined>(defaultFont.value);
  let fontSize = $state<number>();
  let sizeDraft = $state<string>();
  let sizeLabel = $derived(formatDecimal(fontSize));
  let fonts = $state.raw<{ value: string; label: string }[] | null>(null);
  let fontStatus = $state('');
  let loadingFonts = false;
  let fontItems = $derived([defaultFont, ...(fonts ?? [])]);
  let familyName = $derived(fontFamily && unquoteFontFamily(fontFamily));
  let selectedFont = $derived(fontItems.find(({ value, label }) => value === fontFamily || (value && label.toLowerCase() === familyName?.toLowerCase())));
  let fontLabel = $derived(selectedFont?.label ?? familyName ?? m.mixed_fonts());
  let canUndo = $state(false);
  let canRedo = $state(false);
  let activeFormats = $state<string[]>([]);

  const textFormats = [
    { type: 'bold', label: m.bold(), icon: Bold, shortcut: 'B', apply: (editor: Editor) => editor.chain().focus().toggleBold().run() },
    { type: 'strike', label: m.strikethrough(), icon: Strikethrough, shortcut: 'Shift+S', apply: (editor: Editor) => editor.chain().focus().toggleStrike().run() },
    { type: 'underline', label: m.underline(), icon: Underline, shortcut: 'U', apply: (editor: Editor) => editor.chain().focus().toggleUnderline().run() },
    { type: 'italic', label: m.italic(), icon: Italic, shortcut: 'I', apply: (editor: Editor) => editor.chain().focus().toggleItalic().run() },
  ];
  const listFormats = [
    { type: 'bulletList', label: m.bullet_list(), icon: List, shortcut: 'Shift+8', apply: (editor: Editor) => editor.chain().focus().toggleBulletList().run() },
    { type: 'orderedList', label: m.numbered_list(), icon: ListOrdered, shortcut: 'Shift+7', apply: (editor: Editor) => editor.chain().focus().toggleOrderedList().run() },
  ];
  const formats = [...textFormats, ...listFormats];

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

  const dashInput = Extension.create({
    name: 'dashInput',
    // Handle three hyphens before StarterKit's horizontal rule shortcut.
    priority: 110,
    addStorage() {
      return { enDashPosition: null as number | null };
    },
    onTransaction({ transaction }) {
      if (transaction.docChanged || transaction.selectionSet) {
        this.storage.enDashPosition = transaction.getMeta(this.name) ?? null;
      }
    },
    addInputRules() {
      return [new InputRule({
        find: /(?:---|--|–-)$/,
        handler: ({ state, range, match }) => {
          const input = match[0];
          if (input === '–-' && this.storage.enDashPosition !== range.from) return null;

          const dash = input === '--' ? '–' : '—';
          const transaction = state.tr.insertText(dash, range.from, range.to);
          if (dash === '–') transaction.setMeta(this.name, range.from);
        },
      })];
    },
  });

  const bracketPairPositions = new PluginKey<Map<number, number>>('bracketPairPositions');
  const trackBracketPairs = Extension.create({
    name: 'trackBracketPairs',
    addProseMirrorPlugins() {
      return [new Plugin({
        key: bracketPairPositions,
        state: {
          init: () => new Map<number, number>(),
          apply(transaction, pairs) {
            if (!transaction.docChanged) return pairs;
            const mapped = new Map<number, number>();
            for (const [closing, opening] of pairs) {
              const nextOpening = transaction.mapping.mapResult(opening, 1);
              const nextClosing = transaction.mapping.mapResult(closing, 1);
              if (!nextOpening.deleted && !nextClosing.deleted) {
                mapped.set(nextClosing.pos, nextOpening.pos);
              }
            }
            const inserted = transaction.getMeta(bracketPairPositions) as { opening: number; closing: number } | undefined;
            if (inserted) mapped.set(inserted.closing, inserted.opening);
            return mapped;
          },
        },
      })];
    },
  });

  function pairBracket(view: Editor['view'], from: number, to: number, text: string) {
    if (!autoPairBrackets || !view.editable || view.composing) return false;
    const closing = bracketPairs.get(text);
    if (!closing) return false;

    const caret = from + text.length;
    const transaction = view.state.tr.insertText(text + closing, from, to)
      .setMeta(bracketPairPositions, { opening: from, closing: caret });
    transaction.setSelection(TextSelection.create(transaction.doc, caret));
    view.dispatch(transaction.scrollIntoView());
    return true;
  }

  function deleteEmptyBracketPair(view: Editor['view']) {
    if (!autoPairBrackets || !view.editable || view.composing) return false;
    const { selection } = view.state;
    if (!isTextSelection(selection) || !selection.empty) return false;
    const caret = selection.head;
    const opening = bracketPairPositions.getState(view.state)?.get(caret);
    if (opening !== caret - 1) return false;

    view.dispatch(view.state.tr.delete(opening, caret + 1).scrollIntoView());
    return true;
  }

  function commitUnicode(view: Editor['view']) {
    if (!unicodeEntry || unicodeEntry.invalid) return;
    const point = Number.parseInt(unicodeEntry.hex, 16);
    if (!point || point > 0x10ffff || (point >= 0xd800 && point <= 0xdfff)) {
      unicodeEntry.invalid = true;
      return;
    }

    unicodeEntry = undefined;
    const text = String.fromCodePoint(point);
    const { from, to } = view.state.selection;
    if (!pairBracket(view, from, to, text)) {
      view.dispatch(view.state.tr.insertText(text).scrollIntoView());
    }
    typewriterAudio?.play();
  }

  function handleUnicodeKey(view: Editor['view'], event: KeyboardEvent) {
    if (event.isComposing) return false;
    const { key, code, ctrlKey, shiftKey, altKey, metaKey } = event;
    if (ctrlKey && shiftKey && !altKey && !metaKey && (code === 'KeyU' || key.toLowerCase() === 'u')) {
      if (!event.repeat) unicodeEntry = { hex: '', invalid: false, acceptOnRelease: true };
      return true;
    }
    if (!unicodeEntry || ['Control', 'Shift', 'Alt', 'AltGraph', 'Meta'].includes(key)) return false;

    if (key === 'Escape') {
      unicodeEntry = undefined;
      return true;
    }
    if (altKey || metaKey || (ctrlKey && !shiftKey)) {
      unicodeEntry = undefined;
      return false;
    }
    if (key === 'Enter' || key === ' ') {
      commitUnicode(view);
      return true;
    }
    if (key === 'Backspace') {
      unicodeEntry.hex = unicodeEntry.hex.slice(0, -1);
      unicodeEntry.invalid = false;
      return true;
    }

    // A non-Latin layout can still enter hex digits using the corresponding physical keys.
    const digit = /^[0-9a-f]$/i.test(key) ? key : /^(?:Digit|Key)([0-9A-F])$/.exec(code)?.[1];
    if (digit && unicodeEntry.hex.length < 8) {
      unicodeEntry.hex += digit.toUpperCase();
      unicodeEntry.invalid = false;
      return true;
    }
    if (digit || key.length === 1) {
      unicodeEntry.invalid = true;
      return true;
    }

    unicodeEntry = undefined;
    return false;
  }

  function handleUnicodeKeyUp(view: Editor['view'], event: KeyboardEvent) {
    if (unicodeEntry?.acceptOnRelease && (event.key === 'Control' || event.key === 'Shift')) {
      unicodeEntry.acceptOnRelease = false;
      if (unicodeEntry.hex) commitUnicode(view);
    }
    return false;
  }

  function firstMatchingIndex(start: number, end: number, matches: (index: number) => boolean) {
    while (start < end) {
      const middle = Math.floor((start + end) / 2);
      if (matches(middle)) end = middle;
      else start = middle + 1;
    }
    return start;
  }

  onMount(() => {
    let frame = 0;
    let needsPagination = false;
    let followCaret = false;
    let pageCountChanged = false;
    const instance = new Editor({
      element: surface,
      editable: !disabled,
      extensions: [
        StarterKit.configure({ link: false, heading: { levels: [...headingLevels] } }),
        paragraphStyleShortcuts, dashInput, trackBracketPairs, TextStyle, FontFamily, FontSize, ParagraphSpacingExtension,
      ],
      content: html,
      editorProps: {
        attributes: { class: 'writing-typography', role: 'textbox', 'aria-multiline': 'true',
          'aria-label': m.editor_content(), 'aria-readonly': String(readOnly), spellcheck: String(!readOnly) },
        handleKeyDown: (view, event) => view.editable && (handleUnicodeKey(view, event) ||
          (event.key === 'Backspace' && !event.isComposing && !event.altKey && !event.ctrlKey && !event.metaKey &&
            !event.shiftKey && deleteEmptyBracketPair(view)) || moveAcrossPageBreak(view, event)),
        handleTextInput: pairBracket,
        handleDOMEvents: {
          beforeinput: (view, event) => {
            if (view.editable && !event.isComposing && event.inputType === 'insertText' && event.data) {
              typewriterAudio?.play();
            }
            if (event.inputType !== 'deleteContentBackward' || event.isComposing || !event.cancelable ||
                !deleteEmptyBracketPair(view)) return false;
            event.preventDefault();
            return true;
          },
          keyup: handleUnicodeKeyUp,
          compositionstart: () => {
            unicodeEntry = undefined;
            return false;
          },
          compositionend: (view, event) => {
            if (view.editable && event.data) typewriterAudio?.play();
            return false;
          },
        },
      },
      onCreate: ({ editor }) => {
        updateToolbar(editor);
        reportHeadings(editor);
      },
      onTransaction: ({ editor, transaction }) => untrack(() => {
        if (transaction.docChanged || transaction.selectionSet || !editor.isEditable) unicodeEntry = undefined;
        updateToolbar(editor);
      }),
      onUpdate: ({ editor }) => {
        schedulePagination(true);
        onChange?.(editor.getHTML());
        reportHeadings(editor);
      },
    });
    editor = instance;

    function moveAcrossPageBreak(view: Editor['view'], event: KeyboardEvent): boolean {
      const { key, shiftKey, altKey, ctrlKey, metaKey, isComposing } = event;
      if ((key !== 'ArrowUp' && key !== 'ArrowDown') || altKey || ctrlKey || metaKey ||
          isComposing || view.composing || !instance.isEditable || pageFlow.children.length <= 2) return false;

      const { selection } = view.state;
      if (!isTextSelection(selection) || (!selection.empty && !shiftKey)) return false;
      const { $head: head, anchor } = selection;
      const start = head.start();
      const end = head.end();
      const up = key === 'ArrowUp';
      const midpoint = ({ top, bottom }: { top: number; bottom: number }) => (top + bottom) / 2;
      const caret = view.coordsAtPos(head.pos);
      const caretY = midpoint(caret);
      const separatorY = (index: number) => midpoint(pageFlow.children[index * 2 + 1].getBoundingClientRect());
      const separatorCount = pageFlow.children.length / 2;
      const nextSeparator = firstMatchingIndex(0, separatorCount, (index) => separatorY(index) > caretY);
      const boundary = up ? nextSeparator - 1 : nextSeparator;
      if (boundary < 0 || boundary >= separatorCount - 1) return false;

      // Find where this text block crosses the float, even when the target line is offscreen.
      const breakY = separatorY(boundary);
      const belowBreak = (pos: number) => midpoint(view.coordsAtPos(pos)) > breakY;
      if (up ? belowBreak(start) : !belowBreak(end)) return false;
      const split = firstMatchingIndex(start, end, belowBreak);
      const source = view.coordsAtPos(up ? split : split - 1);
      const sameLine = (a: { top: number; bottom: number }, b: { top: number; bottom: number }) => {
        // Tight line spacing can make adjacent glyph boxes overlap.
        if (Math.abs((a.bottom - a.top) - (b.bottom - b.top)) < 0.5) return Math.abs(a.top - b.top) < 0.5;
        return a.top < b.bottom && b.top < a.bottom;
      };
      if (!sameLine(caret, source)) return false;

      const target = up ? split - 1 : split;
      const targetLine = view.coordsAtPos(target);
      const step = up ? -1 : 1;
      let closest = target;
      let distance = Math.abs(targetLine.left - caret.left);
      for (let pos = target + step; pos >= start && pos <= end; pos += step) {
        const bounds = view.coordsAtPos(pos);
        if (!sameLine(bounds, targetLine)) break;
        const delta = Math.abs(bounds.left - caret.left);
        if (delta < distance) {
          closest = pos;
          distance = delta;
        }
      }

      instance.chain().setTextSelection({ from: shiftKey ? anchor : closest, to: closest }).scrollIntoView().run();

      // The sticky toolbar covers the top of the scroll container.
      const panel = toolbar.parentElement;
      if (panel && toolbar.offsetHeight) {
        const hiddenBy = toolbar.getBoundingClientRect().bottom - view.coordsAtPos(closest).top;
        if (hiddenBy > 0) panel.scrollTop -= hiddenBy + 5;
      }
      return true;
    }

    function schedulePagination(afterEdit = false) {
      needsPagination = true;
      followCaret ||= afterEdit;
      scheduleCaret();
    }

    function scheduleCaret() {
      if (!frame) frame = requestAnimationFrame(() => {
        frame = 0;
        if (needsPagination) {
          needsPagination = false;
          paginate();
        }
        updateCaret(zoom / 100);
      });
    }

    function updateCaret(scale: number) {
      const { view } = instance;
      const selection = view.dom.ownerDocument.getSelection();
      if (!instance.isEditable || !view.hasFocus() || !selection?.isCollapsed || !selection.rangeCount ||
        !view.dom.contains(selection.anchorNode)) {
        editorCaret.hidden = true;
        return;
      }

      const range = selection.getRangeAt(0);
      // The text fragment has font height even when the line box has extra leading.
      const bounds = range.getClientRects()[0];
      const caret = bounds?.height ? bounds : view.coordsAtPos(view.posAtDOM(range.startContainer, range.startOffset));
      const height = caret.bottom - caret.top;
      if (!height) {
        editorCaret.hidden = true;
        return;
      }

      const sheet = pageFlow.parentElement!.getBoundingClientRect();
      editorCaret.style.left = `${(caret.left - sheet.left) / scale}px`;
      editorCaret.style.top = `${(caret.top - sheet.top) / scale}px`;
      editorCaret.style.height = `${height / scale}px`;
      editorCaret.hidden = false;
      for (const animation of editorCaret.getAnimations()) animation.currentTime = 0;
    }

    function paginate() {
      const scale = zoom / 100;
      const { dom } = instance.view;
      const [body, separator] = pageFlow.children;
      const bodyHeight = body.getBoundingClientRect().height;
      if (!bodyHeight) return;
      const boundary = separator.getBoundingClientRect();
      const pageStep = bodyHeight + boundary.height;
      const contentTop = dom.getBoundingClientRect().top;
      const contentBottom = dom.lastElementChild?.getBoundingClientRect().bottom ?? contentTop;
      const contentHeight = contentBottom - contentTop;
      const count = 1 + Math.max(0, Math.ceil((contentHeight - bodyHeight - 0.1 * scale) / pageStep));

      if (count !== pageCount) {
        pageCount = count;
        pageCountChanged = true;
        // Adding a barrier can move more lines down. Recheck after the DOM update.
        schedulePagination();
        restoreZoomAfterLayout();
        return;
      }
      if (restoreZoomViewport) {
        const restore = restoreZoomViewport;
        restore();
        // Give the browser another frame to settle the scroll bounds and native selection.
        requestAnimationFrame(() => {
          if (restoreZoomViewport !== restore || needsPagination) return;
          restore();
          restoreZoomViewport = undefined;
        });
      } else if (pageCountChanged && followCaret && instance.view.hasFocus() && instance.state.selection.empty) {
        instance.view.dispatch(instance.state.tr.scrollIntoView());
      }
      pageCountChanged = false;
      followCaret = false;
    }

    const resizeObserver = new ResizeObserver(() => schedulePagination());
    resizeObserver.observe(instance.view.dom);
    resizeObserver.observe(pageStack);
    const onFontsLoaded = () => schedulePagination();
    const onBlur = () => untrack(() => {
      editorCaret.hidden = true;
      unicodeEntry = undefined;
    });
    document.fonts.addEventListener('loadingdone', onFontsLoaded);
    document.addEventListener('selectionchange', scheduleCaret);
    instance.view.dom.addEventListener('focus', scheduleCaret);
    instance.view.dom.addEventListener('blur', onBlur);
    schedulePagination();
    return () => {
      restoreZoomViewport = undefined;
      cancelAnimationFrame(frame);
      resizeObserver.disconnect();
      document.fonts.removeEventListener('loadingdone', onFontsLoaded);
      document.removeEventListener('selectionchange', scheduleCaret);
      instance.view.dom.removeEventListener('focus', scheduleCaret);
      instance.view.dom.removeEventListener('blur', onBlur);
      instance.destroy();
    };
  });

  function reportHeadings(editor: Editor) {
    if (!onHeadingsChange) return;
    const headings: TextHeading[] = [];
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

    const position = editor.view.posAtDOM(heading, 0);
    editor.commands.focus(position, { scrollIntoView: false });
    panel.scrollTop += editor.view.coordsAtPos(position).top - panel.getBoundingClientRect().top - toolbar.offsetHeight - 12;
  }

  export function focusText() {
    dismissMenu(false);
    if (editor && !editor.view.hasFocus()) editor.view.focus();
  }

  export function isEnteringUnicode() {
    return unicodeEntry !== undefined;
  }

  export function useZoomShortcut(event: KeyboardEvent) {
    if (!editor || disabled || event.defaultPrevented || event.isComposing || !event.ctrlKey || event.altKey || event.metaKey) return false;

    const step = event.key === '+' || event.key === '=' ? 1 : event.key === '-' ? -1 : 0;
    if (!step) return false;

    event.preventDefault();
    event.stopPropagation();
    zoom = zoomLevels[zoomLevels.indexOf(zoom) + step] ?? zoom;
    return true;
  }

  let previousZoom = untrack(() => zoom);
  $effect.pre(() => {
    const newZoom = zoom;
    if (newZoom === previousZoom) return;

    const ratio = newZoom / previousZoom;
    previousZoom = newZoom;
    const panel = toolbar?.parentElement;
    const stack = pageStack;
    if (!panel || !stack) return;

    // Measure the first visible point below the sticky toolbar in page coordinates.
    const pageOffset = () => panel.getBoundingClientRect().top + panel.clientTop + toolbar.offsetHeight - stack.getBoundingClientRect().top;
    const offset = pageOffset();
    const scaledOffset = offset > 0 ? offset * ratio : offset;
    restoreZoomViewport = () => {
      if (stack.isConnected) panel.scrollTop += scaledOffset - pageOffset();
    };
    restoreZoomAfterLayout();
  });

  function restoreZoomAfterLayout() {
    const restore = restoreZoomViewport;
    if (!restore) return;
    void tick().then(() => {
      if (restoreZoomViewport === restore) restore();
    });
  }

  $effect(() => {
    const instance = editor;
    const editable = !disabled;
    if (instance && instance.isEditable !== editable) {
      untrack(() => instance.setEditable(editable, false));
      if (!editable) editorCaret.hidden = true;
    }
  });

  function updateToolbar(editor: Editor) {
    style = editor.isActive('heading') ? editor.getAttributes('heading').level : 'paragraph';
    fontFamily = getFontFamily(editor);
    fontSize = getFontSize(editor);
    spacing = getParagraphSpacing(editor);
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
    fontStatus = m.fonts_loading();
    try {
      const families = await FontService.SystemFonts();
      fonts = (families ?? [])
        .filter((label) => label.toLowerCase() !== defaultFont.label.toLowerCase())
        .sort((a, b) => a.localeCompare(b, getLocale()))
        .map((label) => ({ value: cssFontFamily(label), label }));
      fontStatus = '';
    } catch {
      fontStatus = m.fonts_load_failed();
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
    const triggers = { zoom: zoomTrigger, paragraph: styleTrigger, font: fontTrigger, size: sizeInput, spacing: spacingTrigger };
    const trigger = openMenu && triggers[openMenu.type];
    openMenu = null;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  function chooseZoom(value: number) {
    dismissMenu(false);
    zoom = value;
    // Let zoom capture the viewport before restoring the editor's native selection.
    void tick().then(() => {
      if (surface?.isConnected && !disabled) focusText();
    });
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

  function formatDecimal(value: number | null | undefined) {
    if (value == null) return '';
    const decimalSeparator = new Intl.NumberFormat(getLocale()).formatToParts(1.1)
      .find((part) => part.type === 'decimal')?.value ?? '.';
    return String(value).replace('.', decimalSeparator);
  }

  function parseDecimal(value: string) {
    const normalized = value.trim().replace(',', '.');
    return /^(?:\d+(?:\.\d*)?|\.\d+)$/.test(normalized) ? Number(normalized) : NaN;
  }

  function commitSize(input: HTMLInputElement, refocus: boolean) {
    if (sizeDraft === undefined) {
      if (refocus) editor?.commands.focus();
      return;
    }

    const size = parseDecimal(sizeDraft);
    if (!Number.isFinite(size) || size <= 0) {
      if (refocus) {
        input.setCustomValidity(m.font_size_invalid());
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

  function chooseSpacing(value: typeof spacingItems[number]['value']) {
    dismissMenu(false);
    if (!editor || disabled) return;
    if (value === 'custom') {
      for (const { attribute } of spacingFields) {
        spacingDraft[attribute] = formatDecimal(spacing?.[attribute]);
      }
      spacingDialog?.querySelectorAll('input').forEach((input) => input.setCustomValidity(''));
      spacingDialog?.showModal();
    } else {
      applyParagraphSpacing(editor, { lineHeight: value === 'default' ? null : value }, true);
    }
  }

  function saveSpacing(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault();
    if (!editor || disabled) return;

    const attrs: Partial<ParagraphSpacing> = {};
    for (const { attribute, min, max } of spacingFields) {
      const value = spacingDraft[attribute].trim();
      if (value === formatDecimal(spacing?.[attribute])) continue;
      const amount = value ? parseDecimal(value) : null;
      if (amount !== null && !(amount >= min && amount <= max)) {
        const input = event.currentTarget.elements.namedItem(attribute) as HTMLInputElement;
        input.setCustomValidity(m.number_range({ min: formatDecimal(min), max: formatDecimal(max) }));
        input.reportValidity();
        return;
      }
      attrs[attribute] = amount;
    }
    applyParagraphSpacing(editor, attrs, false);
    spacingDialog?.close();
  }
</script>

{#snippet formatButtons(items: typeof formats)}
  {#each items as format (format.type)}
    <button type="button" class={['icon-button', format.type]} title={`${format.label} (${modifier}+${format.shortcut})`} aria-label={format.label}
      aria-pressed={activeFormats.includes(format.type)} disabled={disabled || !editor}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor && format.apply(editor)}>
      <format.icon size={16} aria-hidden="true" />
    </button>
  {/each}
{/snippet}

<div class="editor-tools" bind:this={toolbar} hidden={focusMode || readOnly}>
  <div class="tool-group" role="group" aria-label={m.edit_history()}>
    <button class="icon-button" type="button" title={m.undo_shortcut({ modifier })} aria-label={m.undo()} disabled={disabled || !canUndo}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor?.chain().focus().undo().run()}>
      <Undo2 size={16} aria-hidden="true" />
    </button>
    <button class="icon-button" type="button" title={m.redo_shortcut({ modifier })} aria-label={m.redo()} disabled={disabled || !canRedo}
      onmousedown={(event) => event.preventDefault()} onclick={() => editor?.chain().focus().redo().run()}>
      <Redo2 size={16} aria-hidden="true" />
    </button>
  </div>
  <div class="tool-group">
    <button type="button" class="style-trigger zoom-trigger" bind:this={zoomTrigger} aria-haspopup="menu"
      aria-expanded={openMenu?.type === 'zoom'} aria-controls={openMenu?.type === 'zoom' ? 'zoom-menu' : undefined}
      aria-label={m.page_zoom_value({ zoom })} title={m.page_zoom_shortcuts()} disabled={disabled || !editor}
      onmousedown={(event) => event.preventDefault()} onclick={(event) => toggleMenu('zoom', event.currentTarget)}
      onkeydown={(event) => openWithArrow(event, 'zoom', event.currentTarget)}>
      {zoom}%<ChevronDown class="style-caret" size={14} aria-hidden="true" />
    </button>
  </div>
  <div class="tool-group">
    <button type="button" class="style-trigger" bind:this={styleTrigger} aria-haspopup="menu"
      aria-expanded={openMenu?.type === 'paragraph'} aria-controls={openMenu?.type === 'paragraph' ? 'paragraph-style-menu' : undefined}
      aria-label={m.paragraph_style_value({ style: styleLabel })} disabled={disabled || !editor}
      onmousedown={(event) => event.preventDefault()} onclick={(event) => toggleMenu('paragraph', event.currentTarget)}
      onkeydown={(event) => openWithArrow(event, 'paragraph', event.currentTarget)}>
      {styleLabel}<ChevronDown class="style-caret" size={14} aria-hidden="true" />
    </button>
  </div>
  <div class="tool-group select-tools" role="group" aria-label={m.font_and_size()}>
    <button type="button" class="style-trigger font-trigger" bind:this={fontTrigger} aria-haspopup="dialog"
      aria-expanded={openMenu?.type === 'font'} aria-controls={openMenu?.type === 'font' ? 'font-menu' : undefined}
      aria-label={m.font_value({ font: fontLabel })} title={fontLabel} disabled={disabled || !editor}
      onmousedown={(event) => event.preventDefault()} onclick={(event) => toggleMenu('font', event.currentTarget)}
      onkeydown={(event) => openWithArrow(event, 'font', event.currentTarget)}>
      <span class="font-label">{fontLabel}</span><ChevronDown class="style-caret" size={14} aria-hidden="true" />
    </button>
    <div class="numeric-control" bind:this={sizeControl}>
      <input type="text" aria-label={m.font_size()} title={m.font_size()}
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
      <button type="button" class="numeric-toggle icon-button" aria-label={m.font_size_suggestions()} title={m.font_size_suggestions()}
        aria-haspopup="menu" aria-expanded={openMenu?.type === 'size'} aria-controls={openMenu?.type === 'size' ? 'font-size-menu' : undefined}
        disabled={disabled || !editor} onmousedown={(event) => event.preventDefault()}
        onclick={() => sizeControl && toggleMenu('size', sizeControl)}
        onkeydown={(event) => sizeControl && openWithArrow(event, 'size', sizeControl)}>
        <ChevronDown class="style-caret" size={14} aria-hidden="true" />
      </button>
    </div>
  </div>
  <div class="tool-group" role="group" aria-label={m.text_formatting()}>
    {@render formatButtons(textFormats)}
  </div>
  <div class="tool-group" role="group" aria-label={m.spacing_and_lists()}>
    <button type="button" class="spacing-trigger icon-button" bind:this={spacingTrigger} aria-label={m.paragraph_spacing()}
      title={m.paragraph_spacing()} aria-haspopup="menu" aria-expanded={openMenu?.type === 'spacing'}
      aria-controls={openMenu?.type === 'spacing' ? 'spacing-menu' : undefined}
      disabled={disabled || !spacing} onmousedown={(event) => event.preventDefault()}
      onclick={(event) => toggleMenu('spacing', event.currentTarget)}
      onkeydown={(event) => openWithArrow(event, 'spacing', event.currentTarget)}>
      <LineHeight size={16} aria-hidden="true" />
    </button>
    {@render formatButtons(listFormats)}
  </div>
  <button type="button" class="icon-button focus-trigger" aria-label={m.focus_mode()} aria-keyshortcuts="F12" title={m.focus_mode_shortcut()}
    disabled={disabled || !editor} onmousedown={(event) => event.preventDefault()} onclick={onFocusMode}>
    <Focus size={16} aria-hidden="true" />
  </button>
  {#if unicodeEntry}
    <div class="unicode-entry" role="status">
      {m.unicode_entry()} <code>U+{unicodeEntry.hex || '…'}</code>
      {#if unicodeEntry.invalid}<span>{m.invalid_unicode()}</span>{/if}
    </div>
  {/if}
</div>

{#if openMenu?.type === 'zoom' && !disabled}
  <PopupMenu id="zoom-menu" label={m.page_zoom()} items={zoomItems} origin={openMenu.origin}
    anchor={zoomTrigger} selected={zoom} compact onChoose={chooseZoom} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'paragraph' && !disabled}
  <PopupMenu id="paragraph-style-menu" label={m.paragraph_style()} items={paragraphMenuItems} origin={openMenu.origin}
    anchor={styleTrigger} selected={style} onChoose={changeStyle} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'font' && !disabled}
  <PopupMenu id="font-menu" label={m.font()} items={fontItems} origin={openMenu.origin}
    anchor={fontTrigger} selected={selectedFont?.value} searchLabel={m.search_fonts()} status={fontStatus} emptyLabel={m.no_fonts()}
    onChoose={changeFont} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'size' && !disabled}
  <PopupMenu id="font-size-menu" label={m.font_size()} items={fontSizes} origin={openMenu.origin}
    anchor={sizeControl} selected={fontSize} compact onChoose={chooseSize} onDismiss={dismissMenu} />
{:else if openMenu?.type === 'spacing' && !disabled}
  <PopupMenu id="spacing-menu" label={m.paragraph_spacing()} items={spacingItems} origin={openMenu.origin}
    anchor={spacingTrigger} selected={selectedSpacing} onChoose={chooseSpacing} onDismiss={dismissMenu} />
{/if}

{#if !readOnly}
  <dialog class="spacing-dialog" bind:this={spacingDialog} aria-labelledby="spacing-title"
    onclose={() => { if (!disabled) focusText(); }}>
    <form onsubmit={saveSpacing}>
      <h2 id="spacing-title">{m.custom_spacing()}</h2>
      <div class="form-fields">
        {#each spacingFields as { attribute, label } (attribute)}
          <div class="floating-field">
            <input class="floating-control" id={`spacing-${attribute}`} name={attribute} type="text" inputmode="decimal" autocomplete="off"
              placeholder={spacing?.[attribute] === undefined ? m.mixed_values() : m.default_value()}
              bind:value={spacingDraft[attribute]} oninput={(event) => event.currentTarget.setCustomValidity('')} />
            <label class="floating-label" for={`spacing-${attribute}`}>{label}</label>
          </div>
        {/each}
      </div>
      <div class="dialog-actions">
        <button class="secondary" type="button" onclick={() => spacingDialog?.close()}>{m.cancel()}</button>
        <button class="primary" type="submit">{m.apply()}</button>
      </div>
    </form>
  </dialog>
{/if}

<div class="pages-area" style:--page-scale={zoom / 100} style:--page-count={pageCount}>
  <div class="page-stack" bind:this={pageStack}>
    <div class="writing-pages"
      style:--editor-placeholder={JSON.stringify(m.editor_placeholder())}
      style:--paragraph-line-height={paragraphLineHeight} style:--heading-line-height={headingLineHeight}>
      <div class="page-flow" aria-hidden="true" bind:this={pageFlow}>
        {#each Array(pageCount) as _}
          <div class="page-body"></div>
          <div class="page-separator"></div>
        {/each}
      </div>
      <div bind:this={surface}></div>
      <div class="editor-caret" bind:this={editorCaret} aria-hidden="true" hidden></div>
    </div>
  </div>
</div>

<style>
  .editor-tools {
    position: sticky;
    top: 0;
    left: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px 16px;
    padding: 8px 16px;
    /* Align with the page when the toolbar has room for all controls. */
    padding-inline-start: clamp(16px, calc(100% - 1064px), max(16px, calc((100% - 800px) / 2)));
    border-bottom: 1px solid var(--border);
    background: var(--inset);
  }
  .editor-tools[hidden] { display: none; }
  .unicode-entry {
    position: absolute;
    inset-block-start: 100%;
    inset-inline-end: 0;
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    padding: 6px 10px;
    border: 1px solid var(--border);
    color: var(--accent);
    background: var(--surface);
    font-size: .875rem;
    pointer-events: none;
  }
  .tool-group { display: flex; align-items: center; gap: 2px; }
  .select-tools { gap: 8px; }
  .editor-tools > .tool-group + .tool-group { position: relative; }
  .editor-tools > .tool-group + .tool-group::before {
    content: '';
    position: absolute;
    inset-block: 4px;
    inset-inline-start: -8px;
    width: 1px;
    background: var(--border);
  }
  .focus-trigger { margin-inline-start: auto; }
  .editor-tools button {
    height: var(--control-height);
    border: 1px solid transparent;
    border-radius: 0;
    color: inherit;
    background: transparent;
    font: inherit;
  }
  .editor-tools button:hover:enabled, .editor-tools button[aria-pressed='true'], .editor-tools .spacing-trigger[aria-expanded='true'] {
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
  .editor-tools .zoom-trigger { min-width: 82px; gap: 8px; font-variant-numeric: tabular-nums; }
  .editor-tools .font-trigger { min-width: 104px; max-width: 184px; }
  .font-label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .editor-tools :global(.style-caret) {
    flex-shrink: 0;
    color: var(--accent);
  }
  :is(.style-trigger, .numeric-toggle)[aria-expanded='true'] :global(.style-caret) { transform: rotate(180deg); }
  .numeric-control {
    display: flex;
    background: var(--surface);
  }
  .numeric-control input {
    width: 58px;
    min-width: 0;
    min-height: 0;
    padding: 0 6px;
    border: 1px solid var(--border);
    border-inline-end: 0;
    color: inherit;
    background: transparent;
    font-size: .875rem;
  }
  .editor-tools .numeric-toggle { border-color: var(--border); }
  .numeric-control:focus-within :is(input, .numeric-toggle) { border-color: var(--border-hover); }
  .editor-tools .numeric-toggle[aria-expanded='true'] { background: var(--surface-hover); }
  .spacing-dialog { width: min(360px, calc(100% - 32px)); }
  .pages-area {
    --page-width: 210mm;
    --page-height: 297mm;
    --page-margin: 20mm;
    --page-gap: 24px;
    --page-step: calc(var(--page-height) + var(--page-gap));
    --body-height: calc(var(--page-height) - 2 * var(--page-margin));
    --stack-height: calc(var(--page-count) * var(--page-step) - var(--page-gap));
    --scaled-width: calc(var(--page-width) * var(--page-scale));
    width: max(100%, var(--scaled-width) + 40px);
    padding: 24px 20px 40px;
  }
  /* Match the scrollable area to the scaled sheet geometry. */
  .page-stack {
    width: var(--scaled-width);
    height: calc(var(--stack-height) * var(--page-scale));
    margin-inline: auto;
    overflow: clip;
  }
  .writing-pages {
    --page-border: var(--border);
    position: relative;
    display: flow-root;
    width: var(--page-width);
    height: var(--stack-height);
    padding: var(--page-margin);
    /* Scale during layout so text is rendered at the selected size. */
    zoom: var(--page-scale);
    overflow: clip;
    isolation: isolate;
  }
  .page-flow { display: contents; }
  .page-body, .page-separator { float: left; clear: left; pointer-events: none; }
  .page-body { position: relative; width: 0; height: var(--body-height); }
  .page-body::before {
    content: '';
    position: absolute;
    top: calc(-1 * var(--page-margin));
    left: calc(-1 * var(--page-margin));
    z-index: -1;
    box-sizing: border-box;
    width: var(--page-width);
    height: var(--page-height);
    border: 1px solid var(--page-border);
    background: var(--surface);
  }
  /* The full-width float keeps lines out of both margins and the gap between sheets. */
  .page-separator {
    position: relative;
    z-index: 1;
    width: 100%;
    height: calc(2 * var(--page-margin) + var(--page-gap));
    background: var(--canvas);
  }
  /* Cover native selection highlights that span the float between two text areas. */
  .page-separator::before, .page-separator::after {
    content: '';
    position: absolute;
    inset-inline: 0;
    height: var(--page-margin);
    box-sizing: border-box;
    background: var(--surface);
  }
  .page-separator::before {
    top: 0;
    border-bottom: 1px solid var(--page-border);
  }
  .page-separator::after {
    bottom: 0;
    border-top: 1px solid var(--page-border);
  }
  .writing-pages :global(.tiptap) {
    position: relative;
    min-height: calc(var(--stack-height) - 2 * var(--page-margin));
    /* The editor draws its own caret to avoid WebKit repaint artifacts. */
    caret-color: transparent;
    outline: none;
    overflow-wrap: anywhere;
  }
  /* Prevent a custom opening margin from collapsing outside the editor. */
  .writing-pages :global(.tiptap:has(> :first-child[style*="margin-top:"], > :first-child > li:first-child > p[style*="margin-top:"]))::before {
    content: '';
    display: table;
  }
  .editor-caret {
    position: absolute;
    z-index: 1;
    width: 1px;
    background: currentColor;
    pointer-events: none;
  }
  @media (prefers-reduced-motion: no-preference) {
    .editor-caret { animation: editor-caret-blink 1.1s steps(1) infinite; }
    @keyframes editor-caret-blink { 50% { opacity: 0; } }
  }
  /* Include list markers in the same line as the opening text so they wrap together. */
  .writing-pages :global(.tiptap li) { list-style-position: inside; }
  .writing-pages :global(.tiptap li + li) { margin-top: 1em; }
  .writing-pages :global(.tiptap li > p:first-child) { display: inline; }
  /* WebKit needs a nonzero inline box to paint the caret after the marker. */
  .writing-pages :global(.tiptap li > p:first-child:has(> br.ProseMirror-trailingBreak:only-child)) {
    display: inline-block;
    min-inline-size: 1px;
    margin: 0;
  }
  /* The list marker shares the first paragraph's line box. */
  .writing-pages :global(.tiptap li:has(> p:first-child[style*="line-height:"])) { line-height: 0; }
  .writing-pages :global(.tiptap li:has(> p:first-child[style*="line-height:"]) > :not(:first-child, h1, h2, h3)) {
    line-height: var(--paragraph-line-height);
  }
  .writing-pages :global(.tiptap li:has(> p:first-child[style*="margin-"])) { list-style-position: outside; }
  .writing-pages :global(.tiptap li > p:first-child[style*="margin-"]) { display: block; margin: 0; }
  /* An explicit margin takes precedence over the adjacent default gap. */
  .writing-pages :global(.tiptap li + li:has(> p:first-child[style*="margin-top:"])),
  .writing-pages :global(.tiptap li:has(> p:only-child[style*="margin-bottom:"]) + li),
  .writing-pages :global(.tiptap :is(ul, ol):has(> li:first-child > p:first-child[style*="margin-top:"])),
  .writing-pages :global(.tiptap :is(ul, ol):has(> li:last-child > p:last-child[style*="margin-bottom:"]) + *),
  .writing-pages :global(.tiptap [style*="margin-bottom:"] + *) { margin-top: 0; }
  .writing-pages :global(.tiptap :is(ul, ol):has(> li:last-child > p:last-child[style*="margin-bottom:"])),
  .writing-pages :global(.tiptap :has(+ [style*="margin-top:"], + :is(ul, ol) > li:first-child > p:first-child[style*="margin-top:"])) {
    margin-bottom: 0;
  }
  .writing-pages:focus-within { --page-border: var(--border-hover); }
  .writing-pages :global(.tiptap > :first-child) { margin-top: 0; }
  .writing-pages :global(.tiptap > :last-child) { margin-bottom: 0; }
  .writing-pages :global(.tiptap > p:only-child:has(> br.ProseMirror-trailingBreak:only-child)) { position: relative; }
  .writing-pages:focus-within :global(.tiptap > p:only-child:has(> br.ProseMirror-trailingBreak:only-child))::before {
    content: var(--editor-placeholder);
    position: absolute;
    inset: 0 auto auto 0;
    color: var(--muted);
    pointer-events: none;
  }
</style>
