package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"changeme/internal/project"
	"changeme/internal/recent"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ProjectService struct {
	defaultDirectory string
	recent           *recent.Store
	window           application.Window
	archiveMu        sync.Mutex
	projectOpen      atomic.Bool
}

type OpenedProject struct {
	Project  project.Project `json:"project"`
	Books    []project.Book  `json:"books"`
	Revision string          `json:"revision"`
	Warning  string          `json:"warning"`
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
	document, err := project.Create(title, directory)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(document), nil
}

func (s *ProjectService) Open(path string) (OpenedProject, error) {
	document, err := project.Open(path)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(document), nil
}

func (s *ProjectService) Save(path, revision string, books []project.Book) (string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	updated, err := project.Save(path, revision, books)
	if err != nil {
		return "", fmt.Errorf("не удалось сохранить проект: %w", err)
	}
	return updated, nil
}

func (s *ProjectService) CloseProject(quit bool) {
	s.projectOpen.Store(false)
	if quit {
		application.Get().Quit()
	}
}

func (s *ProjectService) canQuit() bool {
	if !s.projectOpen.Load() {
		return true
	}
	application.Get().Event.Emit("forester:close-requested")
	return false
}

func (s *ProjectService) remember(document project.Document) OpenedProject {
	s.projectOpen.Store(true)
	opened := OpenedProject{Project: document.Project, Books: document.Books, Revision: document.Revision}
	if err := s.recent.Remember(document.Project); err != nil {
		opened.Warning = fmt.Sprintf("не удалось сохранить список недавних проектов: %v", err)
	}
	return opened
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
