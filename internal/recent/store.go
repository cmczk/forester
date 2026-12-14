package recent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"changeme/internal/project"
)

const recentProjectLimit = 20

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (r *Store) List() ([]project.Project, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return []project.Project{}, nil
	}
	if err != nil {
		return nil, err
	}
	var projects []project.Project
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *Store) Remember(item project.Project) error {
	return r.Update(func(projects []project.Project) ([]project.Project, error) {
		projects = slices.DeleteFunc(projects, func(entry project.Project) bool {
			return entry.Path == item.Path
		})
		projects = append([]project.Project{item}, projects...)
		if len(projects) > recentProjectLimit {
			projects = projects[:recentProjectLimit]
		}
		return projects, nil
	})
}

func (r *Store) Update(change func([]project.Project) ([]project.Project, error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	projects, err := r.List()
	if err != nil {
		return fmt.Errorf("не удалось прочитать список недавних проектов: %w", err)
	}
	updated, err := change(projects)
	if err != nil {
		return err
	}
	return r.write(updated)
}

func (r *Store) write(projects []project.Project) error {
	data, err := json.MarshalIndent(projects, "", "  ")
	if err != nil {
		return err
	}
	directory := filepath.Dir(r.path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".recent-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), r.path)
}
