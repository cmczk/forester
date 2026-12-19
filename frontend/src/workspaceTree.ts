import { getLocale } from './paraglide/runtime.js';

export type SectionKind = 'text' | 'character' | 'location' | 'artifact' | 'history-event';
export type TreeItem = { id: string; trashed?: boolean; trashedWithParent?: boolean } & ({ title: string } | { name: string });
export type TreeRow = { id: string; folder: boolean };
export type ItemLocation = TreeRow & { section: SectionKind; parentID: string };
export type DropTarget = ItemLocation | { section: SectionKind; containerID: string };
export type DropPosition = 'before' | 'after' | 'inside';
export type WorkspaceOrder = Record<string, string[]>;

export function supportsNestedFolders(section: SectionKind): section is 'text' | 'location' {
  return section === 'text' || section === 'location';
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

  function add(row: TreeRow, parentID: string) {
    const siblings = children.get(parentID);
    if (siblings) siblings.push(row);
    else children.set(parentID, [row]);
  }

  for (const folder of folders) {
    for (const id of members(folder) ?? []) {
      ownerByItem.set(id, folder.id);
      if (!folder.trashed) parentByItem.set(id, folder.id);
    }
    if (!folder.trashed) {
      const parent = foldersByID.get(folder.parentId ?? '');
      const parentID = parent && !parent.trashed ? parent.id : '';
      if (parentID) parentByFolder.set(folder.id, parentID);
      add({ id: folder.id, folder: true }, parentID);
    }
  }
  for (const item of items) {
    if (!item.trashed) add({ id: item.id, folder: false }, parentByItem.get(item.id) ?? '');
  }

  const collator = new Intl.Collator(getLocale(), { numeric: true, sensitivity: 'base' });
  const titleOf = (row: TreeRow) => itemTitle((row.folder ? foldersByID : itemsByID).get(row.id)!);
  const compareRowsByTitle = (a: TreeRow, b: TreeRow) =>
    collator.compare(titleOf(a), titleOf(b)) || collator.compare(rowKey(a), rowKey(b));
  for (const [parentID, rows] of children) {
    const ranks = new Map((order[containerKey(section, parentID)] ?? []).map((key, index) => [key, index]));
    rows.sort((a, b) => (ranks.get(rowKey(a)) ?? ranks.size) - (ranks.get(rowKey(b)) ?? ranks.size)
      || compareRowsByTitle(a, b));
  }
  return { children, itemsByID, foldersByID, ownerByItem, parentByItem, parentByFolder, compareRowsByTitle };
}

export function dropParent(target: DropTarget, position: DropPosition) {
  if ('containerID' in target) return target.containerID;
  return position === 'inside' ? target.id : target.parentID;
}

export function folderBranch(
  rootID: string,
  tree: {
    itemsByID: ReadonlyMap<string, TreeItem>;
    foldersByID: ReadonlyMap<string, TreeItem & { parentId?: string }>;
    ownerByItem: ReadonlyMap<string, string>;
  },
  members: (id: string) => string[],
  include: (child: TreeItem, parent: TreeItem) => boolean,
) {
  const childFolders = new Map<string, (TreeItem & { parentId?: string })[]>();
  for (const folder of tree.foldersByID.values()) {
    if (!folder.parentId) continue;
    const siblings = childFolders.get(folder.parentId);
    if (siblings) siblings.push(folder);
    else childFolders.set(folder.parentId, [folder]);
  }
  const folders = new Set([rootID]);
  const items = new Set<string>();
  for (const id of folders) {
    const parent = tree.foldersByID.get(id)!;
    for (const child of childFolders.get(id) ?? []) {
      if (include(child, parent)) folders.add(child.id);
    }
    for (const member of members(id)) {
      const item = tree.itemsByID.get(member);
      if (item && tree.ownerByItem.get(member) === id && include(item, parent)) items.add(member);
    }
  }
  return { folders, items };
}
