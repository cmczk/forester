package project

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEmptyProjectAcceptsTextsAndKeepsSharedFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Трилогия.fst")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	const shared = "world/locations.json"
	const locations = `[{"name":"Застава"}]`
	for name, data := range map[string]string{
		manifestName: `{"title":"Трилогия","revision":"original","texts":[]}`,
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
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(archive.Bytes(), after) {
		t.Fatalf("opening a project changed its archive: %v", err)
	}
	texts := []Text{
		{ID: "outpost", Title: "Застава", Kind: TextKindNovel, HTML: "<h1>Глава первая</h1><p><strong>Текст романа</strong></p>"},
		{ID: "return", Title: "Возвращение", Kind: TextKindNovella, HTML: "<p><em>Текст повести</em></p>", CollectionOnly: true},
		{ID: "road", Title: "Дорога", Kind: TextKindShortStory},
	}
	collections := []Collection{
		{ID: "stories", Title: "Мир", Kind: CollectionKindCompilation, TextIDs: []string{"road", "outpost"}},
		{ID: "cycle", Title: "Застава", Kind: CollectionKindCycle, TextIDs: []string{"outpost", "return"}},
	}
	revision, err := Save(path, old.Revision, texts, collections)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.Texts, texts) || !reflect.DeepEqual(reopened.Collections, collections) ||
		reopened.Project.Title != old.Project.Title || reopened.Revision != revision {
		t.Fatalf("unexpected project after reopening: %+v", reopened)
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
			if _, err := Save(project.Project.Path, project.Revision, texts, collections); err == nil {
				t.Fatal("saved invalid collection links")
			}
		})
	}
	reopened, err := Open(project.Project.Path)
	if err != nil || len(reopened.Texts) != 0 || len(reopened.Collections) != 0 || reopened.Revision != project.Revision {
		t.Fatalf("rejected save changed the archive: %+v, %v", reopened, err)
	}
}

func TestSaveRejectsStaleProjectRevision(t *testing.T) {
	project, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	texts := []Text{{ID: "text1", Title: "Рассказ", Kind: TextKindShortStory, HTML: "<p>Актуальный текст</p>"}}
	if _, err := Save(project.Project.Path, project.Revision, texts, nil); err != nil {
		t.Fatal(err)
	}
	texts[0].HTML = "<p>Устаревший текст</p>"
	if _, err := Save(project.Project.Path, project.Revision, texts, nil); !errors.Is(err, ErrChanged) {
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
