package desktop

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"changeme/internal/project"
	"changeme/internal/settings"
)

func TestCreateProjectRequiresAnExistingExplicitDirectory(t *testing.T) {
	directory := t.TempDir()
	defaultDirectory := filepath.Join(directory, "Documents", "Forester")
	service := newProjectService(defaultDirectory, filepath.Join(directory, "recent.json"))
	for _, missing := range []string{defaultDirectory, filepath.Join(directory, "Новая папка")} {
		if _, err := service.Create("Мир", missing); err == nil {
			t.Fatalf("created a project in missing directory %q", missing)
		}
		if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("explicitly entered directory was created: %v", err)
		}
	}
	ordinaryFile := filepath.Join(directory, "file.txt")
	if err := os.WriteFile(ordinaryFile, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create("Мир", ordinaryFile); err == nil {
		t.Fatal("created a project with a file as the directory")
	}
	for _, target := range []struct{ input, expected string }{{"", defaultDirectory}, {directory, directory}} {
		opened, err := service.Create("Мир", target.input)
		if err != nil {
			t.Fatal(err)
		}
		if got := filepath.Dir(opened.Project.Path); got != target.expected {
			t.Fatalf("created in %q, want %q", got, target.expected)
		}
		reopened, err := project.Open(opened.Project.Path)
		if err != nil || len(opened.Texts) != 0 || len(reopened.Texts) != 0 {
			t.Fatalf("new project did not stay empty when reopened: %+v, %+v, %v", opened.Texts, reopened.Texts, err)
		}
	}
}

func TestRenameUpdatesRecentsAndPreservesTextContents(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	first, err := service.Create("Мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create("Ещё один мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	first.Texts = []project.Text{{ID: "text1", Title: "История", Kind: project.TextKindNovel, HTML: "<p>Текст романа</p>"}}
	first.RootOrder = []project.RootItem{{ID: "text1"}}
	revision, err := service.Save(first.Project.Path, first.Revision, first.Texts, first.Collections, first.RootOrder,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SetEditorZoom(first.Project.Path, 200); err != nil {
		t.Fatal(err)
	}
	if err := service.SetSidebarWidth(first.Project.Path, 365); err != nil {
		t.Fatal(err)
	}
	expected := project.Project{Title: "Трилогия", Path: filepath.Join(directory, "Трилогия.forest")}
	if err := service.recent.Remember(expected); err != nil {
		t.Fatal(err)
	}
	result, err := service.Rename(first.Project.Path, "  Трилогия  ")
	if err != nil || result.Warning != "" || result.Project != expected {
		t.Fatalf("rename returned %+v, %v", result, err)
	}
	expectedRecent := []RecentProject{recentProjectFromDisk(t, second.Project), recentProjectFromDisk(t, expected)}
	if !reflect.DeepEqual(result.Recent, expectedRecent) {
		t.Fatalf("unexpected recent projects after rename: %+v", result.Recent)
	}
	if _, err := os.Stat(first.Project.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("archive still exists at the old path: %v", err)
	}
	list, err := service.RecentProjects()
	if err != nil || !reflect.DeepEqual(list, expectedRecent) {
		t.Fatalf("rename changed the order of recent projects: %v, %v", list, err)
	}
	reopened, err := service.Open(expected.Path)
	if err != nil || reopened.Project != expected || reopened.EditorZoom != 200 || reopened.SidebarWidth != 365 ||
		!reflect.DeepEqual(reopened.Texts, first.Texts) {
		t.Fatalf("reopened project: %+v, %v", reopened, err)
	}
	if _, err := service.Save(expected.Path, revision, first.Texts, first.Collections, first.RootOrder,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); !errors.Is(err, project.ErrChanged) {
		t.Fatalf("save with the revision from before the rename returned %v", err)
	}
}

func TestRenameRejectsExistingArchive(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	first, err := service.Create("Первый мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create("Второй мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Rename(first.Project.Path, second.Project.Title); err == nil {
		t.Fatal("rename overwrote an existing archive")
	}
	for _, before := range []OpenedProject{first, second} {
		after, err := project.Open(before.Project.Path)
		if err != nil || before.Project != after.Project || before.Revision != after.Revision || !reflect.DeepEqual(before.Texts, after.Texts) {
			t.Fatalf("archive changed after rejected rename: %+v, %v", after, err)
		}
	}
	list, err := service.RecentProjects()
	if err != nil || !reflect.DeepEqual(list, []RecentProject{recentProjectFromDisk(t, second.Project), recentProjectFromDisk(t, first.Project)}) {
		t.Fatalf("recent projects changed after rejected rename: %v, %v", list, err)
	}
}

func TestDuplicateProjectAddsRecentAndCopiesSettings(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	original, err := service.Create("Мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	service.CloseProject(false)
	if err := service.SetEditorZoom(original.Project.Path, 125); err != nil {
		t.Fatal(err)
	}
	if err := service.SetSidebarWidth(original.Project.Path, 350); err != nil {
		t.Fatal(err)
	}
	if warning, err := service.Duplicate(original.Project.Path); err != nil || warning != "" {
		t.Fatalf("duplicate returned warning %q and error %v", warning, err)
	}
	if service.projectOpen.Load() {
		t.Fatal("duplicating a project opened it")
	}
	duplicated := project.Project{Title: "Мир (copy)", Path: filepath.Join(directory, "Мир (copy).forest")}
	want := []RecentProject{recentProjectFromDisk(t, duplicated), recentProjectFromDisk(t, original.Project)}
	if recent, err := service.RecentProjects(); err != nil || !reflect.DeepEqual(recent, want) {
		t.Fatalf("recent projects = %+v, %v, want %+v", recent, err, want)
	}
	opened, err := service.Open(duplicated.Path)
	if err != nil || opened.EditorZoom != 125 || opened.SidebarWidth != 350 {
		t.Fatalf("duplicate settings: %+v, %v", opened, err)
	}
	if err := service.SetEditorZoom(duplicated.Path, 150); err != nil {
		t.Fatal(err)
	}
	reopened, err := service.Open(original.Project.Path)
	if err != nil || reopened.EditorZoom != 125 || reopened.Revision != original.Revision {
		t.Fatalf("original project changed: %+v, %v", reopened, err)
	}
}

func TestRemoveFromRecentPreservesArchive(t *testing.T) {
	directory := t.TempDir()
	recentPath := filepath.Join(directory, "recent.json")
	service := newProjectService(directory, recentPath)
	removed, err := service.Create("Скрываемый мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	retained, err := service.Create("Другой мир", directory)
	if err != nil {
		t.Fatal(err)
	}

	path := removed.Project.Path
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RemoveFromRecent(path); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
		t.Fatalf("removing a recent entry changed its archive: %v", err)
	}

	restarted := newProjectService(directory, recentPath)
	list, err := restarted.RecentProjects()
	if err != nil || len(list) != 1 || list[0].Project != retained.Project {
		t.Fatalf("unexpected recent projects after restart: %v, %v", list, err)
	}
	if _, err := restarted.Open(path); err != nil {
		t.Fatal(err)
	}
	list, err = restarted.RecentProjects()
	if err != nil || len(list) != 2 || list[0].Project != removed.Project {
		t.Fatalf("opening the project did not return it to recents: %v, %v", list, err)
	}
}

func TestRecentProjectsTrackMissingArchives(t *testing.T) {
	directory := t.TempDir()
	recentPath := filepath.Join(directory, "recent.json")
	service := newProjectService(directory, recentPath)
	opened, err := service.Create("Перемещённый мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	path := opened.Project.Path
	movedPath := filepath.Join(directory, "moved.forest")
	wantAvailable := recentProjectFromDisk(t, opened.Project)
	if err := os.Rename(path, movedPath); err != nil {
		t.Fatal(err)
	}

	service = newProjectService(directory, recentPath)
	wantMissing := []RecentProject{{Project: opened.Project, Missing: true}}
	if list, err := service.RecentProjects(); err != nil || !reflect.DeepEqual(list, wantMissing) {
		t.Fatalf("recent entries after moving archive: %+v, %v", list, err)
	}
	if err := os.Rename(movedPath, path); err != nil {
		t.Fatal(err)
	}
	if list, err := service.RecentProjects(); err != nil || !reflect.DeepEqual(list, []RecentProject{wantAvailable}) {
		t.Fatalf("recent entries after restoring archive: %+v, %v", list, err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := service.RemoveFromRecent(path); err != nil {
		t.Fatal(err)
	}
	if list, err := service.RecentProjects(); err != nil || len(list) != 0 {
		t.Fatalf("recent entries after removing missing archive from list: %+v, %v", list, err)
	}
}

func TestSaveAndOpenCulturalPhenomena(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	opened, err := service.Create("Culture", directory)
	if err != nil {
		t.Fatal(err)
	}
	path := opened.Project.Path
	phenomena := []project.CulturalPhenomenon{
		{ID: "chess", Title: "Tower Chess", ShortDescription: "A local board game", Description: "Rules and variants", Trashed: true, TrashedWithParent: true},
	}
	groups := []project.CulturalPhenomenonGroup{
		{ID: "games", Title: "Games", PhenomenonIDs: []string{}, Trashed: true},
		{ID: "boardgames", Title: "Board Games", Description: "Played indoors", PhenomenonIDs: []string{"chess"},
			ParentID: "games", Trashed: true, TrashedWithParent: true},
	}
	order := map[string][]string{"cultural-phenomenon/games": {"folder:boardgames"}}
	save := func(phenomena []project.CulturalPhenomenon, groups []project.CulturalPhenomenonGroup, order map[string][]string) {
		t.Helper()
		if _, err := service.Save(path, opened.Revision, opened.Texts, opened.Collections, opened.RootOrder,
			nil, nil, nil, nil, nil, nil, nil, nil, order, nil, nil, phenomena, groups); err != nil {
			t.Fatal(err)
		}
		opened, err = service.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(opened.CulturalPhenomena, phenomena) || !reflect.DeepEqual(opened.CulturalPhenomenonGroups, groups) ||
			!reflect.DeepEqual(opened.WorkspaceOrder, order) {
			t.Fatalf("reopened culture: phenomena %+v, groups %+v, order %+v", opened.CulturalPhenomena, opened.CulturalPhenomenonGroups, opened.WorkspaceOrder)
		}
	}
	save(phenomena, groups, order)
	save(nil, nil, nil)
}

func TestRandomRecentIdeaSkipsUnavailableProjectsAndHiddenNotes(t *testing.T) {
	directory := t.TempDir()
	recentPath := filepath.Join(directory, "recent.json")
	service := newProjectService(directory, recentPath)
	create := func(title string, notes []project.IdeaNote) OpenedProject {
		t.Helper()
		opened, err := service.Create(title, directory)
		if err != nil {
			t.Fatal(err)
		}
		opened.Revision, err = service.Save(opened.Project.Path, opened.Revision, opened.Texts, opened.Collections,
			opened.RootOrder, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, notes, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return opened
	}

	empty := project.IdeaNote{ID: "empty", Text: " \n\t", Width: 280, Height: 184}
	trashed := project.IdeaNote{ID: "trashed", Text: "In the trash", Width: 280, Height: 184, Trashed: true}
	note := project.IdeaNote{ID: "visible", Text: "\nFirst line\nДругая строка\n", Width: 280, Height: 184}
	visible := create("Available", []project.IdeaNote{empty, note, trashed})
	create("No visible notes", []project.IdeaNote{empty, trashed})
	missing := create("Missing", []project.IdeaNote{note})
	if err := os.Remove(missing.Project.Path); err != nil {
		t.Fatal(err)
	}
	invalid := create("Invalid", []project.IdeaNote{note})
	if err := os.WriteFile(invalid.Project.Path, []byte("not a project archive"), 0600); err != nil {
		t.Fatal(err)
	}

	service = newProjectService(directory, recentPath)
	idea, err := service.RandomRecentIdea()
	want := RecentIdea{ProjectPath: visible.Project.Path, Text: "First line\nДругая строка"}
	if err != nil || idea == nil || *idea != want {
		t.Fatalf("random note = %+v, %v, want %+v", idea, err, want)
	}
	projects, err := service.recent.List()
	if err != nil || len(projects) != 4 || projects[0] != invalid.Project || service.projectOpen.Load() {
		t.Fatalf("reading a random note opened a project or changed recents: %v, %v", projects, err)
	}
	if err := service.RemoveFromRecent(visible.Project.Path); err != nil {
		t.Fatal(err)
	}
	if idea, err := service.RandomRecentIdea(); err != nil || idea != nil {
		t.Fatalf("random note without eligible projects = %+v, %v", idea, err)
	}
}

func TestDeleteProjectRemovesArchiveAndRecentEntry(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	removed, err := service.Create("Удаляемый мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	retained, err := service.Create("Другой мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SetEditorZoom(removed.Project.Path, 75); err != nil {
		t.Fatal(err)
	}
	if warning, err := service.Delete(removed.Project.Path); err != nil || warning != "" {
		t.Fatalf("delete returned warning %q and error %v", warning, err)
	}
	if _, err := os.Stat(removed.Project.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted archive stat: %v", err)
	}
	if preferences, err := service.settings.ReadProject(removed.Project.Path); err != nil || preferences.EditorZoom != 0 {
		t.Fatalf("deleted project settings: %+v, %v", preferences, err)
	}
	if _, err := project.Open(retained.Project.Path); err != nil {
		t.Fatalf("other project could not be opened: %v", err)
	}
	list, err := service.RecentProjects()
	if err != nil || len(list) != 1 || list[0] != recentProjectFromDisk(t, retained.Project) {
		t.Fatalf("unexpected recent entries after deletion: %v, %v", list, err)
	}
}

func TestDeleteProjectKeepsDirectoryAtRecentPath(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	path := filepath.Join(directory, "replaced.forest")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := service.recent.Remember(project.Project{Title: "Заменённый проект", Path: path}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Delete(path); err == nil {
		t.Fatal("deleting a directory in place of a project succeeded")
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("directory was removed: %v", err)
	}
	if list, err := service.RecentProjects(); err != nil || len(list) != 1 || list[0].ModifiedAt != "" {
		t.Fatalf("failed deletion changed the recent entries: %v, %v", list, err)
	}
}

func TestRecentProjectModificationTimeFollowsArchiveSaves(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	opened, err := service.Create("Мир", directory)
	if err != nil {
		t.Fatal(err)
	}
	originalTime := time.Date(2024, 5, 6, 12, 45, 0, 0, time.UTC)
	if err := os.Chtimes(opened.Project.Path, originalTime, originalTime); err != nil {
		t.Fatal(err)
	}
	list, err := service.RecentProjects()
	if err != nil || len(list) != 1 || list[0].ModifiedAt != originalTime.Format(time.RFC3339) {
		t.Fatalf("recent projects did not return the archive time: %v, %v", list, err)
	}

	opened.Texts = []project.Text{{ID: "text1", Title: "История", Kind: project.TextKindNovella, HTML: "<p>Продолжение истории</p>"}}
	opened.RootOrder = []project.RootItem{{ID: "text1"}}
	if _, err := service.Save(opened.Project.Path, opened.Revision, opened.Texts, opened.Collections, opened.RootOrder,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	updated, err := service.RecentProjects()
	if err != nil || len(updated) != 1 || updated[0].ModifiedAt == list[0].ModifiedAt || updated[0] != recentProjectFromDisk(t, opened.Project) {
		t.Fatalf("recent projects did not refresh the archive time after saving: %v, %v", updated, err)
	}
}

func TestSidebarPlacementTravelsWithProjectArchive(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	opened, err := service.Create("World", directory)
	if err != nil {
		t.Fatal(err)
	}
	if opened.SidebarOnRight != nil {
		t.Fatal("new project has a sidebar position override")
	}
	path := opened.Project.Path
	if err := service.SetSidebarOnRight(path, true); err != nil {
		t.Fatal(err)
	}
	texts := []project.Text{{ID: "story", Title: "Story", Kind: project.TextKindShortStory, HTML: "<p>Story</p>"}}
	revision, err := service.Save(path, opened.Revision, texts, opened.Collections, []project.RootItem{{ID: "story"}},
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	copiedDirectory := t.TempDir()
	copiedPath := filepath.Join(copiedDirectory, filepath.Base(path))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(copiedPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	restarted := newProjectService(copiedDirectory, filepath.Join(copiedDirectory, "recent.json"))
	copied, err := restarted.Open(copiedPath)
	if err != nil || copied.SidebarOnRight == nil || !*copied.SidebarOnRight {
		t.Fatalf("copied project did not keep its right sidebar: %+v, %v", copied, err)
	}
	if err := restarted.SetSidebarOnRight(copiedPath, false); err != nil {
		t.Fatal(err)
	}
	reopened, err := restarted.Open(copiedPath)
	if err != nil || reopened.SidebarOnRight == nil || *reopened.SidebarOnRight ||
		reopened.Revision != revision || !reflect.DeepEqual(reopened.Texts, texts) {
		t.Fatalf("reopened project after switching to the left: %+v, %v", reopened, err)
	}
	original, err := restarted.Open(path)
	if err != nil || original.SidebarOnRight == nil || !*original.SidebarOnRight {
		t.Fatalf("original project did not keep its right sidebar: %+v, %v", original, err)
	}
}

func TestProjectSettingsPersistPerProjectAcrossSessions(t *testing.T) {
	directory := t.TempDir()
	recentPath := filepath.Join(directory, "recent.json")
	service := newProjectService(directory, recentPath)
	first, err := service.Create("Первый мир", directory)
	if err != nil || first.EditorZoom != defaultEditorZoom || first.SidebarWidth != defaultSidebarWidth {
		t.Fatalf("new project returned zoom %d and sidebar width %d, %v", first.EditorZoom, first.SidebarWidth, err)
	}
	second, err := service.Create("Второй мир", directory)
	if err != nil || second.EditorZoom != defaultEditorZoom || second.SidebarWidth != defaultSidebarWidth {
		t.Fatalf("new project returned zoom %d and sidebar width %d, %v", second.EditorZoom, second.SidebarWidth, err)
	}
	before := recentProjectFromDisk(t, first.Project)
	selection := &settings.ProjectSelection{Kind: "text", ID: "story", ParentID: "volume"}
	if err := service.SetLastSelection(first.Project.Path, selection); err != nil {
		t.Fatal(err)
	}
	if err := service.SetSidebarWidth(first.Project.Path, 420); err != nil {
		t.Fatal(err)
	}
	hiddenSections := []string{"character", "trash"}
	if err := service.SetHiddenSidebarSections(first.Project.Path, hiddenSections); err != nil {
		t.Fatal(err)
	}
	hiddenForms := map[string][]string{
		"character": {"appearance", "conflicts"},
		"artifact":  {"general-information"},
	}
	if err := service.SetHiddenFormSections(first.Project.Path, hiddenForms); err != nil {
		t.Fatal(err)
	}
	hiddenFields := map[string][]string{
		"character": {"hair", "internalConflict"},
		"artifact":  {"shortDescription"},
	}
	if err := service.SetHiddenFormFields(first.Project.Path, hiddenFields); err != nil {
		t.Fatal(err)
	}
	for _, zoom := range []int{125, 150, 200} {
		if err := service.SetEditorZoom(first.Project.Path, zoom); err != nil {
			t.Fatal(err)
		}
	}
	if err := service.SetEditorZoom(second.Project.Path, 75); err != nil {
		t.Fatal(err)
	}
	if err := service.SetEditorZoom(first.Project.Path, 120); err == nil {
		t.Fatal("accepted an unsupported zoom level")
	}
	if err := service.SetSidebarWidth(first.Project.Path, maxSidebarWidth+1); err == nil {
		t.Fatal("accepted an unsupported sidebar width")
	}
	if err := service.RemoveFromRecent(first.Project.Path); err != nil {
		t.Fatal(err)
	}
	service.CloseProject(false)

	restarted := newProjectService(directory, recentPath)
	for _, item := range []struct {
		project        OpenedProject
		zoom           int
		width          int
		selection      *settings.ProjectSelection
		hiddenSections []string
		hiddenForms    map[string][]string
		hiddenFields   map[string][]string
	}{{first, 200, 420, selection, hiddenSections, hiddenForms, hiddenFields}, {second, 75, defaultSidebarWidth, nil, nil, nil, nil}} {
		reopened, err := restarted.Open(item.project.Project.Path)
		if err != nil || reopened.Revision != item.project.Revision || reopened.EditorZoom != item.zoom || reopened.SidebarWidth != item.width {
			t.Fatalf("reopened project: %+v, %v, want zoom %d, sidebar width %d and the original revision", reopened, err, item.zoom, item.width)
		}
		if !reflect.DeepEqual(reopened.LastSelection, item.selection) {
			t.Fatalf("reopened %q with selection %+v, want %+v", reopened.Project.Title, reopened.LastSelection, item.selection)
		}
		if !reflect.DeepEqual(reopened.HiddenSidebarSections, item.hiddenSections) {
			t.Fatalf("reopened %q with hidden sections %v, want %v", reopened.Project.Title, reopened.HiddenSidebarSections, item.hiddenSections)
		}
		if !reflect.DeepEqual(reopened.HiddenFormSections, item.hiddenForms) {
			t.Fatalf("reopened %q with hidden form sections %v, want %v", reopened.Project.Title, reopened.HiddenFormSections, item.hiddenForms)
		}
		if !reflect.DeepEqual(reopened.HiddenFormFields, item.hiddenFields) {
			t.Fatalf("reopened %q with hidden form fields %v, want %v", reopened.Project.Title, reopened.HiddenFormFields, item.hiddenFields)
		}
	}
	if err := restarted.SetLastSelection(first.Project.Path, nil); err != nil {
		t.Fatal(err)
	}
	if reopened, err := restarted.Open(first.Project.Path); err != nil || reopened.LastSelection != nil {
		t.Fatalf("reopened project with cleared selection: %+v, %v", reopened.LastSelection, err)
	}
	if err := restarted.SetHiddenSidebarSections(first.Project.Path, []string{}); err != nil {
		t.Fatal(err)
	}
	if reopened, err := restarted.Open(first.Project.Path); err != nil || len(reopened.HiddenSidebarSections) != 0 {
		t.Fatalf("reopened project with all sections visible: hidden sections %v, %v", reopened.HiddenSidebarSections, err)
	}
	if err := restarted.SetHiddenFormSections(first.Project.Path, map[string][]string{}); err != nil {
		t.Fatal(err)
	}
	if reopened, err := restarted.Open(first.Project.Path); err != nil || len(reopened.HiddenFormSections) != 0 ||
		!reflect.DeepEqual(reopened.HiddenFormFields, hiddenFields) {
		t.Fatalf("reopened project with cleared form sections: hidden sections %v, hidden fields %v, %v",
			reopened.HiddenFormSections, reopened.HiddenFormFields, err)
	}
	if err := restarted.SetHiddenFormFields(first.Project.Path, map[string][]string{}); err != nil {
		t.Fatal(err)
	}
	if reopened, err := restarted.Open(first.Project.Path); err != nil || len(reopened.HiddenFormFields) != 0 {
		t.Fatalf("reopened project with all form fields visible: hidden form fields %v, %v", reopened.HiddenFormFields, err)
	}
	if after := recentProjectFromDisk(t, first.Project); after != before {
		t.Fatalf("changing settings changed the project modification time: %+v", after)
	}
}

func recentProjectFromDisk(t *testing.T, item project.Project) RecentProject {
	t.Helper()
	info, err := os.Stat(item.Path)
	if err != nil {
		t.Fatal(err)
	}
	return RecentProject{Project: item, ModifiedAt: info.ModTime().UTC().Format(time.RFC3339)}
}
