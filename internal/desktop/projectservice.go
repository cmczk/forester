package desktop

import (
	"crypto/rand"
	"errors"
	randv2 "math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"changeme/internal/i18n"
	"changeme/internal/project"
	"changeme/internal/recent"
	"changeme/internal/settings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	defaultEditorZoom   = 100
	defaultSidebarWidth = 314
	minSidebarWidth     = 195
	maxSidebarWidth     = 560
)

type ProjectService struct {
	defaultDirectory string
	recent           *recent.Store
	settings         *settings.Store
	window           application.Window
	archiveMu        sync.Mutex
	entityImages     map[string]map[string]project.PreparedEntityImage
	projectOpen      atomic.Bool
}

type OpenedProject struct {
	Project                  project.Project                   `json:"project"`
	Texts                    []project.Text                    `json:"texts"`
	Collections              []project.Collection              `json:"collections"`
	RootOrder                []project.RootItem                `json:"rootOrder"`
	WorkspaceOrder           map[string][]string               `json:"workspaceOrder,omitempty"`
	Characters               []project.Character               `json:"characters"`
	CharacterGroups          []project.CharacterGroup          `json:"characterGroups"`
	Locations                []project.Location                `json:"locations"`
	LocationGroups           []project.LocationGroup           `json:"locationGroups"`
	CulturalPhenomena        []project.CulturalPhenomenon      `json:"culturalPhenomena"`
	CulturalPhenomenonGroups []project.CulturalPhenomenonGroup `json:"culturalPhenomenonGroups"`
	Artifacts                []project.Artifact                `json:"artifacts"`
	ArtifactGroups           []project.ArtifactGroup           `json:"artifactGroups"`
	HistoryEvents            []project.HistoryEvent            `json:"historyEvents"`
	HistoryEventGroups       []project.HistoryEventGroup       `json:"historyEventGroups"`
	IdeaNotes                []project.IdeaNote                `json:"ideaNotes"`
	Revision                 string                            `json:"revision"`
	EditorZoom               int                               `json:"editorZoom"`
	SidebarWidth             int                               `json:"sidebarWidth"`
	SidebarOnRight           *bool                             `json:"sidebarOnRight,omitempty"`
	HiddenSidebarSections    []string                          `json:"hiddenSidebarSections,omitempty"`
	HiddenFormSections       map[string][]string               `json:"hiddenFormSections,omitempty"`
	HiddenFormFields         map[string][]string               `json:"hiddenFormFields,omitempty"`
	LastSelection            *settings.ProjectSelection        `json:"lastSelection,omitempty"`
	Warning                  string                            `json:"warning"`
}

type RecentProject struct {
	project.Project
	ModifiedAt string `json:"modifiedAt"`
	Missing    bool   `json:"missing"`
}

type RecentIdea struct {
	ProjectPath string `json:"projectPath"`
	Text        string `json:"text"`
}

type RenamedProject struct {
	Project project.Project `json:"project"`
	Recent  []RecentProject `json:"recent"`
	Warning string          `json:"warning"`
}

type UpdatedCover struct {
	Preview    string `json:"preview"`
	ModifiedAt string `json:"modifiedAt"`
}

func newProjectService(defaultDirectory, recentPath string) *ProjectService {
	return &ProjectService{
		defaultDirectory: defaultDirectory,
		recent:           recent.NewStore(recentPath),
		settings:         settings.NewStore(filepath.Join(filepath.Dir(recentPath), "project-settings")),
	}
}

func (s *ProjectService) DefaultDirectory() string {
	return s.defaultDirectory
}

func (s *ProjectService) RecentProjects() ([]RecentProject, error) {
	projects, err := s.recent.List()
	if err != nil {
		return nil, i18n.Errorf("native_recent_load_failed", err)
	}
	return recentProjectsWithFileStatus(projects), nil
}

func (s *ProjectService) RandomRecentIdea() (*RecentIdea, error) {
	projects, err := s.recent.List()
	if err != nil {
		return nil, i18n.Errorf("native_recent_load_failed", err)
	}
	// The first eligible project in a random order gives every eligible project the same chance.
	for _, index := range randv2.Perm(len(projects)) {
		path := projects[index].Path
		if _, missing := projectFileStatus(path); missing {
			continue
		}
		notes, err := project.ReadIdeaNotes(path)
		if err != nil {
			continue
		}
		notes = slices.DeleteFunc(notes, func(note project.IdeaNote) bool {
			return note.Trashed || strings.TrimSpace(note.Text) == ""
		})
		if len(notes) > 0 {
			return &RecentIdea{ProjectPath: path, Text: strings.TrimSpace(notes[randv2.IntN(len(notes))].Text)}, nil
		}
	}
	return nil, nil
}

func recentProjectsWithFileStatus(projects []project.Project) []RecentProject {
	result := make([]RecentProject, len(projects))
	for i, item := range projects {
		modifiedAt, missing := projectFileStatus(item.Path)
		result[i] = RecentProject{Project: item, ModifiedAt: modifiedAt, Missing: missing}
	}
	return result
}

func projectFileStatus(path string) (modifiedAt string, missing bool) {
	info, err := os.Stat(path)
	if err != nil {
		return "", errors.Is(err, os.ErrNotExist)
	}
	if !info.Mode().IsRegular() {
		return "", true
	}
	return info.ModTime().UTC().Format(time.RFC3339), false
}

func (s *ProjectService) SelectDirectory(directory string) (string, error) {
	return s.selectDirectory(directory, i18n.Text("native_choose_project_folder"))
}

func (s *ProjectService) selectDirectory(directory, title string) (string, error) {
	directory, err := expandHomeDirectory(directory)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(directory) {
		directory = s.defaultDirectory
	}
	return application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                title,
		ButtonText:           i18n.Text("native_choose"),
		CanChooseDirectories: true,
		CanCreateDirectories: true,
		Directory:            existingDirectory(directory),
		Window:               s.window,
	}).PromptForSingleSelection()
}

func (s *ProjectService) SelectProject() (string, error) {
	return application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:          i18n.Text("native_open_project"),
		ButtonText:     i18n.Text("native_open"),
		CanChooseFiles: true,
		Directory:      existingDirectory(s.defaultDirectory),
		Window:         s.window,
		Filters:        []application.FileFilter{{DisplayName: i18n.Text("native_project_filter"), Pattern: "*.forest;*.FOREST"}},
	}).PromptForSingleSelection()
}

func (s *ProjectService) CoverPreview(path string) (string, error) {
	return project.CoverPreview(path)
}

func (s *ProjectService) CoverOriginal(path string) (string, error) {
	return project.CoverOriginal(path)
}

func (s *ProjectService) EntityImagePreview(path, id string) (string, error) {
	return project.EntityImagePreview(path, id)
}

func (s *ProjectService) EntityPrimaryImagePreview(path, id string) (string, error) {
	return project.EntityPrimaryImagePreview(path, id)
}

func (s *ProjectService) SetEntityImagePrimaryPreview(path, id, encoded string) error {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	image, pending := s.entityImages[path][id]
	if !pending {
		return errors.New(i18n.Text("native_image_read_failed"))
	}
	updated, err := image.WithPrimaryPreview(encoded)
	if err != nil {
		return err
	}
	s.entityImages[path][id] = updated
	return nil
}

func (s *ProjectService) EntityImageOriginal(path, id string) (string, error) {
	s.archiveMu.Lock()
	image, pending := s.entityImages[path][id]
	s.archiveMu.Unlock()
	if pending {
		return image.OriginalDataURL()
	}
	return project.EntityImageOriginal(path, id)
}

type UploadedEntityImage struct {
	ID      string `json:"id"`
	Preview string `json:"preview"`
}

func (s *ProjectService) PrepareEntityImage(path, encoded string) (UploadedEntityImage, error) {
	if err := project.ValidatePath(path); err != nil {
		return UploadedEntityImage{}, err
	}
	image, err := project.PrepareEntityImage(encoded)
	if err != nil {
		return UploadedEntityImage{}, err
	}
	id := strings.ToLower(rand.Text())
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	if s.entityImages == nil {
		s.entityImages = make(map[string]map[string]project.PreparedEntityImage)
	}
	if s.entityImages[path] == nil {
		s.entityImages[path] = make(map[string]project.PreparedEntityImage)
	}
	s.entityImages[path][id] = image
	return UploadedEntityImage{ID: id, Preview: image.PreviewDataURL()}, nil
}

func (s *ProjectService) DiscardEntityImages(path string, ids []string) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	s.discardEntityImages(path, ids)
}

func (s *ProjectService) discardEntityImages(path string, ids []string) {
	pending := s.entityImages[path]
	for _, id := range ids {
		delete(pending, id)
	}
	if len(pending) == 0 {
		delete(s.entityImages, path)
	}
}

func (s *ProjectService) SelectCover(path string) (UpdatedCover, error) {
	if err := project.ValidatePath(path); err != nil {
		return UpdatedCover{}, err
	}
	imagePath, err := application.Get().Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:          i18n.Text("native_choose_cover"),
		ButtonText:     i18n.Text("native_choose"),
		CanChooseFiles: true,
		Window:         s.window,
		Filters: []application.FileFilter{{
			DisplayName: i18n.Text("native_image_filter"),
			Pattern:     "*.jpg;*.jpeg;*.png;*.gif;*.webp;*.JPG;*.JPEG;*.PNG;*.GIF;*.WEBP",
		}},
	}).PromptForSingleSelection()
	if err != nil || imagePath == "" {
		return UpdatedCover{}, err
	}
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	preview, err := project.SetCover(path, imagePath)
	if err != nil {
		return UpdatedCover{}, i18n.Errorf("native_cover_save_failed", err)
	}
	modifiedAt, _ := projectFileStatus(path)
	return UpdatedCover{Preview: preview, ModifiedAt: modifiedAt}, nil
}

func (s *ProjectService) Create(title, directory string) (OpenedProject, error) {
	useDefaultDirectory := directory == ""
	if useDefaultDirectory {
		directory = s.defaultDirectory
	}
	directory, err := expandHomeDirectory(directory)
	if err != nil {
		return OpenedProject{}, err
	}
	document, err := project.Create(title, directory, useDefaultDirectory)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(document, true), nil
}

func expandHomeDirectory(directory string) (string, error) {
	if directory != "~" && !strings.HasPrefix(directory, "~/") && !strings.HasPrefix(directory, "~"+string(filepath.Separator)) {
		return directory, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", i18n.Errorf("native_home_directory_failed", err)
	}
	return filepath.Join(home, directory[1:]), nil
}

func (s *ProjectService) Open(path string) (OpenedProject, error) {
	document, err := project.Open(path)
	if err != nil {
		return OpenedProject{}, err
	}
	return s.remember(document, false), nil
}

func (s *ProjectService) SetEditorZoom(path string, zoom int) error {
	if !validEditorZoom(zoom) {
		return errors.New(i18n.Text("native_invalid_zoom"))
	}
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.EditorZoom = zoom
	})
}

func validEditorZoom(zoom int) bool {
	switch zoom {
	case 50, 75, 90, defaultEditorZoom, 125, 150, 200:
		return true
	}
	return false
}

func (s *ProjectService) SetSidebarWidth(path string, width int) error {
	if !validSidebarWidth(width) {
		return errors.New(i18n.Text("native_invalid_sidebar_width"))
	}
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.SidebarWidth = width
	})
}

func validSidebarWidth(width int) bool {
	return width >= minSidebarWidth && width <= maxSidebarWidth
}

func (s *ProjectService) SetSidebarOnRight(path string, onRight bool) error {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	return project.SetSidebarOnRight(path, onRight)
}

func (s *ProjectService) SetHiddenSidebarSections(path string, sections []string) error {
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.HiddenSidebarSections = sections
	})
}

func (s *ProjectService) SetHiddenFormSections(path string, sections map[string][]string) error {
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.HiddenFormSections = sections
	})
}

func (s *ProjectService) SetHiddenFormFields(path string, fields map[string][]string) error {
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.HiddenFormFields = fields
	})
}

func (s *ProjectService) SetLastSelection(path string, selection *settings.ProjectSelection) error {
	return s.updateProjectSettings(path, func(preferences *settings.Project) {
		preferences.LastSelection = selection
	})
}

func (s *ProjectService) updateProjectSettings(path string, update func(*settings.Project)) error {
	if err := project.ValidatePath(path); err != nil {
		return err
	}
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	preferences, err := s.settings.ReadProject(path)
	if err != nil {
		return err
	}
	update(&preferences)
	return s.settings.WriteProject(path, preferences)
}

func (s *ProjectService) Save(path, revision string, texts []project.Text, collections []project.Collection, rootOrder []project.RootItem,
	characters []project.Character, characterGroups []project.CharacterGroup,
	locations []project.Location, locationGroups []project.LocationGroup,
	artifacts []project.Artifact, artifactGroups []project.ArtifactGroup,
	historyEvents []project.HistoryEvent, historyEventGroups []project.HistoryEventGroup, workspaceOrder map[string][]string,
	imageIDs []string, ideaNotes []project.IdeaNote,
	culturalPhenomena []project.CulturalPhenomenon, culturalPhenomenonGroups []project.CulturalPhenomenonGroup,
) (string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	entityImages := make(map[string]project.PreparedEntityImage, len(imageIDs))
	for _, id := range imageIDs {
		if image, ok := s.entityImages[path][id]; ok {
			entityImages[id] = image
		}
	}
	updated, err := project.Save(path, revision, texts, collections, rootOrder, characters, characterGroups, locations, locationGroups,
		artifacts, artifactGroups, historyEvents, historyEventGroups, project.SaveOptions{
			WorkspaceOrder:           workspaceOrder,
			EntityImages:             entityImages,
			IdeaNotes:                &ideaNotes,
			CulturalPhenomena:        &culturalPhenomena,
			CulturalPhenomenonGroups: &culturalPhenomenonGroups,
		})
	if err != nil {
		return "", i18n.Errorf("native_project_save_failed", err)
	}
	s.discardEntityImages(path, imageIDs)
	return updated, nil
}

func (s *ProjectService) Reveal(path string) error {
	if err := project.ValidatePath(path); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New(i18n.Text("native_project_file_missing"))
	}
	if err != nil {
		return i18n.Errorf("native_project_stat_failed", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New(i18n.Text("native_not_a_project_file"))
	}
	if err := showFileInFileManager(path); err != nil {
		return i18n.Errorf("native_project_reveal_failed", err)
	}
	return nil
}

func (s *ProjectService) Duplicate(path string) (string, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()

	copy, err := project.Duplicate(path)
	if err != nil {
		return "", i18n.Errorf("native_project_copy_failed", err)
	}
	var warnings []string
	if err := s.recent.Remember(copy); err != nil {
		warnings = append(warnings, i18n.Format("native_project_copy_recent_warning", copy.Path, err))
	}
	preferences, err := s.settings.ReadProject(path)
	if err == nil {
		err = s.settings.WriteProject(copy.Path, preferences)
	}
	if err != nil {
		warnings = append(warnings, i18n.Format("native_project_copy_settings_warning", err))
	}
	return strings.Join(warnings, "\n"), nil
}

func (s *ProjectService) RemoveFromRecent(path string) error {
	err := s.recent.Update(func(projects []project.Project) ([]project.Project, error) {
		return slices.DeleteFunc(projects, func(item project.Project) bool { return item.Path == path }), nil
	})
	if err != nil {
		return i18n.Errorf("native_recent_remove_failed", err)
	}
	return nil
}

func (s *ProjectService) Delete(path string) (string, error) {
	if err := project.ValidatePath(path); err != nil {
		return "", err
	}
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()

	removed := false
	err := s.recent.Update(func(projects []project.Project) ([]project.Project, error) {
		index, err := recentProjectIndex(projects, path)
		if err != nil {
			return nil, err
		}
		if err := project.Delete(path); err != nil {
			return nil, i18n.Errorf("native_project_delete_failed", err)
		}
		removed = true
		return slices.Delete(projects, index, index+1), nil
	})
	if !removed {
		return "", err
	}
	var warnings []string
	if err != nil {
		warnings = append(warnings, i18n.Format("native_project_delete_recent_warning", err))
	}
	if err := s.settings.RemoveProject(path); err != nil {
		warnings = append(warnings, i18n.Format("native_project_delete_settings_warning", err))
	}
	return strings.Join(warnings, "\n"), nil
}

func (s *ProjectService) Rename(path, title string) (RenamedProject, error) {
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()

	var result RenamedProject
	err := s.recent.Update(func(projects []project.Project) ([]project.Project, error) {
		index, err := recentProjectIndex(projects, path)
		if err != nil {
			return nil, err
		}
		renamed, err := project.Rename(path, title)
		if err != nil {
			return nil, i18n.Errorf("native_project_rename_failed", err)
		}
		updated := make([]project.Project, 0, len(projects))
		for i, item := range projects {
			if i == index {
				updated = append(updated, renamed)
			} else if item.Path != renamed.Path {
				updated = append(updated, item)
			}
		}
		result = RenamedProject{Project: renamed, Recent: recentProjectsWithFileStatus(updated)}
		return updated, nil
	})
	if result.Recent == nil {
		return result, err
	}
	var warnings []string
	if err != nil {
		warnings = append(warnings, i18n.Format("native_project_rename_recent_warning", err))
	}
	if err := s.settings.RenameProject(path, result.Project.Path); err != nil {
		warnings = append(warnings, i18n.Format("native_project_rename_settings_warning", err))
	}
	result.Warning = strings.Join(warnings, "\n")
	return result, nil
}

func recentProjectIndex(projects []project.Project, path string) (int, error) {
	index := slices.IndexFunc(projects, func(item project.Project) bool { return item.Path == path })
	if index < 0 {
		return -1, errors.New(i18n.Text("native_project_no_longer_recent"))
	}
	return index, nil
}

func (s *ProjectService) CloseProject(quit bool) {
	s.archiveMu.Lock()
	s.entityImages = nil
	s.archiveMu.Unlock()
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

func (s *ProjectService) remember(document project.Document, isNew bool) OpenedProject {
	s.projectOpen.Store(true)
	opened := OpenedProject{
		Project: document.Project, Texts: document.Texts, Collections: document.Collections, RootOrder: document.RootOrder,
		WorkspaceOrder: document.WorkspaceOrder,
		Characters:     document.Characters, CharacterGroups: document.CharacterGroups,
		Locations: document.Locations, LocationGroups: document.LocationGroups,
		CulturalPhenomena: document.CulturalPhenomena, CulturalPhenomenonGroups: document.CulturalPhenomenonGroups,
		Artifacts: document.Artifacts, ArtifactGroups: document.ArtifactGroups,
		HistoryEvents: document.HistoryEvents, HistoryEventGroups: document.HistoryEventGroups,
		IdeaNotes: document.IdeaNotes,
		Revision:  document.Revision, EditorZoom: defaultEditorZoom, SidebarWidth: defaultSidebarWidth,
		SidebarOnRight: document.SidebarOnRight,
	}
	var warnings []string
	if isNew {
		if err := s.settings.RemoveProject(document.Project.Path); err != nil {
			warnings = append(warnings, i18n.Format("native_project_settings_reset_warning", err))
		}
	} else {
		preferences, err := s.settings.ReadProject(document.Project.Path)
		if err != nil {
			warnings = append(warnings, i18n.Format("native_project_settings_read_warning", err))
		} else {
			if validEditorZoom(preferences.EditorZoom) {
				opened.EditorZoom = preferences.EditorZoom
			}
			if validSidebarWidth(preferences.SidebarWidth) {
				opened.SidebarWidth = preferences.SidebarWidth
			}
			opened.HiddenSidebarSections = preferences.HiddenSidebarSections
			opened.HiddenFormSections = preferences.HiddenFormSections
			opened.HiddenFormFields = preferences.HiddenFormFields
			opened.LastSelection = preferences.LastSelection
		}
	}
	if err := s.recent.Remember(document.Project); err != nil {
		warnings = append(warnings, i18n.Format("native_recent_save_warning", err))
	}
	opened.Warning = strings.Join(warnings, "\n")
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
