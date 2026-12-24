<script lang="ts">
  import { m } from './paraglide/messages.js';
  import { getLocale } from './paraglide/runtime.js';
  import { flushSync, onMount, tick, untrack, type Snippet } from 'svelte';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import ArrowDownAZ from '@lucide/svelte/icons/arrow-down-a-z';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import BookOpen from '@lucide/svelte/icons/book-open';
  import Calendar from '@lucide/svelte/icons/calendar';
  import CalendarPlus from '@lucide/svelte/icons/calendar-plus';
  import CalendarRange from '@lucide/svelte/icons/calendar-range';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import Clock from '@lucide/svelte/icons/clock';
  import Crosshair from '@lucide/svelte/icons/crosshair';
  import Diamond from '@lucide/svelte/icons/diamond';
  import DiamondPlus from '@lucide/svelte/icons/diamond-plus';
  import Drama from '@lucide/svelte/icons/drama';
  import EyeOff from '@lucide/svelte/icons/eye-off';
  import FilePlus from '@lucide/svelte/icons/file-plus';
  import FileText from '@lucide/svelte/icons/file-text';
  import FolderPlus from '@lucide/svelte/icons/folder-plus';
  import Gem from '@lucide/svelte/icons/gem';
  import Globe from '@lucide/svelte/icons/globe';
  import GripVertical from '@lucide/svelte/icons/grip-vertical';
  import LibraryBig from '@lucide/svelte/icons/library-big';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import ListRestart from '@lucide/svelte/icons/list-restart';
  import MapPin from '@lucide/svelte/icons/map-pin';
  import MapPinPlus from '@lucide/svelte/icons/map-pin-plus';
  import MapPinned from '@lucide/svelte/icons/map-pinned';
  import PanelLeftClose from '@lucide/svelte/icons/panel-left-close';
  import PanelLeftOpen from '@lucide/svelte/icons/panel-left-open';
  import PanelRightClose from '@lucide/svelte/icons/panel-right-close';
  import PanelRightOpen from '@lucide/svelte/icons/panel-right-open';
  import Plus from '@lucide/svelte/icons/plus';
  import ScrollText from '@lucide/svelte/icons/scroll-text';
  import Search from '@lucide/svelte/icons/search';
  import Sparkle from '@lucide/svelte/icons/sparkle';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import User from '@lucide/svelte/icons/user';
  import UserPlus from '@lucide/svelte/icons/user-plus';
  import Users from '@lucide/svelte/icons/users';
  import { Events } from '@wailsio/runtime';
  import { ProjectService, type OpenedProject } from '../bindings/changeme/internal/desktop';
  import { ArtifactOwnerKind, CollectionKind, TextKind, type Artifact, type ArtifactOwner, type Character, type CharacterGroup, type Collection,
    type CharacterConnection, type CulturalPhenomenon, type HistoryEvent, type IdeaNote, type Location, type LocationGroup,
    type Text } from '../bindings/changeme/internal/project';
  import type { ProjectSelection } from '../bindings/changeme/internal/settings';
  import CharacterCanvas from './CharacterCanvas.svelte';
  import type { CharacterConnectionNoteChanges } from './CharacterConnectionNote.svelte';
  import type { CanvasPositions, Point } from './canvasSelection';
  import ChoiceMenu from './ChoiceMenu.svelte';
  import CollectionView from './CollectionView.svelte';
  import EntityDetails, { type EntityField, type EntityTextareaField, type FormVisibilityScope } from './EntityDetails.svelte';
  import EntityImage, { imageFormSection, type EntityImageUpload, type ImageTarget } from './EntityImage.svelte';
  import PopupMenu from './PopupMenu.svelte';
  import ProjectIdeas from './ProjectIdeas.svelte';
  import ProjectSearch, { type ProjectSearchResult } from './ProjectSearch.svelte';
  import ProjectTimer from './ProjectTimer.svelte';
  import TextExport from './TextExport.svelte';
  import ProjectTrash, { renameShortcut, type TrashItemRef, type TrashMenuEvent, type TrashSource } from './ProjectTrash.svelte';
  import TextEditor, { type TextHeading } from './TextEditor.svelte';
  import { createItemDrag, createSectionDrag } from './itemDrag';
  import { buildTree, containerKey, dropParent, folderBranch, itemTitle, rowKey, supportsNestedFolders, uniqueMembers,
    type DropPosition, type DropTarget, type ItemLocation, type SectionKind, type TreeRow, type WorkspaceOrder } from './workspaceTree';
  import { nextSidebarRow } from './sidebarNavigation';

  type TitledItem = Location | CulturalPhenomenon | Artifact | HistoryEvent;
  type TitledGroup = Omit<LocationGroup, 'locationIds'> & { memberIds: string[] };
  type TitledSection<Item extends TitledItem = TitledItem> = { items: Item[]; groups: TitledGroup[]; expanded: boolean };
  type ItemWithImage = Collection | Character | CharacterGroup | TitledItem | TitledGroup;
  type WorkspaceItem = Text | ItemWithImage;
  type ImageReferences = { primaryImageId: string; imageIds: string[] };
  type TrashPreview = {
    title: string;
    text?: Text;
    ideaNote?: IdeaNote;
    entity?: { kind: GroupedItemKind; item: Character | TitledItem };
    list?: { item: Collection | CharacterGroup | TitledGroup; icon: typeof FileText; items: string[]; emptyLabel: string };
  };
  const titledKinds = ['location', 'cultural-phenomenon', 'artifact', 'history-event'] as const;
  const sidebarSections = ['text', 'character', ...titledKinds, 'ideas', 'trash'] as const;
  const sidebarOrderKey = 'sidebar';
  type TitledKind = typeof titledKinds[number];
  type SidebarSection = typeof sidebarSections[number];
  type GroupedItemKind = 'character' | TitledKind;
  type EntityFormKind = 'collection' | GroupedItemKind | `${GroupedItemKind}-group`;
  type SectionAction = {
    value: 'item' | 'group';
    label: string;
    icon: typeof FileText;
    run: () => void;
  };
  type SidebarMenuAction = SectionAction['value'] | SidebarSection | 'sort' | 'hide' | 'reset-order' | 'move-sidebar';
  type WorkspaceSelection = ProjectSelection & { kind: 'text' | 'collection' | GroupedItemKind | 'ideas' };
  const titledSectionOptions = {
    location: {
      id: 'world', label: m.world, icon: Globe, itemIcon: MapPin, groupIcon: MapPinned, addIcon: MapPinPlus,
      emptyMessage: m.no_locations, rootDropHint: m.remove_location_from_group,
      addItem: m.add_location, addGroup: m.create_location_group,
      itemTitle: m.location_title, groupTitle: m.location_group_title,
      editItem: m.edit_location_title, editGroup: m.edit_location_group_title,
      revealItem: m.reveal_location, revealGroup: m.reveal_location_group,
      itemActions: m.location_actions, groupActions: m.location_group_actions,
      deleteItem: m.delete_location_confirm, deleteGroup: m.delete_location_group_confirm,
      deleteItemDescription: m.delete_location_description, deleteGroupDescription: m.delete_location_group_description,
    },
    'cultural-phenomenon': {
      id: 'culture', label: m.culture, icon: Drama, itemIcon: Sparkle, groupIcon: Sparkles, addIcon: FilePlus,
      emptyMessage: m.no_cultural_phenomena, rootDropHint: m.remove_cultural_phenomenon_from_group,
      addItem: m.add_cultural_phenomenon, addGroup: m.create_cultural_phenomenon_group,
      itemTitle: m.cultural_phenomenon_title, groupTitle: m.cultural_phenomenon_group_title,
      editItem: m.edit_cultural_phenomenon_title, editGroup: m.edit_cultural_phenomenon_group_title,
      revealItem: m.reveal_cultural_phenomenon, revealGroup: m.reveal_cultural_phenomenon_group,
      itemActions: m.cultural_phenomenon_actions, groupActions: m.cultural_phenomenon_group_actions,
      deleteItem: m.delete_cultural_phenomenon_confirm, deleteGroup: m.delete_cultural_phenomenon_group_confirm,
      deleteItemDescription: m.delete_cultural_phenomenon_description, deleteGroupDescription: m.delete_cultural_phenomenon_group_description,
    },
    artifact: {
      id: 'artifacts', label: m.artifacts, icon: Gem, itemIcon: Diamond, groupIcon: Gem, addIcon: DiamondPlus,
      emptyMessage: m.no_artifacts, rootDropHint: m.remove_artifact_from_group,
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
      emptyMessage: m.no_history_events, rootDropHint: m.remove_history_event_from_group,
      addItem: m.add_history_event, addGroup: m.create_history_event_group,
      itemTitle: m.history_event_title, groupTitle: m.history_event_group_title,
      editItem: m.edit_history_event_title, editGroup: m.edit_history_event_group_title,
      revealItem: m.reveal_history_event, revealGroup: m.reveal_history_event_group,
      itemActions: m.history_event_actions, groupActions: m.history_event_group_actions,
      deleteItem: m.delete_history_event_confirm, deleteGroup: m.delete_history_event_group_confirm,
      deleteItemDescription: m.delete_history_event_description, deleteGroupDescription: m.delete_history_event_group_description,
    },
  };
  const sidebarSectionOptions = {
    text: { label: m.works, icon: BookOpen },
    character: { label: m.characters, icon: Users },
    ...titledSectionOptions,
    ideas: { label: m.ideas, icon: Lightbulb },
    trash: { label: m.trash, icon: Trash2 },
  };
  const entityItemIcon = (kind: GroupedItemKind) => kind === 'character' ? User : titledSectionOptions[kind].itemIcon;
  const entityGroupIcon = (kind: GroupedItemKind) => kind === 'character' ? Users : titledSectionOptions[kind].groupIcon;

  let { opened, defaultSidebarOnRight, autoPairBrackets, typewriterSound, onClose, onDirtyChange }: {
    opened: OpenedProject;
    defaultSidebarOnRight: boolean;
    autoPairBrackets: boolean;
    typewriterSound: boolean;
    onClose: (quit: boolean) => Promise<void>;
    onDirtyChange: (dirty: boolean) => void;
  } = $props();

  const project = untrack(() => opened);
  const textKinds = [
    { value: TextKind.TextKindShortStory, label: m.short_story() },
    { value: TextKind.TextKindNovella, label: m.novella() },
    { value: TextKind.TextKindNovel, label: m.novel() },
    { value: TextKind.TextKindScreenplay, label: m.screenplay() },
    { value: TextKind.TextKindTranslation, label: m.translation() },
  ];
  const collectionKinds = [
    { value: CollectionKind.CollectionKindCompilation, label: m.compilation() },
    { value: CollectionKind.CollectionKindCycle, label: m.cycle() },
  ];
  let texts = $state<Text[]>(project.texts ?? []);
  let collections = $state<Collection[]>(uniqueMembers(project.collections ?? [],
    (folder) => folder.textIds, (folder, textIds) => ({ ...folder, textIds })));
  let characters = $state<Character[]>(project.characters ?? []);
  let characterGroups = $state<CharacterGroup[]>(uniqueMembers(project.characterGroups ?? [],
    (folder) => folder.characterIds, (folder, characterIds) => ({ ...folder, characterIds })));
  const artifactOwners = $derived([
    ...characters.map(({ id, name, trashed }) => ({
      owner: { kind: ArtifactOwnerKind.ArtifactOwnerCharacter, id }, label: name, trashed,
    })),
    ...characterGroups.map(({ id, title, trashed }) => ({
      owner: { kind: ArtifactOwnerKind.ArtifactOwnerCharacterGroup, id }, label: m.artifact_owner_group({ title }), trashed,
    })),
  ].map((item) => ({ ...item, value: artifactOwnerValue(item.owner) }))
    .sort((a, b) => a.label.localeCompare(b.label, getLocale())));
  const withUniqueMembers = (groups: TitledGroup[]) =>
    uniqueMembers(groups, (group) => group.memberIds, (group, memberIds) => ({ ...group, memberIds }));
  let titledSections = $state<Record<TitledKind, TitledSection> & { artifact: TitledSection<Artifact> }>({
    location: {
      items: project.locations ?? [],
      groups: withUniqueMembers((project.locationGroups ?? []).map(({ locationIds, ...group }) => ({ ...group, memberIds: locationIds ?? [] }))),
      expanded: false,
    },
    'cultural-phenomenon': {
      items: project.culturalPhenomena ?? [],
      groups: withUniqueMembers((project.culturalPhenomenonGroups ?? []).map(({ phenomenonIds, ...group }) =>
        ({ ...group, memberIds: phenomenonIds ?? [] }))),
      expanded: false,
    },
    artifact: {
      items: project.artifacts ?? [],
      groups: withUniqueMembers((project.artifactGroups ?? []).map(({ artifactIds, ...group }) => ({ ...group, memberIds: artifactIds ?? [] }))),
      expanded: false,
    },
    'history-event': {
      items: project.historyEvents ?? [],
      groups: withUniqueMembers((project.historyEventGroups ?? []).map(({ eventIds, ...group }) => ({ ...group, memberIds: eventIds ?? [] }))),
      expanded: false,
    },
  });
  let workspaceOrder = $state<WorkspaceOrder>(Object.fromEntries(
    Object.entries(project.workspaceOrder ?? {}).filter((entry): entry is [string, string[]] => Array.isArray(entry[1])),
  ));
  let textTree = $derived(buildTree(texts, collections, (folder) => folder.textIds, workspaceOrder, 'text'));
  let characterTree = $derived(buildTree(characters, characterGroups, (folder) => folder.characterIds, workspaceOrder, 'character'));
  let locationTree = $derived(buildTree(titledSections.location.items, titledSections.location.groups,
    (folder) => folder.memberIds, workspaceOrder, 'location'));
  let cultureTree = $derived(buildTree(titledSections['cultural-phenomenon'].items, titledSections['cultural-phenomenon'].groups,
    (folder) => folder.memberIds, workspaceOrder, 'cultural-phenomenon'));
  let artifactTree = $derived(buildTree(titledSections.artifact.items, titledSections.artifact.groups,
    (folder) => folder.memberIds, workspaceOrder, 'artifact'));
  let historyTree = $derived(buildTree(titledSections['history-event'].items, titledSections['history-event'].groups,
    (folder) => folder.memberIds, workspaceOrder, 'history-event'));
  let trees = $derived({ text: textTree, character: characterTree, location: locationTree, 'cultural-phenomenon': cultureTree,
    artifact: artifactTree, 'history-event': historyTree });
  let textsByID = $derived(textTree.itemsByID);
  let collectionsByID = $derived(textTree.foldersByID);
  let charactersByID = $derived(characterTree.itemsByID);
  let visibleRootOrder = $derived(treeRows('text'));
  let ideaNotes = $state<IdeaNote[]>(project.ideaNotes ?? []);
  let activeIdeaNotes = $derived(ideaNotes.filter((note) => !note.trashed));
  const restoredSelection = untrack(() => restoreSelection(project.lastSelection));
  const initialSelection = restoredSelection ?? untrack((): WorkspaceSelection | undefined => {
    const item = visibleRootOrder[0];
    return item && { kind: item.folder ? 'collection' : 'text', id: item.id };
  });
  const initialParentID = initialSelection?.parentId ?? '';
  let ideasOpen = $state(initialSelection?.kind === 'ideas');
  let charactersCanvasOpen = $state(initialSelection?.kind === 'character' && !initialSelection.id && !initialParentID);
  let activeTextID = $state(initialSelection?.kind === 'text' ? initialSelection.id : '');
  let selectedCollectionID = $state(initialSelection?.kind === 'collection' ? initialSelection.id : '');
  let activeCollectionID = $derived(activeTextID ? textTree.parentByItem.get(activeTextID) ?? '' : selectedCollectionID);
  let activeCharacterID = $state(initialSelection?.kind === 'character' ? initialSelection.id : '');
  let selectedCharacterGroupID = $state(initialSelection?.kind === 'character' && !initialSelection.id ? initialParentID : '');
  let titledSelection = $state.raw<{ kind: TitledKind; id: string; groupID: string } | undefined>(
    initialSelection && initialSelection.kind !== 'text' && initialSelection.kind !== 'collection' && initialSelection.kind !== 'character' && initialSelection.kind !== 'ideas'
      ? { kind: initialSelection.kind, id: initialSelection.id, groupID: initialSelection.id ? '' : initialParentID } : undefined);
  let activeText = $derived(textsByID.get(activeTextID));
  let activeCollection = $derived(collectionsByID.get(activeCollectionID));
  let parentCollection = $derived(activeText ? activeCollection
    : collectionsByID.get(textTree.parentByFolder.get(activeCollectionID) ?? ''));
  let activeCharacter = $derived(charactersByID.get(activeCharacterID));
  let activeCharacterGroup = $derived(characterTree.foldersByID.get(characterTree.parentByItem.get(activeCharacter?.id ?? '') ?? ''));
  let selectedCharacterGroup = $derived(characterTree.foldersByID.get(selectedCharacterGroupID));
  let activeTitledOptions = $derived(titledSelection && titledSectionOptions[titledSelection.kind]);
  let activeTitledItem = $derived(titledSelection && trees[titledSelection.kind].itemsByID.get(titledSelection.id));
  let activeTitledGroup = $derived.by(() => {
    if (!titledSelection) return;
    const tree = trees[titledSelection.kind];
    const groupID = titledSelection.id ? tree.parentByItem.get(titledSelection.id) : titledSelection.groupID;
    const group = tree.foldersByID.get(groupID ?? '');
    if (group && !group.trashed) return group;
  });
  let activeEntity = $derived(activeCharacter ?? selectedCharacterGroup ?? activeTitledItem ?? activeTitledGroup);
  let activeItem = $derived(activeText ?? activeCollection ?? activeEntity);
  let trashSelection = $state.raw<TrashItemRef>();
  let trashPreview = $derived(trashSelection && getTrashPreview(trashSelection));
  let lastSelection = $derived.by((): WorkspaceSelection | null => {
    if (ideasOpen) return { kind: 'ideas', id: '' };
    if (charactersCanvasOpen) return { kind: 'character', id: '' };
    if (activeText) return { kind: 'text', id: activeText.id, parentId: activeCollection?.id };
    if (activeCollection) return { kind: 'collection', id: activeCollection.id, parentId: parentCollection?.id };
    if (activeCharacter) return { kind: 'character', id: activeCharacter.id, parentId: activeCharacterGroup?.id };
    if (selectedCharacterGroup) return { kind: 'character', id: '', parentId: selectedCharacterGroup.id };
    if (titledSelection && (activeTitledItem || activeTitledGroup)) {
      return { kind: titledSelection.kind, id: activeTitledItem?.id ?? '', parentId: activeTitledGroup?.id };
    }
    return null;
  });
  let activeTitleField = $derived(activeCharacter ? m.character_name() : selectedCharacterGroup ? m.character_group_title() : activeTitledOptions
    ? (activeTitledItem ? activeTitledOptions.itemTitle() : activeTitledOptions.groupTitle())
    : activeText ? m.work_title() : m.collection_title());
  let revealLabel = $derived(activeCharacter ? m.reveal_character() : selectedCharacterGroup ? m.reveal_character_group() : activeTitledOptions
    ? (activeTitledItem ? activeTitledOptions.revealItem() : activeTitledOptions.revealGroup())
    : activeText ? m.reveal_work() : m.reveal_collection());
  let activeSidebarSection: SidebarSection = $derived(activeCharacter || selectedCharacterGroup ? 'character' : titledSelection?.kind ?? 'text');
  let revealList = $derived(activeSidebarSection === 'character' ? 'characters-list' : activeTitledOptions ? `${activeTitledOptions.id}-list` : 'texts-list');
  let trashSources: TrashSource[] = $derived([
    {
      kind: 'idea-note', items: ideaNotes.map((note) => ({ id: note.id, title: ideaNoteTitle(note), trashed: note.trashed })),
      icon: Lightbulb, menuLabel: m.idea_note_actions(),
      deleteTitle: (title) => m.delete_idea_note_confirm({ title }), deleteDescription: m.delete_idea_note_description(),
      moveToTrash: (id) => setIdeaNoteTrashed(id, true), restore: (id) => setIdeaNoteTrashed(id, false),
      deletePermanently: (id) => { ideaNotes = ideaNotes.filter((note) => note.id !== id); },
    },
    {
      kind: 'text', items: texts, icon: FileText, menuLabel: m.work_actions(), deleteTitle: (title) => m.delete_work_confirm({ title }),
      ...trashTreeSource('text'),
      deleteDescription: m.delete_work_description(),
      moveToTrash: trashText, restore: restoreText, deletePermanently: deleteText,
    },
    {
      kind: 'collection', items: collections, icon: LibraryBig, menuLabel: m.collection_actions(), deleteTitle: (title) => m.delete_collection_confirm({ title }),
      ...trashTreeSource('text', true),
      deleteDescription: m.delete_collection_description(),
      moveToTrash: trashCollection, restore: restoreCollection, deletePermanently: deleteCollection,
    },
    {
      kind: 'character', items: characters.map(({ id, name, trashed }) => ({ id, title: name, trashed })),
      ...trashTreeSource('character'),
      icon: User, menuLabel: m.character_actions(), deleteTitle: (title) => m.delete_character_confirm({ title }),
      deleteDescription: m.delete_character_description(),
      moveToTrash: (id) => setCharacterTrashed(id, true), restore: (id) => setCharacterTrashed(id, false), deletePermanently: deleteCharacter,
    },
    {
      kind: 'character-group', items: characterGroups, icon: Users, menuLabel: m.character_group_actions(),
      ...trashTreeSource('character', true),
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
          ...trashTreeSource(kind),
          deleteTitle: (title) => options.deleteItem({ title }), deleteDescription: options.deleteItemDescription(),
          moveToTrash: (id) => setTitledItemTrashed(kind, id, true), restore: (id) => setTitledItemTrashed(kind, id, false),
          deletePermanently: (id) => deleteTitledItem(kind, id),
        },
        {
          kind: `${kind}-group`, items: section.groups, icon: options.groupIcon, menuLabel: options.groupActions(),
          ...trashTreeSource(kind, true),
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
  const itemDrag = createItemDrag(canDropItem, dropItem);
  const sectionDrag = createSectionDrag<SidebarSection>(moveSidebarSection);
  const expandedCharacterGroups = new SvelteSet<string>();
  const expandedTitledGroups = {
    location: new SvelteSet<string>(),
    'cultural-phenomenon': new SvelteSet<string>(),
    artifact: new SvelteSet<string>(),
    'history-event': new SvelteSet<string>(),
  };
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
  const entityImagePreviews = new SvelteMap<string, EntityImageUpload>();
  const pendingEntityImages = new Set<string>();

  const minSidebarWidth = 195;
  const sidebarShortcut = 'F9';
  const initialSidebarWidth = project.sidebarWidth ?? 314;
  let workspaceWidth = $state(window.innerWidth);
  let sidebarWidth = $state(initialSidebarWidth);
  let savedSidebarWidth = initialSidebarWidth;
  const initialSidebarOnRight = project.sidebarOnRight ?? untrack(() => defaultSidebarOnRight);
  let sidebarOnRight = $state(initialSidebarOnRight);
  let savedSidebarOnRight = initialSidebarOnRight;
  const initialHiddenSidebarSections = project.hiddenSidebarSections ?? [];
  let hiddenSidebarSections = $state.raw(initialHiddenSidebarSections);
  let savedHiddenSidebarSections = initialHiddenSidebarSections;
  const sidebarOrder = $derived.by(() => {
    const ranks = new Map([...new Set(workspaceOrder[sidebarOrderKey])].map((section, index) => [section, index]));
    return [...sidebarSections].sort((a, b) => (ranks.get(a) ?? ranks.size) - (ranks.get(b) ?? ranks.size));
  });
  const initialHiddenFormSections = project.hiddenFormSections ?? {};
  let hiddenFormSections = $state.raw(initialHiddenFormSections);
  let savedHiddenFormSections = initialHiddenFormSections;
  const initialHiddenFormFields = project.hiddenFormFields ?? {};
  let hiddenFormFields = $state.raw(initialHiddenFormFields);
  let savedHiddenFormFields = initialHiddenFormFields;
  let sidebarCollapsed = $state(false);
  let sidebarToggle: HTMLButtonElement;
  let textsExpanded = $state(false);
  let revealedRowID = $state('');
  let charactersExpanded = $state(false);
  let sidebarMenu = $state.raw<{
    section?: SidebarSection;
    actions: SectionAction[];
    trigger: HTMLButtonElement;
    x: number;
    y: number;
  }>();
  let sidebarVisibilityActions = $derived(sidebarOrder.map((section) => {
    const { label, icon } = sidebarSectionOptions[section];
    return { value: section, label: label(), icon, checked: !hiddenSidebarSections.includes(section) };
  }));
  let sidebarToggleLabel = $derived(sidebarCollapsed ? m.expand_sidebar() : m.collapse_sidebar());
  let SidebarToggleIcon = $derived(sidebarOnRight
    ? (sidebarCollapsed ? PanelRightOpen : PanelRightClose)
    : (sidebarCollapsed ? PanelLeftOpen : PanelLeftClose));
  let sidebarResizeDirection = $derived(sidebarOnRight ? -1 : 1);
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
  let projectIdeas = $state<ReturnType<typeof ProjectIdeas>>();
  let characterCanvas = $state<ReturnType<typeof CharacterCanvas>>();
  let projectSearch: ReturnType<typeof ProjectSearch>;
  let projectTimer: ReturnType<typeof ProjectTimer>;
  let timerButton = $state<HTMLButtonElement>();
  let projectTrash: ReturnType<typeof ProjectTrash>;
  let textExport: ReturnType<typeof TextExport>;
  let newTextTitle = $state('');
  let newTextKind = $state<TextKind>();
  let newTextCollection = $state<Collection>();
  let newCollectionTitle = $state('');
  let newCollectionKind = $state<CollectionKind>();
  let newCollectionParentID = '';
  let newItemKind = $state<GroupedItemKind>('character');
  let creatingGroup = $state(false);
  let newItemParentID = '';
  let newItemTitle = $state('');
  let newCharacterPosition: Point | undefined;
  const collectionImageHidden = $derived(hiddenFormSections.collection?.includes(imageFormSection) ?? false);
  const isCultureGroupForm = $derived(creatingGroup && newItemKind === 'cultural-phenomenon');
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
      sectionDrag.finish();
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
    resizeSidebar(sidebarDrag.startWidth + sidebarResizeDirection * (event.clientX - sidebarDrag.startX));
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
    itemDrag.finish();
    sectionDrag.finish();
    if (!sidebarCollapsed) {
      if (sidebarToggle.closest('aside')?.contains(document.activeElement)) sidebarToggle.focus({ preventScroll: true });
      if (titleEdit?.rowID) commitTitleEdit();
    }
    sidebarCollapsed = !sidebarCollapsed;
  }

  function toggleFocusMode() {
    if (!activeText || leaving || addTextDialog.open || addCollectionDialog.open || addNamedItemDialog.open ||
        discardDialog.open || sidebarMenu || projectTrash?.isOpen() || projectTimer?.isOpen() || textExport?.isOpen()) return;
    commitTitleEdit();
    endSidebarDrag();
    itemDrag.finish();
    sectionDrag.finish();
    textEditor?.focusText();
    focusMode = !focusMode;
    showFocusHint = focusMode;
    clearTimeout(focusHintTimer);
    if (focusMode) focusHintTimer = setTimeout(() => { showFocusHint = false; }, 3000);
  }

  function useWorkspaceShortcut(event: KeyboardEvent) {
    if (itemDrag.escape(event) || sectionDrag.escape(event)) return;
    if ((event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey && !event.isComposing && event.code === 'KeyO') {
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) openProjectSearch();
      return;
    }
    if (projectSearch.isOpen() || sidebarMenu || projectTrash?.isOpen() || addTextDialog.open || addCollectionDialog.open || addNamedItemDialog.open ||
        discardDialog.open || projectTimer?.isOpen() || textExport?.isOpen()) return;
    const unmodified = !event.ctrlKey && !event.metaKey && !event.altKey && !event.shiftKey && !event.isComposing;
    if (event.key === sidebarShortcut && unmodified && !focusMode && !leaving) {
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) toggleSidebar();
      return;
    }

    if (trashPreview) return;
    if (ideasOpen) {
      projectIdeas?.useFitShortcut(event);
      return;
    }
    if (charactersCanvasOpen) {
      characterCanvas?.useFitShortcut(event);
      return;
    }
    if (!activeText) return;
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
      case 'ArrowLeft': width = visibleSidebarWidth - sidebarResizeDirection * 16; break;
      case 'ArrowRight': width = visibleSidebarWidth + sidebarResizeDirection * 16; break;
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
    if (sidebarOnRight === savedSidebarOnRight && editorZoom === savedEditorZoom && (sidebarDrag || sidebarWidth === savedSidebarWidth) &&
        hiddenSidebarSections === savedHiddenSidebarSections && hiddenFormSections === savedHiddenFormSections &&
        hiddenFormFields === savedHiddenFormFields && sameSelection(lastSelection, savedSelection)) return settingsSave;
    settingsSave ??= writeProjectSettings().finally(() => { settingsSave = undefined; });
    return settingsSave;
  }

  async function writeProjectSettings() {
    settingsSaveError = '';
    try {
      while (true) {
        if (sidebarOnRight !== savedSidebarOnRight) {
          const onRight = sidebarOnRight;
          await ProjectService.SetSidebarOnRight(project.project.path, onRight);
          savedSidebarOnRight = onRight;
        } else if (editorZoom !== savedEditorZoom) {
          const zoom = editorZoom;
          await ProjectService.SetEditorZoom(project.project.path, zoom);
          savedEditorZoom = zoom;
        } else if (!sidebarDrag && sidebarWidth !== savedSidebarWidth) {
          const width = sidebarWidth;
          await ProjectService.SetSidebarWidth(project.project.path, width);
          savedSidebarWidth = width;
        } else if (hiddenSidebarSections !== savedHiddenSidebarSections) {
          const sections = hiddenSidebarSections;
          await ProjectService.SetHiddenSidebarSections(project.project.path, sections);
          savedHiddenSidebarSections = sections;
        } else if (hiddenFormSections !== savedHiddenFormSections) {
          const sections = hiddenFormSections;
          await ProjectService.SetHiddenFormSections(project.project.path, sections);
          savedHiddenFormSections = sections;
        } else if (hiddenFormFields !== savedHiddenFormFields) {
          const fields = hiddenFormFields;
          await ProjectService.SetHiddenFormFields(project.project.path, fields);
          savedHiddenFormFields = fields;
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

  function editEntityField(entity: Partial<Record<EntityField, string>>, field: EntityField, value: string) {
    if ((entity[field] ?? '') === value) return;
    entity[field] = value;
    recordEdit();
  }

  function artifactOwnerValue(owner: ArtifactOwner | null | undefined) {
    return owner ? `${owner.kind}:${owner.id}` : '';
  }

  function artifactOwnerField(artifact: Artifact) {
    const current = artifactOwnerValue(artifact.owner);
    const owners = artifactOwners.filter(({ trashed, value }) => !trashed || value === current);
    return {
      value: current,
      items: [{ value: '', label: m.artifact_owner_unspecified() }, ...owners],
      onChoose(value: string) {
        if (value === artifactOwnerValue(artifact.owner)) return;
        artifact.owner = owners.find((item) => item.value === value)?.owner;
        recordEdit();
      },
    };
  }

  function imageReferencesOf(item: ItemWithImage): ImageReferences {
    const gallery = item.imageIds?.length ? item.imageIds : item.primaryImageId == null && item.imageId ? [item.imageId] : [];
    return { primaryImageId: item.primaryImageId ?? gallery[0] ?? '', imageIds: [...new Set(gallery)] };
  }

  function imageIDsOf(item: ItemWithImage) {
    const { primaryImageId, imageIds } = imageReferencesOf(item);
    return primaryImageId ? [primaryImageId, ...imageIds] : imageIds;
  }

  function primaryImageOf(id: string) {
    if (!id) return;
    return { id, preview: entityImagePreviews.get(id)?.primaryPreview };
  }

  function storeEntityImage(image: EntityImageUpload) {
    entityImagePreviews.set(image.id, image);
    pendingEntityImages.add(image.id);
    return image.id;
  }

  function updatedImageReferences({ primaryImageId, imageIds }: ImageReferences, target: ImageTarget,
    addedIDs: readonly string[], removedID?: string): ImageReferences {
    if (target === 'gallery') {
      return { primaryImageId, imageIds: [...imageIds.filter((id) => id !== removedID), ...addedIDs] };
    }
    const [mainID] = addedIDs;
    if (!mainID) return { primaryImageId: '', imageIds };
    const gallery = imageIds.includes(primaryImageId)
      ? imageIds.flatMap((id) => id === primaryImageId ? addedIDs : [id])
      : [...addedIDs, ...imageIds];
    return { primaryImageId: mainID, imageIds: gallery };
  }

  function setEntityImages(entity: ItemWithImage, target: ImageTarget, uploads: readonly EntityImageUpload[], removedID?: string) {
    const refs = updatedImageReferences(imageReferencesOf(entity), target, uploads.map(storeEntityImage), removedID);
    entity.imageId = undefined;
    Object.assign(entity, refs);
    recordEdit();
  }

  function discardImages(ids: string[]) {
    if (ids.length) void ProjectService.DiscardEntityImages(project.project.path, ids).catch(console.warn);
  }

  function changeFormVisibility(kind: EntityFormKind, scope: FormVisibilityScope, hidden: string[]) {
    const visibility = { ...(scope === 'sections' ? hiddenFormSections : hiddenFormFields) };
    if (hidden.length > 0) visibility[kind] = hidden;
    else delete visibility[kind];
    if (scope === 'sections') hiddenFormSections = visibility;
    else hiddenFormFields = visibility;
    void saveProjectSettings();
  }

  function toggleCollectionImage() {
    const hidden = hiddenFormSections.collection ?? [];
    changeFormVisibility('collection', 'sections', collectionImageHidden
      ? hidden.filter((section) => section !== imageFormSection)
      : [...hidden, imageFormSection]);
  }

  function resizeCharacterField(character: Character, field: EntityTextareaField, height: number) {
    if (character.fieldHeights?.[field] === height) return;
    character.fieldHeights = { ...character.fieldHeights, [field]: height };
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
        const imageIDs = new Set([
          ...collections, ...characters, ...characterGroups,
          ...titledKinds.flatMap((kind) => [...titledSections[kind].items, ...titledSections[kind].groups]),
        ].flatMap(imageIDsOf));
        const discarded: string[] = [];
        for (const id of entityImagePreviews.keys()) {
          if (!imageIDs.has(id)) {
            entityImagePreviews.delete(id);
            if (pendingEntityImages.delete(id)) discarded.push(id);
          }
        }
        discardImages(discarded);
        const uploads = [...pendingEntityImages];
        revision = await ProjectService.Save(project.project.path, revision,
          $state.snapshot(texts).map((text) => ({ ...text, collectionOnly: textTree.ownerByItem.has(text.id) })),
          $state.snapshot(collections), visibleRootOrder.map(({ id, folder }) => ({ id, collection: folder })),
          $state.snapshot(characters), $state.snapshot(characterGroups),
          $state.snapshot(titledSections.location.items),
          $state.snapshot(titledSections.location.groups).map(({ memberIds, ...group }) => ({ ...group, locationIds: memberIds })),
          $state.snapshot(titledSections.artifact.items),
          $state.snapshot(titledSections.artifact.groups).map(({ memberIds, ...group }) => ({ ...group, artifactIds: memberIds })),
          $state.snapshot(titledSections['history-event'].items),
          $state.snapshot(titledSections['history-event'].groups).map(({ memberIds, ...group }) => ({ ...group, eventIds: memberIds })),
          $state.snapshot(workspaceOrder), uploads, $state.snapshot(ideaNotes),
          $state.snapshot(titledSections['cultural-phenomenon'].items),
          $state.snapshot(titledSections['cultural-phenomenon'].groups).map(({ memberIds, ...group }) =>
            ({ ...group, phenomenonIds: memberIds })));
        for (const id of uploads) pendingEntityImages.delete(id);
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
    ideasOpen = false;
    charactersCanvasOpen = false;
    if (!activeCharacterID && !selectedCharacterGroupID && !titledSelection && activeTextID === id && activeCollectionID === collectionID) return;
    commitTitleEdit();
    if (activeTextID !== id && panel) panel.scrollTop = 0;
    activeCharacterID = '';
    selectedCharacterGroupID = '';
    titledSelection = undefined;
    activeTextID = id;
    selectedCollectionID = '';
    expandFolderPath('text', collectionID);
  }

  function selectCollection(id: string) {
    trashSelection = undefined;
    ideasOpen = false;
    charactersCanvasOpen = false;
    commitTitleEdit();
    activeCharacterID = '';
    selectedCharacterGroupID = '';
    titledSelection = undefined;
    activeTextID = '';
    selectedCollectionID = id;
    expandFolderPath('text', textTree.parentByFolder.get(id) ?? '');
  }

  function selectCharacter(id: string, groupID = '') {
    trashSelection = undefined;
    ideasOpen = false;
    const selectedGroupID = id ? '' : groupID;
    const openCanvas = !id && !groupID;
    if (charactersCanvasOpen === openCanvas && activeCharacterID === id && selectedCharacterGroupID === selectedGroupID) return;
    commitTitleEdit();
    charactersCanvasOpen = openCanvas;
    activeTextID = '';
    selectedCollectionID = '';
    titledSelection = undefined;
    activeCharacterID = id;
    selectedCharacterGroupID = selectedGroupID;
    if (id && groupID) expandedCharacterGroups.add(groupID);
  }

  function selectTitledItem(kind: TitledKind, id: string, groupID = '') {
    trashSelection = undefined;
    ideasOpen = false;
    charactersCanvasOpen = false;
    if (titledSelection?.kind === kind && titledSelection.id === id && titledSelection.groupID === (id ? '' : groupID)) return;
    commitTitleEdit();
    activeTextID = '';
    selectedCollectionID = '';
    activeCharacterID = '';
    selectedCharacterGroupID = '';
    titledSelection = { kind, id, groupID: id ? '' : groupID };
    if (id) expandFolder(kind, groupID);
  }

  function sameSelection(first: ProjectSelection | null, second: ProjectSelection | null) {
    return first?.kind === second?.kind && first?.id === second?.id && first?.parentId === second?.parentId;
  }

  function restoreSelection(saved: ProjectSelection | null | undefined): WorkspaceSelection | undefined {
    if (!saved) return;
    const { kind, id, parentId } = saved;
    if (kind === 'ideas') return { kind, id: '' };
    if (kind === 'text') {
      const text = textsByID.get(id);
      if (text && !text.trashed) return { kind, id, parentId: textTree.parentByItem.get(id) };
      return;
    }
    if (kind === 'collection') {
      const collection = collectionsByID.get(id);
      if (collection && !collection.trashed) return { kind, id, parentId: textTree.parentByFolder.get(id) };
      return;
    }
    if (kind === 'character') {
      if (!id && !parentId) return { kind, id };
      const item = id ? charactersByID.get(id) : characterTree.foldersByID.get(parentId ?? '');
      if (item && !item.trashed) return { kind, id, parentId: id ? characterTree.parentByItem.get(id) : parentId };
      return;
    }
    const titledKind = titledKinds.find((candidate) => candidate === kind);
    if (!titledKind) return;
    const tree = trees[titledKind];
    const item = id ? tree.itemsByID.get(id) : tree.foldersByID.get(parentId ?? '');
    if (item && !item.trashed) return { kind: titledKind, id, parentId: id ? tree.parentByItem.get(id) : parentId };
  }

  function expandFolderPath(section: 'text' | 'location' | 'cultural-phenomenon', folderID: string) {
    const expanded = section === 'text' ? expandedCollections : expandedTitledGroups[section];
    const { parentByFolder } = trees[section];
    for (let id = folderID; id; id = parentByFolder.get(id) ?? '') {
      expanded.add(id);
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
    if (charactersCanvasOpen) {
      charactersExpanded = true;
      return 'characters-heading';
    }
    if (activeCharacter) {
      charactersExpanded = true;
      if (activeCharacterGroup) expandedCharacterGroups.add(activeCharacterGroup.id);
      return groupedItemRowID('character', activeCharacter.id, activeCharacterGroup?.id);
    }
    if (selectedCharacterGroup) {
      charactersExpanded = true;
      return `character-group-row-${selectedCharacterGroup.id}`;
    }
    if (titledSelection) {
      const { kind } = titledSelection;
      titledSections[kind].expanded = true;
      if (activeTitledGroup) {
        if (supportsNestedFolders(kind)) {
          expandFolderPath(kind, activeTitledItem ? activeTitledGroup.id : trees[kind].parentByFolder.get(activeTitledGroup.id) ?? '');
        } else if (activeTitledItem) {
          expandedTitledGroups[kind].add(activeTitledGroup.id);
        }
      }
      return activeTitledItem
        ? groupedItemRowID(kind, activeTitledItem.id, activeTitledGroup?.id)
        : `${kind}-group-row-${titledSelection.groupID}`;
    }
    textsExpanded = true;
    expandFolderPath('text', parentCollection?.id ?? '');
    return activeText ? `text-row-${textRowID(activeTextID, activeCollectionID)}` : `collection-row-${activeCollectionID}`;
  }

  async function revealActiveItem(showSection = false) {
    if (showSection) setSidebarSectionVisible(activeSidebarSection, true);
    if (hiddenSidebarSections.includes(activeSidebarSection)) return;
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

  function treeRows(section: SectionKind, parentID = '') {
    return trees[section].children.get(parentID) ?? [];
  }

  function writeVisibleOrder(key: string, order: string[]) {
    const visible = new Set(order);
    workspaceOrder[key] = [...order, ...(workspaceOrder[key] ?? []).filter((entry) => !visible.has(entry))];
  }

  function sortContainer(section: SectionKind, parentID = '') {
    const rows = treeRows(section, parentID);
    const order = [...rows].sort(trees[section].compareRowsByTitle).map(rowKey);
    if (order.every((entry, index) => entry === rowKey(rows[index]))) return;
    writeVisibleOrder(containerKey(section, parentID), order);
    saveItemChange();
  }

  function sortGroupAction(section: SectionKind, id: string) {
    return { value: 'sort', label: m.sort_alphabetically(), icon: ArrowDownAZ, run: () => sortContainer(section, id) };
  }

  function readMembers(section: SectionKind, id: string): string[] {
    if (section === 'text') return collectionsByID.get(id)?.textIds ?? [];
    if (section === 'character') return characterTree.foldersByID.get(id)?.characterIds ?? [];
    return trees[section].foldersByID.get(id)?.memberIds ?? [];
  }

  function writeMembers(section: SectionKind, id: string, ids: string[]) {
    if (section === 'text') collectionsByID.get(id)!.textIds = ids;
    else if (section === 'character') characterTree.foldersByID.get(id)!.characterIds = ids;
    else trees[section].foldersByID.get(id)!.memberIds = ids;
  }

  function expandFolder(section: SectionKind, id: string) {
    if (!id) return;
    if (supportsNestedFolders(section)) expandFolderPath(section, id);
    else if (section === 'character') expandedCharacterGroups.add(id);
    else expandedTitledGroups[section].add(id);
  }

  function forgetOrderRow(section: SectionKind, row: TreeRow, parentID: string) {
    const key = containerKey(section, parentID);
    const order = workspaceOrder[key];
    if (order) workspaceOrder[key] = order.filter((id) => id !== rowKey(row));
  }

  function forgetDeletedRow(section: SectionKind, row: TreeRow) {
    forgetDeletedRows(section, new Set(row.folder ? [row.id] : []), new Set(row.folder ? [] : [row.id]));
  }

  function forgetDeletedRows(section: SectionKind, folders: ReadonlySet<string>, items: ReadonlySet<string>) {
    const keys = new Set([
      ...[...folders].map((id) => rowKey({ id, folder: true })),
      ...[...items].map((id) => rowKey({ id, folder: false })),
    ]);
    const prefix = `${section}/`;
    for (const container of Object.keys(workspaceOrder)) {
      if (!container.startsWith(prefix)) continue;
      if (folders.has(container.slice(prefix.length))) delete workspaceOrder[container];
      else if (workspaceOrder[container].some((key) => keys.has(key))) {
        workspaceOrder[container] = workspaceOrder[container].filter((key) => !keys.has(key));
      }
    }
  }

  function setFolderTrashed(section: SectionKind, id: string, trashed: boolean) {
    const tree = trees[section];
    const root = tree.foldersByID.get(id);
    if (!root || !!root.trashed === trashed) return;
    commitTitleEdit();
    itemDrag.finish();
    const branch = folderBranch(id, trashed ? tree.children : tree.trashChildren);
    for (const folderID of branch.folders) {
      const folder = tree.foldersByID.get(folderID)!;
      folder.trashed = trashed;
      folder.trashedWithParent = trashed && folderID !== id ? true : undefined;
    }
    for (const itemID of branch.items) {
      const item = tree.itemsByID.get(itemID)!;
      item.trashed = trashed;
      item.trashedWithParent = trashed || undefined;
    }
    return branch;
  }

  function removeFolderBranch(section: SectionKind, id: string) {
    const tree = trees[section];
    const root = tree.foldersByID.get(id);
    if (!root) return;
    commitTitleEdit();
    itemDrag.finish();
    const branch = folderBranch(id, root.trashed ? tree.trashChildren : tree.children);
    forgetDeletedRows(section, branch.folders, branch.items);
    for (const folder of tree.foldersByID.values()) {
      if (branch.folders.has(folder.id)) continue;
      if ('parentId' in folder && folder.parentId && branch.folders.has(folder.parentId)) folder.parentId = undefined;
      const members = readMembers(section, folder.id);
      if (members.some((id) => branch.items.has(id))) {
        writeMembers(section, folder.id, members.filter((id) => !branch.items.has(id)));
      }
    }
    if (section === 'text') {
      for (const id of branch.folders) expandedCollections.delete(id);
      for (const id of branch.items) {
        expandedTexts.delete(id);
        expandedTexts.delete(textRowID(id, tree.ownerByItem.get(id) ?? ''));
        textHeadings.delete(id);
      }
      collections = collections.filter((folder) => !branch.folders.has(folder.id));
      texts = texts.filter((item) => !branch.items.has(item.id));
    } else if (section === 'character') {
      for (const id of branch.folders) expandedCharacterGroups.delete(id);
      characterGroups = characterGroups.filter((folder) => !branch.folders.has(folder.id));
      clearArtifactOwners(ArtifactOwnerKind.ArtifactOwnerCharacterGroup, branch.folders);
      removeCharacters(branch.items);
    } else {
      for (const id of branch.folders) expandedTitledGroups[section].delete(id);
      const titledSection = titledSections[section];
      titledSection.groups = titledSection.groups.filter((folder) => !branch.folders.has(folder.id));
      titledSection.items = titledSection.items.filter((item) => !branch.items.has(item.id));
    }
    return branch;
  }

  function canDropItem(source: ItemLocation, target: DropTarget, position: DropPosition) {
    if (leaving || !treeRows(source.section, source.parentID).some((row) => rowKey(row) === rowKey(source))) return false;
    const destination = dropParent(target, position);
    const tree = trees[source.section];
    if (destination && (!tree.foldersByID.has(destination) || tree.foldersByID.get(destination)?.trashed)) return false;
    if (!source.folder || !destination) return true;
    if (!supportsNestedFolders(source.section)) return false;
    const { foldersByID } = trees[source.section];
    for (let folder = foldersByID.get(destination); folder; folder = foldersByID.get(folder.parentId ?? '')) {
      if (folder.id === source.id) return false;
    }
    return true;
  }

  function dropItem(source: ItemLocation, target: DropTarget, position: DropPosition) {
    const { section, id, parentID } = source;
    const destination = dropParent(target, position);
    const key = containerKey(section, destination);
    const sourceKey = rowKey(source);
    const moving = destination !== parentID;

    if (position !== 'inside' && 'id' in target) {
      const current = treeRows(section, destination).map(rowKey);
      const next = current.filter((entry) => entry !== sourceKey);
      const anchor = next.indexOf(rowKey(target));
      if (anchor < 0) return;
      next.splice(anchor + (position === 'after' ? 1 : 0), 0, sourceKey);
      if (!moving && next.every((entry, index) => entry === current[index])) return;
      writeVisibleOrder(key, next);
    }

    if (moving) {
      const folder = source.folder && supportsNestedFolders(section) ? trees[section].foldersByID.get(id) : undefined;
      const previousOwner = source.folder ? folder?.parentId : trees[section].ownerByItem.get(id);
      forgetOrderRow(section, source, parentID);
      if (previousOwner && previousOwner !== parentID) forgetOrderRow(section, source, previousOwner);
      if (folder) {
        folder.parentId = destination || undefined;
      } else if (!source.folder) {
        if (previousOwner) writeMembers(section, previousOwner, readMembers(section, previousOwner).filter((member) => member !== id));
        if (destination) writeMembers(section, destination, [...readMembers(section, destination), id]);
        if (section === 'text' && expandedTexts.delete(textRowID(id, parentID))) {
          expandedTexts.add(textRowID(id, destination));
        }
      }
      expandFolder(section, destination);
    }
    recordEdit();
  }

  function setCharacterTrashed(id: string, trashed: boolean) {
    const character = charactersByID.get(id);
    if (!character) return;
    itemDrag.finish();
    character.trashed = trashed;
    character.trashedWithParent = undefined;
    if (!trashed) charactersExpanded = true;
    else if (activeCharacterID === id) selectRemainingCharacterEntry();
  }

  function deleteCharacter(id: string) {
    if (!charactersByID.has(id)) return;
    itemDrag.finish();
    forgetDeletedRow('character', { id, folder: false });
    removeCharacters(new Set([id]));
    for (const group of characterGroups) {
      if (group.characterIds?.includes(id)) group.characterIds = group.characterIds.filter((member) => member !== id);
    }
    if (activeCharacterID === id) selectRemainingCharacterEntry();
  }

  function removeCharacters(ids: ReadonlySet<string>) {
    characters = characters.filter((character) => !ids.has(character.id));
    clearArtifactOwners(ArtifactOwnerKind.ArtifactOwnerCharacter, ids);
    for (const character of characters) {
      if (character.connections?.some(({ targetId }) => ids.has(targetId))) {
        character.connections = character.connections.filter(({ targetId }) => !ids.has(targetId));
      }
    }
  }

  function clearArtifactOwners(kind: ArtifactOwnerKind, ids: ReadonlySet<string>) {
    for (const artifact of titledSections.artifact.items) {
      if (artifact.owner?.kind === kind && ids.has(artifact.owner.id)) artifact.owner = undefined;
    }
  }

  function selectRemainingCharacterEntry() {
    const next = characters.find((character) => !character.trashed);
    const nextGroup = characterGroups.find((group) => !group.trashed);
    if (next) selectCharacter(next.id, characterTree.parentByItem.get(next.id));
    else if (nextGroup) selectCharacter('', nextGroup.id);
    else selectNearbyRoot();
  }

  function setCharacterGroupTrashed(id: string, trashed: boolean) {
    const branch = setFolderTrashed('character', id, trashed);
    if (!branch) return;
    if (!trashed) charactersExpanded = true;
    else if (branch.folders.has(selectedCharacterGroupID) || branch.items.has(activeCharacterID)) selectRemainingCharacterEntry();
  }

  function deleteCharacterGroup(id: string) {
    const branch = removeFolderBranch('character', id);
    if (branch && (branch.folders.has(selectedCharacterGroupID) || branch.items.has(activeCharacterID))) {
      selectRemainingCharacterEntry();
    }
  }

  function setTitledItemTrashed(kind: TitledKind, id: string, trashed: boolean) {
    const item = trees[kind].itemsByID.get(id);
    if (!item) return;
    itemDrag.finish();
    item.trashed = trashed;
    item.trashedWithParent = undefined;
    if (!trashed) titledSections[kind].expanded = true;
    else if (titledSelection?.kind === kind && titledSelection.id === id) selectAfterTitledItemRemoval(kind);
  }

  function deleteTitledItem(kind: TitledKind, id: string) {
    if (!trees[kind].itemsByID.has(id)) return;
    itemDrag.finish();
    const section = titledSections[kind];
    forgetDeletedRow(kind, { id, folder: false });
    section.items = section.items.filter((item) => item.id !== id);
    for (const group of section.groups) {
      if (group.memberIds.includes(id)) group.memberIds = group.memberIds.filter((member) => member !== id);
    }
    if (titledSelection?.kind === kind && titledSelection.id === id) selectAfterTitledItemRemoval(kind);
  }

  function selectAfterTitledItemRemoval(kind: TitledKind) {
    const section = titledSections[kind];
    const parent = activeTitledGroup;
    const nextItem = section.items.find((item) => !item.trashed);
    const nextGroup = section.groups.find((group) => !group.trashed);
    if (parent) selectTitledItem(kind, '', parent.id);
    else if (nextItem) selectTitledItem(kind, nextItem.id, trees[kind].parentByItem.get(nextItem.id));
    else if (nextGroup) selectTitledItem(kind, '', nextGroup.id);
    else selectNearbyRoot();
  }

  function setTitledGroupTrashed(kind: TitledKind, id: string, trashed: boolean) {
    const parentID = trees[kind].parentByFolder.get(id);
    const branch = setFolderTrashed(kind, id, trashed);
    if (!branch) return;
    if (trashed) selectAfterTitledGroupRemoval(kind, branch, parentID);
    else {
      titledSections[kind].expanded = true;
      if (supportsNestedFolders(kind)) expandFolderPath(kind, trees[kind].parentByFolder.get(id) ?? '');
    }
  }

  function deleteTitledGroup(kind: TitledKind, id: string) {
    const parentID = trees[kind].parentByFolder.get(id);
    const branch = removeFolderBranch(kind, id);
    if (branch) selectAfterTitledGroupRemoval(kind, branch, parentID);
  }

  function selectAfterTitledGroupRemoval(kind: TitledKind, branch: ReturnType<typeof folderBranch>, parentID?: string) {
    if (titledSelection?.kind !== kind || (!branch.folders.has(titledSelection.groupID) && !branch.items.has(titledSelection.id))) return;
    if (parentID) selectTitledItem(kind, '', parentID);
    else selectAfterTitledItemRemoval(kind);
  }

  function selectNearbyRoot(index = 0) {
    const item = visibleRootOrder[index] ?? visibleRootOrder.at(-1);
    if (item?.folder) selectCollection(item.id);
    else selectText(item?.id ?? '');
  }

  function trashText(id: string) {
    const text = textsByID.get(id);
    if (!text) return;
    commitTitleEdit();
    itemDrag.finish();
    const index = visibleRootOrder.findIndex((row) => !row.folder && row.id === id);
    text.trashed = true;
    text.trashedWithParent = undefined;
    if (activeTextID !== id) return;
    if (activeCollectionID) selectCollection(activeCollectionID);
    else selectNearbyRoot(index);
  }

  function trashCollection(id: string) {
    const index = visibleRootOrder.findIndex((row) => row.folder && row.id === id);
    const parentID = textTree.parentByFolder.get(id);
    const branch = setFolderTrashed('text', id, true);
    if (branch) selectAfterCollectionRemoval(branch, parentID, index);
  }

  function restoreText(id: string) {
    const text = textsByID.get(id);
    if (!text) return;
    text.trashed = false;
    text.trashedWithParent = undefined;
    textsExpanded = true;
    expandFolder('text', textTree.parentByItem.get(id) ?? '');
  }

  function restoreCollection(id: string) {
    if (!setFolderTrashed('text', id, false)) return;
    textsExpanded = true;
    expandFolderPath('text', textTree.parentByFolder.get(id) ?? '');
    if (activeCollectionID === id) expandedCollections.add(id);
  }

  function deleteText(id: string) {
    if (!textsByID.has(id)) return;
    itemDrag.finish();
    const index = visibleRootOrder.findIndex((row) => !row.folder && row.id === id);
    const parentID = activeCollectionID;
    forgetDeletedRow('text', { id, folder: false });
    texts = texts.filter((text) => text.id !== id);
    expandedTexts.delete(id);
    textHeadings.delete(id);
    for (const collection of collections) {
      if (collection.textIds?.includes(id)) {
        collection.textIds = collection.textIds.filter((member) => member !== id);
        expandedTexts.delete(textRowID(id, collection.id));
      }
    }
    if (activeTextID === id) {
      if (parentID) selectCollection(parentID);
      else selectNearbyRoot(index);
    }
  }

  function deleteCollection(id: string) {
    const index = visibleRootOrder.findIndex((row) => row.folder && row.id === id);
    const parentID = textTree.parentByFolder.get(id);
    const branch = removeFolderBranch('text', id);
    if (branch) selectAfterCollectionRemoval(branch, parentID, index);
  }

  function selectAfterCollectionRemoval(branch: ReturnType<typeof folderBranch>, parentID: string | undefined, index: number) {
    if (!branch.folders.has(selectedCollectionID) && !branch.items.has(activeTextID)) return;
    if (parentID) selectCollection(parentID);
    else selectNearbyRoot(index);
  }

  function saveItemChange() {
    recordEdit();
    void save();
  }

  function toggleCharacters() {
    charactersExpanded = !charactersCanvasOpen || !!trashPreview || !charactersExpanded;
    selectCharacter('');
  }

  async function openCanvasCharacter(id: string) {
    selectCharacter(id, characterTree.parentByItem.get(id));
    await tick();
    titleButton?.focus({ preventScroll: true });
  }

  function moveCanvasCharacters(positions: CanvasPositions) {
    if (leaving) return;
    let changed = false;
    for (const [id, position] of positions) {
      const character = charactersByID.get(id);
      if (!character || character.trashed ||
          (character.canvasPosition?.x === position.x && character.canvasPosition.y === position.y)) continue;
      character.canvasPosition = position;
      changed = true;
    }
    if (changed) recordEdit();
  }

  function addCharacterConnection(sourceID: string, connection: CharacterConnection) {
    const source = charactersByID.get(sourceID);
    const target = charactersByID.get(connection.targetId);
    if (leaving || !source || !target || source.trashed || target.trashed || source.id === target.id) return;
    if (source.connections?.some(({ targetId }) => targetId === target.id) ||
        target.connections?.some(({ targetId }) => targetId === source.id)) return;
    source.connections = [...(source.connections ?? []), connection];
    recordEdit();
  }

  function editCharacterConnection(sourceID: string, targetID: string, changes: CharacterConnectionNoteChanges) {
    const connection = charactersByID.get(sourceID)?.connections?.find(({ targetId }) => targetId === targetID);
    if (leaving || !connection) return;
    Object.assign(connection, changes);
    recordEdit();
  }

  function deleteCharacterConnection(sourceID: string, targetID: string) {
    const source = charactersByID.get(sourceID);
    if (leaving || !source?.connections?.some(({ targetId }) => targetId === targetID)) return;
    source.connections = source.connections.filter(({ targetId }) => targetId !== targetID);
    recordEdit();
  }

  function openIdeas() {
    commitTitleEdit();
    trashSelection = undefined;
    activeTextID = '';
    selectedCollectionID = '';
    activeCharacterID = '';
    selectedCharacterGroupID = '';
    titledSelection = undefined;
    charactersCanvasOpen = false;
    ideasOpen = true;
  }

  function ideaNoteTitle(note: IdeaNote) {
    return note.text.trim().split('\n', 1)[0].trim().slice(0, 72) || m.untitled_idea_note();
  }

  function createIdeaNote(geometry: Pick<IdeaNote, 'x' | 'y' | 'width' | 'height'>) {
    const id = newItemID();
    ideaNotes.push({ id, text: '', ...geometry });
    recordEdit();
    return id;
  }

  function editIdeaNote(note: IdeaNote, changes: Partial<Omit<IdeaNote, 'id' | 'trashed'>>) {
    const fields = Object.keys(changes) as (keyof typeof changes)[];
    if (fields.every((field) => changes[field] === note[field])) return;
    Object.assign(note, changes);
    recordEdit();
  }

  function moveIdeaNotes(positions: CanvasPositions) {
    if (leaving) return;
    let changed = false;
    for (const note of activeIdeaNotes) {
      const position = positions.get(note.id);
      if (!position || (note.x === position.x && note.y === position.y)) continue;
      Object.assign(note, position);
      changed = true;
    }
    if (changed) recordEdit();
  }

  function setIdeaNoteTrashed(id: string, trashed: boolean) {
    const note = ideaNotes.find((note) => note.id === id);
    if (note) note.trashed = trashed;
  }

  function showIdeaNoteMenu(event: TrashMenuEvent<HTMLElement>, note: IdeaNote) {
    projectTrash.showMenu(event, { kind: 'idea-note', id: note.id }, {
      showDeleteShortcut: true,
      onDuplicate: async () => {
        const id = newItemID();
        let { x, y } = note;
        const positions = new Set(activeIdeaNotes.map((other) => `${other.x},${other.y}`));
        do { x += 24; y += 24; } while (positions.has(`${x},${y}`));
        ideaNotes.push({ ...note, id, x, y });
        saveItemChange();
        await tick();
        document.getElementById(`idea-note-${id}`)?.focus({ preventScroll: true });
      },
    });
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
    else if (characterId || characterGroupId) selectCharacter(characterId ?? '', characterGroupId);
    else {
      const kind = titledKinds.find((kind) => kind === groupedKind);
      if (kind) selectTitledItem(kind, row.getAttribute(`data-${kind}-id`) ?? '', row.getAttribute(`data-${kind}-group-id`) ?? '');
    }
    row.focus();
  }

  function openTrashItem(target: TrashItemRef) {
    commitTitleEdit();
    trashSelection = target;
  }

  function openProjectSearch() {
    if (leaving || document.querySelector('dialog[open], .popup-menu')) return;
    commitTitleEdit();
    endSidebarDrag();
    itemDrag.finish();
    sectionDrag.finish();

    const results: ProjectSearchResult[] = [];
    for (const section of ['text', 'character', ...titledKinds] as const) {
      const { foldersByID, itemsByID } = trees[section];
      const containers: { id: string; path: string }[] = [{ id: '', path: sidebarSectionOptions[section].label() }];
      for (const { id: parentID, path } of containers) {
        for (const { id, folder } of treeRows(section, parentID)) {
          const item = (folder ? foldersByID : itemsByID).get(id)!;
          const title = itemTitle(item);
          const kind = folder ? (section === 'text' ? 'collection' : `${section}-group` as const) : section;
          const icon = section === 'text' ? (folder ? LibraryBig : FileText)
            : folder ? entityGroupIcon(section) : entityItemIcon(section);
          results.push({ kind, id, icon, title, path });
          if (folder) containers.push({ id, path: `${path} / ${title}` });
        }
      }
    }
    for (const note of activeIdeaNotes) {
      results.push({ kind: 'idea-note', id: note.id, icon: Lightbulb, title: ideaNoteTitle(note), path: m.ideas() });
    }
    void projectSearch.show(results);
  }

  function openSearchResult(result: ProjectSearchResult) {
    focusMode = false;
    showFocusHint = false;
    clearTimeout(focusHintTimer);
    if (result.kind === 'idea-note') {
      setSidebarSectionVisible('ideas', true);
      sidebarCollapsed = false;
    }
    void openAndRevealItem(result);
  }

  async function openAndRevealItem({ kind, id }: TrashItemRef) {
    if (kind === 'idea-note') {
      openIdeas();
      await tick();
      document.getElementById(`idea-note-${id}`)?.focus({ preventScroll: true });
      return;
    }

    if (kind === 'text') selectText(id, textTree.parentByItem.get(id));
    else if (kind === 'collection') selectCollection(id);
    else if (kind === 'character') selectCharacter(id, characterTree.parentByItem.get(id));
    else if (kind === 'character-group') selectCharacter('', id);
    else {
      const section = titledKinds.find((section) => kind === section || kind === `${section}-group`);
      if (!section) return;
      if (kind === section) selectTitledItem(section, id, trees[section].parentByItem.get(id));
      else selectTitledItem(section, '', id);
    }
    await revealActiveItem(true);
  }

  function trashTreeSource(section: SectionKind, folder = false): Pick<TrashSource, 'isNested' | 'children'> {
    const folderKind = section === 'text' ? 'collection' : `${section}-group`;
    return {
      isNested: (id) => trees[section].nestedTrashRows.has(rowKey({ id, folder })),
      children: folder ? (id) => (trees[section].trashChildren.get(id) ?? []).map((row) => ({
        kind: row.folder ? folderKind : section,
        id: row.id,
      })) : undefined,
    };
  }

  function trashFolderTitles(section: SectionKind, id: string) {
    const { trashChildren, foldersByID, itemsByID } = trees[section];
    return (trashChildren.get(id) ?? []).map((row) => itemTitle((row.folder ? foldersByID : itemsByID).get(row.id)!));
  }

  function getTrashPreview({ kind, id }: TrashItemRef): TrashPreview | undefined {
    if (kind === 'idea-note') {
      const note = ideaNotes.find((note) => note.id === id);
      return note?.trashed ? { title: ideaNoteTitle(note), ideaNote: note } : undefined;
    }
    if (kind === 'text') {
      const text = textsByID.get(id);
      return text?.trashed ? { title: text.title, text } : undefined;
    }
    if (kind === 'collection') {
      const collection = collectionsByID.get(id);
      if (!collection?.trashed) return;
      const items = trashFolderTitles('text', id);
      return { title: collection.title, list: { item: collection, icon: LibraryBig, items, emptyLabel: m.empty_collection() } };
    }
    if (kind === 'character') {
      const character = charactersByID.get(id);
      return character?.trashed ? { title: character.name, entity: { kind, item: character } } : undefined;
    }
    if (kind === 'character-group') {
      const group = characterGroups.find((group) => group.id === id);
      if (!group?.trashed) return;
      return { title: group.title,
        list: { item: group, icon: Users, items: trashFolderTitles('character', id), emptyLabel: m.empty_group() },
      };
    }
    const titledKind = titledKinds.find((candidate) => kind === candidate || kind === `${candidate}-group`);
    if (!titledKind) return;
    if (kind === titledKind) {
      const item = trees[titledKind].itemsByID.get(id);
      return item?.trashed ? { title: item.title, entity: { kind, item } } : undefined;
    }
    const group = titledSections[titledKind].groups.find((group) => group.id === id);
    if (!group?.trashed) return;
    const items = trashFolderTitles(titledKind, id);
    return { title: group.title, list: { item: group, icon: entityGroupIcon(titledKind), items, emptyLabel: m.empty_group() } };
  }

  function editTitleLabel(title: string) {
    if (activeCharacter) return m.edit_character_name({ name: title });
    if (selectedCharacterGroup) return m.edit_character_group_title({ title });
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
    itemDrag.resetClick();
    sectionDrag.resetClick();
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

  function sectionCreationActions(kind: SectionKind): SectionAction[] {
    if (kind === 'text') {
      return [
        { value: 'item', label: m.add_work(), icon: FilePlus, run: () => showAddText() },
        { value: 'group', label: m.create_collection(), icon: FolderPlus, run: () => showAddCollection() },
      ];
    }
    const options = kind === 'character'
      ? { addItem: m.add_character, addGroup: m.create_character_group, addIcon: UserPlus, groupIcon: Users }
      : titledSectionOptions[kind];
    return [
      { value: 'item', label: options.addItem(), icon: options.addIcon, run: () => showAddNamedItem(kind, false) },
      { value: 'group', label: options.addGroup(), icon: options.groupIcon, run: () => showAddNamedItem(kind, true) },
    ];
  }

  function setSidebarSectionVisible(section: SidebarSection, visible: boolean) {
    if (visible === !hiddenSidebarSections.includes(section)) return;
    hiddenSidebarSections = visible
      ? hiddenSidebarSections.filter((hidden) => hidden !== section)
      : [...hiddenSidebarSections, section];
    void saveProjectSettings();
  }

  function moveSidebarSection(source: SidebarSection, target: SidebarSection, position: 'before' | 'after') {
    if (leaving) return;
    const visible = sidebarOrder.filter((section) => !hiddenSidebarSections.includes(section));
    if (!visible.includes(source)) return;
    const next = visible.filter((section) => section !== source);
    const index = next.indexOf(target);
    if (index < 0) return;
    next.splice(index + (position === 'after' ? 1 : 0), 0, source);
    if (next.every((section, index) => section === visible[index])) return;

    // Keep hidden sections in their slots so they return to the same place when shown.
    let visibleIndex = 0;
    const order = sidebarOrder.map((section) => hiddenSidebarSections.includes(section) ? section : next[visibleIndex++]);
    if (order.every((section, index) => section === sidebarSections[index])) delete workspaceOrder[sidebarOrderKey];
    else workspaceOrder[sidebarOrderKey] = order;
    saveItemChange();
  }

  function showSidebarMenu(event: (MouseEvent | KeyboardEvent) & { currentTarget: HTMLElement },
    section?: SidebarSection, actions: SectionAction[] = []) {
    if (event.defaultPrevented || (event.target instanceof Element && event.target.closest('input, textarea, [contenteditable="true"]'))) return;
    if (event instanceof KeyboardEvent && (event.isComposing ||
        (event.key !== 'ContextMenu' && !(event.shiftKey && event.key === 'F10')))) return;
    event.preventDefault();
    if (leaving) return;
    const trigger = event.currentTarget instanceof HTMLButtonElement ? event.currentTarget : sidebarToggle;
    const rect = trigger.getBoundingClientRect();
    const atPointer = event instanceof MouseEvent && (event.clientX !== 0 || event.clientY !== 0);
    sidebarMenu = { section, actions, trigger, x: atPointer ? event.clientX : rect.left, y: atPointer ? event.clientY : rect.bottom };
  }

  function dismissSidebarMenu(restoreFocus: boolean) {
    const trigger = sidebarMenu?.trigger;
    sidebarMenu = undefined;
    if (restoreFocus) trigger?.focus({ preventScroll: true });
  }

  function chooseSidebarAction(value: SidebarMenuAction) {
    if (!sidebarMenu || leaving) return;
    const { section, actions } = sidebarMenu;
    const hidingFromHeading = value === 'hide' && section !== undefined;
    dismissSidebarMenu(!hidingFromHeading);
    if (hidingFromHeading) {
      setSidebarSectionVisible(section, false);
      sidebarToggle.focus({ preventScroll: true });
    } else if (value === 'sort') {
      if (section && section !== 'trash' && section !== 'ideas') sortContainer(section);
    } else if (value === 'move-sidebar') {
      endSidebarDrag();
      sidebarOnRight = !sidebarOnRight;
      void saveProjectSettings();
    } else if (value === 'reset-order') {
      if (workspaceOrder[sidebarOrderKey]) {
        delete workspaceOrder[sidebarOrderKey];
        saveItemChange();
      }
    } else if (value === 'item' || value === 'group') {
      actions.find((action) => action.value === value)?.run();
    } else if (value !== 'hide') {
      setSidebarSectionVisible(value, hiddenSidebarSections.includes(value));
    }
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

  function placeCopy(section: SectionKind, parentID: string, original: TreeRow, copy: TreeRow) {
    const key = containerKey(section, parentID);
    if (!workspaceOrder[key]) return;
    const copyKey = rowKey(copy);
    const order = treeRows(section, parentID).map(rowKey).filter((entry) => entry !== copyKey);
    order.splice(order.indexOf(rowKey(original)) + 1, 0, copyKey);
    writeVisibleOrder(key, order);
  }

  function copyFolderOrder(section: SectionKind, originalID: string, copyID: string, rows: TreeRow[]) {
    if (workspaceOrder[containerKey(section, originalID)]) {
      workspaceOrder[containerKey(section, copyID)] = rows.map(rowKey);
    }
  }

  function copyText(text: Text, title = text.title): Text {
    return { id: newItemID(), title, kind: text.kind, html: text.html };
  }

  async function duplicateText(id: string, collectionID: string) {
    const text = textsByID.get(id);
    if (!text || text.trashed) return;

    commitTitleEdit();
    const copy = copyText(text, m.copy_title({ title: text.title }));
    texts.push(copy);
    if (collectionID) writeMembers('text', collectionID, [...readMembers('text', collectionID), copy.id]);
    placeCopy('text', collectionID, { id, folder: false }, { id: copy.id, folder: false });
    textsExpanded = true;
    selectText(copy.id, collectionID);
    saveItemChange();
    await tick();
    textEditor?.focusText();
  }

  async function duplicateCollection(id: string) {
    const collection = collectionsByID.get(id);
    if (!collection || collection.trashed) return;

    commitTitleEdit();
    const parentID = textTree.parentByFolder.get(id) ?? '';
    const copy: Collection & { textIds: string[] } = {
      id: newItemID(), title: m.copy_title({ title: collection.title }), kind: collection.kind, textIds: [],
      parentId: parentID || undefined, ...imageReferencesOf(collection),
    };
    const foldersToCopy = [{ originalID: id, copy }];
    const copiedTexts: Text[] = [];
    for (const { originalID, copy: folder } of foldersToCopy) {
      const rows = treeRows('text', originalID).map((row) => {
        if (row.folder) {
          const child = collectionsByID.get(row.id)!;
          const id = newItemID();
          foldersToCopy.push({
            originalID: child.id, copy: { id, title: child.title, kind: child.kind, textIds: [], parentId: folder.id, ...imageReferencesOf(child) },
          });
          return { id, folder: true };
        }
        const text = copyText(textsByID.get(row.id)!);
        copiedTexts.push(text);
        folder.textIds.push(text.id);
        return { id: text.id, folder: false };
      });
      copyFolderOrder('text', originalID, folder.id, rows);
    }
    texts.push(...copiedTexts);
    collections.push(...foldersToCopy.map(({ copy }) => copy));
    placeCopy('text', parentID, { id, folder: true }, { id: copy.id, folder: true });
    textsExpanded = true;
    selectCollection(copy.id);
    expandedCollections.add(copy.id);
    saveItemChange();
    await tick();
  }

  function showTextMenu(event: TrashMenuEvent, id: string, collectionID: string) {
    projectTrash.showMenu(event, { kind: 'text', id }, {
      onRename: () => {
        const text = textsByID.get(id);
        if (!text) return;
        setSidebarSectionVisible('text', true);
        sidebarCollapsed = false;
        textsExpanded = true;
        expandFolderPath('text', collectionID);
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
      onRename: () => {
        setSidebarSectionVisible('text', true);
        sidebarCollapsed = false;
        textsExpanded = true;
        expandFolderPath('text', textTree.parentByFolder.get(collection.id) ?? '');
        startTitleEdit(collection, `collection-row-${collection.id}`);
      },
      onDuplicate: () => duplicateCollection(collection.id),
      extraActions: [
        { value: 'add-work', label: m.create_work(), icon: FilePlus, opensDialog: true, run: () => showAddText(collection) },
        { value: 'add-collection', label: m.create_collection(), icon: FolderPlus, opensDialog: true,
          run: () => showAddCollection(collection.id) },
        sortGroupAction('text', collection.id),
      ],
    });
  }

  function groupedItemRowID(kind: GroupedItemKind, id: string, groupID = '') {
    return groupID ? `${kind}-row-${groupID}-${id}` : `${kind}-row-${id}`;
  }

  function copyCharacter(character: Character, name = character.name): Character {
    return { ...character, id: newItemID(), name, trashed: false, canvasPosition: undefined, connections: undefined };
  }

  async function duplicateCharacter(id: string, groupID: string) {
    const character = charactersByID.get(id);
    if (!character || character.trashed) return;

    const copy = copyCharacter(character, m.copy_title({ title: character.name }));
    characters.push(copy);
    if (groupID) writeMembers('character', groupID, [...readMembers('character', groupID), copy.id]);
    placeCopy('character', groupID, { id, folder: false }, { id: copy.id, folder: false });
    saveItemChange();
    await tick();
    document.getElementById(groupedItemRowID('character', copy.id, groupID))?.focus({ preventScroll: true });
  }

  async function duplicateCharacterGroup(id: string) {
    const group = characterTree.foldersByID.get(id);
    if (!group || group.trashed) return;

    const members = treeRows('character', id).map((row) => copyCharacter(charactersByID.get(row.id)!));
    const copy = {
      ...group, id: newItemID(), title: m.copy_title({ title: group.title }), characterIds: members.map(({ id }) => id), trashed: false,
    };
    characters.push(...members);
    characterGroups.push(copy);
    copyFolderOrder('character', id, copy.id, members.map(({ id }) => ({ id, folder: false })));
    placeCopy('character', '', { id, folder: true }, { id: copy.id, folder: true });
    expandedCharacterGroups.add(copy.id);
    saveItemChange();
    await tick();
    document.getElementById(`character-group-row-${copy.id}`)?.focus({ preventScroll: true });
  }

  function showCharacterGroupMenu(event: TrashMenuEvent, group: CharacterGroup) {
    projectTrash.showMenu(event, { kind: 'character-group', id: group.id }, {
      onRename: () => startTitleEdit(group, `character-group-row-${group.id}`),
      onDuplicate: () => duplicateCharacterGroup(group.id),
      extraActions: [
        { value: 'add-character', label: m.add_character(), icon: UserPlus, opensDialog: true,
          run: () => showAddNamedItem('character', false, group.id) },
        sortGroupAction('character', group.id),
      ],
    });
  }

  async function duplicateTitledItem(kind: TitledKind, id: string, groupID: string) {
    const item = trees[kind].itemsByID.get(id);
    if (!item || item.trashed) return;

    const copy = { ...item, id: newItemID(), title: m.copy_title({ title: item.title }), trashed: false };
    titledSections[kind].items.push(copy);
    if (groupID) writeMembers(kind, groupID, [...readMembers(kind, groupID), copy.id]);
    placeCopy(kind, groupID, { id, folder: false }, { id: copy.id, folder: false });
    saveItemChange();
    await tick();
    document.getElementById(groupedItemRowID(kind, copy.id, groupID))?.focus({ preventScroll: true });
  }

  async function duplicateTitledGroup(kind: TitledKind, id: string, parentID: string) {
    const tree = trees[kind];
    const group = tree.foldersByID.get(id);
    if (!group || group.trashed) return;

    const copy: TitledGroup = {
      ...group, id: newItemID(), title: m.copy_title({ title: group.title }), memberIds: [], parentId: parentID || undefined, trashed: false,
    };
    const groupsToCopy = [{ originalID: id, copy }];
    const copiedItems: TitledItem[] = [];
    for (const { originalID, copy: folder } of groupsToCopy) {
      const rows = (tree.children.get(originalID) ?? []).map((row) => {
        const id = newItemID();
        if (row.folder) {
          const child = tree.foldersByID.get(row.id)!;
          groupsToCopy.push({ originalID: child.id, copy: { ...child, id, memberIds: [], parentId: folder.id, trashed: false } });
        } else {
          copiedItems.push({ ...tree.itemsByID.get(row.id)!, id, trashed: false });
          folder.memberIds.push(id);
        }
        return { id, folder: row.folder };
      });
      copyFolderOrder(kind, originalID, folder.id, rows);
    }
    const section = titledSections[kind];
    section.items.push(...copiedItems);
    section.groups.push(...groupsToCopy.map(({ copy }) => copy));
    placeCopy(kind, parentID, { id, folder: true }, { id: copy.id, folder: true });
    expandedTitledGroups[kind].add(copy.id);
    saveItemChange();
    await tick();
    document.getElementById(`${kind}-group-row-${copy.id}`)?.focus({ preventScroll: true });
  }

  function showGroupedItemMenu(event: TrashMenuEvent, kind: GroupedItemKind, item: Character | TitledItem, groupID: string) {
    projectTrash.showMenu(event, { kind, id: item.id }, {
      onRename: () => startTitleEdit(item, groupedItemRowID(kind, item.id, groupID)),
      onDuplicate: () => kind === 'character'
        ? duplicateCharacter(item.id, groupID)
        : duplicateTitledItem(kind, item.id, groupID),
    });
  }

  function showTitledGroupMenu(event: TrashMenuEvent, kind: TitledKind, group: TitledGroup, parentID: string) {
    const { id } = group;
    const options = titledSectionOptions[kind];
    projectTrash.showMenu(event, { kind: `${kind}-group`, id }, {
      onRename: () => startTitleEdit(group, `${kind}-group-row-${id}`),
      onDuplicate: () => duplicateTitledGroup(kind, id, parentID),
      extraActions: [
        { value: 'add-item', label: options.addItem(), icon: options.addIcon, opensDialog: true,
          run: () => showAddNamedItem(kind, false, id) },
        ...(supportsNestedFolders(kind) ? [
          { value: 'add-subgroup', label: options.addGroup(), icon: options.groupIcon, opensDialog: true,
            run: () => showAddNamedItem(kind, true, id) },
        ] : []),
        sortGroupAction(kind, id),
      ],
    });
  }

  async function addText(event: SubmitEvent) {
    event.preventDefault();
    const title = newTextTitle.trim();
    const kind = newTextKind;
    if (!title || !kind || leaving || newTextCollection?.trashed) return;
    const id = newItemID();
    const collection = newTextCollection;
    texts.push({ id, title, kind, html: '' });
    if (collection) writeMembers('text', collection.id, [...readMembers('text', collection.id), id]);
    recordEdit();
    textsExpanded = true;
    selectText(id, collection?.id);
    addTextDialog.close();
    await tick();
    textEditor?.focusText();
  }

  function showAddCollection(parentID = '') {
    newCollectionParentID = parentID;
    newCollectionTitle = '';
    newCollectionKind = undefined;
    addCollectionDialog.showModal();
  }

  async function addCollection(event: SubmitEvent) {
    event.preventDefault();
    const title = newCollectionTitle.trim();
    const kind = newCollectionKind;
    if (!title || !kind || leaving) return;
    const parent = collectionsByID.get(newCollectionParentID);
    if (newCollectionParentID && (!parent || parent.trashed)) return;
    const id = newItemID();
    collections.push({ id, title, kind, textIds: [], parentId: parent?.id });
    textsExpanded = true;
    selectCollection(id);
    expandedCollections.add(id);
    recordEdit();
    addCollectionDialog.close();
    if (parent) await revealActiveItem();
  }

  function showAddNamedItem(kind: GroupedItemKind, group: boolean, parentID = '', position?: Point) {
    newItemKind = kind;
    creatingGroup = group;
    newItemParentID = parentID;
    newItemTitle = '';
    newCharacterPosition = position;
    addNamedItemDialog.showModal();
  }

  async function addNamedItem(event: SubmitEvent) {
    event.preventDefault();
    const label = newItemTitle.trim();
    if (!label || leaving) return;
    const kind = newItemKind;
    const parent = trees[kind].foldersByID.get(newItemParentID);
    if (newItemParentID && (!parent || parent.trashed)) return;
    const id = newItemID();
    if (kind === 'character') {
      if (creatingGroup) {
        characterGroups.push({ id, title: label, characterIds: [] });
        expandedCharacterGroups.add(id);
      } else {
        characters.push({ id, name: label, canvasPosition: newCharacterPosition });
      }
      charactersExpanded = true;
    } else {
      const section = titledSections[kind];
      if (creatingGroup) {
        section.groups.push({ id, title: label, memberIds: [], parentId: parent?.id });
        expandedTitledGroups[kind].add(id);
      } else {
        section.items.push({ id, title: label });
      }
      section.expanded = true;
    }
    if (parent) {
      if (!creatingGroup) writeMembers(kind, parent.id, [...readMembers(kind, parent.id), id]);
      if (kind === 'character') selectCharacter(id, parent.id);
      else selectTitledItem(kind, creatingGroup ? '' : id, creatingGroup ? id : parent.id);
    }
    recordEdit();
    addNamedItemDialog.close();
    if (parent) await revealActiveItem();
  }

  async function leave(quit: boolean) {
    if (leaving || discardDialog.open || (textExport?.isOpen() && !textExport.close())) return;
    projectSearch.close();
    dismissSidebarMenu(false);
    commitTitleEdit();
    endSidebarDrag();
    itemDrag.finish();
    sectionDrag.finish();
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
  onclickcapture={(event) => { itemDrag.preventDragClick(event); sectionDrag.preventDragClick(event); }}
  onpointermovecapture={(event) => { itemDrag.move(event); sectionDrag.move(event); moveSidebarDrag(event); }}
  onpointerupcapture={(event) => { itemDrag.release(event); sectionDrag.release(event); endSidebarDrag(event); }}
  onpointercancelcapture={(event) => { itemDrag.cancel(event); sectionDrag.cancel(event); endSidebarDrag(event); }}
  onblur={() => { endSidebarDrag(); itemDrag.finish(); sectionDrag.finish(); }} onresize={() => endSidebarDrag()} />

{#snippet entityPicture(item: ItemWithImage, Icon: typeof FileText, readOnly = false)}
  {@const { primaryImageId, imageIds } = imageReferencesOf(item)}
  <EntityImage icon={Icon} title={itemTitle(item)} path={project.project.path}
    primary={primaryImageOf(primaryImageId)}
    images={imageIds.map((id) => ({ id, preview: entityImagePreviews.get(id)?.preview }))} disabled={leaving}
    onUpload={readOnly ? undefined : (uploads, target) => setEntityImages(item, target, uploads)}
    onRemove={readOnly ? undefined : (id, target) => setEntityImages(item, target, [], id)} />
{/snippet}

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
  {@const location = { section: 'text' as const, id: text.id, parentID: collectionID, folder: false }}
  <li>
    {#if titleEdit?.rowID === buttonID}
      {@render sidebarTitleEditor(FileText, m.work_title(), current)}
    {:else}
      <button type="button" class="item-button" class:revealed-row={revealedRowID === buttonID}
        id={buttonID} aria-controls={`text-outline-${rowID}`}
        aria-expanded={expanded} aria-current={current ? 'true' : undefined} aria-keyshortcuts={renameShortcut}
        data-text-id={text.id} data-collection-id={collectionID} title={text.title} disabled={leaving}
        {...itemDrag.row(location, leaving)}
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

{#snippet workRows(rows: TreeRow[], parentID = '')}
  {#each rows as row (rowKey(row))}
    {#if row.folder}
      {@render collectionRow(collectionsByID.get(row.id)!, parentID)}
    {:else}
      {@render textRow(textsByID.get(row.id)!, parentID)}
    {/if}
  {/each}
{/snippet}

{#snippet collectionRow(collection: Collection, parentID: string)}
  {@const buttonID = `collection-row-${collection.id}`}
  {@const expanded = expandedCollections.has(collection.id)}
  {@const current = !trashPreview && !activeText && collection.id === activeCollectionID}
  {@const location = { section: 'text' as const, id: collection.id, parentID, folder: true }}
  <li>
    {#if titleEdit?.rowID === buttonID}
      {@render sidebarTitleEditor(LibraryBig, m.collection_title(), current)}
    {:else}
      <button type="button" class="item-button" class:revealed-row={revealedRowID === buttonID}
        id={buttonID} aria-controls={`collection-members-${collection.id}`}
        aria-expanded={expanded} aria-current={current ? 'true' : undefined} aria-keyshortcuts={renameShortcut}
        data-collection-id={collection.id} title={collection.title} disabled={leaving}
        {...itemDrag.row(location, leaving)}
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
        {@render workRows(treeRows('text', collection.id), collection.id)}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet groupedItemRow(kind: GroupedItemKind, item: Character | TitledItem, groupID = '')}
  {@const { id } = item}
  {@const rowID = groupedItemRowID(kind, id, groupID)}
  {@const title = itemTitle(item)}
  {@const isCharacter = kind === 'character'}
  {@const active = isCharacter ? activeCharacter : titledSelection?.kind === kind ? activeTitledItem : undefined}
  {@const activeGroup = isCharacter ? activeCharacterGroup : activeTitledGroup}
  {@const current = !trashPreview && active?.id === id && (activeGroup?.id ?? '') === groupID}
  {@const Icon = entityItemIcon(kind)}
  <li>
    {#if titleEdit?.rowID === rowID}
      {@render sidebarTitleEditor(Icon, kind === 'character' ? m.character_name() : titledSectionOptions[kind].itemTitle(), current)}
    {:else}
      <button type="button" class="item-button" id={rowID} {title}
        disabled={leaving} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
        aria-current={current ? 'true' : undefined}
        data-grouped-kind={kind} {...{ [`data-${kind}-id`]: id, [`data-${kind}-group-id`]: groupID }}
        class:revealed-row={revealedRowID === rowID}
        {...itemDrag.row({ section: kind, id, parentID: groupID, folder: false }, leaving)}
        onclick={(event) => {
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

{#snippet characterGroupRow(group: CharacterGroup)}
  {@const { id, title } = group}
  {@const expanded = expandedCharacterGroups.has(id)}
  {@const rowID = `character-group-row-${id}`}
  {@const current = !trashPreview && selectedCharacterGroup?.id === id}
  <li>
    {#if titleEdit?.rowID === rowID}
      {@render sidebarTitleEditor(Users, m.character_group_title(), current)}
    {:else}
      <button type="button" class="item-button" id={rowID} {title} disabled={leaving}
        aria-expanded={expanded} aria-controls={`character-group-${id}`} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
        aria-current={current ? 'true' : undefined}
        data-character-group-id={id} class:revealed-row={revealedRowID === rowID}
        {...itemDrag.row({ section: 'character', id, parentID: '', folder: true }, leaving)}
        onblur={clearRevealedRow}
        oncontextmenu={(event) => showCharacterGroupMenu(event, group)}
        onkeydown={(event) => { showCharacterGroupMenu(event, group); navigateItems(event); }}
        onclick={(event) => {
          selectCharacter('', id);
          if (expanded) expandedCharacterGroups.delete(id);
          else expandedCharacterGroups.add(id);
          event.currentTarget.focus({ preventScroll: true });
        }}>
        <Users size={16} aria-hidden="true" />
        <span class="item-name">{title}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
        <ChevronRight class="item-caret" size={14} aria-hidden="true" />
      </button>
    {/if}
    <ul class="item-children" id={`character-group-${id}`} hidden={!expanded}>
      {#if expanded}
        {#each treeRows('character', id) as row (row.id)}
          {@render groupedItemRow('character', charactersByID.get(row.id)!, id)}
        {/each}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet sectionHeader(kind: SectionKind, id: string, expanded: boolean,
  dropHint: string, toggle: () => void, groupButtonIcon?: Snippet, itemButtonIcon?: Snippet)}
  {@const { label, icon: Icon } = sidebarSectionOptions[kind]}
  {@const actions = sectionCreationActions(kind)}
  <div class="texts-header" {...sectionDrag.target(kind, leaving)}>
    <button class="texts-toggle" id={`${id}-heading`} type="button" data-ripple-parent aria-expanded={expanded}
      aria-controls={`${id}-list`} aria-current={kind === 'character' && charactersCanvasOpen && !trashPreview ? 'page' : undefined}
      title={dropHint} aria-haspopup="menu" disabled={leaving}
      {...itemDrag.target({ section: kind, containerID: '' }, leaving)}
      {...sectionDrag.source(kind, leaving)}
      oncontextmenu={(event) => showSidebarMenu(event, kind, actions)}
      onkeydown={(event) => showSidebarMenu(event, kind, actions)} onclick={toggle}>
      <Icon size={16} aria-hidden="true" />
      <span>{label()}</span>
      <GripVertical class="item-grip" size={14} aria-hidden="true" />
    </button>
    <div class="texts-actions">
      {#each actions as action (action.value)}
        {@const buttonIcon = action.value === 'group' ? groupButtonIcon : itemButtonIcon}
        <button class="icon-button" type="button" aria-label={action.label} title={action.label}
          onclick={action.run} disabled={leaving}>
          {#if buttonIcon}
            {@render buttonIcon()}
          {:else}
            <action.icon size={20} aria-hidden="true" />
          {/if}
        </button>
      {/each}
    </div>
  </div>
{/snippet}

{#snippet charactersSection()}
  {@const rows = treeRows('character')}
  {#snippet groupButtonIcon()}
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
      stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="6.5" cy="8" r="3" />
      <path d="M1.5 20v-1.5A3.5 3.5 0 0 1 5 15h3a3.5 3.5 0 0 1 3.5 3.5V20" />
      <path d="M12.5 5.2a3 3 0 1 1 0 5.6M14 15h.5a3 3 0 0 1 3 3V20" />
      <path d="M20 10v6m-3-3h6" />
    </svg>
  {/snippet}
  <section aria-labelledby="characters-heading" hidden={hiddenSidebarSections.includes('character')}>
    {@render sectionHeader('character', 'characters', charactersExpanded,
      m.remove_character_from_group(), toggleCharacters, groupButtonIcon)}
    <nav id="characters-list" aria-labelledby="characters-heading" hidden={!charactersExpanded}>
      <ul class="item-list">
        {#each rows as row (rowKey(row))}
          {#if row.folder}
            {@render characterGroupRow(characterTree.foldersByID.get(row.id)!)}
          {:else}
            {@render groupedItemRow('character', charactersByID.get(row.id)!)}
          {/if}
        {/each}
      </ul>
      {#if !rows.length}
        <p class="empty-sidebar-section">{m.no_characters()}</p>
      {/if}
    </nav>
  </section>
{/snippet}

{#snippet titledGroupRow(kind: TitledKind, group: TitledGroup, parentID: string)}
  {@const GroupIcon = titledSectionOptions[kind].groupIcon}
  {@const expanded = expandedTitledGroups[kind].has(group.id)}
  {@const rowID = `${kind}-group-row-${group.id}`}
  {@const current = !trashPreview && titledSelection?.kind === kind && !activeTitledItem && activeTitledGroup?.id === group.id}
  <li>
    {#if titleEdit?.rowID === rowID}
      {@render sidebarTitleEditor(GroupIcon, titledSectionOptions[kind].groupTitle(), current)}
    {:else}
      <button type="button" class="item-button" id={rowID} title={group.title} disabled={leaving}
        aria-expanded={expanded} aria-controls={`${kind}-group-${group.id}`} aria-haspopup="menu" aria-keyshortcuts={renameShortcut}
        aria-current={current ? 'true' : undefined}
        data-grouped-kind={kind} {...{ [`data-${kind}-group-id`]: group.id }} class:revealed-row={revealedRowID === rowID}
        {...itemDrag.row({ section: kind, id: group.id, parentID, folder: true }, leaving)}
        onblur={clearRevealedRow}
        oncontextmenu={(event) => showTitledGroupMenu(event, kind, group, parentID)}
        onkeydown={(event) => { showTitledGroupMenu(event, kind, group, parentID); navigateItems(event); }}
        onclick={(event) => {
          selectTitledItem(kind, '', group.id);
          if (expanded) expandedTitledGroups[kind].delete(group.id);
          else expandedTitledGroups[kind].add(group.id);
          event.currentTarget.focus({ preventScroll: true });
        }}>
        <GroupIcon size={16} aria-hidden="true" />
        <span class="item-name">{group.title}</span>
        <GripVertical class="item-grip" size={14} aria-hidden="true" />
        <ChevronRight class="item-caret" size={14} aria-hidden="true" />
      </button>
    {/if}
    <ul class="item-children" id={`${kind}-group-${group.id}`} hidden={!expanded}>
      {#if expanded}
        {@render titledRows(kind, treeRows(kind, group.id), group.id)}
      {/if}
    </ul>
  </li>
{/snippet}

{#snippet titledRows(kind: TitledKind, rows: TreeRow[], parentID = '')}
  {#each rows as row (rowKey(row))}
    {#if row.folder}
      {@render titledGroupRow(kind, trees[kind].foldersByID.get(row.id)!, parentID)}
    {:else}
      {@render groupedItemRow(kind, trees[kind].itemsByID.get(row.id)!, parentID)}
    {/if}
  {/each}
{/snippet}

{#snippet titledSidebarSection(kind: TitledKind)}
  {@const section = titledSections[kind]}
  {@const options = titledSectionOptions[kind]}
  {@const { id, itemIcon: ItemIcon } = options}
  {@const rows = treeRows(kind)}
  {#snippet groupButtonIcon()}
    {@render addEntityIcon(ItemIcon, `${id}-group-icon-mask`)}
  {/snippet}
  {#snippet itemButtonIcon()}
    {@render addEntityIcon(ItemIcon)}
  {/snippet}
  <section aria-labelledby={`${id}-heading`} hidden={hiddenSidebarSections.includes(kind)}>
    {@render sectionHeader(kind, id, section.expanded,
      options.rootDropHint(), () => { section.expanded = !section.expanded; },
      groupButtonIcon, kind === 'cultural-phenomenon' ? itemButtonIcon : undefined)}
    <nav id={`${id}-list`} aria-labelledby={`${id}-heading`} hidden={!section.expanded}>
      <ul class="item-list">
        {@render titledRows(kind, rows)}
      </ul>
      {#if !rows.length}
        <p class="empty-sidebar-section">{options.emptyMessage()}</p>
      {/if}
    </nav>
  </section>
{/snippet}

{#snippet addEntityIcon(Icon: typeof FileText, maskID?: string)}
  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    {#if maskID}
      <mask id={maskID}>
        <rect width="24" height="24" fill="white" stroke="none" />
        <Icon y={7} size={16} color="black" fill="black" strokeWidth={4.5} absoluteStrokeWidth overflow="visible" />
      </mask>
      <g mask={`url(#${maskID})`}>
        <Icon x={5} size={16} strokeWidth={1.75} absoluteStrokeWidth />
      </g>
    {/if}
    <Icon y={maskID ? 7 : 4} size={16} strokeWidth={1.75} absoluteStrokeWidth />
    <path d="M20 15v6m-3-3h6" />
  </svg>
{/snippet}

{#snippet sidebar(trashSection: Snippet)}
  <aside class="sidebar" id="project-sidebar" aria-label={m.project()} hidden={focusMode} oncontextmenu={showSidebarMenu}>
    {#if !sidebarCollapsed}
      <button class="back" type="button" aria-label={m.back_from_project({ title: project.project.title })} title={project.project.path}
        onclick={() => leave(false)} disabled={leaving}>
        <ArrowLeft size={18} aria-hidden="true" />
        <span class="project-name">{project.project.title}</span>
      </button>
    {/if}

    <div class="sidebar-texts" id="project-texts" data-item-scroll hidden={sidebarCollapsed}>
      {#each sidebarOrder as section (section)}
        {#if section === 'text'}
          <section aria-labelledby="texts-heading" hidden={hiddenSidebarSections.includes('text')}>
            {@render sectionHeader('text', 'texts', textsExpanded,
              m.move_work_to_root(), () => { textsExpanded = !textsExpanded; })}
            <nav id="texts-list" aria-labelledby="texts-heading" hidden={!textsExpanded}>
              <ul class="item-list">
                {@render workRows(visibleRootOrder)}
              </ul>
              {#if !visibleRootOrder.length}
                <p class="empty-sidebar-section">{m.no_works()}</p>
              {/if}
            </nav>
          </section>
        {:else if section === 'character'}
          {@render charactersSection()}
        {:else if section === 'ideas'}
          <section aria-labelledby="ideas-heading" hidden={hiddenSidebarSections.includes('ideas')}>
            <div class="texts-header" {...sectionDrag.target('ideas', leaving)}>
              <button type="button" id="ideas-heading" class="texts-toggle ideas-link" data-ripple-parent
                aria-current={ideasOpen && !trashPreview ? 'page' : undefined} disabled={leaving} onclick={openIdeas}
                {...sectionDrag.source('ideas', leaving)}
                oncontextmenu={(event) => showSidebarMenu(event, 'ideas')} onkeydown={(event) => showSidebarMenu(event, 'ideas')}>
                <Lightbulb size={16} aria-hidden="true" /><span>{m.ideas()}</span>
                <GripVertical class="item-grip" size={14} aria-hidden="true" />
              </button>
            </div>
          </section>
        {:else if section === 'trash'}
          {@render trashSection()}
        {:else}
          {@render titledSidebarSection(section)}
        {/if}
      {/each}
    </div>

    <div class="sidebar-footer">
      {#if !sidebarCollapsed}
        <button class="icon-button" type="button" aria-label={m.project_search()}
          title={`${m.project_search()} (Ctrl+O)`} aria-keyshortcuts="Control+O Meta+O" aria-haspopup="dialog"
          disabled={leaving} onclick={openProjectSearch}>
          <Search size={18} aria-hidden="true" />
        </button>
        <button class="timer-button icon-button" type="button" bind:this={timerButton} aria-label={m.writing_timer()}
          title={m.writing_timer()} aria-haspopup="dialog" disabled={leaving} onclick={() => projectTimer.open()}>
          <Clock size={18} aria-hidden="true" />
        </button>
      {/if}
      <button class="sidebar-toggle icon-button" type="button" bind:this={sidebarToggle} aria-label={sidebarToggleLabel}
        title={`${sidebarToggleLabel} (${sidebarShortcut})`} aria-keyshortcuts={sidebarShortcut} aria-controls="project-texts"
        aria-expanded={!sidebarCollapsed} aria-haspopup="menu" onkeydown={showSidebarMenu} onclick={toggleSidebar}>
        <SidebarToggleIcon size={18} aria-hidden="true" />
      </button>
    </div>
  </aside>
{/snippet}

<div class="workspace" class:sidebar-on-right={sidebarOnRight} class:sidebar-collapsed={sidebarCollapsed}
  class:resizing={sidebarDrag !== undefined} class:focus-mode={focusMode}
  bind:clientWidth={workspaceWidth} style:--sidebar-width={`${visibleSidebarWidth}px`}>
  <ProjectTimer projectPath={project.project.path} bind:this={projectTimer} onRestoreFocus={() => {
    if (focusMode) textEditor?.focusText();
    else (timerButton ?? sidebarToggle).focus({ preventScroll: true });
  }} />

  <ProjectTrash sources={trashSources} activeItem={trashSelection} sectionIcon={sidebarSectionOptions.trash.icon}
    {sidebarCollapsed} {sectionDrag} hidden={hiddenSidebarSections.includes('trash')}
    disabled={leaving} onOpen={openTrashItem} onChange={saveItemChange} onRestore={openAndRevealItem}
    onSectionMenu={(event) => showSidebarMenu(event, 'trash')}
    onFocusSidebar={() => {
      const worksHeading = !sidebarCollapsed && !hiddenSidebarSections.includes('text') ? document.getElementById('texts-heading') : null;
      (worksHeading ?? sidebarToggle).focus({ preventScroll: true });
    }}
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
      {:else if trashPreview.ideaNote}
        <div class="idea-preview">{trashPreview.ideaNote.text}</div>
      {:else if trashPreview.entity}
        {@const { kind, item } = trashPreview.entity}
        {#key `${kind}:${item.id}`}
          {#snippet formImage()}{@render entityPicture(item, entityItemIcon(kind), true)}{/snippet}
          <EntityDetails entity={item} readOnly disabled={leaving} hiddenSections={hiddenFormSections[kind] ?? undefined}
            hiddenFields={hiddenFormFields[kind] ?? undefined}
            owner={kind === 'artifact' && 'title' in item ? artifactOwnerField(item) : undefined}
            image={imageIDsOf(item).length ? formImage : undefined} hasPrimary={!!imageReferencesOf(item).primaryImageId}
            onVisibilityChange={(scope, hidden) => changeFormVisibility(kind, scope, hidden)} />
        {/key}
      {:else if trashPreview.list}
        {@const { items, emptyLabel, item, icon } = trashPreview.list}
        <div class="trash-preview-list item-image-container">
          <div class="trash-preview-body" class:item-with-image={!!imageReferencesOf(item).primaryImageId}>
            <div>
              {#if items.length}
                <ul>
                  {#each items as title}<li>{title}</li>{/each}
                </ul>
              {:else}
                <p>{emptyLabel}</p>
              {/if}
            </div>
            {#if imageIDsOf(item).length}{@render entityPicture(item, icon, true)}{/if}
          </div>
        </div>
      {/if}
    </main>
  {/if}

  {#if ideasOpen}
    <main class="writing-area" class:preview-hidden={!!trashPreview} inert={!!trashPreview} aria-labelledby="ideas-title">
      <ProjectIdeas bind:this={projectIdeas} notes={activeIdeaNotes} disabled={leaving || !!trashPreview}
        onCreate={createIdeaNote} onEdit={editIdeaNote} onMove={moveIdeaNotes}
        onDelete={(id) => void projectTrash.confirmDeletion({ kind: 'idea-note', id })}
        onMenu={showIdeaNoteMenu} messages={projectMessages} />
    </main>
  {:else if charactersCanvasOpen}
    <main class="writing-area" class:preview-hidden={!!trashPreview} inert={!!trashPreview} aria-labelledby="characters-title">
      <CharacterCanvas bind:this={characterCanvas} path={project.project.path} disabled={leaving || !!trashPreview} messages={projectMessages}
        characters={characters.filter((character) => !character.trashed).map((character) => ({
          id: character.id, name: character.name, position: character.canvasPosition, connections: character.connections,
          portrait: primaryImageOf(imageReferencesOf(character).primaryImageId),
        }))}
        onCreate={(position) => showAddNamedItem('character', false, '', position)} onOpen={openCanvasCharacter} onMove={moveCanvasCharacters}
        onConnect={addCharacterConnection} onEditConnection={editCharacterConnection} onDeleteConnection={deleteCharacterConnection} />
    </main>
  {:else if activeItem}
    {@const title = itemTitle(activeItem)}
    {@const detailTitleEdit = titleEdit?.rowID ? undefined : titleEdit}
    <main class="writing-area" class:preview-hidden={!!trashPreview} inert={!!trashPreview}>
      <header class="item-header" hidden={focusMode}>
        {#if parentCollection}
          {@const collection = parentCollection}
          <button type="button" class="parent-collection" onclick={() => selectCollection(collection.id)} disabled={leaving}>
            <ArrowLeft size={16} aria-hidden="true" /> {collection.title}
          </button>
        {/if}
        <div class="item-heading">
          <h1>
            <span class="item-title-field">
              <span class="item-title-measure" aria-hidden="true">{detailTitleEdit?.draft ?? title}</span>
              {#if detailTitleEdit}
                <input class="item-title-input" id="workspace-item-title" type="text" aria-label={activeTitleField} autocomplete="off"
                  enterkeyhint="done" bind:this={titleInput} bind:value={detailTitleEdit.draft} onblur={commitTitleEdit} onkeydown={handleTitleKey} />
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
            title={revealLabel} aria-controls={revealList} onclick={() => revealActiveItem(true)} disabled={leaving}>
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
              onHeadingsChange={(headings) => updateTextHeadings(text.id, headings)} disabled={leaving} {autoPairBrackets} {typewriterSound}
              bind:zoom={() => editorZoom, changeEditorZoom} {focusMode} onFocusMode={toggleFocusMode} />
          {/key}
        </section>
        <div class="focus-hint" role="status">
          {#if showFocusHint}<p>{m.focus_exit_hint({ toggle: 'F12', escape: 'Escape' })}</p>{/if}
        </div>
      {:else if activeCollection}
        {@const collection = activeCollection}
        {#key collection.id}
          {#snippet collectionImage()}{@render entityPicture(collection, LibraryBig)}{/snippet}
          <CollectionView collectionID={collection.id} {itemDrag} image={collectionImage}
            imageHidden={collectionImageHidden} onToggleImage={toggleCollectionImage}
            items={treeRows('text', collection.id).map((row) => ({
              ...row, title: (row.folder ? collectionsByID : textsByID).get(row.id)!.title,
            }))} disabled={leaving}
            onCreateWork={() => showAddText(collection)} onCreateCollection={() => showAddCollection(collection.id)}
            onOpen={({ id, folder }) => folder ? selectCollection(id) : selectText(id, collection.id)}
            onItemMenu={(event, { id, folder }) => folder
              ? showCollectionMenu(event, collectionsByID.get(id)!)
              : showTextMenu(event, id, collection.id)} />
        {/key}
      {:else if activeEntity}
        {@const entityKind = titledSelection?.kind ?? 'character'}
        {@const character = activeCharacter}
        {@const item = character ?? activeTitledItem}
        {@const formKind = item ? entityKind : `${entityKind}-group` as const}
        {#key `${formKind}:${activeEntity.id}`}
          {@const entity = activeEntity}
          {#snippet formImage()}{@render entityPicture(entity, item ? entityItemIcon(entityKind) : entityGroupIcon(entityKind))}{/snippet}
          <EntityDetails {entity} disabled={leaving} hiddenSections={hiddenFormSections[formKind] ?? undefined}
            hiddenFields={hiddenFormFields[formKind] ?? undefined} image={formImage}
            owner={entityKind === 'artifact' && activeTitledItem ? artifactOwnerField(activeTitledItem) : undefined}
            onVisibilityChange={(scope, hidden) => changeFormVisibility(formKind, scope, hidden)}
            onEdit={(field, value) => editEntityField(entity, field, value)}
            onResize={character && ((field, height) => resizeCharacterField(character, field, height))} />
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
        <button class="secondary" type="button" onclick={() => showAddCollection()} disabled={leaving}>
          <LibraryBig size={16} aria-hidden="true" /> {m.create_collection()}
        </button>
      </div>
      {@render projectMessages()}
    </main>
  {/if}
</div>

{#if sidebarMenu}
  {#key sidebarMenu}
    <PopupMenu id={sidebarMenu.section ? 'section-context-menu' : 'sidebar-context-menu'}
      label={sidebarMenu.section ? sidebarSectionOptions[sidebarMenu.section].label() : m.sidebar_sections()}
      items={sidebarMenu.section ? [
        ...sidebarMenu.actions.map((action) => ({ ...action, opensDialog: true })),
        ...(sidebarMenu.section === 'trash' || sidebarMenu.section === 'ideas' ? [] : [
          { value: 'sort' as const, label: m.sort_alphabetically(), icon: ArrowDownAZ, separatorBefore: true },
        ]),
        { value: 'hide', label: m.hide_section(), icon: EyeOff, separatorBefore: true },
      ] : [
        ...sidebarVisibilityActions,
        { value: 'reset-order', label: m.sort_sidebar_sections_default(), icon: ListRestart, separatorBefore: true },
        { value: 'move-sidebar', label: sidebarOnRight ? m.move_sidebar_left() : m.move_sidebar_right(),
          icon: sidebarOnRight ? ArrowLeft : ArrowRight, separatorBefore: true },
      ]}
      origin={sidebarMenu} onChoose={chooseSidebarAction} onDismiss={dismissSidebarMenu} />
  {/key}
{/if}

<TextExport bind:this={textExport} projectPath={project.project.path} />
<ProjectSearch bind:this={projectSearch} onChoose={openSearchResult} />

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
      <button class="primary" type="submit" disabled={!newCollectionTitle.trim() || !newCollectionKind || leaving}>{m.create()}</button>
    </div>
  </form>
</dialog>

<dialog bind:this={addNamedItemDialog} aria-labelledby="named-item-dialog-title"
  aria-describedby={isCultureGroupForm ? 'named-item-dialog-hint' : undefined}>
  <form onsubmit={addNamedItem}>
    <h2 id="named-item-dialog-title" class:with-hint={isCultureGroupForm}>{newItemHeading}</h2>
    {#if isCultureGroupForm}
      <p class="named-item-dialog-hint" id="named-item-dialog-hint">{m.cultural_phenomenon_group_hint()}</p>
    {/if}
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
  #named-item-dialog-title.with-hint { margin-bottom: 6px; }
  .named-item-dialog-hint { margin: 0 0 24px; color: var(--muted); font-size: .875rem; }

  .workspace {
    --sidebar-resizer-width: 10px;
    --sidebar-panel-width: calc(var(--sidebar-width) - var(--sidebar-resizer-width));
    --sidebar-footer-bottom-inset: 10px;
    position: relative;
    display: grid;
    grid-template-areas: "timer timer timer" "sidebar divider content";
    grid-template-columns: var(--sidebar-panel-width) var(--sidebar-resizer-width) minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    height: calc(100dvh - var(--window-titlebar-height));
  }
  .sidebar-on-right {
    grid-template-areas: "timer timer timer" "content divider sidebar";
    grid-template-columns: minmax(0, 1fr) var(--sidebar-resizer-width) var(--sidebar-panel-width);
  }
  .workspace > main { grid-area: content; }
  .preview-hidden { visibility: hidden; }
  .sidebar-collapsed, .focus-mode {
    grid-template-areas: "timer" "content";
    grid-template-columns: minmax(0, 1fr);
  }
  .sidebar-collapsed {
    --collapsed-sidebar-inset: 10px;
    --collapsed-sidebar-clearance: calc(var(--collapsed-sidebar-inset) + var(--control-height) + 10px);
  }
  .sidebar-collapsed:not(.sidebar-on-right, .focus-mode) { --workspace-form-inset-start: var(--collapsed-sidebar-clearance); }
  .sidebar-collapsed.sidebar-on-right:not(.focus-mode) { --workspace-form-inset-end: var(--collapsed-sidebar-clearance); }
  .sidebar {
    grid-area: sidebar;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    background: var(--inset);
  }
  .sidebar[hidden], .item-header[hidden] { display: none; }
  .sidebar-collapsed .sidebar {
    position: absolute;
    grid-area: auto;
    z-index: 2;
    inset-inline-start: var(--collapsed-sidebar-inset);
    inset-block-end: var(--sidebar-footer-bottom-inset);
    background: transparent;
  }
  .sidebar-collapsed.sidebar-on-right .sidebar {
    inset-inline-start: auto;
    inset-inline-end: var(--collapsed-sidebar-inset);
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
  .back, .sidebar-footer button {
    border: 1px solid var(--border);
    color: inherit;
    background: var(--surface);
  }
  .back :global(svg) { flex-shrink: 0; color: var(--accent); }
  :is(.back, .sidebar-footer button):hover:enabled { border-color: var(--border-hover); background: var(--surface-hover); }
  .sidebar-footer {
    display: flex;
    flex: none;
    gap: 8px;
    margin-block: auto var(--sidebar-footer-bottom-inset);
    margin-inline: 16px;
  }
  .sidebar-footer button { color: var(--accent); }
  .sidebar-footer .sidebar-toggle { margin-inline-start: auto; }
  .sidebar-on-right .sidebar-footer { flex-direction: row-reverse; }
  .sidebar-on-right .sidebar-footer .sidebar-toggle { margin-inline: 0 auto; }
  .sidebar-collapsed .sidebar-footer { margin: 0; }
  .sidebar-resizer {
    grid-area: divider;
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
    --heading-inset: 8px;
    --heading-border-width: 2px;
    position: relative;
    isolation: isolate;
    display: flex;
    align-items: center;
    gap: 4px;
    margin-block: 0 8px;
    margin-inline: calc(-8px - var(--heading-inset)) -8px;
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
    padding-inline-start: calc(var(--heading-inset) - var(--heading-border-width));
    border: 0;
    border-inline-start: var(--heading-border-width) solid transparent;
    color: inherit;
    background: transparent;
    text-align: left;
    text-transform: uppercase;
    font-size: .875rem;
    font-weight: 680;
  }
  .sidebar :global(.texts-toggle svg) { flex-shrink: 0; color: var(--accent); }
  .sidebar :global(.texts-toggle span) { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sidebar-texts > :global(section:not([hidden]) ~ section:not([hidden])) { margin-top: 12px; }
  .sidebar :global(.texts-toggle[data-item-draggable]) { cursor: grab; user-select: none; }
  .sidebar :global(.texts-toggle[data-item-dragging]) { opacity: .6; cursor: grabbing; }
  .sidebar :global(.texts-toggle .item-grip) { color: var(--muted); margin-inline-start: auto; touch-action: none; }
  .sidebar :global(.texts-header[data-item-drop='before']) { box-shadow: inset 0 2px var(--accent); }
  .sidebar :global(.texts-header[data-item-drop='after']) { box-shadow: inset 0 -2px var(--accent); }
  .sidebar :global(.texts-header:has(> .texts-toggle[aria-current='page'])) {
    --section-action-hover: color-mix(in srgb, var(--surface-hover), var(--accent) 12%);
    background: var(--surface-hover);
  }
  .ideas-link:hover:enabled { color: var(--accent); background: var(--surface-hover); }
  .sidebar :global(.texts-toggle[aria-current='page']) { color: var(--accent); border-inline-start-color: var(--accent); }
  .empty-sidebar-section { margin: 0 0 0 8px; padding: 6px 10px; color: var(--muted); font-size: .8rem; }
  .sidebar :global(.texts-actions) { display: flex; flex: none; gap: 2px; margin-inline-start: auto; }
  .sidebar :global(.texts-actions button) {
    border: 0;
    color: var(--accent);
    background: transparent;
  }
  .sidebar :global(.texts-actions button:hover:enabled) { background: var(--section-action-hover, var(--surface-hover)); }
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
  .item-button[data-item-draggable] { cursor: grab; user-select: none; }
  .item-button[data-item-dragging] { opacity: .6; cursor: grabbing; }
  .item-button :global(.item-grip) { color: var(--muted); touch-action: none; }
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
  .item-title-button, .item-title-measure, .item-title-input {
    min-height: 36px;
    padding: 4px 8px;
    border: 1px solid transparent;
    letter-spacing: inherit;
  }
  .item-title-measure { display: block; padding-inline-end: 10px; overflow: hidden; white-space: pre; visibility: hidden; }
  .item-title-button, .item-title-input { position: absolute; inset: 0; width: 100%; color: inherit; }
  .item-title-button {
    background: transparent;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: pre;
  }
  .item-title-button:enabled { cursor: text; }
  .item-title-button:hover:enabled { border-color: var(--border-hover); }
  .item-title-field:has(> .item-title-input) { min-width: min(12rem, 100%); }
  .item-title-input {
    height: 100%;
    border-color: var(--border);
    background: var(--inset);
  }
  .item-title-input:focus { border-color: var(--accent); }
  .item-title-input:focus-visible { outline-offset: -2px; }
  .save-status { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .item-header .error { width: 100%; margin: 0; }
  .writing-panel { overflow: auto; }
  #trash-preview-title { overflow-wrap: anywhere; }
  .idea-preview { overflow: auto; padding: 18px clamp(16px, 3vw, 36px); white-space: pre-wrap; overflow-wrap: anywhere; }
  .trash-preview-list { overflow: auto; padding: 18px clamp(16px, 3vw, 36px); }
  .trash-preview-body:not(.item-with-image) { max-width: 56rem; }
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
    .workspace { --sidebar-resizer-width: 0px; }
    .sidebar-resizer { display: none; }
    .back { margin-top: 10px; }
    .sidebar-texts { padding-block: 10px; }
    .sidebar :global(.item-button) { min-height: 32px; }
  }
</style>
