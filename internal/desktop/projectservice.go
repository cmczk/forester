package desktop

import (
	"fmt"
	"os"
	"path/filepath"

	"changeme/internal/project"
	"changeme/internal/recent"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ProjectService struct {
	defaultDirectory string
	recent           *recent.Store
	window           application.Window
}

type OpenedProject struct {
	Project project.Project `json:"project"`
	Warning string          `json:"warning"`
}

func newProjectService(defaultDirectory, recentPath string) *ProjectService {
	return &ProjectService{defaultDirectory: defaultDirectory, recent: recent.NewStore(recentPath)}
}

func (s *ProjectService) DefaultDirectory() string {
	return s.defaultDirectory
}

func (s *ProjectService) RecentProjects() ([]project.Project, error) {
	projects, err := s.recent.List()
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
	item, err := project.Create(title, directory)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(item), nil
}

func (s *ProjectService) Open(path string) (OpenedProject, error) {
	item, err := project.Open(path)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(item), nil
}

func (s *ProjectService) remember(item project.Project) OpenedProject {
	result := OpenedProject{Project: item}
	if err := s.recent.Remember(item); err != nil {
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
