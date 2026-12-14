package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const recentProjectLimit = 20

type recentProjects struct {
	path string
	mu   sync.Mutex
}

func (r *recentProjects) list() ([]Project, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return []Project{}, nil
	}
	if err != nil {
		return nil, err
	}
	var projects []Project
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *recentProjects) remember(project Project) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	projects, err := r.list()
	if err != nil {
		return err
	}
	projects = slices.DeleteFunc(projects, func(recent Project) bool {
		return recent.Path == project.Path
	})
	projects = append([]Project{project}, projects...)
	if len(projects) > recentProjectLimit {
		projects = projects[:recentProjectLimit]
	}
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
