export type TextLocation = { textID: string; collectionID: string };
export type TextDropTarget = { collectionID: string; textID?: string };
export type DropPosition = 'before' | 'after' | 'inside';

export function createTextDrag(onMove: (source: TextLocation, target: TextDropTarget, position: DropPosition) => void) {
  let source: TextLocation | undefined;
  let highlighted: HTMLElement | undefined;

  function clearHighlight() {
    highlighted?.removeAttribute('data-text-drop');
    highlighted = undefined;
  }

  function finish() {
    source = undefined;
    clearHighlight();
  }

  function start(event: DragEvent, location: TextLocation) {
    if (!event.dataTransfer) return;
    finish();
    source = location;
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('application/x-forester-text', location.textID);
  }

  function accepts(target: TextDropTarget) {
    if (!source) return false;
    if (source.collectionID === target.collectionID) return !!target.textID && source.textID !== target.textID;
    return !source.collectionID && !!target.collectionID;
  }

  function positionAt(event: DragEvent, row: HTMLElement, target: TextDropTarget): DropPosition {
    if (!target.textID) return 'inside';
    const bounds = row.getBoundingClientRect();
    return event.clientY < bounds.top + bounds.height / 2 ? 'before' : 'after';
  }

  function target(location: TextDropTarget, disabled: boolean) {
    return {
      ondragover(event: DragEvent) {
        if (disabled || !accepts(location)) return;
        const row = event.currentTarget as HTMLElement;
        event.preventDefault();
        if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
        if (highlighted !== row) clearHighlight();
        highlighted = row;
        row.dataset.textDrop = positionAt(event, row, location);
      },
      ondragleave(event: DragEvent) {
        if (highlighted !== event.currentTarget) return;
        if (event.relatedTarget instanceof Node && highlighted?.contains(event.relatedTarget)) return;
        clearHighlight();
      },
      ondrop(event: DragEvent) {
        if (disabled || !source || !accepts(location)) return;
        event.preventDefault();
        const from = source;
        const position = positionAt(event, event.currentTarget as HTMLElement, location);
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
