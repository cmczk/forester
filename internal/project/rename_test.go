package project

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRenamePreservesUnknownData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "original.forest")
	archive, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(archive)
	for name, data := range map[string]string{
		manifestName: `{"title":"Новое название","revision":"original","texts":[],"rootOrder":[],"custom":9007199254740993}`,
		"world.json": `{"locations":["Форпост"]}`,
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(writer.Close(), archive.Close()); err != nil {
		t.Fatal(err)
	}
	project, err := Rename(path, "Новое название")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(project.Path) != "Новое название.forest" {
		t.Fatalf("unexpected archive path after rename: %q", project.Path)
	}
	updated, err := zip.OpenReader(project.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer updated.Close()
	entries, err := indexArchive(&updated.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data, err := readArchiveEntry(entries, manifestName, maxManifestSize)
	if err != nil {
		t.Fatal(err)
	}
	var metadata map[string]json.RawMessage
	if err := json.Unmarshal(data, &metadata); err != nil {
		t.Fatal(err)
	}
	if string(metadata["custom"]) != "9007199254740993" || string(metadata["title"]) != `"Новое название"` {
		t.Fatalf("unexpected manifest after rename: %s", data)
	}
	if data, err := readArchiveEntry(entries, "world.json", 1024); err != nil || string(data) != `{"locations":["Форпост"]}` {
		t.Fatalf("shared file changed: %q, %v", data, err)
	}
}
