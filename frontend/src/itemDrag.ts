export type TextLocation = { kind: 'text'; id: string; collectionID: string };
export type ItemLocation = TextLocation | { kind: 'collection'; id: string };
export type DropTarget = ItemLocation | { kind: 'root' };
export type DropPosition = 'before' | 'after' | 'inside';

export function createItemDrag(onMove: (source: ItemLocation, target: DropTarget, position: DropPosition) => void) {
  let source: ItemLocation | undefined;
  let highlighted: HTMLElement | undefined;

  function clearHighlight() {
    highlighted?.removeAttribute('data-item-drop');
    highlighted = undefined;
  }

  function finish() {
    source = undefined;
    clearHighlight();
  }

  function start(event: DragEvent, location: ItemLocation) {
    if (!event.dataTransfer) return;
    finish();
    source = location;
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('application/x-forester-item', location.id);
  }

  function positionAt(event: DragEvent, from: ItemLocation, to: DropTarget): DropPosition | undefined {
    if (to.kind === 'root') return from.kind === 'text' && from.collectionID ? 'inside' : undefined;
    if (from.kind === 'collection') {
      if (to.kind === 'collection' ? from.id === to.id : to.collectionID) return;
    } else if (to.kind === 'text') {
      if (from.collectionID === to.collectionID ? from.id === to.id : from.collectionID && to.collectionID) return;
    }

    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const offset = event.clientY - bounds.top;
    if (to.kind === 'collection' && from.kind === 'text' && !from.collectionID &&
        offset >= bounds.height / 4 && offset <= bounds.height * 3 / 4) {
      return 'inside';
    }
    return offset < bounds.height / 2 ? 'before' : 'after';
  }

  function target(location: DropTarget, disabled: boolean) {
    return {
      ondragover(event: DragEvent) {
        if (disabled || !source) return;
        const position = positionAt(event, source, location);
        if (!position) return;
        const row = event.currentTarget as HTMLElement;
        event.preventDefault();
        if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
        if (highlighted !== row) clearHighlight();
        highlighted = row;
        row.dataset.itemDrop = position;
      },
      ondragleave(event: DragEvent) {
        if (highlighted !== event.currentTarget) return;
        if (event.relatedTarget instanceof Node && highlighted?.contains(event.relatedTarget)) return;
        clearHighlight();
      },
      ondrop(event: DragEvent) {
        if (disabled || !source) return;
        const position = positionAt(event, source, location);
        if (!position) return;
        event.preventDefault();
        const from = source;
        finish();
        onMove(from, location, position);
      },
    };
  }

  return { start, finish, target };
}

export function moveRelative<T>(items: T[], from: number, anchor: number, position: 'before' | 'after') {
  if (from < 0 || anchor < 0) return false;
  const boundary = anchor + (position === 'after' ? 1 : 0);
  const to = from < boundary ? boundary - 1 : boundary;
  if (from === to) return false;
  const [item] = items.splice(from, 1);
  items.splice(to, 0, item);
  return true;
}
