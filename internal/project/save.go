package project

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"changeme/internal/i18n"
)

const ErrChanged = i18n.Error("native_project_changed_on_disk")

type editableProjectArchive struct {
	path     string
	file     *os.File
	info     os.FileInfo
	archive  *zip.Reader
	entries  map[string]*zip.File
	manifest projectManifest
}

func openEditableProjectArchive(path string) (_ *editableProjectArchive, err error) {
	if err := ValidatePath(path); err != nil {
		return nil, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	source, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = source.Close()
		}
	}()
	info, err := source.Stat()
	if err != nil {
		return nil, err
	}
	archive, err := zip.NewReader(source, info.Size())
	if err != nil {
		return nil, err
	}
	entries, err := indexArchive(archive)
	if err != nil {
		return nil, err
	}
	manifest, err := readManifest(entries)
	if err != nil {
		return nil, err
	}
	return &editableProjectArchive{path: path, file: source, info: info, archive: archive, entries: entries, manifest: manifest}, nil
}

type SaveOptions struct {
	WorkspaceOrder           map[string][]string
	EntityImages             map[string]PreparedEntityImage
	IdeaNotes                *[]IdeaNote                // nil preserves the existing notes
	CulturalPhenomena        *[]CulturalPhenomenon      // nil preserves the existing phenomena
	CulturalPhenomenonGroups *[]CulturalPhenomenonGroup // nil preserves the existing groups
}

func Save(path, revision string, texts []Text, collections []Collection, rootOrder []RootItem,
	characters []Character, characterGroups []CharacterGroup, locations []Location, locationGroups []LocationGroup,
	artifacts []Artifact, artifactGroups []ArtifactGroup, historyEvents []HistoryEvent, historyEventGroups []HistoryEventGroup,
	options ...SaveOptions,
) (string, error) {
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return "", err
	}
	defer source.file.Close()
	previous := source.manifest
	if previous.Revision != revision {
		return "", ErrChanged
	}
	workspaceOrder := previous.WorkspaceOrder
	ideaNotes := previous.IdeaNotes
	culturalPhenomena := previous.CulturalPhenomena
	culturalPhenomenonGroups := previous.CulturalPhenomenonGroups
	var images map[string]PreparedEntityImage
	if len(options) > 0 {
		workspaceOrder = options[0].WorkspaceOrder
		images = options[0].EntityImages
		if options[0].IdeaNotes != nil {
			ideaNotes = *options[0].IdeaNotes
		}
		if options[0].CulturalPhenomena != nil {
			culturalPhenomena = *options[0].CulturalPhenomena
		}
		if options[0].CulturalPhenomenonGroups != nil {
			culturalPhenomenonGroups = *options[0].CulturalPhenomenonGroups
		}
	}
	metadata, err := makeManifest(previous.Title, texts, collections, rootOrder, characters, characterGroups, locations, locationGroups,
		artifacts, artifactGroups, historyEvents, historyEventGroups, ideaNotes, culturalPhenomena, culturalPhenomenonGroups)
	if err != nil {
		return "", err
	}
	metadata.WorkspaceOrder = workspaceOrder
	metadata.SidebarOnRight = previous.SidebarOnRight
	added, err := source.prepareEntityImages(metadata, images)
	if err != nil {
		return "", err
	}
	delete(source.entries, manifestName)
	for _, text := range previous.Texts {
		delete(source.entries, text.filename())
	}
	for _, text := range metadata.Texts {
		if source.entries[text.filename()] != nil {
			return "", i18n.Errorf("native_archive_path_in_use", text.filename())
		}
	}
	var extra []*zip.File
	for _, entry := range source.archive.File {
		if source.entries[entry.Name] != nil {
			extra = append(extra, entry)
		}
	}
	if err := source.replace(func(out io.Writer) error {
		return writeProjectArchive(out, metadata, texts, extra, added)
	}); err != nil {
		return "", err
	}
	return metadata.Revision, nil
}

func SetSidebarOnRight(path string, onRight bool) error {
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return err
	}
	defer source.file.Close()
	if saved := source.manifest.SidebarOnRight; saved != nil && *saved == onRight {
		return nil
	}
	// Sidebar placement is independent of the content revision.
	return source.replace(func(out io.Writer) error {
		return source.writeWithManifest(out, func(manifest map[string]json.RawMessage) {
			manifest["sidebarOnRight"], _ = json.Marshal(onRight)
		})
	})
}

func (source *editableProjectArchive) writeWithManifest(out io.Writer, update func(map[string]json.RawMessage)) error {
	data, err := readArchiveEntry(source.entries, manifestName, maxManifestSize)
	if err != nil {
		return err
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	update(manifest)
	updated, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	var retained []*zip.File
	for _, entry := range source.archive.File {
		if entry.Name != manifestName {
			retained = append(retained, entry)
		}
	}
	return writeArchiveContents(out, updated, nil, retained, nil)
}

func (source *editableProjectArchive) replace(write func(io.Writer) error) error {
	staged, err := source.stage(filepath.Dir(source.path), write)
	if err != nil {
		return err
	}
	defer os.Remove(staged)
	return os.Rename(staged, source.path)
}

func (source *editableProjectArchive) stage(directory string, write func(io.Writer) error) (_ string, err error) {
	temp, err := os.CreateTemp(directory, ".forester-*.forest")
	if err != nil {
		return "", err
	}
	defer func() {
		_ = temp.Close()
		if err != nil {
			_ = os.Remove(temp.Name())
		}
	}()
	if err := temp.Chmod(source.info.Mode().Perm()); err != nil {
		return "", err
	}
	if err := write(temp); err != nil {
		return "", err
	}
	if err := errors.Join(temp.Sync(), temp.Close(), source.file.Close()); err != nil {
		return "", err
	}
	if err := source.checkUnchanged(); err != nil {
		return "", err
	}
	return temp.Name(), nil
}

func (source *editableProjectArchive) checkUnchanged() error {
	currentInfo, err := os.Stat(source.path)
	if err != nil {
		return err
	}
	info := source.info
	if !os.SameFile(info, currentInfo) || info.Size() != currentInfo.Size() || !info.ModTime().Equal(currentInfo.ModTime()) {
		return ErrChanged
	}
	return nil
}
