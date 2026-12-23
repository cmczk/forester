package project

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestEmptyProjectAcceptsTextsAndKeepsSharedFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Трилогия.forest")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	const shared = "world/locations.json"
	const locations = `[{"name":"Застава"}]`
	for name, data := range map[string]string{
		manifestName: `{"title":"Трилогия","revision":"original","texts":[],"rootOrder":[]}`,
		shared:       locations,
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	old, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(old.Texts) != 0 {
		t.Fatalf("empty project opened with texts %+v", old.Texts)
	}
	if len(old.Characters) != 0 || len(old.CharacterGroups) != 0 {
		t.Fatalf("legacy project opened with characters or groups: %+v", old)
	}
	if len(old.Locations) != 0 || len(old.LocationGroups) != 0 {
		t.Fatalf("legacy project opened with locations or groups: %+v", old)
	}
	if len(old.CulturalPhenomena) != 0 || len(old.CulturalPhenomenonGroups) != 0 {
		t.Fatalf("legacy project opened with cultural phenomena or groups: %+v", old)
	}
	if len(old.Artifacts) != 0 || len(old.ArtifactGroups) != 0 {
		t.Fatalf("legacy project opened with artifacts or groups: %+v", old)
	}
	if len(old.HistoryEvents) != 0 || len(old.HistoryEventGroups) != 0 {
		t.Fatalf("legacy project opened with events or groups: %+v", old)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(archive.Bytes(), after) {
		t.Fatalf("opening a project changed its archive: %v", err)
	}
	texts := []Text{
		{ID: "outpost", Title: "Застава", Kind: TextKindNovel, HTML: "<h1>Глава первая</h1><p><strong>Текст романа</strong></p>"},
		{ID: "return", Title: "Возвращение", Kind: TextKindNovella, HTML: "<p><em>Текст повести</em></p>", CollectionOnly: true},
		{ID: "road", Title: "Дорога", Kind: TextKindShortStory},
		{ID: "screenplay", Title: "Сценарий", Kind: TextKindScreenplay},
		{ID: "translation", Title: "Перевод", Kind: TextKindTranslation},
	}
	collections := []Collection{
		{ID: "stories", Title: "Мир", Kind: CollectionKindCompilation, TextIDs: []string{"road", "outpost"}},
		{ID: "cycle", Title: "Застава", Kind: CollectionKindCycle, TextIDs: []string{"outpost", "return"}},
	}
	order := []RootItem{
		{ID: "outpost"}, {ID: "road"}, {ID: "screenplay"}, {ID: "translation"},
		{ID: "stories", Collection: true}, {ID: "cycle", Collection: true},
	}
	characters := []Character{
		{
			ID: "anna", Name: "Анна", ShortDescription: "Анна хранит ключи от городских ворот.",
			Description:            strings.Repeat("Она выросла в портовом городе.\n", 1500),
			ApparentAge:            "На вид около сорока.",
			HeightAndBuild:         "Невысокая, широкоплечая.",
			FaceAndEyes:            "Угловатое лицо, серые глаза.",
			Hair:                   "Короткие тёмные волосы с сединой у висков.",
			DistinguishingFeatures: "Тонкий шрам над левой бровью.",
			ClothingAndAccessories: "Потёртая кожаная куртка.\nЧасы на правой руке.",
			PostureAndGait:         "Держится прямо, ходит быстрым мелким шагом.",
			Goal:                   "Найти корабль до рассвета.",
			Desire:                 "Уехать из города и начать новую жизнь.",
			Flaw:                   "Она скрывает свои планы даже от близких.",
			Need:                   "Научиться доверять другим.\nИ просить помощи.",
			InternalConflict:       "Анна хочет уехать.\nНо она боится оставить город.",
			ExternalConflict:       "Стража требует ключи.",
			RelationshipConflict:   "Брат просит её остаться.",
			EnvironmentalConflict:  "Шторм перекрыл выход из гавани.",
			FieldHeights:           map[string]int{"description": 280, "clothingAndAccessories": 160},
		},
		{ID: "mark", Name: "Марк", Trashed: true, FieldHeights: map[string]int{"description": 360}},
	}
	groups := []CharacterGroup{
		{
			ID: "friends", Title: "Друзья", CharacterIDs: []string{"anna", "mark"},
			ShortDescription: "Друзья детства.",
			Description:      "Анна и Марк выросли в одном квартале.\nОни до сих пор встречаются у гавани.",
		},
		{ID: "family", Title: "Семья", CharacterIDs: []string{"anna", "mark"}, Trashed: true},
		{ID: "neighbors", Title: "Соседи", CharacterIDs: []string{}},
	}
	worldLocations := []Location{
		{
			ID: "gate", Title: "Городские ворота",
			ShortDescription: "Вход в старый город.",
			Description:      "По обе стороны ворот стоят башни.\nНа закате стража поднимает мост.",
		},
		{ID: "harbor", Title: "Гавань", Trashed: true},
		{ID: "cave", Title: "Пещера"},
	}
	locationGroups := []LocationGroup{
		{
			ID: "city", Title: "Город", LocationIDs: []string{"gate", "harbor"}, ParentID: "island",
			ShortDescription: "Портовый город.",
			Description:      "Старый город окружён стеной.\nЗа стеной начинается гавань.",
		},
		{ID: "route", Title: "Маршрут", LocationIDs: []string{"gate"}, Trashed: true},
		{ID: "island", Title: "Остров", LocationIDs: []string{"cave"}, ParentID: "archipelago"},
		{ID: "archipelago", Title: "Архипелаг", LocationIDs: []string{}},
	}
	artifacts := []Artifact{
		{
			ID: "key", Title: "Ключ",
			ShortDescription: "Запасной ключ от городских ворот.",
			Description:      "Ключ выковал городской кузнец.\nНа бородке видна метка мастера.",
			Owner:            &ArtifactOwner{Kind: ArtifactOwnerCharacter, ID: "anna"},
		},
		{ID: "ring", Title: "Кольцо", Owner: &ArtifactOwner{Kind: ArtifactOwnerCharacterGroup, ID: "friends"}, Trashed: true},
		{ID: "coin", Title: "Монета"},
	}
	artifactGroups := []ArtifactGroup{
		{
			ID: "treasury", Title: "Сокровищница", ArtifactIDs: []string{"key", "ring"},
			ShortDescription: "Реликвии городского совета.",
			Description:      "Каждая реликвия имеет свою историю.\nИх хранят под охраной.",
		},
		{ID: "heirlooms", Title: "Реликвии", ArtifactIDs: []string{"key"}, Trashed: true},
		{ID: "museum", Title: "Музей", ArtifactIDs: []string{}},
	}
	events := []HistoryEvent{
		{
			ID: "founding", Title: "Основание города",
			ShortDescription: "Первые поселенцы высадились на острове.",
			Description:      "Поселенцы построили пристань.\nК зиме вокруг неё выросли первые дома.",
		},
		{ID: "flood", Title: "Наводнение", Trashed: true},
	}
	eventGroups := []HistoryEventGroup{
		{
			ID: "cityhistory", Title: "История города", EventIDs: []string{"founding", "flood"},
			ShortDescription: "Вехи истории порта.",
			Description:      "Летопись начинается с высадки поселенцев.\nПоследняя запись рассказывает о наводнении.",
		},
		{ID: "firstcentury", Title: "Первый век", EventIDs: []string{"founding"}, Trashed: true},
		{ID: "secondcentury", Title: "Второй век", EventIDs: []string{}},
	}
	revision, err := Save(path, old.Revision, texts, collections, order, characters, groups,
		worldLocations, locationGroups, artifacts, artifactGroups, events, eventGroups)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.Texts, texts) || !reflect.DeepEqual(reopened.Collections, collections) ||
		!reflect.DeepEqual(reopened.Characters, characters) || !reflect.DeepEqual(reopened.CharacterGroups, groups) ||
		!reflect.DeepEqual(reopened.Locations, worldLocations) || !reflect.DeepEqual(reopened.LocationGroups, locationGroups) ||
		!reflect.DeepEqual(reopened.Artifacts, artifacts) || !reflect.DeepEqual(reopened.ArtifactGroups, artifactGroups) ||
		!reflect.DeepEqual(reopened.HistoryEvents, events) || !reflect.DeepEqual(reopened.HistoryEventGroups, eventGroups) ||
		reopened.Project.Title != old.Project.Title || reopened.Revision != revision {
		t.Fatalf("unexpected project after reopening: %+v", reopened)
	}

	artifacts[0].Owner = nil
	if _, err := Save(path, reopened.Revision, texts, collections, order, characters, groups,
		worldLocations, locationGroups, artifacts, artifactGroups, events, eventGroups); err != nil {
		t.Fatal(err)
	}
	reopened, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.Artifacts, artifacts) {
		t.Fatalf("unexpected artifacts after clearing owner: %+v", reopened.Artifacts)
	}

	updated, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer updated.Close()
	entry, err := updated.Open(shared)
	if err != nil {
		t.Fatal(err)
	}
	defer entry.Close()
	if data, err := io.ReadAll(entry); err != nil || string(data) != locations {
		t.Fatalf("shared file changed: %q, %v", data, err)
	}
}

func TestSaveRejectsInvalidLocationGroupHierarchy(t *testing.T) {
	tests := []struct {
		name   string
		parent string
	}{
		{name: "missing parent", parent: "missing"},
		{name: "self reference", parent: "island"},
		{name: "cycle through a trashed group", parent: "city"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document, err := Create("Мир", t.TempDir(), false)
			if err != nil {
				t.Fatal(err)
			}
			groups := []LocationGroup{
				{ID: "island", Title: "Остров", ParentID: tt.parent},
				{ID: "city", Title: "Город", ParentID: "district", Trashed: true},
				{ID: "district", Title: "Район", ParentID: "island"},
			}
			_, err = Save(document.Project.Path, document.Revision, nil, nil, []RootItem{}, nil, nil, nil, groups, nil, nil, nil, nil)
			if err == nil {
				t.Fatal("saved an invalid location group hierarchy")
			}
			reopened, err := Open(document.Project.Path)
			if err != nil {
				t.Fatal(err)
			}
			if reopened.Revision != document.Revision || len(reopened.LocationGroups) != 0 {
				t.Fatalf("rejected save changed the project: %+v", reopened)
			}
		})
	}
}

func TestSaveAndOpenNestedCollections(t *testing.T) {
	document, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	texts := []Text{
		{ID: "story", Title: "Рассказ", Kind: TextKindShortStory, CollectionOnly: true},
	}
	collections := []Collection{
		{ID: "cycle", Title: "Цикл", Kind: CollectionKindCycle, TextIDs: []string{}},
		{ID: "volume", Title: "Том", Kind: CollectionKindCompilation, TextIDs: []string{}, ParentID: "cycle"},
		{ID: "stories", Title: "Сборник", Kind: CollectionKindCompilation, TextIDs: []string{"story"}, ParentID: "volume"},
	}
	for _, step := range []struct {
		name        string
		rootID      string
		parentTrash bool
	}{
		{name: "nested", rootID: "cycle"},
		{name: "parent in trash", rootID: "volume", parentTrash: true},
		{name: "parent restored", rootID: "cycle"},
	} {
		t.Run(step.name, func(t *testing.T) {
			collections[0].Trashed = step.parentTrash
			order := []RootItem{{ID: step.rootID, Collection: true}}
			revision, err := Save(document.Project.Path, document.Revision, texts, collections, order,
				nil, nil, nil, nil, nil, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(document.Project.Path)
			if err != nil {
				t.Fatal(err)
			}
			if reopened.Revision != revision || !reflect.DeepEqual(reopened.RootOrder, order) ||
				!reflect.DeepEqual(reopened.Collections, collections) || !reflect.DeepEqual(reopened.Texts, texts) {
				t.Fatalf("unexpected project after reopening: %+v", reopened)
			}
			document = reopened
		})
	}
}

func TestSaveRejectsInvalidCollectionHierarchy(t *testing.T) {
	document, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		parent string
		order  []RootItem
	}{
		{name: "missing parent", parent: "missing", order: []RootItem{}},
		{name: "self reference", parent: "cycle", order: []RootItem{}},
		{name: "cycle through a trashed collection", parent: "volume", order: []RootItem{{ID: "cycle", Collection: true}}},
		{name: "nested collection listed at the root", order: []RootItem{{ID: "cycle", Collection: true}, {ID: "stories", Collection: true}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			collections := []Collection{
				{ID: "cycle", Title: "Цикл", Kind: CollectionKindCycle, ParentID: tt.parent},
				{ID: "volume", Title: "Том", Kind: CollectionKindCompilation, ParentID: "cycle", Trashed: true},
				{ID: "stories", Title: "Сборник", Kind: CollectionKindCompilation, ParentID: "cycle"},
			}
			_, err := Save(document.Project.Path, document.Revision, nil, collections, tt.order,
				nil, nil, nil, nil, nil, nil, nil, nil)
			if err == nil {
				t.Fatal("saved an invalid collection hierarchy")
			}
			reopened, err := Open(document.Project.Path)
			if err != nil {
				t.Fatal(err)
			}
			if reopened.Revision != document.Revision || len(reopened.Collections) != 0 {
				t.Fatalf("rejected save changed the project: %+v", reopened)
			}
		})
	}
}

func TestSaveAndOpenMixedRootOrder(t *testing.T) {
	document, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	path := document.Project.Path
	texts := []Text{
		{ID: "road", Title: "Дорога", Kind: TextKindShortStory},
		{ID: "hidden", Title: "Глава", Kind: TextKindNovella, CollectionOnly: true},
		{ID: "cycle", Title: "Рассказ", Kind: TextKindShortStory},
	}
	collections := []Collection{{ID: "cycle", Title: "Цикл", Kind: CollectionKindCycle, TextIDs: []string{"hidden"}}}
	mixed := []RootItem{{ID: "cycle"}, {ID: "cycle", Collection: true}, {ID: "road"}}
	orderByFolder := map[string][]string{
		"text/":      {"item:cycle", "folder:cycle", "item:road"},
		"text/cycle": {"item:hidden"},
	}
	revision, err := Save(path, document.Revision, texts, collections, mixed, nil, nil, nil, nil, nil, nil, nil, nil, SaveOptions{WorkspaceOrder: orderByFolder})
	if err != nil {
		t.Fatal(err)
	}
	for name, order := range map[string][]RootItem{
		"absent":    nil,
		"missing":   mixed[:2],
		"duplicate": {mixed[0], mixed[1], mixed[0]},
		"nested":    {mixed[0], mixed[1], {ID: "hidden"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Save(path, revision, texts, collections, order, nil, nil, nil, nil, nil, nil, nil, nil); err == nil {
				t.Fatal("saved invalid root order")
			}
		})
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.RootOrder, mixed) || reopened.Revision != revision {
		t.Fatalf("root order = %+v, want %+v", reopened.RootOrder, mixed)
	}
	if !reflect.DeepEqual(reopened.WorkspaceOrder, orderByFolder) {
		t.Fatalf("workspace order = %+v, want %+v", reopened.WorkspaceOrder, orderByFolder)
	}
}

func TestSaveRejectsInvalidCollectionLinks(t *testing.T) {
	project, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	texts := []Text{{ID: "story", Title: "Рассказ", Kind: TextKindShortStory, CollectionOnly: true}}
	for name, ids := range map[string][]string{
		"missing":   {"story", "unknown"},
		"duplicate": {"story", "story"},
		"orphaned":  {},
	} {
		t.Run(name, func(t *testing.T) {
			collections := []Collection{{ID: "cycle", Title: "Цикл", Kind: CollectionKindCycle, TextIDs: ids}}
			if _, err := Save(project.Project.Path, project.Revision, texts, collections, []RootItem{{ID: "cycle", Collection: true}}, nil, nil, nil, nil, nil, nil, nil, nil); err == nil {
				t.Fatal("saved invalid collection links")
			}
		})
	}
	reopened, err := Open(project.Project.Path)
	if err != nil || len(reopened.Texts) != 0 || len(reopened.Collections) != 0 || reopened.Revision != project.Revision {
		t.Fatalf("rejected save changed the archive: %+v, %v", reopened, err)
	}
}

func TestSaveRejectsInvalidCharacterGroupLinks(t *testing.T) {
	document, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	path := document.Project.Path
	characters := []Character{{ID: "anna", Name: "Анна"}}
	for name, ids := range map[string][]string{
		"missing":   {"anna", "unknown"},
		"duplicate": {"anna", "anna"},
	} {
		t.Run(name, func(t *testing.T) {
			groups := []CharacterGroup{{ID: "friends", Title: "Друзья", CharacterIDs: ids}}
			if _, err := Save(path, document.Revision, nil, nil, document.RootOrder, characters, groups, nil, nil, nil, nil, nil, nil); err == nil {
				t.Fatal("saved invalid character group links")
			}
		})
	}
	reopened, err := Open(path)
	if err != nil || len(reopened.Characters) != 0 || len(reopened.CharacterGroups) != 0 || reopened.Revision != document.Revision {
		t.Fatalf("rejected save changed the archive: %+v, %v", reopened, err)
	}
}

func TestSaveAndValidateCharacterConnections(t *testing.T) {
	document, err := Create("Connections", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	connection := CharacterConnection{
		TargetID: "boris", FromSide: CharacterConnectionTop, ToSide: CharacterConnectionLeft,
		Text: "Former colleagues", Color: IdeaNoteColorTeal, Width: 340, Height: 210,
	}
	characters := []Character{{ID: "anna", Name: "Anna", Connections: []CharacterConnection{connection}},
		{ID: "boris", Name: "Boris", Trashed: true}}
	path := document.Project.Path
	revision, err := Save(path, document.Revision, nil, nil, document.RootOrder, characters, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, invalidate := range map[string]func([]Character){
		"self connection": func(items []Character) { items[0].Connections[0].TargetID = "anna" },
		"missing target":  func(items []Character) { items[0].Connections[0].TargetID = "missing" },
		"invalid side":    func(items []Character) { items[0].Connections[0].FromSide = "middle" },
		"invalid color":   func(items []Character) { items[0].Connections[0].Color = "unknown" },
		"negative width":  func(items []Character) { items[0].Connections[0].Width = -1 },
		"negative height": func(items []Character) { items[0].Connections[0].Height = -1 },
		"reverse duplicate": func(items []Character) {
			items[1].Connections = []CharacterConnection{{TargetID: "anna", FromSide: CharacterConnectionLeft, ToSide: CharacterConnectionTop}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			items := []Character{characters[0], characters[1]}
			items[0].Connections = []CharacterConnection{connection}
			invalidate(items)
			if _, err := Save(path, revision, nil, nil, document.RootOrder, items, nil, nil, nil, nil, nil, nil, nil); err == nil {
				t.Fatal("saved invalid connection")
			}
		})
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Revision != revision || len(reopened.Characters) != 2 || !reopened.Characters[1].Trashed ||
		len(reopened.Characters[0].Connections) != 1 || reopened.Characters[0].Connections[0] != connection {
		t.Fatalf("connection did not survive reopening: %+v", reopened.Characters)
	}
}

func TestSaveAndOpenTrash(t *testing.T) {
	document, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	path := document.Project.Path
	texts := []Text{
		{ID: "story", Title: "Рассказ", Kind: TextKindShortStory, CollectionOnly: true},
		{ID: "draft", Title: "Черновик", Kind: TextKindNovella, HTML: "<p>Текст</p>", CollectionOnly: true, Trashed: true, TrashedWithParent: true},
		{ID: "novel", Title: "Роман", Kind: TextKindNovel, Trashed: true},
	}
	collections := []Collection{{ID: "cycle", Title: "Цикл", Kind: CollectionKindCycle, TextIDs: []string{"story", "draft"}, Trashed: true}}
	revision, err := Save(path, document.Revision, texts, collections, []RootItem{{ID: "story"}}, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	order := []RootItem{{ID: "cycle", Collection: true}, {ID: "novel"}, {ID: "story"}}
	revision, err = Save(path, revision, texts, collections, order, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Save(path, revision, texts, collections, order[:2], nil, nil, nil, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("saved an active text without a visible position")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.Texts, texts) || !reflect.DeepEqual(reopened.Collections, collections) ||
		!reflect.DeepEqual(reopened.RootOrder, order) || reopened.Revision != revision {
		t.Fatalf("unexpected project after reopening: %+v", reopened)
	}
	collections[0].Trashed = false
	texts[1].Trashed = false
	texts[1].TrashedWithParent = false
	texts[2].Trashed = false
	if _, err := Save(path, revision, texts, collections, order, nil, nil, nil, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("saved a collection-only text at the root of a project with an active parent")
	}
	if _, err := Save(path, revision, texts, collections, order[:2], nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("could not restore the collection and its works: %v", err)
	}
}

func TestSaveRejectsStaleProjectRevision(t *testing.T) {
	project, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	texts := []Text{{ID: "text1", Title: "Рассказ", Kind: TextKindShortStory, HTML: "<p>Актуальный текст</p>"}}
	order := []RootItem{{ID: "text1"}}
	if _, err := Save(project.Project.Path, project.Revision, texts, nil, order, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	texts[0].HTML = "<p>Устаревший текст</p>"
	if _, err := Save(project.Project.Path, project.Revision, texts, nil, order, nil, nil, nil, nil, nil, nil, nil, nil); !errors.Is(err, ErrChanged) {
		t.Fatalf("stale save returned %v", err)
	}
	reopened, err := Open(project.Project.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Texts[0].HTML; got != "<p>Актуальный текст</p>" {
		t.Fatalf("stale save replaced the current text: %q", got)
	}
}
