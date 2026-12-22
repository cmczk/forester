export type Point = { x: number; y: number };
export type Rect = Point & { width: number; height: number };
export type CanvasPositions = ReadonlyMap<string, Point>;

export function selectionModifier(event: Pick<MouseEvent, 'shiftKey' | 'ctrlKey' | 'metaKey'>) {
  return event.shiftKey || event.ctrlKey || event.metaKey;
}

export function toggleSelection(selection: ReadonlySet<string>, id: string) {
  const next = new Set(selection);
  if (!next.delete(id)) next.add(id);
  return next;
}

export function selectionRect(start: Point, end: Point): Rect {
  return {
    x: Math.min(start.x, end.x), y: Math.min(start.y, end.y),
    width: Math.abs(start.x - end.x), height: Math.abs(start.y - end.y),
  };
}

export function selectInRect(base: ReadonlySet<string>, items: Iterable<Rect & { id: string }>, rect: Rect) {
  const selection = new Set(base);
  for (const item of items) {
    if (item.x < rect.x + rect.width && item.x + item.width > rect.x &&
        item.y < rect.y + rect.height && item.y + item.height > rect.y) selection.add(item.id);
  }
  return selection;
}

export function translatePositions(origins: CanvasPositions, dx: number, dy: number): CanvasPositions {
  return new Map(Array.from(origins, ([id, { x, y }]) => [id, { x: x + dx, y: y + dy }]));
}
