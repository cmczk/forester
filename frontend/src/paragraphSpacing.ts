import { Extension, type Editor } from '@tiptap/core';
import { closeHistory } from '@tiptap/pm/history';
import type { Node as ProseMirrorNode } from '@tiptap/pm/model';
import type { EditorState } from '@tiptap/pm/state';

export const paragraphLineHeight = 1.7;
export const headingLineHeight = 1.2;
const spacingTypes = ['paragraph', 'heading'];
const spacingStyles = { lineHeight: 'line-height', marginTop: 'margin-top', marginBottom: 'margin-bottom' } as const;
export type SpacingAttribute = keyof typeof spacingStyles;
export type ParagraphSpacing = Record<SpacingAttribute, number | null>;

const spacingAttributes = Object.keys(spacingStyles) as SpacingAttribute[];

export const ParagraphSpacingExtension = Extension.create({
  name: 'paragraphSpacing',
  addGlobalAttributes() {
    return [{
      types: spacingTypes,
      attributes: Object.fromEntries(spacingAttributes.map((attribute) => {
        const property = spacingStyles[attribute];
        const lineHeight = attribute === 'lineHeight';
        return [attribute, {
          default: null,
          parseHTML: (element: HTMLElement) => {
            const value = element.style.getPropertyValue(property);
            if (lineHeight) {
              const height = Number(value);
              return Number.isFinite(height) && height > 0 ? height : null;
            }
            const margin = /^(\d*\.?\d+(?:e[+-]?\d+)?)(pt|px)$/i.exec(value);
            if (!margin) return null;
            const points = Number(margin[1]) * (margin[2] === 'px' ? 0.75 : 1);
            return Number.isFinite(points) ? points : null;
          },
          renderHTML: (attributes: Record<string, unknown>) => {
            const value = attributes[attribute];
            return typeof value === 'number' ? { style: `${property}: ${value}${lineHeight ? '' : 'pt'}` } : {};
          },
        }];
      })),
    }];
  },
});

function visitSelectedParagraphs(state: EditorState, visit: (node: ProseMirrorNode, pos: number) => void) {
  const { doc, selection } = state;
  for (const { $from, $to } of selection.ranges) {
    doc.nodesBetween($from.pos, $to.pos, (node, pos) => {
      if (!node.isTextblock) return;
      // Stopping at the start of the next paragraph leaves it outside the selection.
      if (spacingTypes.includes(node.type.name) && (selection.empty || pos + 1 !== $to.pos)) {
        visit(node, pos);
      }
      return false;
    });
  }
}

export function getParagraphSpacing(editor: Editor) {
  let spacing: (Record<SpacingAttribute, number | null | undefined> & { defaultLineHeight: boolean }) | undefined;
  visitSelectedParagraphs(editor.state, (node) => {
    const { lineHeight, marginTop, marginBottom } = node.attrs as ParagraphSpacing;
    const values = {
      lineHeight: lineHeight ?? (node.type.name === 'heading' ? headingLineHeight : paragraphLineHeight),
      marginTop,
      marginBottom,
      defaultLineHeight: lineHeight === null,
    };
    if (!spacing) {
      spacing = values;
      return;
    }
    for (const attribute of spacingAttributes) {
      if (spacing[attribute] !== values[attribute]) spacing[attribute] = undefined;
    }
    spacing.defaultLineHeight &&= values.defaultLineHeight;
  });
  return spacing;
}

export function applyParagraphSpacing(editor: Editor, attrs: Partial<ParagraphSpacing>, refocus: boolean) {
  const chain = editor.chain();
  if (refocus) chain.focus();
  chain.command(({ state, tr }) => {
    const storedMarks = tr.storedMarks;
    visitSelectedParagraphs(state, (node, pos) => {
      if (Object.entries(attrs).some(([attribute, value]) => node.attrs[attribute] !== value)) {
        tr.setNodeMarkup(pos, undefined, { ...node.attrs, ...attrs });
      }
    });
    if (tr.docChanged) {
      if (storedMarks) tr.setStoredMarks(storedMarks);
      closeHistory(tr);
    }
    return true;
  }).run();
}
