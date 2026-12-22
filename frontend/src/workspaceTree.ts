import { getLocale } from './paraglide/runtime.js';

export type SectionKind = 'text' | 'character' | 'location' | 'cultural-phenomenon' | 'artifact' | 'history-event';
export type TreeItem = { id: string; trashed?: boolean; trashedWithParent?: boolean } & ({ title: string } | { name: string });
export type TreeRow = { id: string; folder: boolean };
export type ItemLocation = TreeRow & { section: SectionKind; parentID: string };
export type DropTarget = ItemLocation | { section: SectionKind; containerID: string };
export type DropPosition = 'before' | 'after' | 'inside';
export type WorkspaceOrder = Record<string, string[]>;

export function supportsNestedFolders(section: SectionKind): section is 'text' | 'location' | 'cultural-phenomenon' {
  return section === 'text' || section === 'location' || section === 'cultural-phenomenon';
}

export function itemTitle(item: TreeItem) {
  return 'name' in item ? item.name : item.title;
}

export function rowKey(row: TreeRow) {
  return `${row.folder ? 'folder' : 'item'}:${row.id}`;
}

export function containerKey(section: SectionKind, parentID: string) {
  return `${section}/${parentID}`;
}

// Older projects can list one item in multiple folders. Prefer a live folder and
// retain the first assignment when several folders have the same trash status.
export function uniqueMembers<T extends { id: string; trashed?: boolean }>(
  folders: T[], read: (folder: T) => string[] | null | undefined, withMembers: (folder: T, members: string[]) => T,
) {
  const owner = new Map<string, T>();
  for (const folder of folders) {
    for (const id of read(folder) ?? []) {
      const previous = owner.get(id);
      if (!previous || (previous.trashed && !folder.trashed)) owner.set(id, folder);
    }
  }
  return folders.map((folder) => withMembers(folder, (read(folder) ?? []).filter((id) => owner.get(id) === folder)));
}

export function buildTree<I extends TreeItem, F extends TreeItem & { parentId?: string }>(
  items: I[], folders: F[], members: (folder: F) => string[] | null | undefined,
  order: WorkspaceOrder, section: SectionKind,
) {
  const itemsByID = new Map(items.map((item) => [item.id, item]));
  const foldersByID = new Map(folders.map((folder) => [folder.id, folder]));
  const ownerByItem = new Map<string, string>();
  const parentByItem = new Map<string, string>();
  const parentByFolder = new Map<string, string>();
  const children = new Map<string, TreeRow[]>();
  const trashChildren = new Map<string, TreeRow[]>();
  const nestedTrashRows = new Set<string>();

  function add(rowsByParent: Map<string, TreeRow[]>, row: TreeRow, parentID: string) {
    const siblings = rowsByParent.get(parentID);
    if (siblings) siblings.push(row);
    else rowsByParent.set(parentID, [row]);
  }

  function addTrashChild(row: TreeRow, item: TreeItem, parentID: string | undefined) {
    if (!item.trashedWithParent || !parentID || !foldersByID.get(parentID)?.trashed) return;
    add(trashChildren, row, parentID);
    nestedTrashRows.add(rowKey(row));
  }

  for (const folder of folders) {
    for (const id of members(folder) ?? []) {
      ownerByItem.set(id, folder.id);
      if (!folder.trashed) parentByItem.set(id, folder.id);
    }
    const row = { id: folder.id, folder: true };
    if (folder.trashed) {
      addTrashChild(row, folder, folder.parentId);
    } else {
      const parent = foldersByID.get(folder.parentId ?? '');
      const parentID = parent && !parent.trashed ? parent.id : '';
      if (parentID) parentByFolder.set(folder.id, parentID);
      add(children, row, parentID);
    }
  }
  for (const item of items) {
    const row = { id: item.id, folder: false };
    if (item.trashed) addTrashChild(row, item, ownerByItem.get(item.id));
    else add(children, row, parentByItem.get(item.id) ?? '');
  }

  const collator = new Intl.Collator(getLocale(), { numeric: true, sensitivity: 'base' });
  const titleOf = (row: TreeRow) => itemTitle((row.folder ? foldersByID : itemsByID).get(row.id)!);
  const compareRowsByTitle = (a: TreeRow, b: TreeRow) =>
    collator.compare(titleOf(a), titleOf(b)) || collator.compare(rowKey(a), rowKey(b));
  for (const rowsByParent of [children, trashChildren]) {
    for (const [parentID, rows] of rowsByParent) {
      const ranks = new Map((order[containerKey(section, parentID)] ?? []).map((key, index) => [key, index]));
      rows.sort((a, b) => (ranks.get(rowKey(a)) ?? ranks.size) - (ranks.get(rowKey(b)) ?? ranks.size)
        || compareRowsByTitle(a, b));
    }
  }
  return { children, trashChildren, nestedTrashRows, itemsByID, foldersByID, ownerByItem, parentByItem, parentByFolder,
    compareRowsByTitle };
}

export function dropParent(target: DropTarget, position: DropPosition) {
  if ('containerID' in target) return target.containerID;
  return position === 'inside' ? target.id : target.parentID;
}

export function folderBranch(rootID: string, children: ReadonlyMap<string, TreeRow[]>) {
  const folders = new Set([rootID]);
  const items = new Set<string>();
  for (const id of folders) {
    for (const row of children.get(id) ?? []) {
      (row.folder ? folders : items).add(row.id);
    }
  }
  return { folders, items };
}
