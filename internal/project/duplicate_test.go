package project

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestDuplicatePreservesArchive(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "Мир.forest")
	entries := map[string]string{
		manifestName:       `{"title":"Мир","revision":"original","texts":[{"id":"draft","title":"Черновик","kind":"novel","trashed":true}],"rootOrder":[{"id":"draft"}],"custom":9007199254740993}`,
		"texts/draft.html": "<p>Черновик</p>",
		coverPreviewName:   "preview",
		"world.json":       `{"locations":["Форпост"]}`,
	}
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, data := range entries {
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

	conflict := filepath.Join(directory, "Мир (copy).forest")
	if err := os.WriteFile(conflict, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	duplicated, err := Duplicate(path)
	if err != nil {
		t.Fatal(err)
	}
	expected := Project{Title: "Мир (copy 2)", Path: filepath.Join(directory, "Мир (copy 2).forest")}
	if duplicated != expected {
		t.Fatalf("duplicate = %+v, want %+v", duplicated, expected)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, archive.Bytes()) {
		t.Fatalf("original archive changed: %v", err)
	}
	if data, err := os.ReadFile(conflict); err != nil || string(data) != "existing" {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
	opened, err := Open(duplicated.Path)
	if err != nil || opened.Project != expected || opened.Revision == "original" || len(opened.Texts) != 1 || !opened.Texts[0].Trashed {
		t.Fatalf("unexpected duplicated project: %+v, %v", opened, err)
	}
	file, err := zip.OpenReader(duplicated.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fromCopy, err := indexArchive(&file.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data, err := readArchiveEntry(fromCopy, manifestName, maxManifestSize)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil || string(manifest["custom"]) != "9007199254740993" {
		t.Fatalf("unknown manifest data changed: %s, %v", data, err)
	}
	delete(entries, manifestName)
	for name, expected := range entries {
		if data, err := readArchiveEntry(fromCopy, name, 1024); err != nil || string(data) != expected {
			t.Fatalf("entry %q changed: %q, %v", name, data, err)
		}
	}
	if _, err := Duplicate(filepath.Join(directory, "missing.forest")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("duplicate of missing project returned %v", err)
	}
}
