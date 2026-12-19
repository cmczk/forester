package settings

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Project struct {
	EditorZoom            int                 `json:"editorZoom"`
	SidebarWidth          int                 `json:"sidebarWidth,omitempty"`
	HiddenSidebarSections []string            `json:"hiddenSidebarSections,omitempty"`
	HiddenFormSections    map[string][]string `json:"hiddenFormSections,omitempty"`
	HiddenFormFields      map[string][]string `json:"hiddenFormFields,omitempty"`
	LastSelection         *ProjectSelection   `json:"lastSelection,omitempty"`
}

type ProjectSelection struct {
	Kind     string `json:"kind"`
	ID       string `json:"id"`
	ParentID string `json:"parentId,omitempty"`
}

type Store struct {
	directory string
}

func NewStore(directory string) *Store {
	return &Store{directory: directory}
}

func (s *Store) projectFile(path string) string {
	key := sha256.Sum256([]byte(filepath.Clean(path)))
	return filepath.Join(s.directory, fmt.Sprintf("%x.json", key))
}

func (s *Store) ReadProject(path string) (Project, error) {
	data, err := os.ReadFile(s.projectFile(path))
	if errors.Is(err, os.ErrNotExist) {
		return Project{}, nil
	}
	if err != nil {
		return Project{}, err
	}
	var settings Project
	if err := json.Unmarshal(data, &settings); err != nil {
		return Project{}, err
	}
	return settings, nil
}

func (s *Store) WriteProject(path string, settings Project) error {
	return writeJSON(s.projectFile(path), settings)
}

func writeJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (s *Store) RenameProject(oldPath, newPath string) error {
	oldFile, newFile := s.projectFile(oldPath), s.projectFile(newPath)
	if oldFile == newFile {
		return nil
	}
	if err := os.Rename(oldFile, newFile); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.RemoveProject(newPath)
}

func (s *Store) RemoveProject(path string) error {
	err := os.Remove(s.projectFile(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
