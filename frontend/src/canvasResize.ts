import type { Rect } from './canvasSelection';

type Edge = -1 | 0 | 1;
export type Edges = { x: Edge; y: Edge };
export type Size = Pick<Rect, 'width' | 'height'>;

const minimumNoteSize = { width: 144, height: 96 };

export function noteEdges(event: PointerEvent & { currentTarget: HTMLElement }): Edges {
  const bounds = event.currentTarget.getBoundingClientRect();
  const margin = event.pointerType === 'touch' ? 12 : 7;
  const horizontal = Math.min(margin, bounds.width / 4);
  const vertical = Math.min(margin, bounds.height / 4);
  return {
    x: event.clientX - bounds.left <= horizontal ? -1 : bounds.right - event.clientX <= horizontal ? 1 : 0,
    y: event.clientY - bounds.top <= vertical ? -1 : bounds.bottom - event.clientY <= vertical ? 1 : 0,
  };
}

export function resizeCursor({ x, y }: Edges) {
  if (x && y) return x === y ? 'nwse-resize' : 'nesw-resize';
  return x ? 'ew-resize' : y ? 'ns-resize' : '';
}

export function resizeNoteRect(origin: Rect, edges: Edges, dx: number, dy: number,
  maximum: Size = { width: Infinity, height: Infinity }): Rect {
  const width = edges.x ? Math.max(Math.min(minimumNoteSize.width, origin.width),
    Math.min(maximum.width, origin.width + dx * edges.x)) : origin.width;
  const height = edges.y ? Math.max(Math.min(minimumNoteSize.height, origin.height),
    Math.min(maximum.height, origin.height + dy * edges.y)) : origin.height;
  return {
    x: origin.x + (edges.x < 0 ? origin.width - width : 0),
    y: origin.y + (edges.y < 0 ? origin.height - height : 0),
    width, height,
  };
}
