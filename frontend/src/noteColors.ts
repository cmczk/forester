import { IdeaNoteColor } from '../bindings/changeme/internal/project';
import { m } from './paraglide/messages.js';

export const defaultNoteColor = IdeaNoteColor.IdeaNoteColorDefault;

export const notePalette = [
  { value: defaultNoteColor, label: m.idea_note_color_default, color: 'var(--accent)' },
  { value: IdeaNoteColor.IdeaNoteColorRose, label: m.idea_note_color_rose, color: '#d48e8a' },
  { value: IdeaNoteColor.IdeaNoteColorCopper, label: m.idea_note_color_copper, color: '#d4a080' },
  { value: IdeaNoteColor.IdeaNoteColorAmber, label: m.idea_note_color_amber, color: '#d4b578' },
  { value: IdeaNoteColor.IdeaNoteColorMoss, label: m.idea_note_color_moss, color: '#a8bf80' },
  { value: IdeaNoteColor.IdeaNoteColorTeal, label: m.idea_note_color_teal, color: '#82bbb3' },
  { value: IdeaNoteColor.IdeaNoteColorLilac, label: m.idea_note_color_lilac, color: '#b7a0ce' },
];

export function noteColorStyle(color: IdeaNoteColor | undefined) {
  return color ? notePalette.find((item) => item.value === color)?.color : undefined;
}
