package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"changeme/internal/project"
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
		project, err := service.Create("Мир", target.input)
		if err != nil {
			t.Fatal(err)
		}
		if got := filepath.Dir(project.Project.Path); got != target.expected {
			t.Fatalf("created in %q, want %q", got, target.expected)
		}
	}
}

func TestRenameUpdatesRecentsAndPreservesBookContents(t *testing.T) {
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
	first.Books[0].HTML = "<p>Текст книги</p>"
	revision, err := service.Save(first.Project.Path, first.Revision, first.Books)
	if err != nil {
		t.Fatal(err)
	}
	expected := project.Project{Title: "Трилогия", Path: filepath.Join(directory, "Трилогия.fst")}
	if err := service.recent.Remember(expected); err != nil {
		t.Fatal(err)
	}
	result, err := service.Rename(first.Project.Path, "  Трилогия  ")
	if err != nil || result.Warning != "" || result.Project != expected || !reflect.DeepEqual(result.Recent, []project.Project{second.Project, expected}) {
		t.Fatalf("rename returned %+v, %v", result, err)
	}
	if _, err := os.Stat(first.Project.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("archive still exists at the old path: %v", err)
	}
	list, err := service.RecentProjects()
	if err != nil || !reflect.DeepEqual(list, []project.Project{second.Project, expected}) {
		t.Fatalf("rename changed the order of recent projects: %v, %v", list, err)
	}
	reopened, err := service.Open(expected.Path)
	if err != nil || reopened.Project != expected || !reflect.DeepEqual(reopened.Books, first.Books) {
		t.Fatalf("reopened project: %+v, %v", reopened, err)
	}
	if _, err := service.Save(expected.Path, revision, first.Books); !errors.Is(err, project.ErrChanged) {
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
		if err != nil || before.Project != after.Project || before.Revision != after.Revision || !reflect.DeepEqual(before.Books, after.Books) {
			t.Fatalf("archive changed after rejected rename: %+v, %v", after, err)
		}
	}
	list, err := service.RecentProjects()
	if err != nil || !reflect.DeepEqual(list, []project.Project{second.Project, first.Project}) {
		t.Fatalf("recent projects changed after rejected rename: %v, %v", list, err)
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
	if warning, err := service.Delete(removed.Project.Path); err != nil || warning != "" {
		t.Fatalf("delete returned warning %q and error %v", warning, err)
	}
	if _, err := os.Stat(removed.Project.Path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted archive stat: %v", err)
	}
	if _, err := project.Open(retained.Project.Path); err != nil {
		t.Fatalf("other project could not be opened: %v", err)
	}
	list, err := service.RecentProjects()
	if err != nil || len(list) != 1 || list[0] != retained.Project {
		t.Fatalf("unexpected recent entries after deletion: %v, %v", list, err)
	}
}

func TestDeleteProjectKeepsDirectoryAtRecentPath(t *testing.T) {
	directory := t.TempDir()
	service := newProjectService(directory, filepath.Join(directory, "recent.json"))
	path := filepath.Join(directory, "replaced.fst")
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
	if list, err := service.RecentProjects(); err != nil || len(list) != 1 {
		t.Fatalf("failed deletion changed the recent entries: %v, %v", list, err)
	}
}
