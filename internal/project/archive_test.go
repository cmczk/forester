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

func TestLegacyProjectKeepsSharedFilesWhenBooksAreSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Трилогия.fst")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	const shared = "world/locations.json"
	const locations = `[{"name":"Застава"}]`
	for name, data := range map[string]string{
		manifestName: `{"formatVersion":1,"title":"Трилогия"}`,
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
	if !reflect.DeepEqual(old.Books, []Book{initialBook()}) {
		t.Fatalf("legacy project opened with books %+v", old.Books)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(archive.Bytes(), after) {
		t.Fatalf("opening a legacy project changed its archive: %v", err)
	}
	books := []Book{
		{ID: old.Books[0].ID, Title: "Застава", HTML: "<h1>Глава первая</h1><p><strong>Текст первой книги</strong></p>"},
		{ID: "volume2", Title: "Возвращение", HTML: "<p><em>Текст второй книги</em></p>"},
	}
	revision, err := Save(path, old.Revision, books)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopened.Books, books) || reopened.Project.Title != old.Project.Title || reopened.Revision != revision {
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

func TestSaveRejectsStaleProjectRevision(t *testing.T) {
	project, err := Create("Мир", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	books := project.Books
	books[0].HTML = "<p>Актуальный текст</p>"
	if _, err := Save(project.Project.Path, project.Revision, books); err != nil {
		t.Fatal(err)
	}
	books[0].HTML = "<p>Устаревший текст</p>"
	if _, err := Save(project.Project.Path, project.Revision, books); !errors.Is(err, ErrChanged) {
		t.Fatalf("stale save returned %v", err)
	}
	reopened, err := Open(project.Project.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Books[0].HTML; got != "<p>Актуальный текст</p>" {
		t.Fatalf("stale save replaced the current text: %q", got)
	}
}
