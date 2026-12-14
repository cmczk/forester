package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ProjectService struct {
	defaultDirectory string
	recent           recentProjects
	window           application.Window
}

type OpenedProject struct {
	Project Project `json:"project"`
	Warning string  `json:"warning"`
}

func (s *ProjectService) DefaultDirectory() string {
	return s.defaultDirectory
}

func (s *ProjectService) RecentProjects() ([]Project, error) {
	projects, err := s.recent.list()
	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить список недавних проектов: %w", err)
	}
	return projects, nil
}

func (s *ProjectService) SelectDirectory(directory string) (string, error) {
	return application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "Выберите папку проекта",
		ButtonText:           "Выбрать",
		CanChooseDirectories: true,
		CanCreateDirectories: true,
		Directory:            existingDirectory(directory),
		Window:               s.window,
	}).PromptForSingleSelection()
}

func (s *ProjectService) SelectProject() (string, error) {
	return application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:          "Открыть проект Forester",
		ButtonText:     "Открыть",
		CanChooseFiles: true,
		Directory:      existingDirectory(s.defaultDirectory),
		Window:         s.window,
		Filters:        []application.FileFilter{{DisplayName: "Проекты Forester", Pattern: "*.fst;*.FST"}},
	}).PromptForSingleSelection()
}

func (s *ProjectService) Create(title, directory string) (OpenedProject, error) {
	project, err := createProject(title, directory)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(project), nil
}

func (s *ProjectService) Open(path string) (OpenedProject, error) {
	project, err := openProject(path)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(project), nil
}

func (s *ProjectService) remember(project Project) OpenedProject {
	result := OpenedProject{Project: project}
	if err := s.recent.remember(project); err != nil {
		result.Warning = fmt.Sprintf("не удалось сохранить список недавних проектов: %v", err)
	}
	return result
}

func existingDirectory(path string) string {
	for path != "" {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return ""
}
