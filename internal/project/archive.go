package project

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"changeme/internal/i18n"
)

const (
	projectExtension = ".forest"
	manifestName     = "manifest.json"
	maxManifestSize  = 16 * 1024 * 1024
	maxTextSize      = 16 * 1024 * 1024
)

type Project struct {
	Title string `json:"title"`
	Path  string `json:"path"`
}

type TextKind string

const (
	TextKindShortStory  TextKind = "short_story"
	TextKindNovella     TextKind = "novella"
	TextKindNovel       TextKind = "novel"
	TextKindScreenplay  TextKind = "screenplay"
	TextKindTranslation TextKind = "translation"
	TextKindUnspecified TextKind = "unspecified"
)

type Text struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Kind              TextKind `json:"kind"`
	HTML              string   `json:"html"`
	CollectionOnly    bool     `json:"collectionOnly,omitempty"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

type CollectionKind string

const (
	CollectionKindCompilation CollectionKind = "compilation"
	CollectionKindCycle       CollectionKind = "cycle"
)

type Collection struct {
	ID                string         `json:"id"`
	Title             string         `json:"title"`
	Kind              CollectionKind `json:"kind"`
	TextIDs           []string       `json:"textIds"`
	ParentID          string         `json:"parentId,omitempty"`
	ImageID           string         `json:"imageId,omitempty"`
	ImageIDs          []string       `json:"imageIds,omitempty"`
	PrimaryImageID    *string        `json:"primaryImageId,omitempty"`
	Trashed           bool           `json:"trashed,omitempty"`
	TrashedWithParent bool           `json:"trashedWithParent,omitempty"`
}

type RootItem struct {
	ID         string `json:"id"`
	Collection bool   `json:"collection,omitempty"`
}

type Document struct {
	Project                  Project
	Texts                    []Text
	Collections              []Collection
	RootOrder                []RootItem
	WorkspaceOrder           map[string][]string
	SidebarOnRight           *bool
	Characters               []Character
	CharacterGroups          []CharacterGroup
	Locations                []Location
	LocationGroups           []LocationGroup
	CulturalPhenomena        []CulturalPhenomenon
	CulturalPhenomenonGroups []CulturalPhenomenonGroup
	Artifacts                []Artifact
	ArtifactGroups           []ArtifactGroup
	HistoryEvents            []HistoryEvent
	HistoryEventGroups       []HistoryEventGroup
	IdeaNotes                []IdeaNote
	Revision                 string
}

type textEntry struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Kind              TextKind `json:"kind"`
	CollectionOnly    bool     `json:"collectionOnly,omitempty"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func (text textEntry) filename() string {
	return "texts/" + text.ID + ".html"
}

type projectManifest struct {
	Title                    string                    `json:"title"`
	Revision                 string                    `json:"revision"`
	Texts                    []textEntry               `json:"texts"`
	Collections              []Collection              `json:"collections"`
	RootOrder                []RootItem                `json:"rootOrder"`
	WorkspaceOrder           map[string][]string       `json:"workspaceOrder,omitempty"`
	SidebarOnRight           *bool                     `json:"sidebarOnRight,omitempty"`
	Characters               []Character               `json:"characters,omitempty"`
	CharacterGroups          []CharacterGroup          `json:"characterGroups,omitempty"`
	Locations                []Location                `json:"locations,omitempty"`
	LocationGroups           []LocationGroup           `json:"locationGroups,omitempty"`
	CulturalPhenomena        []CulturalPhenomenon      `json:"culturalPhenomena,omitempty"`
	CulturalPhenomenonGroups []CulturalPhenomenonGroup `json:"culturalPhenomenonGroups,omitempty"`
	Artifacts                []Artifact                `json:"artifacts,omitempty"`
	ArtifactGroups           []ArtifactGroup           `json:"artifactGroups,omitempty"`
	HistoryEvents            []HistoryEvent            `json:"historyEvents,omitempty"`
	HistoryEventGroups       []HistoryEventGroup       `json:"historyEventGroups,omitempty"`
	IdeaNotes                []IdeaNote                `json:"ideaNotes,omitempty"`
}

func Create(title, directory string, createDirectory bool) (Document, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Document{}, errors.New(i18n.Text("native_project_title_required"))
	}
	directory = filepath.Clean(directory)
	if !filepath.IsAbs(directory) {
		return Document{}, errors.New(i18n.Text("native_absolute_project_directory_required"))
	}
	if !createDirectory {
		if err := checkProjectDirectory(directory); err != nil {
			return Document{}, err
		}
	}

	texts := []Text{}
	collections := []Collection{}
	metadata, err := makeManifest(title, texts, collections, []RootItem{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		return Document{}, err
	}
	var archive bytes.Buffer
	if err := writeProjectArchive(&archive, metadata, texts, nil, nil); err != nil {
		return Document{}, i18n.Errorf("native_project_prepare_failed", err)
	}
	if createDirectory {
		if err := os.MkdirAll(directory, 0755); err != nil {
			return Document{}, i18n.Errorf("native_project_mkdir_failed", err)
		}
	}

	path := filepath.Join(directory, projectFilename(title))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return Document{}, i18n.Errorf("native_filename_exists", filepath.Base(path))
	}
	if err != nil {
		return Document{}, i18n.Errorf("native_project_create_failed", err)
	}
	_, writeErr := file.Write(archive.Bytes())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return Document{}, i18n.Errorf("native_project_write_failed", err)
	}
	return Document{
		Project:     Project{Title: title, Path: path},
		Texts:       texts,
		Collections: collections,
		RootOrder:   metadata.RootOrder,
		Revision:    metadata.Revision,
	}, nil
}

func checkProjectDirectory(directory string) error {
	info, err := os.Stat(directory)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New(i18n.Text("native_project_folder_missing"))
	}
	if err != nil {
		return i18n.Errorf("native_project_folder_stat_failed", err)
	}
	if !info.IsDir() {
		return errors.New(i18n.Text("native_project_folder_is_file"))
	}
	return nil
}

func ValidatePath(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return errors.New(i18n.Text("native_invalid_project_path"))
	}
	return nil
}

func projectFilename(title string) string {
	return Filename(title, projectExtension, i18n.Text("native_untitled_project_filename"))
}

func Filename(title, extension, fallback string) string {
	stem := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, title)
	stem = strings.Trim(stem, ". ")
	if stem == "" {
		stem = fallback
	}
	name := stem + extension
	if !filepath.IsLocal(name) {
		return fallback + " " + name
	}
	return name
}

func makeManifest(title string, texts []Text, collections []Collection, rootOrder []RootItem,
	characters []Character, characterGroups []CharacterGroup, locations []Location, locationGroups []LocationGroup,
	artifacts []Artifact, artifactGroups []ArtifactGroup, historyEvents []HistoryEvent, historyEventGroups []HistoryEventGroup,
	ideaNotes []IdeaNote, culturalPhenomena []CulturalPhenomenon, culturalPhenomenonGroups []CulturalPhenomenonGroup,
) (projectManifest, error) {
	metadata := projectManifest{
		Title:                    title,
		Revision:                 rand.Text(),
		Texts:                    make([]textEntry, 0, len(texts)),
		Collections:              make([]Collection, 0, len(collections)),
		RootOrder:                rootOrder,
		Characters:               make([]Character, 0, len(characters)),
		CharacterGroups:          make([]CharacterGroup, 0, len(characterGroups)),
		Locations:                make([]Location, 0, len(locations)),
		LocationGroups:           make([]LocationGroup, 0, len(locationGroups)),
		CulturalPhenomena:        make([]CulturalPhenomenon, 0, len(culturalPhenomena)),
		CulturalPhenomenonGroups: make([]CulturalPhenomenonGroup, 0, len(culturalPhenomenonGroups)),
		Artifacts:                make([]Artifact, 0, len(artifacts)),
		ArtifactGroups:           make([]ArtifactGroup, 0, len(artifactGroups)),
		HistoryEvents:            make([]HistoryEvent, 0, len(historyEvents)),
		HistoryEventGroups:       make([]HistoryEventGroup, 0, len(historyEventGroups)),
		IdeaNotes:                ideaNotes,
	}
	for _, text := range texts {
		if len(text.HTML) > maxTextSize {
			return projectManifest{}, i18n.Errorf("native_work_too_large", text.Title)
		}
		metadata.Texts = append(metadata.Texts, textEntry{
			ID: text.ID, Title: strings.TrimSpace(text.Title), Kind: text.Kind, CollectionOnly: text.CollectionOnly, Trashed: text.Trashed,
			TrashedWithParent: text.TrashedWithParent,
		})
	}
	for _, collection := range collections {
		collection.Title = strings.TrimSpace(collection.Title)
		if collection.TextIDs == nil {
			collection.TextIDs = []string{}
		}
		metadata.Collections = append(metadata.Collections, collection)
	}
	for _, character := range characters {
		character.Name = strings.TrimSpace(character.Name)
		metadata.Characters = append(metadata.Characters, character)
	}
	for _, group := range characterGroups {
		group.Title = strings.TrimSpace(group.Title)
		if group.CharacterIDs == nil {
			group.CharacterIDs = []string{}
		}
		metadata.CharacterGroups = append(metadata.CharacterGroups, group)
	}
	for _, location := range locations {
		location.Title = strings.TrimSpace(location.Title)
		metadata.Locations = append(metadata.Locations, location)
	}
	for _, group := range locationGroups {
		group.Title = strings.TrimSpace(group.Title)
		if group.LocationIDs == nil {
			group.LocationIDs = []string{}
		}
		metadata.LocationGroups = append(metadata.LocationGroups, group)
	}
	for _, phenomenon := range culturalPhenomena {
		phenomenon.Title = strings.TrimSpace(phenomenon.Title)
		metadata.CulturalPhenomena = append(metadata.CulturalPhenomena, phenomenon)
	}
	for _, group := range culturalPhenomenonGroups {
		group.Title = strings.TrimSpace(group.Title)
		if group.PhenomenonIDs == nil {
			group.PhenomenonIDs = []string{}
		}
		metadata.CulturalPhenomenonGroups = append(metadata.CulturalPhenomenonGroups, group)
	}
	for _, artifact := range artifacts {
		artifact.Title = strings.TrimSpace(artifact.Title)
		metadata.Artifacts = append(metadata.Artifacts, artifact)
	}
	for _, group := range artifactGroups {
		group.Title = strings.TrimSpace(group.Title)
		if group.ArtifactIDs == nil {
			group.ArtifactIDs = []string{}
		}
		metadata.ArtifactGroups = append(metadata.ArtifactGroups, group)
	}
	for _, event := range historyEvents {
		event.Title = strings.TrimSpace(event.Title)
		metadata.HistoryEvents = append(metadata.HistoryEvents, event)
	}
	for _, group := range historyEventGroups {
		group.Title = strings.TrimSpace(group.Title)
		if group.EventIDs == nil {
			group.EventIDs = []string{}
		}
		metadata.HistoryEventGroups = append(metadata.HistoryEventGroups, group)
	}
	return metadata, metadata.validateContents()
}

func (metadata projectManifest) validateRootOrder(activeLinks map[string]bool, collectionsByID map[string]Collection) error {
	if metadata.RootOrder == nil {
		return errors.New(i18n.Text("native_manifest_order_missing"))
	}
	remaining := make(map[RootItem]bool, len(metadata.Texts)+len(metadata.Collections))
	// An item in the trash may keep its position. Older archives may omit it.
	for _, text := range metadata.Texts {
		if !text.CollectionOnly || !activeLinks[text.ID] {
			remaining[RootItem{ID: text.ID}] = !text.Trashed
		}
	}
	for _, collection := range metadata.Collections {
		if collection.ParentID == "" || collectionsByID[collection.ParentID].Trashed {
			remaining[RootItem{ID: collection.ID, Collection: true}] = !collection.Trashed
		}
	}
	for _, item := range metadata.RootOrder {
		if _, ok := remaining[item]; !ok {
			return errors.New(i18n.Text("native_manifest_order_invalid"))
		}
		delete(remaining, item)
	}
	for _, required := range remaining {
		if required {
			return errors.New(i18n.Text("native_manifest_order_incomplete"))
		}
	}
	return nil
}

func (metadata projectManifest) validateContents() error {
	texts, collections := metadata.Texts, metadata.Collections
	textIDs := make(map[string]bool, len(texts))
	for _, text := range texts {
		if !validItemID(text.ID) {
			return errors.New(i18n.Text("native_archive_work_id_invalid"))
		}
		if textIDs[text.ID] {
			return errors.New(i18n.Text("native_archive_work_id_duplicate"))
		}
		if strings.TrimSpace(text.Title) == "" {
			return errors.New(i18n.Text("native_work_title_required"))
		}
		switch text.Kind {
		case TextKindShortStory, TextKindNovella, TextKindNovel, TextKindScreenplay, TextKindTranslation, TextKindUnspecified:
		default:
			return i18n.Errorf("native_invalid_work_type", text.Title)
		}
		textIDs[text.ID] = true
	}
	collectionsByID := make(map[string]Collection, len(collections))
	linkedTexts := make(map[string]bool, len(texts))
	activeLinks := make(map[string]bool, len(texts))
	for _, collection := range collections {
		if _, exists := collectionsByID[collection.ID]; !validItemID(collection.ID) || exists {
			return errors.New(i18n.Text("native_archive_collection_id_invalid"))
		}
		collectionsByID[collection.ID] = collection
		if strings.TrimSpace(collection.Title) == "" {
			return errors.New(i18n.Text("native_collection_title_required"))
		}
		switch collection.Kind {
		case CollectionKindCompilation, CollectionKindCycle:
		default:
			return i18n.Errorf("native_invalid_collection_type", collection.Title)
		}
		members := make(map[string]bool, len(collection.TextIDs))
		for _, id := range collection.TextIDs {
			if !textIDs[id] || members[id] {
				return i18n.Errorf("native_collection_work_reference_invalid", collection.Title)
			}
			members[id] = true
			linkedTexts[id] = true
			if !collection.Trashed {
				activeLinks[id] = true
			}
		}
	}
	if id := invalidFolderParent(collectionsByID, func(collection Collection) string { return collection.ParentID }); id != "" {
		return i18n.Errorf("native_collection_parent_invalid", collectionsByID[id].Title)
	}
	for _, text := range texts {
		if !text.Trashed && text.CollectionOnly && !linkedTexts[text.ID] {
			return i18n.Errorf("native_work_requires_collection", text.Title)
		}
	}
	if err := metadata.validateRootOrder(activeLinks, collectionsByID); err != nil {
		return err
	}
	if err := validateCharacters(metadata.Characters, metadata.CharacterGroups); err != nil {
		return err
	}
	if err := validateLocations(metadata.Locations, metadata.LocationGroups); err != nil {
		return err
	}
	if err := validateCulture(metadata.CulturalPhenomena, metadata.CulturalPhenomenonGroups); err != nil {
		return err
	}
	if err := validateArtifacts(metadata.Artifacts, metadata.ArtifactGroups, metadata.Characters, metadata.CharacterGroups); err != nil {
		return err
	}
	if err := validateIdeaNotes(metadata.IdeaNotes); err != nil {
		return err
	}
	return validateHistory(metadata.HistoryEvents, metadata.HistoryEventGroups)
}

// Follow each parent chain once, including folders in the trash.
func invalidFolderParent[F any](folders map[string]F, parentID func(F) string) string {
	visitedFrom := make(map[string]string, len(folders))
	for id := range folders {
		for current := id; ; {
			if start, visited := visitedFrom[current]; visited {
				if start == id {
					return current
				}
				break
			}
			visitedFrom[current] = id
			parent := parentID(folders[current])
			if parent == "" {
				break
			}
			if _, exists := folders[parent]; !exists {
				return current
			}
			current = parent
		}
	}
	return ""
}

func validItemID(id string) bool {
	return id != "" && len(id) <= 64 && strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) < 0
}

func writeProjectArchive(out io.Writer, metadata projectManifest, texts []Text, extra []*zip.File, assets map[string][]byte) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	return writeArchiveContents(out, data, texts, extra, assets)
}

func writeArchiveContents(out io.Writer, data []byte, texts []Text, extra []*zip.File, assets map[string][]byte) error {
	if len(data) > maxManifestSize {
		return errors.New(i18n.Text("native_project_metadata_too_large"))
	}
	archive := zip.NewWriter(out)
	manifest, err := archive.Create(manifestName)
	if err != nil {
		return err
	}
	if _, err := manifest.Write(data); err != nil {
		return err
	}
	for _, text := range texts {
		entry, err := archive.Create(textEntry{ID: text.ID}.filename())
		if err != nil {
			return err
		}
		if _, err := io.WriteString(entry, text.HTML); err != nil {
			return err
		}
	}
	for _, entry := range extra {
		if err := archive.Copy(entry); err != nil {
			return err
		}
	}
	for name, data := range assets {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err := entry.Write(data); err != nil {
			return err
		}
	}
	return archive.Close()
}

func Open(path string) (Document, error) {
	if !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return Document{}, errors.New(i18n.Text("native_forester_file_required"))
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return Document{}, err
	}
	archive, err := zip.OpenReader(path)
	if archive != nil {
		defer archive.Close()
	}
	if errors.Is(err, os.ErrNotExist) {
		return Document{}, errors.New(i18n.Text("native_project_file_moved"))
	}
	if err != nil {
		return Document{}, i18n.Errorf("native_archive_open_failed", err)
	}
	entries, err := indexArchive(&archive.Reader)
	if err != nil {
		return Document{}, err
	}
	metadata, err := readManifest(entries)
	if err != nil {
		return Document{}, err
	}
	texts := make([]Text, 0, len(metadata.Texts))
	for _, text := range metadata.Texts {
		data, err := readArchiveEntry(entries, text.filename(), maxTextSize)
		if err != nil {
			return Document{}, i18n.Errorf("native_work_open_failed", text.Title, err)
		}
		texts = append(texts, Text{
			ID: text.ID, Title: text.Title, Kind: text.Kind, HTML: string(data), CollectionOnly: text.CollectionOnly, Trashed: text.Trashed,
			TrashedWithParent: text.TrashedWithParent,
		})
	}
	return Document{
		Project:                  Project{Title: metadata.Title, Path: path},
		Texts:                    texts,
		Collections:              metadata.Collections,
		RootOrder:                metadata.RootOrder,
		WorkspaceOrder:           metadata.WorkspaceOrder,
		SidebarOnRight:           metadata.SidebarOnRight,
		Characters:               metadata.Characters,
		CharacterGroups:          metadata.CharacterGroups,
		Locations:                metadata.Locations,
		LocationGroups:           metadata.LocationGroups,
		CulturalPhenomena:        metadata.CulturalPhenomena,
		CulturalPhenomenonGroups: metadata.CulturalPhenomenonGroups,
		Artifacts:                metadata.Artifacts,
		ArtifactGroups:           metadata.ArtifactGroups,
		HistoryEvents:            metadata.HistoryEvents,
		HistoryEventGroups:       metadata.HistoryEventGroups,
		IdeaNotes:                metadata.IdeaNotes,
		Revision:                 metadata.Revision,
	}, nil
}

func indexArchive(archive *zip.Reader) (map[string]*zip.File, error) {
	entries := make(map[string]*zip.File, len(archive.File))
	for _, entry := range archive.File {
		if entries[entry.Name] != nil {
			return nil, i18n.Errorf("native_archive_entry_duplicate", entry.Name)
		}
		entries[entry.Name] = entry
	}
	return entries, nil
}

func readArchiveEntry(entries map[string]*zip.File, name string, limit int64) ([]byte, error) {
	entry := entries[name]
	if entry == nil || entry.FileInfo().IsDir() {
		return nil, i18n.Errorf("native_archive_entry_missing", name)
	}
	if entry.UncompressedSize64 > uint64(limit) {
		return nil, i18n.Errorf("native_archive_entry_too_large", name)
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, i18n.Errorf("native_archive_entry_open_failed", name, err)
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, i18n.Errorf("native_archive_entry_read_failed", name, err)
	}
	if int64(len(data)) > limit {
		return nil, i18n.Errorf("native_archive_entry_too_large", name)
	}
	return data, nil
}

func readManifest(entries map[string]*zip.File) (projectManifest, error) {
	data, err := readArchiveEntry(entries, manifestName, maxManifestSize)
	if err != nil {
		return projectManifest{}, err
	}
	var metadata projectManifest
	if err := json.Unmarshal(data, &metadata); err != nil {
		return projectManifest{}, i18n.Errorf("native_manifest_read_failed", err)
	}
	metadata.Title = strings.TrimSpace(metadata.Title)
	if metadata.Title == "" {
		return projectManifest{}, errors.New(i18n.Text("native_manifest_title_missing"))
	}
	if metadata.Revision == "" {
		return projectManifest{}, errors.New(i18n.Text("native_manifest_revision_missing"))
	}
	if metadata.Texts == nil {
		return projectManifest{}, errors.New(i18n.Text("native_manifest_works_missing"))
	}
	return metadata, metadata.validateContents()
}
