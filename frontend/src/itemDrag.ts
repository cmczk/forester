import { createAttachmentKey } from 'svelte/attachments';
import { dropParent, rowKey, supportsNestedFolders, type DropPosition, type DropTarget, type ItemLocation } from './workspaceTree';

type PointerDrag = {
  item: ItemLocation;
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
  const targets = new WeakMap<HTMLElement, DropTarget>();
  let drag: PointerDrag | undefined;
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

  function positionAt(element: HTMLElement, target: DropTarget, active: PointerDrag, y: number): DropPosition | undefined {
    if (active.item.section !== target.section) return;
    if ('containerID' in target) return 'inside';
    if (rowKey(active.item) === rowKey(target)) return;

    const bounds = element.getBoundingClientRect();
    const fraction = (y - bounds.top) / bounds.height;
    if (fraction >= 0.3 && fraction <= 0.7) {
      if (target.folder && (!active.item.folder || supportsNestedFolders(active.item.section))) return 'inside';
      // At the center of a sibling row, move it past that sibling in the direction of the drag.
      if (element.closest('ul') === active.row.closest('ul')) {
        return bounds.top < active.row.getBoundingClientRect().top ? 'before' : 'after';
      }
    }
    return fraction < 0.5 ? 'before' : 'after';
  }

  function targetAt(x: number, y: number) {
    return document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-item-target]');
  }

  function dropAt(active: PointerDrag, x: number, y: number) {
    // The gaps between rows belong to their nearest drop edge.
    const element = targetAt(x, y) ?? targetAt(x, y - 4) ?? targetAt(x, y + 4);
    const target = element && targets.get(element);
    if (!element || !target) return;
    const position = positionAt(element, target, active, y);
    if (!position || (position === 'inside' && dropParent(target, position) === active.item.parentID)) return;
    if (canMove(active.item, target, position)) return { element, target, position };
  }

  function preview(active: PointerDrag, x: number, y: number) {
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

  function target(location: DropTarget, disabled: boolean) {
    return {
      'data-item-target': disabled ? undefined : '',
      [attachTarget]: (element: HTMLElement) => {
        if (disabled) return;
        targets.set(element, location);
        return () => targets.delete(element);
      },
    };
  }

  function row(location: ItemLocation, disabled: boolean) {
    return {
      ...target(location, disabled),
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

  return { finish, move, release, cancel, escape, resetClick, preventDragClick, row, target };
}
