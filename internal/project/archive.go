package project

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	projectExtension = ".fst"
	manifestName     = "manifest.json"
	maxManifestSize  = 64 * 1024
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
	TextKindUnspecified TextKind = "unspecified"
)

type Text struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Kind           TextKind `json:"kind"`
	HTML           string   `json:"html"`
	CollectionOnly bool     `json:"collectionOnly,omitempty"`
	Trashed        bool     `json:"trashed,omitempty"`
}

type CollectionKind string

const (
	CollectionKindCompilation CollectionKind = "compilation"
	CollectionKindCycle       CollectionKind = "cycle"
)

type Collection struct {
	ID      string         `json:"id"`
	Title   string         `json:"title"`
	Kind    CollectionKind `json:"kind"`
	TextIDs []string       `json:"textIds"`
	Trashed bool           `json:"trashed,omitempty"`
}

type RootItem struct {
	ID         string `json:"id"`
	Collection bool   `json:"collection,omitempty"`
}

type Document struct {
	Project     Project
	Texts       []Text
	Collections []Collection
	RootOrder   []RootItem
	Revision    string
}

type textEntry struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Kind           TextKind `json:"kind"`
	CollectionOnly bool     `json:"collectionOnly,omitempty"`
	Trashed        bool     `json:"trashed,omitempty"`
}

func (text textEntry) filename() string {
	return "texts/" + text.ID + ".html"
}

type projectManifest struct {
	Title       string       `json:"title"`
	Revision    string       `json:"revision"`
	Texts       []textEntry  `json:"texts"`
	Collections []Collection `json:"collections"`
	RootOrder   []RootItem   `json:"rootOrder"`
}

func Create(title, directory string, createDirectory bool) (Document, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Document{}, errors.New("введите название проекта")
	}
	directory = filepath.Clean(directory)
	if !filepath.IsAbs(directory) {
		return Document{}, errors.New("укажите абсолютный путь к папке проекта")
	}
	if !createDirectory {
		if err := checkProjectDirectory(directory); err != nil {
			return Document{}, err
		}
	}

	texts := []Text{}
	collections := []Collection{}
	metadata, err := makeManifest(title, texts, collections, []RootItem{})
	if err != nil {
		return Document{}, err
	}
	var archive bytes.Buffer
	if err := writeProjectArchive(&archive, metadata, texts, nil); err != nil {
		return Document{}, fmt.Errorf("не удалось подготовить файл проекта: %w", err)
	}
	if createDirectory {
		if err := os.MkdirAll(directory, 0755); err != nil {
			return Document{}, fmt.Errorf("не удалось создать папку проекта: %w", err)
		}
	}

	path := filepath.Join(directory, projectFilename(title))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return Document{}, fmt.Errorf("файл %q уже существует в этой папке", filepath.Base(path))
	}
	if err != nil {
		return Document{}, fmt.Errorf("не удалось создать файл проекта: %w", err)
	}
	_, writeErr := file.Write(archive.Bytes())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return Document{}, fmt.Errorf("не удалось записать файл проекта: %w", err)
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
		return errors.New("указанная папка проекта не существует")
	}
	if err != nil {
		return fmt.Errorf("не удалось проверить папку проекта: %w", err)
	}
	if !info.IsDir() {
		return errors.New("указанный путь ведёт к файлу. Укажите папку проекта")
	}
	return nil
}

func ValidatePath(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return errors.New("неверный путь к файлу проекта")
	}
	return nil
}

func projectFilename(title string) string {
	return Filename(title, projectExtension, "Проект")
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

func makeManifest(title string, texts []Text, collections []Collection, rootOrder []RootItem) (projectManifest, error) {
	metadata := projectManifest{
		Title:       title,
		Revision:    rand.Text(),
		Texts:       make([]textEntry, 0, len(texts)),
		Collections: make([]Collection, 0, len(collections)),
		RootOrder:   rootOrder,
	}
	for _, text := range texts {
		if len(text.HTML) > maxTextSize {
			return projectManifest{}, fmt.Errorf("текст произведения %q слишком большой", text.Title)
		}
		metadata.Texts = append(metadata.Texts, textEntry{
			ID: text.ID, Title: strings.TrimSpace(text.Title), Kind: text.Kind, CollectionOnly: text.CollectionOnly, Trashed: text.Trashed,
		})
	}
	for _, collection := range collections {
		collection.Title = strings.TrimSpace(collection.Title)
		if collection.TextIDs == nil {
			collection.TextIDs = []string{}
		}
		metadata.Collections = append(metadata.Collections, collection)
	}
	return metadata, metadata.validateContents()
}

func (metadata projectManifest) validateRootOrder(activeLinks map[string]bool) error {
	if metadata.RootOrder == nil {
		return errors.New("в manifest.json отсутствует порядок произведений и коллекций")
	}
	remaining := make(map[RootItem]bool, len(metadata.Texts)+len(metadata.Collections))
	// An item in the trash may keep its position. Older archives may omit it.
	for _, text := range metadata.Texts {
		if !text.CollectionOnly || !activeLinks[text.ID] {
			remaining[RootItem{ID: text.ID}] = !text.Trashed
		}
	}
	for _, collection := range metadata.Collections {
		remaining[RootItem{ID: collection.ID, Collection: true}] = !collection.Trashed
	}
	for _, item := range metadata.RootOrder {
		if _, ok := remaining[item]; !ok {
			return errors.New("порядок произведений и коллекций содержит недопустимый или повторяющийся элемент")
		}
		delete(remaining, item)
	}
	for _, required := range remaining {
		if required {
			return errors.New("в порядке произведений и коллекций отсутствует элемент верхнего уровня")
		}
	}
	return nil
}

func (metadata projectManifest) validateContents() error {
	texts, collections := metadata.Texts, metadata.Collections
	textIDs := make(map[string]bool, len(texts))
	for _, text := range texts {
		if !validItemID(text.ID) {
			return errors.New("архив содержит недопустимый идентификатор произведения")
		}
		if textIDs[text.ID] {
			return errors.New("архив содержит повторяющийся идентификатор произведения")
		}
		if strings.TrimSpace(text.Title) == "" {
			return errors.New("введите название произведения")
		}
		switch text.Kind {
		case TextKindShortStory, TextKindNovella, TextKindNovel, TextKindUnspecified:
		default:
			return fmt.Errorf("недопустимый тип произведения %q", text.Title)
		}
		textIDs[text.ID] = true
	}
	collectionIDs := make(map[string]bool, len(collections))
	linkedTexts := make(map[string]bool, len(texts))
	activeLinks := make(map[string]bool, len(texts))
	for _, collection := range collections {
		if !validItemID(collection.ID) || collectionIDs[collection.ID] {
			return errors.New("архив содержит недопустимый или повторяющийся идентификатор коллекции")
		}
		collectionIDs[collection.ID] = true
		if strings.TrimSpace(collection.Title) == "" {
			return errors.New("введите название коллекции")
		}
		switch collection.Kind {
		case CollectionKindCompilation, CollectionKindCycle:
		default:
			return fmt.Errorf("недопустимый тип коллекции %q", collection.Title)
		}
		members := make(map[string]bool, len(collection.TextIDs))
		for _, id := range collection.TextIDs {
			if !textIDs[id] || members[id] {
				return fmt.Errorf("коллекция %q содержит ссылку на отсутствующее или повторяющееся произведение", collection.Title)
			}
			members[id] = true
			linkedTexts[id] = true
			if !collection.Trashed {
				activeLinks[id] = true
			}
		}
	}
	for _, text := range texts {
		if !text.Trashed && text.CollectionOnly && !linkedTexts[text.ID] {
			return fmt.Errorf("произведение %q должно входить хотя бы в одну коллекцию", text.Title)
		}
	}
	return metadata.validateRootOrder(activeLinks)
}

func validItemID(id string) bool {
	return id != "" && len(id) <= 64 && strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) < 0
}

func writeProjectArchive(out io.Writer, metadata projectManifest, texts []Text, extra []*zip.File) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	return writeArchiveContents(out, data, texts, extra)
}

func writeArchiveContents(out io.Writer, data []byte, texts []Text, extra []*zip.File) error {
	if len(data) > maxManifestSize {
		return errors.New("слишком много данных о произведениях в проекте")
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
	return archive.Close()
}

func Open(path string) (Document, error) {
	if !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return Document{}, errors.New("выберите файл Forester с расширением .fst")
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
		return Document{}, errors.New("файл проекта не найден. Если он был перемещён, откройте его по новому пути")
	}
	if err != nil {
		return Document{}, fmt.Errorf("не удалось открыть архив проекта: %w", err)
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
			return Document{}, fmt.Errorf("не удалось открыть произведение %q: %w", text.Title, err)
		}
		texts = append(texts, Text{
			ID: text.ID, Title: text.Title, Kind: text.Kind, HTML: string(data), CollectionOnly: text.CollectionOnly, Trashed: text.Trashed,
		})
	}
	return Document{
		Project:     Project{Title: metadata.Title, Path: path},
		Texts:       texts,
		Collections: metadata.Collections,
		RootOrder:   metadata.RootOrder,
		Revision:    metadata.Revision,
	}, nil
}

func indexArchive(archive *zip.Reader) (map[string]*zip.File, error) {
	entries := make(map[string]*zip.File, len(archive.File))
	for _, entry := range archive.File {
		if entries[entry.Name] != nil {
			return nil, fmt.Errorf("в архиве несколько записей %q", entry.Name)
		}
		entries[entry.Name] = entry
	}
	return entries, nil
}

func readArchiveEntry(entries map[string]*zip.File, name string, limit int64) ([]byte, error) {
	entry := entries[name]
	if entry == nil || entry.FileInfo().IsDir() {
		return nil, fmt.Errorf("в архиве проекта отсутствует %s", name)
	}
	if entry.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("файл %s слишком большой", name)
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть %s: %w", name, err)
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать %s: %w", name, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("файл %s слишком большой", name)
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
		return projectManifest{}, fmt.Errorf("не удалось прочитать manifest.json: %w", err)
	}
	metadata.Title = strings.TrimSpace(metadata.Title)
	if metadata.Title == "" {
		return projectManifest{}, errors.New("в manifest.json отсутствует название проекта")
	}
	if metadata.Revision == "" {
		return projectManifest{}, errors.New("в manifest.json отсутствует ревизия проекта")
	}
	if metadata.Texts == nil {
		return projectManifest{}, errors.New("в manifest.json отсутствует список произведений")
	}
	return metadata, metadata.validateContents()
}
