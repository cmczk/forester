import { createAttachmentKey } from 'svelte/attachments';
import { dropParent, rowKey, supportsNestedFolders, type DropPosition, type DropTarget, type ItemLocation } from './workspaceTree';

type PointerDrag<Source> = {
  item: Source;
  row: HTMLElement;
  pointerID: number;
  startX: number;
  startY: number;
  active: boolean;
};

const attachTarget = createAttachmentKey();

export function createItemDrag(
  canMove: (source: ItemLocation, target: DropTarget, position: DropPosition) => boolean,
  onMove: (source: ItemLocation, target: DropTarget, position: DropPosition) => void,
) {
  const drag = createPointerDrag<ItemLocation, DropTarget>('item', (source, row, target, element, y) => {
    if (source.section !== target.section) return;
    let position: DropPosition;
    if ('containerID' in target) {
      position = 'inside';
    } else {
      if (rowKey(source) === rowKey(target)) return;
      const bounds = element.getBoundingClientRect();
      const fraction = (y - bounds.top) / bounds.height;
      position = fraction < 0.5 ? 'before' : 'after';
      if (fraction >= 0.3 && fraction <= 0.7) {
        if (target.folder && (!source.folder || supportsNestedFolders(source.section))) position = 'inside';
        // At the center of a sibling row, move it past that sibling in the direction of the drag.
        else if (element.closest('ul') === row.closest('ul')) position = bounds.top < row.getBoundingClientRect().top ? 'before' : 'after';
      }
    }
    if (position === 'inside' && dropParent(target, position) === source.parentID) return;
    if (canMove(source, target, position)) return position;
  }, onMove);

  function row(location: ItemLocation, disabled: boolean) {
    return { ...drag.target(location, disabled), ...drag.source(location, disabled) };
  }

  return { ...drag, row };
}

export function createSectionDrag<Section extends string>(
  onMove: (source: Section, target: Section, position: 'before' | 'after') => void,
) {
  return createPointerDrag<Section, Section, 'before' | 'after'>('section', (source, row, target, element, y) => {
    if (source === target) return;
    const bounds = element.getBoundingClientRect();
    const fraction = (y - bounds.top) / bounds.height;
    if (fraction >= 0.3 && fraction <= 0.7) return bounds.top < row.getBoundingClientRect().top ? 'before' : 'after';
    return fraction < 0.5 ? 'before' : 'after';
  }, onMove);
}

function createPointerDrag<Source, Target, Position extends DropPosition = DropPosition>(
  kind: 'item' | 'section',
  positionAt: (source: Source, row: HTMLElement, target: Target, element: HTMLElement, y: number) => Position | undefined,
  onMove: (source: Source, target: Target, position: Position) => void,
) {
  const targets = new WeakMap<HTMLElement, Target>();
  const targetSelector = `[data-item-target="${kind}"]`;
  let drag: PointerDrag<Source> | undefined;
  let highlighted: HTMLElement | undefined;
  let scrollFrame = 0;
  let suppressClick = false;

  function clearHighlight() {
    highlighted?.removeAttribute('data-item-drop');
    highlighted = undefined;
  }

  function finish() {
    cancelAnimationFrame(scrollFrame);
    clearHighlight();
    const previous = drag;
    drag = undefined;
    if (!previous) return;
    previous.row.removeAttribute('data-item-dragging');
    if (previous.row.hasPointerCapture(previous.pointerID)) previous.row.releasePointerCapture(previous.pointerID);
  }

  function targetAt(x: number, y: number) {
    return document.elementFromPoint(x, y)?.closest<HTMLElement>(targetSelector);
  }

  function dropAt(active: PointerDrag<Source>, x: number, y: number) {
    // The gaps between rows belong to their nearest drop edge.
    const element = targetAt(x, y) ?? targetAt(x, y - 4) ?? targetAt(x, y + 4);
    if (!element) return;
    const target = targets.get(element);
    if (target === undefined) return;
    const position = positionAt(active.item, active.row, target, element, y);
    if (position) return { element, target, position };
  }

  function preview(active: PointerDrag<Source>, x: number, y: number) {
    const next = dropAt(active, x, y);
    if (next?.element !== highlighted) clearHighlight();
    if (next) {
      highlighted = next.element;
      highlighted.dataset.itemDrop = next.position;
    }

    cancelAnimationFrame(scrollFrame);
    const scroll = document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-item-scroll]');
    if (!scroll) return;
    const bounds = scroll.getBoundingClientRect();
    const distance = Math.min(y - bounds.top, bounds.bottom - y);
    if (distance >= 28) return;
    const speed = Math.min(12, Math.ceil((28 - distance) / 2));
    scrollFrame = requestAnimationFrame(() => {
      const previous = scroll.scrollTop;
      scroll.scrollTop += y < bounds.top + bounds.height / 2 ? -speed : speed;
      if (scroll.scrollTop !== previous && drag === active) preview(active, x, y);
    });
  }

  function target(location: Target, disabled: boolean) {
    return {
      'data-item-target': disabled ? undefined : kind,
      [attachTarget]: (element: HTMLElement) => {
        if (disabled) return;
        targets.set(element, location);
        return () => targets.delete(element);
      },
    };
  }

  function source(location: Source, disabled: boolean) {
    return {
      'data-item-draggable': disabled ? undefined : '',
      onpointerdown(event: PointerEvent & { currentTarget: HTMLElement }) {
        if (disabled || drag || event.button !== 0 || !event.isPrimary) return;
        if (event.pointerType === 'touch' && !(event.target instanceof Element && event.target.closest('.item-grip'))) return;
        const row = event.currentTarget;
        row.setPointerCapture(event.pointerId);
        drag = { item: location, row, pointerID: event.pointerId, startX: event.clientX, startY: event.clientY, active: false };
      },
    };
  }

  function move(event: PointerEvent) {
    const active = drag;
    if (!active || active.pointerID !== event.pointerId) return;
    if (!(event.buttons & 1) || !active.row.isConnected) {
      finish();
      return;
    }
    if (!active.active) {
      if (Math.hypot(event.clientX - active.startX, event.clientY - active.startY) < 5) return;
      active.active = true;
      suppressClick = true;
      active.row.dataset.itemDragging = '';
    }
    event.preventDefault();
    preview(active, event.clientX, event.clientY);
  }

  function release(event: PointerEvent) {
    const active = drag;
    if (!active || active.pointerID !== event.pointerId || event.button !== 0) return;
    const drop = active.active ? dropAt(active, event.clientX, event.clientY) : undefined;
    finish();
    if (drop) onMove(active.item, drop.target, drop.position);
  }

  function cancel(event: PointerEvent) {
    if (drag?.pointerID === event.pointerId) finish();
  }

  function escape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || !drag?.active) return false;
    finish();
    event.preventDefault();
    event.stopPropagation();
    return true;
  }

  function resetClick() {
    suppressClick = false;
  }

  function preventDragClick(event: MouseEvent) {
    if (!suppressClick || event.detail === 0) return;
    suppressClick = false;
    event.preventDefault();
    event.stopPropagation();
  }

  return { finish, move, release, cancel, escape, resetClick, preventDragClick, source, target };
}
