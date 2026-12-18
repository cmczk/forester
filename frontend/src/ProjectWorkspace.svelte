<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { flushSync, onMount, tick, untrack, type Snippet } from 'svelte';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import BookOpen from '@lucide/svelte/icons/book-open';
  import Calendar from '@lucide/svelte/icons/calendar';
  import CalendarPlus from '@lucide/svelte/icons/calendar-plus';
  import CalendarRange from '@lucide/svelte/icons/calendar-range';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import Crosshair from '@lucide/svelte/icons/crosshair';
  import Diamond from '@lucide/svelte/icons/diamond';
  import DiamondPlus from '@lucide/svelte/icons/diamond-plus';
  import FilePlus from '@lucide/svelte/icons/file-plus';
  import FileText from '@lucide/svelte/icons/file-text';
  import FolderPlus from '@lucide/svelte/icons/folder-plus';
  import Gem from '@lucide/svelte/icons/gem';
  import Globe from '@lucide/svelte/icons/globe';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import LibraryBig from '@lucide/svelte/icons/library-big';
  import MapPin from '@lucide/svelte/icons/map-pin';
  import MapPinPlus from '@lucide/svelte/icons/map-pin-plus';
  import MapPinned from '@lucide/svelte/icons/map-pinned';
  import PanelLeftClose from '@lucide/svelte/icons/panel-left-close';
  import PanelLeftOpen from '@lucide/svelte/icons/panel-left-open';
  import Plus from '@lucide/svelte/icons/plus';
  import ScrollText from '@lucide/svelte/icons/scroll-text';
  import User from '@lucide/svelte/icons/user';
  import UserPlus from '@lucide/svelte/icons/user-plus';
  import Users from '@lucide/svelte/icons/users';
  import { Events } from '@wailsio/runtime';
  import { ProjectService, type OpenedProject } from '../bindings/changeme/internal/desktop';
  import { CollectionKind, TextKind, type Character, type CharacterGroup, type Collection, type RootItem, type Text } from '../bindings/changeme/internal/project';
  import type { ProjectSelection } from '../bindings/changeme/internal/settings';
  import CharacterDetails from './CharacterDetails.svelte';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import CollectionView from './CollectionView.svelte';
  import TextExport from './TextExport.svelte';
  import ProjectTrash, { renameShortcut, type TrashItemRef, type TrashMenuEvent, type TrashSource } from './ProjectTrash.svelte';
  import TextEditor, { type TextHeading } from './TextEditor.svelte';
  import { createItemDrag, moveRelative, type DropPosition, type DropTarget, type ItemLocation, type TextLocation } from './itemDrag';
  import { nextSidebarRow } from './sidebarNavigation';

  type TitledItem = { id: string; title: string; trashed?: boolean };
  type TitledGroup = TitledItem & { memberIds: string[]; parentId?: string };
  type TitledSection = { items: TitledItem[]; groups: TitledGroup[]; expanded: boolean };
  type WorkspaceItem = Text | Collection | Character | TitledItem;
  type TrashPreview = { title: string; text?: Text; character?: Character; list?: { items: string[]; emptyLabel: string } };
  const titledKinds = ['location', 'artifact', 'history-event'] as const;
  type TitledKind = typeof titledKinds[number];
  type GroupedItemKind = 'character' | TitledKind;
  type WorkspaceSelection = ProjectSelection & { kind: 'text' | 'collection' | GroupedItemKind };
  type GroupedItemSelection = { id: string; groupID: string };
  type GroupedItemSource = GroupedItemSelection & (
    { kind: GroupedItemKind; group?: never } | { kind: 'location'; group: true }
  );
  type GroupedItemDrag = {
    source: GroupedItemSource;
    handle: HTMLElement;
    pointerId: number;
    startX: number;
    startY: number;
  };

  const titledSectionOptions = {
    location: {
      id: 'world', label: m.world, icon: Globe, itemIcon: MapPin, groupIcon: MapPinned, addIcon: MapPinPlus,
      emptyMessage: m.no_locations, unlinkHint: m.remove_location_from_group,
      addItem: m.add_location, addGroup: m.create_location_group,
      itemTitle: m.location_title, groupTitle: m.location_group_title,
      editItem: m.edit_location_title, editGroup: m.edit_location_group_title,
      revealItem: m.reveal_location, revealGroup: m.reveal_location_group,
      itemActions: m.location_actions, groupActions: m.location_group_actions,
      deleteItem: m.delete_location_confirm, deleteGroup: m.delete_location_group_confirm,
      deleteItemDescription: m.delete_location_description, deleteGroupDescription: m.delete_location_group_description,
    },
    artifact: {
      id: 'artifacts', label: m.artifacts, icon: Gem, itemIcon: Diamond, groupIcon: Gem, addIcon: DiamondPlus,
      emptyMessage: m.no_artifacts, unlinkHint: m.remove_artifact_from_group,
      addItem: m.add_artifact, addGroup: m.create_artifact_group,
      itemTitle: m.artifact_title, groupTitle: m.artifact_group_title,
      editItem: m.edit_artifact_title, editGroup: m.edit_artifact_group_title,
      revealItem: m.reveal_artifact, revealGroup: m.reveal_artifact_group,
      itemActions: m.artifact_actions, groupActions: m.artifact_group_actions,
      deleteItem: m.delete_artifact_confirm, deleteGroup: m.delete_artifact_group_confirm,
      deleteItemDescription: m.delete_artifact_description, deleteGroupDescription: m.delete_artifact_group_description,
    },
    'history-event': {
      id: 'history', label: m.history, icon: ScrollText, itemIcon: Calendar, groupIcon: CalendarRange, addIcon: CalendarPlus,
      emptyMessage: m.no_history_events, unlinkHint: m.remove_history_event_from_group,
      addItem: m.add_history_event, addGroup: m.create_history_event_group,
      itemTitle: m.history_event_title, groupTitle: m.history_event_group_title,
      editItem: m.edit_history_event_title, editGroup: m.edit_history_event_group_title,
      revealItem: m.reveal_history_event, revealGroup: m.reveal_history_event_group,
      itemActions: m.history_event_actions, groupActions: m.history_event_group_actions,
      deleteItem: m.delete_history_event_confirm, deleteGroup: m.delete_history_event_group_confirm,
      deleteItemDescription: m.delete_history_event_description, deleteGroupDescription: m.delete_history_event_group_description,
    },
  };

  let { opened, onClose, onDirtyChange }: {
    opened: OpenedProject;
    onClose: (quit: boolean) => Promise<void>;
    onDirtyChange: (dirty: boolean) => void;
  } = $props();

  const project = untrack(() => opened);
  const textKinds = [
    { value: TextKind.TextKindShortStory, label: m.short_story() },
    { value: TextKind.TextKindNovella, label: m.novella() },
    { value: TextKind.TextKindNovel, label: m.novel() },
    { value: TextKind.TextKindScreenplay, label: m.screenplay() },
  ];
  const collectionKinds = [
    { value: CollectionKind.CollectionKindCompilation, label: m.compilation() },
    { value: CollectionKind.CollectionKindCycle, label: m.cycle() },
  ];
  const initialOrder = project.rootOrder!;
  let texts = $state<Text[]>(project.texts ?? []);
  let collections = $state<Collection[]>(project.collections ?? []);
  let characters = $state<Character[]>(project.characters ?? []);
  let characterGroups = $state<CharacterGroup[]>(project.characterGroups ?? []);
  let charactersByID = $derived(new Map(characters.map((character) => [character.id, character])));
  let visibleCharacters = $derived(characters.filter((character) => !character.trashed));
  let visibleCharacterGroups = $derived(characterGroups.filter((group) => !group.trashed));
  let titledSections = $state<Record<TitledKind, TitledSection>>({
    location: {
      items: project.locations ?? [],
      groups: (project.locationGroups ?? []).map(({ locationIds, ...group }) => ({ ...group, memberIds: locationIds ?? [] })),
      expanded: false,
    },
    artifact: {
      items: project.artifacts ?? [],
      groups: (project.artifactGroups ?? []).map(({ artifactIds, ...group }) => ({ ...group, memberIds: artifactIds ?? [] })),
      expanded: false,
    },
    'history-event': {
      items: project.historyEvents ?? [],
      groups: (project.historyEventGroups ?? []).map(({ eventIds, ...group }) => ({ ...group, memberIds: eventIds ?? [] })),
      expanded: false,
    },
  });
  let titledItemsByID = $derived({
    location: new Map(titledSections.location.items.map((item) => [item.id, item])),
    artifact: new Map(titledSections.artifact.items.map((item) => [item.id, item])),
    'history-event': new Map(titledSections['history-event'].items.map((item) => [item.id, item])),
  });
  let locationGroupsByID = $derived(new Map(titledSections.location.groups.map((group) => [group.id, group])));
  let visibleLocationGroupsByParent = $derived.by(() => {
    const children = new Map<string, TitledGroup[]>();
    for (const group of titledSections.location.groups) {
      if (group.trashed) continue;
      const parent = locationGroupsByID.get(group.parentId ?? '');
      const parentID = parent && !parent.trashed ? parent.id : '';
      const siblings = children.get(parentID);
      if (siblings) siblings.push(group);
      else children.set(parentID, [group]);
    }
    return children;
  });
  let rootOrder = $state<RootItem[]>(initialOrder);
  let textsByID = $derived(new Map(texts.map((text) => [text.id, text])));
  let collectionsByID = $derived(new Map(collections.map((collection) => [collection.id, collection])));
  let visibleRootOrder = $derived(rootOrder.filter(isVisibleRootItem));
  const restoredSelection = untrack(() => restoreSelection(project.lastSelection));
  const initialSelection = restoredSelection ?? untrack((): WorkspaceSelection | undefined => {
    const item = visibleRootOrder[0];
    return item && { kind: item.collection ? 'collection' : 'text', id: item.id };
  });
  const initialParentID = initialSelection?.parentId ?? '';
  let activeTextID = $state(initialSelection?.kind === 'text' ? initialSelection.id : '');
  let activeCollectionID = $state(initialSelection?.kind === 'collection' ? initialSelection.id
    : initialSelection?.kind === 'text' ? initialParentID : '');
  let characterSelection = $state.raw<GroupedItemSelection | undefined>(initialSelection?.kind === 'character'
    ? { id: initialSelection.id, groupID: initialParentID } : undefined);
  let titledSelection = $state.raw<(GroupedItemSelection & { kind: TitledKind }) | undefined>(
    initialSelection && initialSelection.kind !== 'text' && initialSelection.kind !== 'collection' && initialSelection.kind !== 'character'
      ? { kind: initialSelection.kind, id: initialSelection.id, groupID: initialParentID } : undefined);
  let activeText = $derived(textsByID.get(activeTextID));
  let activeCollection = $derived(collectionsByID.get(activeCollectionID));
  let activeCharacter = $derived(charactersByID.get(characterSelection?.id ?? ''));
  let activeCharacterGroup = $derived(visibleCharacterGroups.find((group) =>
    group.id === characterSelection?.groupID && group.characterIds?.includes(characterSelection.id)));
  let activeTitledOptions = $derived(titledSelection && titledSectionOptions[titledSelection.kind]);
  let activeTitledItem = $derived(titledSelection && titledItemsByID[titledSelection.kind].get(titledSelection.id));
  let activeTitledGroup = $derived(titledSelection && titledSections[titledSelection.kind].groups.find((group) =>
    !group.trashed && group.id === titledSelection?.groupID && (!titledSelection.id || group.memberIds.includes(titledSelection.id))));
  let activeItem = $derived(activeText ?? activeCollection ?? activeCharacter ?? activeTitledItem ?? activeTitledGroup);
  let trashSelection = $state.raw<TrashItemRef>();
  let trashPreview = $derived(trashSelection && getTrashPreview(trashSelection));
  let lastSelection = $derived.by((): WorkspaceSelection | null => {
    if (activeText) return { kind: 'text', id: activeText.id, parentId: activeCollection?.id };
    if (activeCollection) return { kind: 'collection', id: activeCollection.id };
    if (activeCharacter) return { kind: 'character', id: activeCharacter.id, parentId: activeCharacterGroup?.id };
    if (titledSelection && (activeTitledItem || activeTitledGroup)) {
      return { kind: titledSelection.kind, id: activeTitledItem?.id ?? '', parentId: activeTitledGroup?.id };
    }
    return null;
  });
  let activeTitleField = $derived(activeCharacter ? m.character_name() : activeTitledOptions
    ? (activeTitledItem ? activeTitledOptions.itemTitle() : activeTitledOptions.groupTitle())
    : activeText ? m.work_title() : m.collection_title());
  let revealLabel = $derived(activeCharacter ? m.reveal_character() : activeTitledOptions
    ? (activeTitledItem ? activeTitledOptions.revealItem() : activeTitledOptions.revealGroup())
    : activeText ? m.reveal_work() : m.reveal_collection());
  let revealList = $derived(activeCharacter ? 'characters-list' : activeTitledOptions ? `${activeTitledOptions.id}-list` : 'texts-list');
  let availableTexts = $derived(texts.filter((text) => !text.trashed && !activeCollection?.textIds?.includes(text.id))
    .map((text) => ({ value: text.id, label: text.title })));
  let trashSources: TrashSource[] = $derived([
    {
      kind: 'text', items: texts, icon: FileText, menuLabel: m.work_actions(), deleteTitle: (title) => m.delete_work_confirm({ title }),
      deleteDescription: m.delete_work_description(),
      moveToTrash: trashText, restore: restoreText, deletePermanently: deleteText,
    },
    {
      kind: 'collection', items: collections, icon: LibraryBig, menuLabel: m.collection_actions(), deleteTitle: (title) => m.delete_collection_confirm({ title }),
      deleteDescription: m.delete_collection_description(),
      moveToTrash: trashCollection, restore: restoreCollection, deletePermanently: deleteCollection,
    },
    {
      kind: 'character', items: characters.map(({ id, name, trashed }) => ({ id, title: name, trashed })),
      icon: User, menuLabel: m.character_actions(), deleteTitle: (title) => m.delete_character_confirm({ title }),
      deleteDescription: m.delete_character_description(),
      moveToTrash: (id) => setCharacterTrashed(id, true), restore: (id) => setCharacterTrashed(id, false), deletePermanently: deleteCharacter,
    },
    {
      kind: 'character-group', items: characterGroups, icon: Users, menuLabel: m.character_group_actions(),
      deleteTitle: (title) => m.delete_character_group_confirm({ title }), deleteDescription: m.delete_character_group_description(),
      moveToTrash: (id) => setCharacterGroupTrashed(id, true), restore: (id) => setCharacterGroupTrashed(id, false),
      deletePermanently: deleteCharacterGroup,
    },
    ...titledKinds.flatMap((kind): TrashSource[] => {
      const section = titledSections[kind];
      const options = titledSectionOptions[kind];
      return [
        {
          kind, items: section.items, icon: options.itemIcon, menuLabel: options.itemActions(),
          deleteTitle: (title) => options.deleteItem({ title }), deleteDescription: options.deleteItemDescription(),
          moveToTrash: (id) => setTitledItemTrashed(kind, id, true), restore: (id) => setTitledItemTrashed(kind, id, false),
          deletePermanently: (id) => deleteTitledItem(kind, id),
        },
        {
          kind: `${kind}-group`, items: section.groups, icon: options.groupIcon, menuLabel: options.groupActions(),
          deleteTitle: (title) => options.deleteGroup({ title }), deleteDescription: options.deleteGroupDescription(),
          moveToTrash: (id) => setTitledGroupTrashed(kind, id, true), restore: (id) => setTitledGroupTrashed(kind, id, false),
          deletePermanently: (id) => deleteTitledGroup(kind, id),
        },
      ];
    }),
  ]);
  const expandedCollections = new SvelteSet<string>();
  const expandedTexts = new SvelteSet<string>();
  const textHeadings = new SvelteMap<string, TextHeading[]>();
  const itemDrag = createItemDrag(dropItem);
  const expandedCharacterGroups = new SvelteSet<string>();
  const expandedTitledGroups = {
    location: new SvelteSet<string>(),
    artifact: new SvelteSet<string>(),
    'history-event': new SvelteSet<string>(),
  };
  let groupedItemDrag = $state.raw<GroupedItemDrag>();
  let draggingGroupedItem = $state(false);
  let groupedItemDropTarget = $state<string>();
  let skipGroupedItemClick = false;
  let revision = project.revision;
  let edits = $state(0);
  let savedEdits = $state(0);
  let dirty = $derived(edits !== savedEdits);
  let saving = $state(false);
  let saveError = $state('');
  let saveTimer: ReturnType<typeof setTimeout>;
  let inFlight: Promise<boolean> | undefined;
  let leaving = $state(false);
  let quitAfterDiscard = false;

  const minSidebarWidth = 195;
  const sidebarShortcut = 'F9';
  const initialSidebarWidth = project.sidebarWidth ?? 314;
  let workspaceWidth = $state(window.innerWidth);
  let sidebarWidth = $state(initialSidebarWidth);
  let savedSidebarWidth = initialSidebarWidth;
  let sidebarCollapsed = $state(false);
  let sidebarToggle: HTMLButtonElement;
  let textsExpanded = $state(false);
  let revealedRowID = $state('');
  let charactersExpanded = $state(false);
  let sidebarToggleLabel = $derived(sidebarCollapsed ? m.expand_sidebar() : m.collapse_sidebar());
  let maxSidebarWidth = $derived(Math.min(560, Math.max(minSidebarWidth, workspaceWidth - 360)));
  let visibleSidebarWidth = $derived(Math.min(sidebarWidth, maxSidebarWidth));
  let sidebarDrag = $state.raw<{ handle: HTMLElement; pointerId: number; startX: number; startWidth: number }>();

  const initialEditorZoom = project.editorZoom ?? 100;
  let editorZoom = $state(initialEditorZoom);
  let savedEditorZoom = initialEditorZoom;
  let savedSelection = project.lastSelection ?? null;
  let settingsSave: Promise<void> | undefined;
  let settingsSaveError = $state('');
  let focusMode = $state(false);
  let showFocusHint = $state(false);
  let focusHintTimer: ReturnType<typeof setTimeout>;
  let panel = $state<HTMLElement>();
  let textEditor = $state<ReturnType<typeof TextEditor>>();
  let addTextDialog: HTMLDialogElement;
  let addCollectionDialog: HTMLDialogElement;
  let addNamedItemDialog: HTMLDialogElement;
  let discardDialog: HTMLDialogElement;
  let projectTrash: ReturnType<typeof ProjectTrash>;
  let textExport: ReturnType<typeof TextExport>;
  let newTextTitle = $state('');
  let newTextKind = $state<TextKind>();
  let newTextCollection = $state<Collection>();
  let newCollectionTitle = $state('');
  let newCollectionKind = $state<CollectionKind>();
  let newItemKind = $state<GroupedItemKind>('character');
  let creatingGroup = $state(false);
  let newLocationParentID = '';
  let newItemTitle = $state('');
  let newItemHeading = $derived(newItemKind === 'character'
    ? (creatingGroup ? m.create_character_group() : m.add_character())
    : (creatingGroup ? titledSectionOptions[newItemKind].addGroup() : titledSectionOptions[newItemKind].addItem()));
  let newItemField = $derived(newItemKind === 'character'
    ? (creatingGroup ? m.character_group_title() : m.character_name())
    : (creatingGroup ? titledSectionOptions[newItemKind].groupTitle() : titledSectionOptions[newItemKind].itemTitle()));
  let titleEdit = $state<{ item: WorkspaceItem; draft: string; rowID?: string }>();
  let titleInput = $state<HTMLInputElement>();
  let titleButton = $state<HTMLButtonElement>();

  $effect(() => { onDirtyChange(dirty); });
  $effect(() => { if (trashSelection && !trashPreview) trashSelection = undefined; });
  $effect(() => {
    if (!sameSelection(lastSelection, savedSelection)) untrack(() => void saveProjectSettings());
  });

  onMount(() => {
    if (restoredSelection) expandActiveItemPath();
    const unsubscribe = Events.On('forester:close-requested', () => void leave(true));
    return () => {
      unsubscribe();
      itemDrag.finish();
      cancelGroupedItemDrag();
      clearTimeout(saveTimer);
      clearTimeout(focusHintTimer);
    };
  });

  function resizeSidebar(width: number) {
    const adjusted = Math.min(maxSidebarWidth, Math.max(minSidebarWidth, Math.round(width)));
    if (adjusted !== visibleSidebarWidth) sidebarWidth = adjusted;
  }

  function startSidebarDrag(event: PointerEvent & { currentTarget: HTMLElement }) {
    if (event.button !== 0 || !event.isPrimary || sidebarDrag) return;
    event.preventDefault();
    const handle = event.currentTarget;
    handle.setPointerCapture(event.pointerId);
    sidebarDrag = { handle, pointerId: event.pointerId, startX: event.clientX, startWidth: visibleSidebarWidth };
  }

  function moveSidebarDrag(event: PointerEvent) {
    if (sidebarDrag?.pointerId !== event.pointerId) return;
    if (!(event.buttons & 1)) {
      endSidebarDrag(event);
      return;
    }
    resizeSidebar(sidebarDrag.startWidth + event.clientX - sidebarDrag.startX);
  }

  function endSidebarDrag(event?: PointerEvent) {
    const drag = sidebarDrag;
    if (!drag || (event && event.pointerId !== drag.pointerId)) return;
    sidebarDrag = undefined;
    if (drag.handle.hasPointerCapture(drag.pointerId)) drag.handle.releasePointerCapture(drag.pointerId);
    void saveProjectSettings();
  }

  function toggleSidebar() {
    endSidebarDrag();
    if (!sidebarCollapsed) {
      if (sidebarToggle.closest('aside')?.contains(document.activeElement)) sidebarToggle.focus({ preventScroll: true });
      if (titleEdit?.rowID) commitTitleEdit();
    }
    sidebarCollapsed = !sidebarCollapsed;
  }

  function toggleFocusMode() {
    if (!activeText || leaving || addTextDialog.open || addCollectionDialog.open || addNamedItemDialog.open ||
        discardDialog.open || projectTrash?.isOpen() || textExport?.isOpen()) return;
    commitTitleEdit();
    endSidebarDrag();
    textEditor?.focusText();
    focusMode = !focusMode;
    showFocusHint = focusMode;
    clearTimeout(focusHintTimer);
    if (focusMode) focusHintTimer = setTimeout(() => { showFocusHint = false; }, 3000);
  }

  function useWorkspaceShortcut(event: KeyboardEvent) {
    if (projectTrash?.isOpen() || addTextDialog.open || addCollectionDialog.open || addNamedItemDialog.open ||
        discardDialog.open || textExport?.isOpen()) return;
    const unmodified = !event.ctrlKey && !event.metaKey && !event.altKey && !event.shiftKey && !event.isComposing;
    if (event.key === sidebarShortcut && unmodified && !focusMode && !leaving) {
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) toggleSidebar();
      return;
    }

    if (!activeText || trashPreview) return;
    if (textEditor?.useZoomShortcut(event)) return;

    const exitWithEscape = event.key === 'Escape' && focusMode && !textEditor?.isEnteringUnicode();
    if (event.key !== 'F12' && !exitWithEscape) return;
    if (!unmodified) return;
    event.preventDefault();
    event.stopPropagation();
    if (!event.repeat) toggleFocusMode();
  }

  function resizeSidebarWithKey(event: KeyboardEvent) {
    let width: number;
    switch (event.key) {
      case 'ArrowLeft': width = visibleSidebarWidth - 16; break;
      case 'ArrowRight': width = visibleSidebarWidth + 16; break;
      case 'Home': width = minSidebarWidth; break;
      case 'End': width = maxSidebarWidth; break;
      default: return;
    }
    event.preventDefault();
    resizeSidebar(width);
    void saveProjectSettings();
  }

  function recordEdit() {
    edits += 1;
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => void save(), 1000);
  }

  function changeEditorZoom(value: number) {
    if (editorZoom === value) return;
    editorZoom = value;
    void saveProjectSettings();
  }

  function saveProjectSettings() {
    if (editorZoom === savedEditorZoom && (sidebarDrag || sidebarWidth === savedSidebarWidth) &&
        sameSelection(lastSelection, savedSelection)) return settingsSave;
    settingsSave ??= writeProjectSettings().finally(() => { settingsSave = undefined; });
    return settingsSave;
  }

  async function writeProjectSettings() {
    settingsSaveError = '';
    try {
      while (true) {
        if (editorZoom !== savedEditorZoom) {
          const zoom = editorZoom;
          await ProjectService.SetEditorZoom(project.project.path, zoom);
          savedEditorZoom = zoom;
        } else if (!sidebarDrag && sidebarWidth !== savedSidebarWidth) {
          const width = sidebarWidth;
          await ProjectService.SetSidebarWidth(project.project.path, width);
          savedSidebarWidth = width;
        } else if (!sameSelection(lastSelection, savedSelection)) {
          const selection = lastSelection;
          await ProjectService.SetLastSelection(project.project.path, selection);
          savedSelection = selection;
        } else {
          return;
        }
      }
    } catch (error) {
      settingsSaveError = m.settings_save_failed({ error: error instanceof Error ? error.message : String(error) });
    }
  }

  function editText(id: string, html: string) {
    const text = textsByID.get(id);
    if (text && text.html !== html) {
      text.html = html;
      recordEdit();
    }
  }

  function editCharacterDescription(character: Character, field: 'shortDescription' | 'description', value: string) {
    if ((character[field] ?? '') === value) return;
    character[field] = value;
    recordEdit();
  }

  function changeTextKind(kind: TextKind) {
    if (!activeText || activeText.kind === kind) return;
    activeText.kind = kind;
    recordEdit();
  }

  function changeCollectionKind(kind: CollectionKind) {
    if (!activeCollection || activeCollection.kind === kind) return;
    activeCollection.kind = kind;
    recordEdit();
  }

  function save() {
    clearTimeout(saveTimer);
    inFlight ??= savePending().finally(() => { inFlight = undefined; });
    return inFlight;
  }

  async function savePending() {
    if (!dirty) return true;
    saving = true;
    saveError = '';
    try {
      while (dirty) {
        const savingEdits = edits;
        revision = await ProjectService.Save(project.project.path, revision,
          $state.snapshot(texts), $state.snapshot(collections), $state.snapshot(rootOrder),
          $state.snapshot(characters), $state.snapshot(characterGroups),
          $state.snapshot(titledSections.location.items),
          $state.snapshot(titledSections.location.groups).map(({ memberIds, ...group }) => ({ ...group, locationIds: memberIds })),
          $state.snapshot(titledSections.artifact.items),
          $state.snapshot(titledSections.artifact.groups).map(({ memberIds, ...group }) => ({ ...group, artifactIds: memberIds })),
          $state.snapshot(titledSections['history-event'].items),
          $state.snapshot(titledSections['history-event'].groups).map(({ memberIds, ...group }) => ({ ...group, eventIds: memberIds })));
        savedEdits = savingEdits;
      }
      return true;
    } catch (error) {
      saveError = error instanceof Error ? error.message : String(error);
      return false;
    } finally {
      saving = false;
    }
  }

  function selectText(id: string, collectionID = '') {
    trashSelection = undefined;
    if (!characterSelection && !titledSelection && activeTextID === id && activeCollectionID === collectionID) return;
    commitTitleEdit();
    if (activeTextID !== id && panel) panel.scrollTop = 0;
    characterSelection = undefined;
    titledSelection = undefined;
    activeTextID = id;
    activeCollectionID = collectionID;
    if (collectionID) expandedCollections.add(collectionID);
  }

  function selectCollection(id: string) {
    trashSelection = undefined;
    commitTitleEdit();
    characterSelection = undefined;
    titledSelection = undefined;
    activeTextID = '';
    activeCollectionID = id;
  }

  function selectCharacter(id: string, groupID = '') {
    trashSelection = undefined;
    if (characterSelection?.id === id && characterSelection.groupID === groupID) return;
    commitTitleEdit();
    activeTextID = '';
    activeCollectionID = '';
    titledSelection = undefined;
    characterSelection = { id, groupID };
    if (groupID) expandedCharacterGroups.add(groupID);
  }

  function selectTitledItem(kind: TitledKind, id: string, groupID = '') {
    trashSelection = undefined;
    if (titledSelection?.kind === kind && titledSelection.id === id && titledSelection.groupID === groupID) return;
    commitTitleEdit();
    activeTextID = '';
    activeCollectionID = '';
    characterSelection = undefined;
    titledSelection = { kind, id, groupID };
    if (id && groupID) expandedTitledGroups[kind].add(groupID);
  }

  function sameSelection(first: ProjectSelection | null, second: ProjectSelection | null) {
    return first?.kind === second?.kind && first?.id === second?.id && first?.parentId === second?.parentId;
  }

  function restoreSelection(saved: ProjectSelection | null | undefined): WorkspaceSelection | undefined {
    if (!saved) return;
    const { kind, id, parentId = '' } = saved;
    if (kind === 'text') {
      const text = textsByID.get(id);
      if (!text || text.trashed) return;
      const collection = collectionsByID.get(parentId);
      if (collection && !collection.trashed && collection.textIds?.includes(id)) return { kind, id, parentId };
      if (rootItemIndex(id) >= 0) return { kind, id };
      const linked = findActiveCollection(id);
      if (linked) return { kind, id, parentId: linked.id };
      return;
    }
    if (kind === 'collection') {
      if (visibleRootOrder.some((item) => item.collection && item.id === id)) return { kind, id };
      return;
    }
    if (kind === 'character') {
      const character = charactersByID.get(id);
      if (!character || character.trashed) return;
      const group = visibleCharacterGroups.find((group) => group.id === parentId && group.characterIds?.includes(id));
      return { kind, id, parentId: group?.id };
    }
    const titledKind = titledKinds.find((candidate) => candidate === kind);
    if (!titledKind) return;
    const group = titledSections[titledKind].groups.find((group) =>
      group.id === parentId && !group.trashed && (!id || group.memberIds.includes(id)));
    const item = titledItemsByID[titledKind].get(id);
    if (id ? item && !item.trashed : group) return { kind: titledKind, id, parentId: group?.id };
  }

  function expandLocationPath(groupID: string) {
    for (let group = locationGroupsByID.get(groupID); group && !group.trashed; group = locationGroupsByID.get(group.parentId ?? '')) {
      expandedTitledGroups.location.add(group.id);
    }
  }

  function toggleCollection(id: string) {
    selectCollection(id);
    if (expandedCollections.has(id)) expandedCollections.delete(id);
    else expandedCollections.add(id);
  }

  function textRowID(id: string, collectionID: string) {
    return collectionID ? `${collectionID}-${id}` : id;
  }

  function expandActiveItemPath() {
    if (activeCharacter) {
      charactersExpanded = true;
      if (activeCharacterGroup) expandedCharacterGroups.add(activeCharacterGroup.id);
      return groupedItemRowID('character', activeCharacter.id, activeCharacterGroup?.id);
    }
    if (titledSelection) {
      const { kind } = titledSelection;
      titledSections[kind].expanded = true;
      if (activeTitledGroup) {
        if (kind === 'location') {
          expandLocationPath(activeTitledItem ? activeTitledGroup.id : activeTitledGroup.parentId ?? '');
        } else if (activeTitledItem) {
          expandedTitledGroups[kind].add(activeTitledGroup.id);
        }
      }
      return activeTitledItem
        ? groupedItemRowID(kind, activeTitledItem.id, activeTitledGroup?.id)
        : `${kind}-group-row-${titledSelection.groupID}`;
    }
    textsExpanded = true;
    if (activeText && activeCollectionID) expandedCollections.add(activeCollectionID);
    return activeText ? `text-row-${textRowID(activeTextID, activeCollectionID)}` : `collection-row-${activeCollectionID}`;
  }

  async function revealActiveItem() {
    sidebarCollapsed = false;
    const rowID = expandActiveItemPath();
    await tick();

    const row = document.getElementById(rowID);
    if (!row) return;
    row.focus({ preventScroll: true });
    row.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    revealedRowID = rowID;
  }

  function clearRevealedRow(event: FocusEvent & { currentTarget: HTMLButtonElement }) {
    if (revealedRowID === event.currentTarget.id) revealedRowID = '';
  }

  function toggleText(id: string, collectionID: string) {
    selectText(id, collectionID);
    const rowID = textRowID(id, collectionID);
    if (expandedTexts.has(rowID)) expandedTexts.delete(rowID);
    else expandedTexts.add(rowID);
  }

  function collectionMembers(collection: Collection) {
    return (collection.textIds ?? []).map((id) => textsByID.get(id)).filter((text): text is Text => text !== undefined && !text.trashed);
  }

  function linkText(collection: Collection, id: string) {
    if (collection.textIds?.includes(id)) return;
    collection.textIds = [...(collection.textIds ?? []), id];
    if (textsByID.get(id)?.collectionOnly) removeRootItem(id);
    expandedCollections.add(collection.id);
    recordEdit();
  }

  function moveText(collection: Collection, id: string, offset: number) {
    const ids = collection.textIds ?? [];
    const members = collectionMembers(collection);
    const index = members.findIndex((text) => text.id === id);
    const neighbor = members[index + offset];
    if (index < 0 || !neighbor) return;
    const source = ids.indexOf(id);
    const destination = ids.indexOf(neighbor.id);
    [ids[source], ids[destination]] = [ids[destination], ids[source]];
    recordEdit();
  }

  function dropItem(source: ItemLocation, target: DropTarget, position: DropPosition) {
    if (leaving) return;
    if (source.kind === 'text' && target.kind === 'collection' && position === 'inside') {
      dropTextInCollection(source, target.id);
      return;
    }
    if (source.kind === 'text' && target.kind === 'text' && target.collectionID && position !== 'inside') {
      dropTextInCollection(source, target.collectionID, { id: target.id, position });
      return;
    }
    dropItemAtRoot(source, target, position);
  }

  function dropCharacter(source: GroupedItemSource, targetID: string) {
    const character = charactersByID.get(source.id);
    const from = characterGroups.find((group) => group.id === source.groupID);
    const target = characterGroups.find((group) => group.id === targetID);
    if (!character || character.trashed || target?.trashed || from?.trashed) return;
    if (targetID && target) {
      expandedCharacterGroups.add(target.id);
      if (target.characterIds?.includes(source.id)) return;
      target.characterIds = [...(target.characterIds ?? []), source.id];
    } else if (!targetID && from?.characterIds?.includes(source.id)) {
      from.characterIds = from.characterIds.filter((id) => id !== source.id);
    } else {
      return;
    }
    recordEdit();
  }

  function dropTitledItem(kind: TitledKind, source: GroupedItemSelection, targetID: string) {
    const item = titledItemsByID[kind].get(source.id);
    const { groups } = titledSections[kind];
    const from = groups.find((group) => group.id === source.groupID);
    const target = groups.find((group) => group.id === targetID);
    if (!item || item.trashed || target?.trashed || from?.trashed) return;
    if (targetID && target) {
      expandedTitledGroups[kind].add(target.id);
      if (target.memberIds.includes(source.id)) return;
      target.memberIds.push(source.id);
    } else if (!targetID && from?.memberIds.includes(source.id)) {
      from.memberIds = from.memberIds.filter((id) => id !== source.id);
      if (titledSelection?.kind === kind && titledSelection.id === source.id && titledSelection.groupID === from.id) {
        selectTitledItem(kind, source.id);
      }
    } else {
      return;
    }
    recordEdit();
  }

  function startGroupedItemDrag(event: PointerEvent & { currentTarget: HTMLElement }, source: GroupedItemSource) {
    if (leaving || groupedItemDrag || event.button !== 0 || !event.isPrimary) return;
    skipGroupedItemClick = false;
    if (event.pointerType === 'touch') return;
    event.preventDefault();
    const handle = event.currentTarget;
    handle.setPointerCapture(event.pointerId);
    groupedItemDrag = { source, handle, pointerId: event.pointerId, startX: event.clientX, startY: event.clientY };
  }

  function groupedItemTargetAt(event: PointerEvent, source: GroupedItemSource) {
    const target = document.elementFromPoint(event.clientX, event.clientY)
      ?.closest<HTMLElement>('[data-group-drop]');
    const targetID = target?.dataset.groupDrop;
    if (target?.dataset.groupKind !== source.kind || targetID === undefined || targetID === source.groupID) return;
    if (source.group) {
      for (let group = locationGroupsByID.get(targetID); group; group = locationGroupsByID.get(group.parentId ?? '')) {
        if (group.id === source.id) return;
      }
    }
    return targetID;
  }

  function moveGroupedItemDrag(event: PointerEvent) {
    const drag = groupedItemDrag;
    if (!drag || drag.pointerId !== event.pointerId) return;
    if (!(event.buttons & 1)) {
      cancelGroupedItemDrag(event);
      return;
    }
    if (!draggingGroupedItem && !movedGroupedItemPointer(event, drag)) return;
    draggingGroupedItem = true;
    skipGroupedItemClick = true;
    groupedItemDropTarget = groupedItemTargetAt(event, drag.source);
  }

  function movedGroupedItemPointer(event: PointerEvent, drag: GroupedItemDrag) {
    return Math.hypot(event.clientX - drag.startX, event.clientY - drag.startY) >= 5;
  }

  function finishGroupedItemDrag(event: PointerEvent) {
    const drag = groupedItemDrag;
    if (!drag || drag.pointerId !== event.pointerId || event.button !== 0) return;
    skipGroupedItemClick = draggingGroupedItem || movedGroupedItemPointer(event, drag);
    const target = skipGroupedItemClick ? groupedItemTargetAt(event, drag.source) : undefined;
    cancelGroupedItemDrag(event);
    if (leaving || target === undefined) return;
    if (drag.source.kind === 'character') dropCharacter(drag.source, target);
    else if (drag.source.group) {
      const group = locationGroupsByID.get(drag.source.id);
      if (!group || group.trashed) return;
      group.parentId = target || undefined;
      expandLocationPath(target);
      recordEdit();
    } else dropTitledItem(drag.source.kind, drag.source, target);
  }

  function cancelGroupedItemDrag(event?: PointerEvent) {
    const drag = groupedItemDrag;
    if (!drag || (event && drag.pointerId !== event.pointerId)) return;
    groupedItemDrag = undefined;
    draggingGroupedItem = false;
    groupedItemDropTarget = undefined;
    if (drag.handle.hasPointerCapture(drag.pointerId)) drag.handle.releasePointerCapture(drag.pointerId);
  }

  function setCharacterTrashed(id: string, trashed: boolean) {
    const character = charactersByID.get(id);
    if (!character) return;
    cancelGroupedItemDrag();
    character.trashed = trashed;
    if (trashed) selectAfterCharacterRemoval(id);
    else charactersExpanded = true;
  }

  function deleteCharacter(id: string) {
    cancelGroupedItemDrag();
    characters = characters.filter((character) => character.id !== id);
    for (const group of characterGroups) {
      if (group.characterIds?.includes(id)) group.characterIds = group.characterIds.filter((member) => member !== id);
    }
    selectAfterCharacterRemoval(id);
  }

  function selectAfterCharacterRemoval(id: string) {
    if (characterSelection?.id !== id) return;
    const next = visibleCharacters[0];
    if (next) selectCharacter(next.id);
    else selectNearbyRoot(-1);
  }

  function setCharacterGroupTrashed(id: string, trashed: boolean) {
    const group = characterGroups.find((group) => group.id === id);
    if (!group) return;
    cancelGroupedItemDrag();
    group.trashed = trashed;
    if (!trashed) charactersExpanded = true;
  }

  function deleteCharacterGroup(id: string) {
    cancelGroupedItemDrag();
    characterGroups = characterGroups.filter((group) => group.id !== id);
    expandedCharacterGroups.delete(id);
  }

  function setTitledItemTrashed(kind: TitledKind, id: string, trashed: boolean) {
    const item = titledItemsByID[kind].get(id);
    if (!item) return;
    cancelGroupedItemDrag();
    item.trashed = trashed;
    if (!trashed) titledSections[kind].expanded = true;
    else if (titledSelection?.kind === kind && titledSelection.id === id) selectAfterTitledItemRemoval(kind);
  }

  function deleteTitledItem(kind: TitledKind, id: string) {
    cancelGroupedItemDrag();
    const section = titledSections[kind];
    section.items = section.items.filter((item) => item.id !== id);
    for (const group of section.groups) {
      if (group.memberIds.includes(id)) group.memberIds = group.memberIds.filter((member) => member !== id);
    }
    if (titledSelection?.kind === kind && titledSelection.id === id) selectAfterTitledItemRemoval(kind);
  }

  function selectAfterTitledItemRemoval(kind: TitledKind) {
    const section = titledSections[kind];
    const parent = section.groups.find((group) => !group.trashed && group.id === titledSelection?.groupID);
    const nextItem = section.items.find((item) => !item.trashed);
    const nextGroup = section.groups.find((group) => !group.trashed);
    if (parent) selectTitledItem(kind, '', parent.id);
    else if (nextItem) selectTitledItem(kind, nextItem.id);
    else if (nextGroup) selectTitledItem(kind, '', nextGroup.id);
    else selectNearbyRoot(-1);
  }

  function setTitledGroupTrashed(kind: TitledKind, id: string, trashed: boolean) {
    const section = titledSections[kind];
    const group = section.groups.find((group) => group.id === id);
    if (!group) return;
    cancelGroupedItemDrag();
    group.trashed = trashed;
    if (trashed) selectAfterTitledGroupRemoval(kind, group);
    else {
      section.expanded = true;
      if (kind === 'location' && group.parentId) expandLocationPath(group.parentId);
    }
  }

  function deleteTitledGroup(kind: TitledKind, id: string) {
    cancelGroupedItemDrag();
    const section = titledSections[kind];
    const group = section.groups.find((group) => group.id === id);
    if (!group) return;
    if (kind === 'location') {
      for (const child of section.groups) {
        if (child.parentId === id) child.parentId = undefined;
      }
    }
    section.groups = section.groups.filter((group) => group.id !== id);
    expandedTitledGroups[kind].delete(id);
    selectAfterTitledGroupRemoval(kind, group);
  }

  function selectAfterTitledGroupRemoval(kind: TitledKind, group: TitledGroup) {
    if (titledSelection?.kind !== kind || titledSelection.groupID !== group.id) return;
    if (titledSelection.id) selectTitledItem(kind, titledSelection.id);
    else {
      const parent = locationGroupsByID.get(group.parentId ?? '');
      if (parent && !parent.trashed) selectTitledItem(kind, '', parent.id);
      else selectAfterTitledItemRemoval(kind);
    }
  }

  function dropTextInCollection(source: TextLocation, collectionID: string, placement?: { id: string; position: 'before' | 'after' }) {
    const collection = collectionsByID.get(collectionID);
    if (!collection) return;
    const ids = collection.textIds ?? [];
    const anchor = placement ? ids.indexOf(placement.id) : -1;
    if (placement && anchor < 0) return;
    if (source.collectionID === collection.id) {
      if (placement && moveRelative(ids, ids.indexOf(source.id), anchor, placement.position)) recordEdit();
      return;
    }

    const text = textsByID.get(source.id);
    const from = rootItemIndex(source.id);
    if (!text || source.collectionID || from < 0) return;
    if (!ids.includes(text.id)) ids.push(text.id);
    if (placement) moveRelative(ids, ids.indexOf(text.id), anchor, placement.position);
    collection.textIds = ids;
    text.collectionOnly = true;
    rootOrder.splice(from, 1);
    expandedCollections.add(collection.id);
    if (expandedTexts.delete(text.id)) expandedTexts.add(textRowID(text.id, collection.id));
    if (activeTextID === text.id && !activeCollectionID) selectText(text.id, collection.id);
    recordEdit();
  }

  function rootItemIndex(id: string, collection = false) {
    return rootOrder.findIndex((item) => item.id === id && !!item.collection === collection);
  }

  function isVisibleRootItem(item: RootItem) {
    const entity = item.collection ? collectionsByID.get(item.id) : textsByID.get(item.id);
    return !!entity && !entity.trashed;
  }

  function ensureRootItem(id: string, collection = false) {
    if (rootItemIndex(id, collection) < 0) rootOrder.push(collection ? { id, collection: true } : { id });
  }

  function removeRootItem(id: string, collection = false) {
    const index = rootItemIndex(id, collection);
    if (index >= 0) rootOrder.splice(index, 1);
  }

  function dropItemAtRoot(source: ItemLocation, target: DropTarget, position: DropPosition) {
    const anchor = target.kind === 'root' ? -1 : rootItemIndex(target.id, target.kind === 'collection');
    if (position !== 'inside' && anchor < 0) return;

    const sourceCollectionID = source.kind === 'text' ? source.collectionID : '';
    if (sourceCollectionID) {
      const collection = collectionsByID.get(sourceCollectionID);
      const text = textsByID.get(source.id);
      if (!text || !collection?.textIds?.includes(text.id)) return;
      showTextAtRoot(text);
      if (expandedTexts.has(textRowID(text.id, collection.id))) expandedTexts.add(text.id);
      unlinkText(collection, text.id);
      textsExpanded = true;
      if (activeTextID === text.id && activeCollectionID === collection.id) selectText(text.id);
    }
    const from = rootItemIndex(source.id, source.kind === 'collection');
    const moved = position !== 'inside' && moveRelative(rootOrder, from, anchor, position);
    if (moved || sourceCollectionID) recordEdit();
  }

  function showTextAtRoot(text: Text) {
    if (!text.collectionOnly) return;
    text.collectionOnly = false;
    ensureRootItem(text.id);
  }

  function unlinkText(collection: Collection, id: string) {
    collection.textIds = (collection.textIds ?? []).filter((linkedID) => linkedID !== id);
    expandedTexts.delete(textRowID(id, collection.id));
  }

  function removeTextLink(collection: Collection, id: string) {
    unlinkText(collection, id);
    showUnlinkedTextAtRoot(id);
    recordEdit();
  }

  function showUnlinkedTextAtRoot(id: string) {
    const text = textsByID.get(id);
    if (!text?.collectionOnly || text.trashed || findActiveCollection(id)) return;
    // Keep collection-only placement while an original collection can still be restored.
    if (!collections.some((collection) => collection.textIds?.includes(id))) text.collectionOnly = false;
    ensureRootItem(id);
  }

  function findActiveCollection(textID: string) {
    return collections.find((collection) => !collection.trashed && collection.textIds?.includes(textID));
  }

  function selectNearbyRoot(index: number) {
    const item = rootOrder.slice(index + 1).find(isVisibleRootItem) ?? rootOrder.findLast(isVisibleRootItem);
    if (item?.collection) selectCollection(item.id);
    else selectText(item?.id ?? '');
  }

  function trashText(id: string) {
    const text = textsByID.get(id);
    if (!text) return;
    commitTitleEdit();
    itemDrag.finish();
    text.trashed = true;
    selectAfterTextRemoval(id);
  }

  function selectAfterTextRemoval(id: string) {
    if (activeTextID !== id) return;
    if (activeCollectionID) selectCollection(activeCollectionID);
    else selectNearbyRoot(rootItemIndex(id));
  }

  function trashCollection(id: string) {
    const collection = collectionsByID.get(id);
    if (!collection) return;
    commitTitleEdit();
    itemDrag.finish();
    collection.trashed = true;
    for (const textID of collection.textIds ?? []) showUnlinkedTextAtRoot(textID);
    selectAfterCollectionRemoval(id);
  }

  function selectAfterCollectionRemoval(id: string) {
    if (activeCollectionID !== id) return;
    if (activeText) {
      const parent = activeText.collectionOnly ? findActiveCollection(activeTextID) : undefined;
      selectText(activeTextID, parent?.id);
    } else {
      selectNearbyRoot(rootItemIndex(id, true));
    }
  }

  function restoreText(id: string) {
    const text = textsByID.get(id);
    if (!text) return;
    text.trashed = false;
    if (text.collectionOnly) showUnlinkedTextAtRoot(id);
    else ensureRootItem(id);
    textsExpanded = true;
  }

  function restoreCollection(id: string) {
    const collection = collectionsByID.get(id);
    if (!collection) return;
    collection.trashed = false;
    ensureRootItem(id, true);
    for (const textID of collection.textIds ?? []) {
      if (!textsByID.get(textID)?.collectionOnly) continue;
      removeRootItem(textID);
      if (activeTextID === textID && !activeCollectionID) selectText(textID, id);
    }
    textsExpanded = true;
  }

  function deleteText(id: string) {
    texts = texts.filter((text) => text.id !== id);
    selectAfterTextRemoval(id);
    removeRootItem(id);
    expandedTexts.delete(id);
    textHeadings.delete(id);
    for (const collection of collections) {
      if (collection.textIds?.includes(id)) unlinkText(collection, id);
    }
  }

  function deleteCollection(id: string) {
    const members = collectionsByID.get(id)?.textIds ?? [];
    collections = collections.filter((collection) => collection.id !== id);
    expandedCollections.delete(id);
    for (const textID of members) {
      expandedTexts.delete(textRowID(textID, id));
      showUnlinkedTextAtRoot(textID);
    }
    selectAfterCollectionRemoval(id);
    removeRootItem(id, true);
  }

  function saveItemChange() {
    recordEdit();
    void save();
  }

  function updateTextHeadings(id: string, headings: TextHeading[]) {
    const previous = textHeadings.get(id);
    if (previous?.length !== headings.length || headings.some(({ text, level }, index) => {
      return text !== previous[index].text || level !== previous[index].level;
    })) {
      textHeadings.set(id, headings);
    }
  }

  async function openTextHeading(id: string, collectionID: string, index: number) {
    selectText(id, collectionID);
    await tick();
    if (activeTextID === id && panel) textEditor?.goToHeading(index, panel);
  }

  function navigateItems(event: KeyboardEvent & { currentTarget: HTMLButtonElement }) {
    const row = nextSidebarRow(event);
    if (!row) return;
    const { textId, collectionId = '', characterId, characterGroupId, groupedKind } = row.dataset;
    if (textId) selectText(textId, collectionId);
    else if (collectionId) selectCollection(collectionId);
    else if (characterId) selectCharacter(characterId, characterGroupId);
    else {
      const kind = titledKinds.find((kind) => kind === groupedKind);
      if (kind) selectTitledItem(kind, row.getAttribute(`data-${kind}-id`) ?? '', row.getAttribute(`data-${kind}-group-id`) ?? '');
    }
    row.focus();
  }

  function itemTitle(item: WorkspaceItem) {
    return 'name' in item ? item.name : item.title;
  }

  function openTrashItem(target: TrashItemRef) {
    commitTitleEdit();
    trashSelection = target;
  }

  function memberTitles(ids: string[] | null | undefined, items: ReadonlyMap<string, WorkspaceItem>) {
    return (ids ?? []).flatMap((id) => {
      const item = items.get(id);
      return item ? [itemTitle(item)] : [];
    });
  }

  function getTrashPreview({ kind, id }: TrashItemRef): TrashPreview | undefined {
    if (kind === 'text') {
      const text = textsByID.get(id);
      return text?.trashed ? { title: text.title, text } : undefined;
    }
    if (kind === 'collection') {
      const collection = collectionsByID.get(id);
      if (!collection?.trashed) return;
      return { title: collection.title, list: { items: memberTitles(collection.textIds, textsByID), emptyLabel: m.empty_collection() } };
    }
    if (kind === 'character') {
      const character = charactersByID.get(id);
      return character?.trashed ? { title: character.name, character } : undefined;
    }
    if (kind === 'character-group') {
      const group = characterGroups.find((group) => group.id === id);
      if (!group?.trashed) return;
      return { title: group.title, list: { items: memberTitles(group.characterIds, charactersByID), emptyLabel: m.empty_group() } };
    }
    const titledKind = titledKinds.find((candidate) => kind === candidate || kind === `${candidate}-group`);
    if (!titledKind) return;
    if (kind === titledKind) {
      const item = titledItemsByID[titledKind].get(id);
      return item?.trashed ? { title: item.title } : undefined;
    }
    const group = titledSections[titledKind].groups.find((group) => group.id === id);
    if (!group?.trashed) return;
    const items = memberTitles(group.memberIds, titledItemsByID[titledKind]);
    if (titledKind === 'location') {
      items.push(...titledSections.location.groups.filter((child) => child.parentId === id).map((child) => child.title));
    }
    return { title: group.title, list: { items, emptyLabel: m.empty_group() } };
  }

  function editTitleLabel(title: string) {
    if (activeCharacter) return m.edit_character_name({ name: title });
    if (activeTitledOptions) return activeTitledItem ? activeTitledOptions.editItem({ title }) : activeTitledOptions.editGroup({ title });
    return activeText ? m.edit_work_title({ title }) : m.edit_collection_title({ title });
  }

  function startTitleEdit(item: WorkspaceItem, rowID?: string) {
    commitTitleEdit();
    flushSync(() => { titleEdit = { item, rowID, draft: itemTitle(item) }; });
    titleInput?.focus({ preventScroll: true });
    titleInput?.select();
    if (rowID) titleInput?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }

  function commitTitleEdit() {
    if (!titleEdit) return;
    const { item, draft } = titleEdit;
    titleEdit = undefined;
    const title = draft.trim();
    if (!title || title === itemTitle(item)) return;
    if ('name' in item) item.name = title;
    else item.title = title;
    recordEdit();
  }

  function commitOnOutsidePointer(event: PointerEvent) {
    if (titleEdit && event.target !== titleInput) commitTitleEdit();
  }

  async function handleTitleKey(event: KeyboardEvent) {
    if (!titleEdit || event.isComposing || (event.key !== 'Enter' && event.key !== 'Escape')) return;
    event.preventDefault();
    const { rowID } = titleEdit;
    if (event.key === 'Enter') commitTitleEdit();
    else titleEdit = undefined;
    await tick();
    const button = rowID ? document.getElementById(rowID) : titleButton;
    button?.focus({ preventScroll: true });
  }

  function showAddText(collection?: Collection) {
    newTextTitle = '';
    newTextKind = undefined;
    newTextCollection = collection;
    addTextDialog.showModal();
  }

  function newItemID() {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
  }

  function copyText(text: Text, collectionOnly: boolean, title = text.title): Text {
    return { id: newItemID(), title, kind: text.kind, html: text.html, collectionOnly };
  }

  async function duplicateText(id: string, collectionID: string) {
    const text = textsByID.get(id);
    const collection = collectionsByID.get(collectionID);
    const ids = collection?.textIds;
    const index = collectionID ? ids?.indexOf(id) ?? -1 : rootItemIndex(id);
    if (!text || text.trashed || collection?.trashed || index < 0) return;

    commitTitleEdit();
    const copy = copyText(text, !!collectionID, m.copy_title({ title: text.title }));
    texts.push(copy);
    if (ids) ids.splice(index + 1, 0, copy.id);
    else rootOrder.splice(index + 1, 0, { id: copy.id });
    textsExpanded = true;
    selectText(copy.id, collectionID);
    saveItemChange();
    await tick();
    textEditor?.focusText();
  }

  async function duplicateCollection(id: string) {
    const collection = collectionsByID.get(id);
    const index = rootItemIndex(id, true);
    if (!collection || collection.trashed || index < 0) return;

    commitTitleEdit();
    const copyID = newItemID();
    const members = collectionMembers(collection).map((text) => copyText(text, true));
    texts.push(...members);
    collections.push({ id: copyID, title: m.copy_title({ title: collection.title }), kind: collection.kind, textIds: members.map((text) => text.id) });
    rootOrder.splice(index + 1, 0, { id: copyID, collection: true });
    textsExpanded = true;
    selectCollection(copyID);
    expandedCollections.add(copyID);
    saveItemChange();
    await tick();
    titleButton?.focus({ preventScroll: true });
  }

  function showTextMenu(event: TrashMenuEvent, id: string, collectionID: string) {
    projectTrash.showMenu(event, { kind: 'text', id }, {
      onRename: () => {
        const text = textsByID.get(id);
        if (!text) return;
        sidebarCollapsed = false;
        textsExpanded = true;
        if (collectionID) expandedCollections.add(collectionID);
        startTitleEdit(text, `text-row-${textRowID(id, collectionID)}`);
      },
      onDuplicate: () => duplicateText(id, collectionID),
      onExport: async () => {
        commitTitleEdit();
        const text = textsByID.get(id);
        if (text) await textExport.show(text);
      },
    });
  }

  function showCollectionMenu(event: TrashMenuEvent, collection: Collection) {
    projectTrash.showMenu(event, { kind: 'collection', id: collection.id }, {
      onRename: () => startTitleEdit(collection, `collection-row-${collection.id}`),
      onDuplicate: () => duplicateCollection(collection.id),
    });
  }

  function groupedItemRowID(kind: GroupedItemKind, id: string, groupID = '') {
    return groupID ? `${kind}-row-${groupID}-${id}` : `${kind}-row-${id}`;
  }

  async function duplicateCharacter(id: string, group?: CharacterGroup) {
    const index = characters.findIndex((character) => character.id === id);
    const character = characters[index];
    const memberIDs = group?.characterIds;
    const memberIndex = memberIDs?.indexOf(id) ?? -1;
    if (!character || character.trashed || (group && memberIndex < 0)) return;

    const copy: Character = {
      id: newItemID(),
      name: m.copy_title({ title: character.name }),
      shortDescription: character.shortDescription,
      description: character.description,
    };
    characters.splice(index + 1, 0, copy);
    memberIDs?.splice(memberIndex + 1, 0, copy.id);
    saveItemChange();
    await tick();
    document.getElementById(groupedItemRowID('character', copy.id, group?.id))?.focus({ preventScroll: true });
  }

  async function duplicateCharacterGroup(id: string) {
    const index = characterGroups.findIndex((group) => group.id === id);
    const group = characterGroups[index];
    if (!group || group.trashed) return;

    const copy = {
      id: newItemID(),
      title: m.copy_title({ title: group.title }),
      characterIds: [...(group.characterIds ?? [])],
    };
    characterGroups.splice(index + 1, 0, copy);
    expandedCharacterGroups.add(copy.id);
    saveItemChange();
    await tick();
    document.getElementById(`character-group-row-${copy.id}`)?.focus({ preventScroll: true });
  }

  function showCharacterGroupMenu(event: TrashMenuEvent, group: CharacterGroup) {
    projectTrash.showMenu(event, { kind: 'character-group', id: group.id }, {
      onRename: () => startTitleEdit(group, `character-group-row-${group.id}`),
      onDuplicate: () => duplicateCharacterGroup(group.id),
    });
  }

  async function duplicateTitledItem(kind: TitledKind, id: string, groupID: string) {
    const { items, groups } = titledSections[kind];
    const index = items.findIndex((item) => item.id === id);
    const item = items[index];
    const group = groups.find((group) => group.id === groupID);
    const memberIndex = group?.memberIds.indexOf(id) ?? -1;
    if (!item || item.trashed || (groupID && (!group || group.trashed || memberIndex < 0))) return;

    const copy = { id: newItemID(), title: m.copy_title({ title: item.title }) };
    items.splice(index + 1, 0, copy);
    group?.memberIds.splice(memberIndex + 1, 0, copy.id);
    saveItemChange();
    await tick();
    document.getElementById(groupedItemRowID(kind, copy.id, groupID))?.focus({ preventScroll: true });
  }

  async function duplicateTitledGroup(kind: TitledKind, id: string) {
    const { groups } = titledSections[kind];
    const index = groups.findIndex((group) => group.id === id);
    const group = groups[index];
    if (!group || group.trashed) return;

    const copy: TitledGroup = {
      id: newItemID(), title: m.copy_title({ title: group.title }), memberIds: [...group.memberIds], parentId: group.parentId,
    };
    const copies = [copy];
    if (kind === 'location') {
      const groupsToCopy = [{ originalID: id, copyID: copy.id }];
      for (const { originalID, copyID } of groupsToCopy) {
        for (const child of visibleLocationGroupsByParent.get(originalID) ?? []) {
          const childID = newItemID();
          copies.push({ id: childID, title: child.title, memberIds: [...child.memberIds], parentId: copyID });
          groupsToCopy.push({ originalID: child.id, copyID: childID });
        }
      }
    }
    groups.splice(index + 1, 0, ...copies);
    expandedTitledGroups[kind].add(copy.id);
    saveItemChange();
    await tick();
    document.getElementById(`${kind}-group-row-${copy.id}`)?.focus({ preventScroll: true });
  }

  function showGroupedItemMenu(event: TrashMenuEvent, kind: GroupedItemKind, item: Character | TitledItem, groupID: string) {
    projectTrash.showMenu(event, { kind, id: item.id }, {
      onRename: () => startTitleEdit(item, groupedItemRowID(kind, item.id, groupID)),
      onDuplicate: () => kind === 'character'
        ? duplicateCharacter(item.id, characterGroups.find((group) => group.id === groupID))
        : duplicateTitledItem(kind, item.id, groupID),
    });
  }

  function showTitledGroupMenu(event: TrashMenuEvent, kind: TitledKind, group: TitledGroup) {
    const { id } = group;
    projectTrash.showMenu(event, { kind: `${kind}-group`, id }, {
      onRename: () => startTitleEdit(group, `${kind}-group-row-${id}`),
      onDuplicate: () => duplicateTitledGroup(kind, id),
      extraActions: kind === 'location' ? [
        { value: 'add-location', label: m.add_location(), icon: MapPinPlus, opensDialog: true,
          run: () => showAddNamedItem('location', false, id) },
        { value: 'add-location-group', label: m.create_location_group(), icon: MapPinned, opensDialog: true,
          run: () => showAddNamedItem('location', true, id) },
      ] : undefined,
    });
  }

  async function addText(event: SubmitEvent) {
    event.preventDefault();
    const title = newTextTitle.trim();
    const kind = newTextKind;
    if (!title || !kind) return;
    const id = newItemID();
    const collection = newTextCollection;
    texts.push({ id, title, kind, html: '', collectionOnly: !!collection });
    if (collection) linkText(collection, id);
    else {
      rootOrder.push({ id });
      recordEdit();
    }
    textsExpanded = true;
    selectText(id, collection?.id);
    addTextDialog.close();
    await tick();
    textEditor?.focusText();
  }

  function showAddCollection() {
    newCollectionTitle = '';
    newCollectionKind = undefined;
    addCollectionDialog.showModal();
  }

  function addCollection(event: SubmitEvent) {
    event.preventDefault();
    const title = newCollectionTitle.trim();
    const kind = newCollectionKind;
    if (!title || !kind) return;
    const id = newItemID();
    collections.push({ id, title, kind, textIds: [] });
    rootOrder.push({ id, collection: true });
    textsExpanded = true;
    selectCollection(id);
    expandedCollections.add(id);
    recordEdit();
    addCollectionDialog.close();
  }

  function showAddNamedItem(kind: GroupedItemKind, group: boolean, locationParentID = '') {
    newItemKind = kind;
    creatingGroup = group;
    newLocationParentID = locationParentID;
    newItemTitle = '';
    addNamedItemDialog.showModal();
  }

  async function addNamedItem(event: SubmitEvent) {
    event.preventDefault();
    const label = newItemTitle.trim();
    if (!label || leaving) return;
    const id = newItemID();
    if (newItemKind === 'character') {
      if (creatingGroup) {
        characterGroups.push({ id, title: label, characterIds: [] });
        expandedCharacterGroups.add(id);
      } else {
        characters.push({ id, name: label });
      }
      charactersExpanded = true;
    } else {
      const section = titledSections[newItemKind];
      const parent = locationGroupsByID.get(newLocationParentID);
      if (newLocationParentID && (!parent || parent.trashed)) return;
      if (creatingGroup) {
        section.groups.push({ id, title: label, memberIds: [], parentId: parent?.id });
        expandedTitledGroups[newItemKind].add(id);
      } else {
        section.items.push({ id, title: label });
        parent?.memberIds.push(id);
      }
      section.expanded = true;
      if (parent) {
        expandLocationPath(parent.id);
        selectTitledItem('location', creatingGroup ? '' : id, creatingGroup ? id : parent.id);
      }
    }
    recordEdit();
    addNamedItemDialog.close();
    if (newLocationParentID) await revealActiveItem();
  }

  async function leave(quit: boolean) {
    if (leaving || discardDialog.open || (textExport?.isOpen() && !textExport.close())) return;
    commitTitleEdit();
    endSidebarDrag();
    leaving = true;
    try {
      if (await save()) {
        await saveProjectSettings();
        await onClose(quit);
      } else {
        quitAfterDiscard = quit;
        discardDialog.showModal();
      }
    } finally {
      leaving = false;
    }
  }

  async function discardAndLeave() {
    clearTimeout(saveTimer);
    leaving = true;
    discardDialog.close();
    try {
      await saveProjectSettings();
      await onClose(quitAfterDiscard);
    } finally {
      leaving = false;
    }
  }

  function useSaveShortcut(event: KeyboardEvent) {
    if ((event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && event.code === 'KeyS') {
      event.preventDefault();
      if (!leaving && !discardDialog.open) {
        commitTitleEdit();
        void save();
      }
    }
  }
</script>

<svelte:window onkeydowncapture={useWorkspaceShortcut} onkeydown={useSaveShortcut} onpointerdowncapture={commitOnOutsidePointer}
  onpointermovecapture={moveSidebarDrag} onpointerupcapture={endSidebarDrag} onpointercancelcapture={endSidebarDrag}
  onblur={() => { endSidebarDrag(); cancelGroupedItemDrag(); }} onresize={() => endSidebarDrag()} />

{#snippet projectMessages()}
  {#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
  {#if settingsSaveError}<p class="error" role="alert">{settingsSaveError}</p>{/if}
  {#if project.warning}<p class="error" role="alert">{project.warning}</p>{/if}
{/snippet}

{#snippet sidebarTitleEditor(Icon: typeof FileText, label: string, current = false)}
  {#if titleEdit}
    <div class="item-button sidebar-title-editor" aria-current={current ? 'true' : undefined}>
      <Icon size={16} aria-hidden="true" />
      <input id="sidebar-item-title" type="text" aria-label={label} autocomplete="off" enterkeyhint="done"
        bind:this={titleInput} bind:value={titleEdit.draft} onblur={commitTitleEdit} onkeydown={handleTitleKey} />
    </div>
  {/if}
{/snippet}

{#snippet textRow(text: Text, collectionID: string)}
  {@const rowID = textRowID(text.id, collectionID)}
  {@const buttonID = `text-row-${rowID}`}
  {@const expanded = expandedTexts.has(rowID)}
  {@const current = !trashPreview && text.id === activeTextID && collectionID === activeCollectionID}
  {@const location = { kind: 'text' as const, id: text.id, collectionID }}
  <li>
    {#if titleEdit?.rowID === buttonID}
      {@render sidebarTitleEditor(FileText, m.work_title(), current)}
    {:else}
      <button type="button" class="item-button" class:revealed-row={revealedRowID === buttonID}
        id={buttonID} aria-controls={`text-outline-${rowID}`}
        aria-expanded={expanded} aria-current={current ? 'true' : undefined} aria-keyshortcuts={renameShortcut}
        data-text-id={text.id} data-collection-id={collectionID} title={text.title} disabled={leaving}
        draggable={!leaving} ondragstart={(event) => itemDrag.start(event, location)} ondragend={itemDrag.finish}
        {...itemDrag.target(location, leaving)}
        aria-haspopup="menu" oncontextmenu={(event) => showTextMenu(event, text.id, collectionID)}
        onclick={(event) => { toggleText(text.id, collectionID); event.currentTarget.focus({ preventScroll: true }); }}
        onblur={clearRevealedRow} onkeydown={(event) => {
          showTextMenu(event, text.id, collectionID);
          navigateItems(event);
        }}>
        <FileText size={16} aria-hidden="true" />
        <span class="item-name">{text.title}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
        <ChevronRight class="item-caret" size={14} aria-hidden="true" />
      </button>
    {/if}
    <ul class="item-children" id={`text-outline-${rowID}`} hidden={!expanded}>
      {#if expanded}
        {#each textHeadings.get(text.id) ?? [] as heading, headingIndex}
          {@const label = heading.text || m.untitled_heading()}
          <li>
            <button type="button" class="heading-button" style:padding-inline-start={`${8 + (heading.level - 1) * 12}px`}
              aria-label={m.outline_heading({ level: heading.level, title: label })} disabled={leaving}
              onclick={() => openTextHeading(text.id, collectionID, headingIndex)}>{label}</button>
          </li>
        {:else}
          <li class="empty-outline">{m.empty_outline()}</li>
        {/each}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet collectionRow(collection: Collection)}
  {@const buttonID = `collection-row-${collection.id}`}
  {@const expanded = expandedCollections.has(collection.id)}
  {@const current = !trashPreview && !activeText && collection.id === activeCollectionID}
  {@const location = { kind: 'collection' as const, id: collection.id }}
  <li>
    {#if titleEdit?.rowID === buttonID}
      {@render sidebarTitleEditor(LibraryBig, m.collection_title(), current)}
    {:else}
      <button type="button" class="item-button" class:revealed-row={revealedRowID === buttonID}
        id={buttonID} aria-controls={`collection-members-${collection.id}`}
        aria-expanded={expanded} aria-current={current ? 'true' : undefined} aria-keyshortcuts={renameShortcut}
        data-collection-id={collection.id} title={collection.title} disabled={leaving}
        draggable={!leaving} ondragstart={(event) => itemDrag.start(event, location)} ondragend={itemDrag.finish}
        {...itemDrag.target(location, leaving)}
        aria-haspopup="menu" oncontextmenu={(event) => showCollectionMenu(event, collection)}
        onclick={(event) => { toggleCollection(collection.id); event.currentTarget.focus({ preventScroll: true }); }}
        onblur={clearRevealedRow} onkeydown={(event) => {
          showCollectionMenu(event, collection);
          navigateItems(event);
        }}>
        <LibraryBig size={16} aria-hidden="true" />
        <span class="item-name">{collection.title}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
        <ChevronRight class="item-caret" size={14} aria-hidden="true" />
      </button>
    {/if}
    <ul class="item-children" id={`collection-members-${collection.id}`} hidden={!expanded}>
      {#if expanded}
        {#each collectionMembers(collection) as text (text.id)}
          {@render textRow(text, collection.id)}
        {/each}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet groupedItemRow(kind: GroupedItemKind, item: Character | TitledItem, groupID = '')}
  {@const { id } = item}
  {@const source = { kind, id, groupID }}
  {@const rowID = groupedItemRowID(kind, id, groupID)}
  {@const title = itemTitle(item)}
  {@const isCharacter = kind === 'character'}
  {@const active = isCharacter ? activeCharacter : titledSelection?.kind === kind ? activeTitledItem : undefined}
  {@const activeGroup = isCharacter ? activeCharacterGroup : activeTitledGroup}
  {@const current = !trashPreview && active?.id === id && (activeGroup?.id ?? '') === groupID}
  {@const Icon = kind === 'character' ? User : titledSectionOptions[kind].itemIcon}
  <li>
    {#if titleEdit?.rowID === rowID}
      {@render sidebarTitleEditor(Icon, kind === 'character' ? m.character_name() : titledSectionOptions[kind].itemTitle(), current)}
    {:else}
      <button type="button" class="item-button grouped-item-row" id={rowID} {title}
        disabled={leaving} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
        aria-current={current ? 'true' : undefined}
        data-grouped-kind={kind} {...{ [`data-${kind}-id`]: id, [`data-${kind}-group-id`]: groupID }}
        class:revealed-row={revealedRowID === rowID}
        class:dragged-grouped-item={draggingGroupedItem && groupedItemDrag?.source.kind === kind
          && !groupedItemDrag.source.group && groupedItemDrag.source.id === id && groupedItemDrag.source.groupID === groupID}
        onpointerdown={(event) => startGroupedItemDrag(event, source)}
        onpointermove={moveGroupedItemDrag} onpointerup={finishGroupedItemDrag}
        onpointercancel={cancelGroupedItemDrag} onlostpointercapture={cancelGroupedItemDrag}
        onclick={(event) => {
          if (event.detail !== 0 && skipGroupedItemClick) return;
          if (kind === 'character') selectCharacter(id, groupID);
          else selectTitledItem(kind, id, groupID);
          event.currentTarget.focus({ preventScroll: true });
        }}
        onblur={clearRevealedRow}
        oncontextmenu={(event) => showGroupedItemMenu(event, kind, item, groupID)}
        onkeydown={(event) => { showGroupedItemMenu(event, kind, item, groupID); navigateItems(event); }}>
        <Icon size={16} aria-hidden="true" />
        <span class="item-name">{title}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
      </button>
    {/if}
  </li>
{/snippet}

{#snippet charactersSection()}
  <section class="sidebar-section" aria-labelledby="characters-heading">
    <div class="texts-header">
      <button class="texts-toggle" id="characters-heading" type="button" data-ripple-parent aria-expanded={charactersExpanded}
        aria-controls="characters-list" title={m.remove_character_from_group()} data-group-kind="character" data-group-drop=""
        data-item-drop={groupedItemDrag?.source.kind === 'character' && groupedItemDropTarget === '' ? 'inside' : undefined}
        onclick={() => { charactersExpanded = !charactersExpanded; }}>
        <Users size={16} aria-hidden="true" />
        <span>{m.characters()}</span>
      </button>
      <div class="texts-actions">
        <button class="icon-button" type="button" aria-label={m.add_character()} title={m.add_character()}
          onclick={() => showAddNamedItem('character', false)} disabled={leaving}>
          <UserPlus size={20} aria-hidden="true" />
        </button>
        <button class="icon-button" type="button" aria-label={m.create_character_group()} title={m.create_character_group()}
          onclick={() => showAddNamedItem('character', true)} disabled={leaving}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
            stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="6.5" cy="8" r="3" />
            <path d="M1.5 20v-1.5A3.5 3.5 0 0 1 5 15h3a3.5 3.5 0 0 1 3.5 3.5V20" />
            <path d="M12.5 5.2a3 3 0 1 1 0 5.6M14 15h.5a3 3 0 0 1 3 3V20" />
            <path d="M20 10v6m-3-3h6" />
          </svg>
        </button>
      </div>
    </div>
    <nav id="characters-list" aria-labelledby="characters-heading" hidden={!charactersExpanded}>
      <ul class="item-list">
        {#each visibleCharacters as character (character.id)}
          {@render groupedItemRow('character', character)}
        {/each}
        {#each visibleCharacterGroups as group (group.id)}
          {@const expanded = expandedCharacterGroups.has(group.id)}
          {@const rowID = `character-group-row-${group.id}`}
          <li data-group-kind="character" data-group-drop={group.id}>
            {#if titleEdit?.rowID === rowID}
              {@render sidebarTitleEditor(Users, m.character_group_title())}
            {:else}
              <button type="button" class="item-button" id={rowID} title={group.title} disabled={leaving}
                aria-expanded={expanded} aria-controls={`character-group-${group.id}`} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
                data-item-drop={groupedItemDrag?.source.kind === 'character' && groupedItemDropTarget === group.id ? 'inside' : undefined}
                oncontextmenu={(event) => showCharacterGroupMenu(event, group)}
                onkeydown={(event) => { showCharacterGroupMenu(event, group); navigateItems(event); }}
                onclick={(event) => {
                  if (expanded) expandedCharacterGroups.delete(group.id);
                  else expandedCharacterGroups.add(group.id);
                  event.currentTarget.focus({ preventScroll: true });
                }}>
                <Users size={16} aria-hidden="true" />
                <span class="item-name">{group.title}</span>
                <ChevronRight class="item-caret" size={14} aria-hidden="true" />
              </button>
            {/if}
            <ul class="item-children" id={`character-group-${group.id}`} hidden={!expanded}>
              {#if expanded}
                {#each group.characterIds ?? [] as id (id)}
                  {@const character = charactersByID.get(id)}
                  {#if character && !character.trashed}{@render groupedItemRow('character', character, group.id)}{/if}
                {/each}
              {/if}
            </ul>
          </li>
        {/each}
      </ul>
      {#if !visibleCharacters.length && !visibleCharacterGroups.length}
        <p class="empty-sidebar-section">{m.no_characters()}</p>
      {/if}
    </nav>
  </section>
{/snippet}

{#snippet titledGroupRow(kind: TitledKind, group: TitledGroup)}
  {@const GroupIcon = titledSectionOptions[kind].groupIcon}
  {@const expanded = expandedTitledGroups[kind].has(group.id)}
  {@const rowID = `${kind}-group-row-${group.id}`}
  {@const current = !trashPreview && titledSelection?.kind === kind && !activeTitledItem && activeTitledGroup?.id === group.id}
  <li data-group-kind={kind} data-group-drop={group.id}>
    {#if titleEdit?.rowID === rowID}
      {@render sidebarTitleEditor(GroupIcon, titledSectionOptions[kind].groupTitle(), current)}
    {:else}
      <button type="button" class="item-button" id={rowID} title={group.title} disabled={leaving}
        aria-expanded={expanded} aria-controls={`${kind}-group-${group.id}`} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
        aria-current={current ? 'true' : undefined}
        data-grouped-kind={kind} {...{ [`data-${kind}-group-id`]: group.id }} class:revealed-row={revealedRowID === rowID}
        data-item-drop={groupedItemDrag?.source.kind === kind && groupedItemDropTarget === group.id ? 'inside' : undefined}
        class:grouped-item-row={kind === 'location'}
        class:dragged-grouped-item={draggingGroupedItem && kind === 'location' && groupedItemDrag?.source.group
          && groupedItemDrag.source.id === group.id}
        onpointerdown={(event) => {
          if (kind === 'location') startGroupedItemDrag(event, {
            kind, id: group.id, groupID: group.parentId ?? '', group: true,
          });
        }}
        onpointermove={moveGroupedItemDrag} onpointerup={finishGroupedItemDrag}
        onpointercancel={cancelGroupedItemDrag} onlostpointercapture={cancelGroupedItemDrag}
        onblur={clearRevealedRow}
        oncontextmenu={(event) => showTitledGroupMenu(event, kind, group)}
        onkeydown={(event) => { showTitledGroupMenu(event, kind, group); navigateItems(event); }}
        onclick={(event) => {
          if (kind === 'location' && event.detail !== 0 && skipGroupedItemClick) return;
          selectTitledItem(kind, '', group.id);
          if (expanded) expandedTitledGroups[kind].delete(group.id);
          else expandedTitledGroups[kind].add(group.id);
          event.currentTarget.focus({ preventScroll: true });
        }}>
        <GroupIcon size={16} aria-hidden="true" />
        <span class="item-name">{group.title}</span>
        {#if kind === 'location'}<GripVertical class="item-grip" size={14} aria-hidden="true" />{/if}
        <ChevronRight class="item-caret" size={14} aria-hidden="true" />
      </button>
    {/if}
    <ul class="item-children" id={`${kind}-group-${group.id}`} hidden={!expanded}>
      {#if expanded}
        {#each group.memberIds as id (id)}
          {@const item = titledItemsByID[kind].get(id)}
          {#if item && !item.trashed}{@render groupedItemRow(kind, item, group.id)}{/if}
        {/each}
        {#if kind === 'location'}
          {#each visibleLocationGroupsByParent.get(group.id) ?? [] as child (child.id)}
            {@render titledGroupRow(kind, child)}
          {/each}
        {/if}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet titledSidebarSection(kind: TitledKind)}
  {@const section = titledSections[kind]}
  {@const options = titledSectionOptions[kind]}
  {@const { id, icon: Icon, itemIcon: ItemIcon, addIcon: AddIcon } = options}
  {@const visibleItems = section.items.filter((item) => !item.trashed)}
  {@const visibleGroups = kind === 'location' ? visibleLocationGroupsByParent.get('') ?? [] : section.groups.filter((group) => !group.trashed)}
  <section class="sidebar-section" aria-labelledby={`${id}-heading`}>
    <div class="texts-header">
      <button class="texts-toggle" id={`${id}-heading`} type="button" data-ripple-parent aria-expanded={section.expanded}
        aria-controls={`${id}-list`} title={options.unlinkHint()} data-group-kind={kind} data-group-drop=""
        data-item-drop={groupedItemDrag?.source.kind === kind && groupedItemDropTarget === '' ? 'inside' : undefined}
        onclick={() => { section.expanded = !section.expanded; }}>
        <Icon size={16} aria-hidden="true" />
        <span>{options.label()}</span>
      </button>
      <div class="texts-actions">
        <button class="icon-button" type="button" aria-label={options.addItem()} title={options.addItem()}
          onclick={() => showAddNamedItem(kind, false)} disabled={leaving}>
          <AddIcon size={20} aria-hidden="true" />
        </button>
        <button class="icon-button" type="button" aria-label={options.addGroup()} title={options.addGroup()}
          onclick={() => showAddNamedItem(kind, true)} disabled={leaving}>
          {@render addGroupIcon(ItemIcon, `${id}-group-icon-mask`)}
        </button>
      </div>
    </div>
    <nav id={`${id}-list`} aria-labelledby={`${id}-heading`} hidden={!section.expanded}>
      <ul class="item-list">
        {#each visibleItems as item (item.id)}
          {@render groupedItemRow(kind, item)}
        {/each}
        {#each visibleGroups as group (group.id)}
          {@render titledGroupRow(kind, group)}
        {/each}
      </ul>
      {#if !visibleItems.length && !visibleGroups.length}
        <p class="empty-sidebar-section">{options.emptyMessage()}</p>
      {/if}
    </nav>
  </section>
{/snippet}

{#snippet addGroupIcon(Icon: typeof FileText, maskID: string)}
  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <mask id={maskID}>
      <rect width="24" height="24" fill="white" stroke="none" />
      <Icon y={7} size={16} color="black" fill="black" strokeWidth={4.5} absoluteStrokeWidth overflow="visible" />
    </mask>
    <g mask={`url(#${maskID})`}>
      <Icon x={5} size={16} strokeWidth={1.75} absoluteStrokeWidth />
    </g>
    <Icon y={7} size={16} strokeWidth={1.75} absoluteStrokeWidth />
    <path d="M20 15v6m-3-3h6" />
  </svg>
{/snippet}

{#snippet sidebar(trashSection: Snippet)}
  <aside class="sidebar" id="project-sidebar" aria-label={m.project()} hidden={focusMode}>
    {#if !sidebarCollapsed}
      <button class="back" type="button" aria-label={m.back_from_project({ title: project.project.title })} title={project.project.path}
        onclick={() => leave(false)} disabled={leaving}>
        <ArrowLeft size={18} aria-hidden="true" />
        <span class="project-name">{project.project.title}</span>
      </button>
    {/if}

    <div class="sidebar-texts" id="project-texts" hidden={sidebarCollapsed}>
      <section aria-labelledby="texts-heading">
        <div class="texts-header">
          <button class="texts-toggle" id="texts-heading" type="button" data-ripple-parent aria-expanded={textsExpanded}
            aria-controls="texts-list" title={m.move_work_to_root()}
            {...itemDrag.target({ kind: 'root' }, leaving)} onclick={() => { textsExpanded = !textsExpanded; }}>
            <BookOpen size={16} aria-hidden="true" />
            <span>{m.works()}</span>
          </button>
          <div class="texts-actions">
            <button class="icon-button" type="button" aria-label={m.add_work()} title={m.add_work()}
              onclick={() => showAddText()} disabled={leaving}>
              <FilePlus size={20} aria-hidden="true" />
            </button>
            <button class="icon-button" type="button" aria-label={m.create_collection()} title={m.create_collection()}
              onclick={showAddCollection} disabled={leaving}>
              <FolderPlus size={20} aria-hidden="true" />
            </button>
          </div>
        </div>
        <nav id="texts-list" aria-labelledby="texts-heading" hidden={!textsExpanded}>
          <ul class="item-list">
            {#each visibleRootOrder as item (`${item.collection ? 'collection' : 'text'}-${item.id}`)}
              {#if item.collection}
                {@const collection = collectionsByID.get(item.id)}
                {#if collection}{@render collectionRow(collection)}{/if}
              {:else}
                {@const text = textsByID.get(item.id)}
                {#if text}{@render textRow(text, '')}{/if}
              {/if}
            {/each}
          </ul>
          {#if !visibleRootOrder.length}
            <p class="empty-sidebar-section">{m.no_works()}</p>
          {/if}
        </nav>
      </section>
      {@render charactersSection()}
      {#each titledKinds as kind (kind)}
        {@render titledSidebarSection(kind)}
      {/each}
      {@render trashSection()}
    </div>

    <button class="sidebar-toggle icon-button" type="button" bind:this={sidebarToggle} aria-label={sidebarToggleLabel}
      title={`${sidebarToggleLabel} (${sidebarShortcut})`} aria-keyshortcuts={sidebarShortcut} aria-controls="project-texts"
      aria-expanded={!sidebarCollapsed} onclick={toggleSidebar}>
      {#if sidebarCollapsed}
        <PanelLeftOpen size={18} aria-hidden="true" />
      {:else}
        <PanelLeftClose size={18} aria-hidden="true" />
      {/if}
    </button>
  </aside>
{/snippet}

<div class="workspace" class:sidebar-collapsed={sidebarCollapsed} class:resizing={sidebarDrag !== undefined} class:focus-mode={focusMode}
  class:dragging-grouped-item={draggingGroupedItem}
  bind:clientWidth={workspaceWidth} style:--sidebar-width={`${visibleSidebarWidth}px`}>
  <ProjectTrash sources={trashSources} activeItem={trashSelection} {sidebarCollapsed} disabled={leaving} onOpen={openTrashItem} onChange={saveItemChange}
    onFocusSidebar={() => (sidebarCollapsed ? sidebarToggle : document.getElementById('texts-heading'))?.focus({ preventScroll: true })}
    children={sidebar} bind:this={projectTrash} />

  {#if !sidebarCollapsed && !focusMode}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (The separator supports keyboard resizing.) -->
    <div class="sidebar-resizer" role="separator" tabindex="0" aria-label={m.sidebar_width()}
      aria-controls="project-sidebar" aria-orientation="vertical" aria-valuemin={minSidebarWidth} aria-valuemax={maxSidebarWidth}
      aria-valuenow={Math.round(visibleSidebarWidth)} onpointerdown={startSidebarDrag}
      onlostpointercapture={endSidebarDrag} onkeydown={resizeSidebarWithKey}></div>
  {/if}

  {#if trashPreview}
    <main class="writing-area" aria-labelledby="trash-preview-title">
      <header class="item-header">
        <div class="item-heading"><h1 id="trash-preview-title">{trashPreview.title}</h1></div>
        {@render projectMessages()}
      </header>
      {#if trashPreview.text}
        <section class="writing-panel" aria-labelledby="trash-preview-title">
          {#key trashPreview.text.id}
            <TextEditor html={trashPreview.text.html} zoom={editorZoom} readOnly />
          {/key}
        </section>
      {:else if trashPreview.character}
        <CharacterDetails character={trashPreview.character} readOnly />
      {:else if trashPreview.list}
        <div class="trash-preview-list">
          {#if trashPreview.list.items.length}
            <ul>
              {#each trashPreview.list.items as item}<li>{item}</li>{/each}
            </ul>
          {:else}
            <p>{trashPreview.list.emptyLabel}</p>
          {/if}
        </div>
      {/if}
    </main>
  {/if}

  {#if activeItem}
    {@const title = itemTitle(activeItem)}
    {@const detailTitleEdit = titleEdit?.rowID ? undefined : titleEdit}
    <main class="writing-area" class:preview-hidden={!!trashPreview} inert={!!trashPreview}>
      <header class="item-header" hidden={focusMode}>
        {#if activeText && activeCollection}
          {@const collection = activeCollection}
          <button type="button" class="parent-collection" onclick={() => selectCollection(collection.id)} disabled={leaving}>
            <ArrowLeft size={16} aria-hidden="true" /> {collection.title}
          </button>
        {/if}
        <div class="item-heading">
          <h1>
            <span class="item-title-field">
              <span class="item-title-measure" aria-hidden="true">{detailTitleEdit?.draft ?? title}</span>
              {#if detailTitleEdit}
                <span class="floating-field">
                  <input class="floating-control item-title-input" id="workspace-item-title" type="text" placeholder=" " autocomplete="off"
                    enterkeyhint="done" bind:this={titleInput} bind:value={detailTitleEdit.draft} onblur={commitTitleEdit} onkeydown={handleTitleKey} />
                  <label class="floating-label" for="workspace-item-title">{activeTitleField}</label>
                </span>
              {:else}
                <button class="item-title-button" type="button" bind:this={titleButton} {title}
                  aria-label={editTitleLabel(title)}
                  onclick={() => startTitleEdit(activeItem)} disabled={leaving}>
                  {title}
                </button>
              {/if}
            </span>
          </h1>
          <button type="button" class="icon-button reveal-item" aria-label={revealLabel}
            title={revealLabel} aria-controls={revealList} onclick={revealActiveItem} disabled={leaving}>
            <Crosshair size={18} aria-hidden="true" />
          </button>
        </div>
        {#if activeText}
          <ChoiceMenu id="text-kind" label={m.work_kind()} placeholder={m.work_kind_unspecified()}
            items={textKinds} value={activeText.kind} disabled={leaving} wide alignRight onChoose={changeTextKind} />
        {:else if activeCollection}
          <ChoiceMenu id="collection-kind" label={m.collection_kind()} placeholder={m.choose_kind()}
            items={collectionKinds} value={activeCollection.kind} disabled={leaving} wide alignRight onChoose={changeCollectionKind} />
        {/if}
        <span class="save-status" role="status">{saving ? m.saving() : dirty ? m.unsaved() : m.saved()}</span>
        {@render projectMessages()}
      </header>
      {#if activeText}
        <section class="writing-panel" id="text-editor" aria-label={activeText.title} bind:this={panel}>
          {#key activeText.id}
            {@const text = activeText}
            <TextEditor bind:this={textEditor} html={text.html} onChange={(html) => editText(text.id, html)}
              onHeadingsChange={(headings) => updateTextHeadings(text.id, headings)} disabled={leaving}
              bind:zoom={() => editorZoom, changeEditorZoom} {focusMode} onFocusMode={toggleFocusMode} />
          {/key}
        </section>
        <div class="focus-hint" role="status">
          {#if showFocusHint}<p>{m.focus_exit_hint({ toggle: 'F12', escape: 'Escape' })}</p>{/if}
        </div>
      {:else if activeCollection}
        {@const collection = activeCollection}
        {#key collection.id}
          <CollectionView collectionID={collection.id} {itemDrag} texts={collectionMembers(collection)} available={availableTexts} disabled={leaving}
            onCreate={() => showAddText(collection)} onLink={(id) => linkText(collection, id)}
            onOpen={(id) => selectText(id, collection.id)} onMove={(id, offset) => moveText(collection, id, offset)}
            onRemove={(id) => removeTextLink(collection, id)} onTextMenu={(event, id) => showTextMenu(event, id, collection.id)} />
        {/key}
      {:else if activeCharacter}
        {#key activeCharacter.id}
          {@const character = activeCharacter}
          <CharacterDetails {character} disabled={leaving} onEdit={(field, value) => editCharacterDescription(character, field, value)} />
        {/key}
      {/if}
    </main>
  {:else}
    <main class="empty-workspace" class:preview-hidden={!!trashPreview} inert={!!trashPreview}>
      <h1>{m.project_no_works()}</h1>
      <div class="empty-actions">
        <button class="primary" type="button" onclick={() => showAddText()} disabled={leaving}>
          <Plus size={16} aria-hidden="true" /> {m.add_work()}
        </button>
        <button class="secondary" type="button" onclick={showAddCollection} disabled={leaving}>
          <LibraryBig size={16} aria-hidden="true" /> {m.create_collection()}
        </button>
      </div>
      {@render projectMessages()}
    </main>
  {/if}
</div>

<TextExport bind:this={textExport} projectPath={project.project.path} />

<dialog bind:this={addTextDialog} aria-labelledby="text-dialog-title">
  <form onsubmit={addText}>
    <h2 id="text-dialog-title">{newTextCollection ? m.create_work() : m.add_work()}</h2>
    <div class="form-fields">
      <div class="floating-field">
        <input class="floating-control" id="text-title" type="text" placeholder=" " bind:value={newTextTitle} autocomplete="off" required />
        <label class="floating-label" for="text-title">{m.work_title()}</label>
      </div>
      <ChoiceMenu id="new-text-kind" label={m.work_kind()} placeholder={m.choose_kind()} items={textKinds}
        value={newTextKind} fullWidth onChoose={(kind) => { newTextKind = kind; }} />
    </div>
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => addTextDialog.close()}>{m.cancel()}</button>
      <button class="primary" type="submit" disabled={!newTextTitle.trim() || !newTextKind}>{m.add()}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={addCollectionDialog} aria-labelledby="collection-dialog-title">
  <form onsubmit={addCollection}>
    <h2 id="collection-dialog-title">{m.create_collection()}</h2>
    <div class="form-fields">
      <div class="floating-field">
        <input class="floating-control" id="collection-title" type="text" placeholder=" " bind:value={newCollectionTitle} autocomplete="off" required />
        <label class="floating-label" for="collection-title">{m.collection_title()}</label>
      </div>
      <ChoiceMenu id="new-collection-kind" label={m.collection_kind()} placeholder={m.choose_kind()} items={collectionKinds}
        value={newCollectionKind} fullWidth onChoose={(kind) => { newCollectionKind = kind; }} />
    </div>
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => addCollectionDialog.close()}>{m.cancel()}</button>
      <button class="primary" type="submit" disabled={!newCollectionTitle.trim() || !newCollectionKind}>{m.create()}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={addNamedItemDialog} aria-labelledby="named-item-dialog-title">
  <form onsubmit={addNamedItem}>
    <h2 id="named-item-dialog-title">{newItemHeading}</h2>
    <div class="floating-field">
      <input class="floating-control" id="new-item-title" type="text" placeholder=" " bind:value={newItemTitle} autocomplete="off" required />
      <label class="floating-label" for="new-item-title">{newItemField}</label>
    </div>
    <div class="dialog-actions">
      <button class="secondary" type="button" onclick={() => addNamedItemDialog.close()}>{m.cancel()}</button>
      <button class="primary" type="submit" disabled={!newItemTitle.trim() || leaving}>{m.create()}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={discardDialog} aria-labelledby="discard-title">
  <h2 id="discard-title">{m.discard_title()}</h2>
  <p>{saveError}</p>
  <div class="dialog-actions">
    <button class="secondary" type="button" onclick={() => discardDialog.close()}>{m.return_to_editor()}</button>
    <button class="secondary" type="button" onclick={discardAndLeave}>{m.close_without_saving()}</button>
  </div>
</dialog>

<style>
  .workspace {
    --sidebar-resizer-width: 10px;
    position: relative;
    display: grid;
    grid-template-columns: calc(var(--sidebar-width) - var(--sidebar-resizer-width)) var(--sidebar-resizer-width) minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
    height: 100dvh;
  }
  .workspace > main { grid-area: -2 / -2 / -1 / -1; }
  .preview-hidden { visibility: hidden; }
  .sidebar-collapsed, .focus-mode { grid-template-columns: minmax(0, 1fr); }
  .sidebar {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    background: var(--inset);
  }
  .sidebar[hidden], .item-header[hidden] { display: none; }
  .sidebar-collapsed .sidebar {
    position: absolute;
    z-index: 2;
    inset-inline-start: 10px;
    inset-block-end: 20px;
    background: transparent;
  }
  .back {
    display: flex;
    flex: none;
    align-items: center;
    gap: 12px;
    min-width: 0;
    min-height: var(--control-height);
    margin: 22px 16px 0;
    padding: 0 12px;
    text-align: start;
  }
  .back, .sidebar-toggle {
    border: 1px solid var(--border);
    color: inherit;
    background: var(--surface);
  }
  .back :global(svg) { flex-shrink: 0; color: var(--accent); }
  :is(.back, .sidebar-toggle):hover:enabled { border-color: var(--border-hover); background: var(--surface-hover); }
  .sidebar-toggle {
    align-self: flex-end;
    margin-block: auto 10px;
    margin-inline-end: 16px;
    color: var(--accent);
  }
  .sidebar-collapsed .sidebar-toggle { margin: 0; }
  .sidebar-resizer {
    display: grid;
    place-items: center;
    background: linear-gradient(var(--border), var(--border)) center / 1px 100% no-repeat var(--inset);
    cursor: col-resize;
    touch-action: none;
  }
  .sidebar-resizer::before {
    width: 3px;
    height: 24px;
    background: var(--border-hover);
    pointer-events: none;
    content: '';
  }
  .resizing .sidebar-resizer::before { background: var(--accent); }
  @media (hover: hover) {
    .sidebar-resizer:hover::before { background: var(--accent); }
  }
  .sidebar-resizer:focus-visible { outline: none; }
  .sidebar-resizer:focus-visible::before {
    outline: 1px solid var(--accent);
    outline-offset: 2px;
  }
  .resizing { cursor: col-resize; user-select: none; }
  .resizing :global(*) { cursor: inherit !important; }
  .project-name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 720; }
  .sidebar-texts {
    min-width: 0;
    min-height: 0;
    overflow-x: hidden;
    overflow-y: auto;
    padding-block: 30px 10px;
    padding-inline: 28px 16px;
  }
  .sidebar :global(.texts-header) {
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    gap: 4px;
    margin: 0 -8px 8px;
  }
  .sidebar :global(.texts-header > .button-ripple) { z-index: -1; }
  .sidebar :global(.texts-toggle) {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
    min-height: var(--control-height);
    padding: 0;
    border: 0;
    color: inherit;
    background: transparent;
    text-align: left;
    text-transform: uppercase;
    font-size: .875rem;
    font-weight: 680;
  }
  .sidebar :global(.texts-toggle svg) { flex-shrink: 0; color: var(--accent); }
  .sidebar :global(.texts-toggle span) { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sidebar-section { margin-top: 12px; }
  .empty-sidebar-section { margin: 0 0 0 8px; padding: 6px 10px; color: var(--muted); font-size: .8rem; }
  .sidebar :global(.texts-actions) { display: flex; flex: none; gap: 2px; margin-inline-start: auto; }
  .sidebar :global(.texts-actions button) {
    border: 0;
    color: var(--accent);
    background: transparent;
  }
  .sidebar :global(.texts-actions button:hover:enabled) { background: var(--surface-hover); }
  .sidebar :global(.item-list), .item-children { padding: 0; border-left: 1px solid var(--border); list-style: none; }
  .sidebar :global(.item-list) { display: grid; grid-template-columns: minmax(0, 1fr); gap: 3px; margin: 0 0 0 8px; }
  .item-children { margin: 2px 0 4px 17px; }
  .sidebar :global(.item-button) {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    min-height: 38px;
    padding: 7px 10px;
    border: 0;
    color: var(--muted);
    background: transparent;
    text-align: left;
    font-size: 0.875rem;
  }
  .sidebar :global(.item-button) { width: 100%; overflow: hidden; padding-inline-end: 14px; }
  .item-button[aria-current='true'] {
    box-shadow: inset 2px 0 var(--accent);
    color: var(--accent);
    background: var(--surface-hover);
  }
  .item-button.revealed-row { outline: 2px solid var(--accent); outline-offset: -2px; }
  .item-button[draggable='true'] { cursor: grab; user-select: none; }
  .grouped-item-row { cursor: grab; user-select: none; }
  .dragged-grouped-item { opacity: .6; }
  .dragging-grouped-item .sidebar :global(*) { cursor: grabbing; }
  .item-button :global(.item-grip) { color: var(--muted); }
  .item-button[data-item-drop='before'] { box-shadow: inset 0 2px var(--accent); }
  .item-button[data-item-drop='after'] { box-shadow: inset 0 -2px var(--accent); }
  :is(.item-button, .texts-toggle)[data-item-drop='inside'] { box-shadow: inset 0 0 0 2px var(--accent); background: var(--surface-hover); }
  .sidebar :global(.item-button:hover:enabled), .heading-button:hover:enabled { color: var(--accent); background: var(--surface-hover); }
  .sidebar :global(.item-name) { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sidebar :global(.item-button svg) { flex-shrink: 0; }
  .sidebar .sidebar-title-editor { padding-block: 0; }
  .sidebar-title-editor input {
    flex: 1;
    min-width: 0;
    height: 24px;
    margin-inline-start: -5px;
    padding: 0 4px;
    border: 1px solid var(--border);
    background: var(--inset);
    color: inherit;
  }
  .sidebar-title-editor input:focus { border-color: var(--accent); }
  .sidebar-title-editor input:focus-visible { outline-width: 1px; outline-offset: -1px; }
  .item-button[aria-expanded='true'] :global(.item-caret) { transform: rotate(90deg); }
  .heading-button, .empty-outline { padding: 6px 8px; color: var(--muted); font-size: 0.8rem; overflow-wrap: anywhere; }
  .heading-button { width: 100%; min-height: 30px; border: 0; background: transparent; text-align: left; }
  .empty-workspace {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 20px;
    width: 100%;
    padding: 24px;
    overflow: auto;
    text-align: center;
  }
  .empty-workspace h1 { font-size: clamp(1.3rem, 3vw, 1.75rem); }
  .empty-actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 8px; }
  .empty-actions button { display: inline-flex; align-items: center; gap: 8px; }
  .writing-area {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    width: 100%;
    max-width: none;
    min-height: 0;
    padding: 0;
  }
  .focus-mode .writing-area { grid-template-rows: minmax(0, 1fr); }
  .item-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px 24px;
    padding: 14px clamp(16px, 3vw, 36px);
    border-bottom: 1px solid var(--border);
  }
  .item-heading { display: flex; flex: 1 1 200px; align-items: center; gap: 4px; min-width: 0; }
  .item-heading h1 { min-width: 0; font-size: 1.3rem; line-height: 1.25; letter-spacing: -.025em; }
  .reveal-item { flex: none; border: 0; color: var(--accent); background: transparent; }
  .reveal-item :global(svg) { transform: translateY(1px); }
  .reveal-item:hover:enabled { background: var(--surface-hover); }
  .parent-collection {
    display: flex;
    flex-basis: 100%;
    align-items: center;
    gap: 6px;
    padding: 4px 8px;
    border: 0;
    color: var(--muted);
    background: transparent;
    text-align: left;
    font-size: .875rem;
    overflow-wrap: anywhere;
  }
  .parent-collection:hover:enabled { color: var(--accent); background: var(--surface-hover); }
  .parent-collection :global(svg) { flex-shrink: 0; }
  .item-title-field { position: relative; display: block; width: fit-content; min-width: min(4ch, 100%); max-width: 100%; }
  .item-title-button, .item-title-measure {
    min-height: 36px;
    padding: 4px 8px;
    border: 1px solid transparent;
    letter-spacing: inherit;
  }
  .item-title-measure { display: block; padding-inline-end: 10px; overflow: hidden; white-space: pre; visibility: hidden; }
  .item-title-button, .item-title-field > .floating-field { position: absolute; inset: 0; }
  .item-title-button {
    width: 100%;
    color: inherit;
    background: transparent;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: pre;
  }
  .item-title-button:enabled { cursor: text; }
  .item-title-button:hover:enabled { border-color: var(--border-hover); }
  .item-title-field:has(> .floating-field) { min-width: min(12rem, 100%); }
  .item-title-field:has(> .floating-field) .item-title-measure {
    min-height: calc(1.25em + var(--floating-control-padding-start) + var(--floating-input-padding-end) + 2px);
    padding-inline: 13px;
  }
  .item-title-input { height: 100%; letter-spacing: inherit; }
  .save-status { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .item-header .error { width: 100%; margin: 0; }
  .writing-panel { overflow: auto; }
  #trash-preview-title { overflow-wrap: anywhere; }
  .trash-preview-list { overflow: auto; padding: 18px clamp(16px, 3vw, 36px); }
  .trash-preview-list ul { max-width: 56rem; margin: 0; padding: 0; list-style: none; }
  .trash-preview-list li { padding: 11px 8px; border-block-end: 1px solid var(--border); overflow-wrap: anywhere; }
  .trash-preview-list p { color: var(--muted); font-size: .875rem; }
  .focus-hint {
    position: absolute;
    z-index: 3;
    inset: 12px 16px auto;
    display: flex;
    justify-content: center;
    pointer-events: none;
  }
  .focus-hint p {
    margin: 0;
    padding: 8px 14px;
    border: 1px solid var(--border);
    background: var(--surface);
    font-size: .875rem;
    text-align: center;
  }

  @media (max-width: 680px) {
    .workspace:not(.sidebar-collapsed, .focus-mode) { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr); }
    .workspace:not(.sidebar-collapsed, .focus-mode) .sidebar { max-height: 36vh; border-bottom: 1px solid var(--border); }
    .sidebar-resizer { display: none; }
    .back { margin-top: 10px; }
    .sidebar-texts { padding-block: 10px; }
    .sidebar :global(.item-button) { min-height: 32px; }
  }
</style>
