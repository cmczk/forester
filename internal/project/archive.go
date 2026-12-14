package project

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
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
	formatVersion    = 2
	maxManifestSize  = 64 * 1024
	maxBookSize      = 16 * 1024 * 1024
)

type Project struct {
	Title string `json:"title"`
	Path  string `json:"path"`
}

type Book struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	HTML  string `json:"html"`
}

type Document struct {
	Project  Project
	Books    []Book
	Revision string
}

type bookEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (b bookEntry) filename() string {
	return "books/" + b.ID + ".html"
}

type projectManifest struct {
	FormatVersion int         `json:"formatVersion"`
	Title         string      `json:"title"`
	Revision      string      `json:"revision"`
	Books         []bookEntry `json:"books"`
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

	books := []Book{initialBook()}
	metadata, err := makeManifest(title, books)
	if err != nil {
		return Document{}, err
	}
	var archive bytes.Buffer
	if err := writeProjectArchive(&archive, metadata, books, nil); err != nil {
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
		Project:  Project{Title: title, Path: path},
		Books:    books,
		Revision: metadata.Revision,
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

func initialBook() Book {
	return Book{ID: "book1", Title: "Книга 1"}
}

func ValidatePath(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return errors.New("неверный путь к файлу проекта")
	}
	return nil
}

func projectFilename(title string) string {
	stem := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, title)
	stem = strings.Trim(stem, ". ")
	if stem == "" {
		stem = "Проект"
	}
	name := stem + projectExtension
	if !filepath.IsLocal(name) {
		return "Проект " + name
	}
	return name
}

func makeManifest(title string, books []Book) (projectManifest, error) {
	metadata := projectManifest{FormatVersion: formatVersion, Title: title, Revision: rand.Text()}
	for _, book := range books {
		if len(book.HTML) > maxBookSize {
			return projectManifest{}, fmt.Errorf("текст книги %q слишком большой", book.Title)
		}
		metadata.Books = append(metadata.Books, bookEntry{ID: book.ID, Title: strings.TrimSpace(book.Title)})
	}
	return metadata, validateBooks(metadata.Books)
}

func validateBooks(books []bookEntry) error {
	if len(books) == 0 {
		return errors.New("в проекте должна быть хотя бы одна книга")
	}
	seen := make(map[string]bool, len(books))
	for _, book := range books {
		if book.ID == "" || len(book.ID) > 64 || strings.IndexFunc(book.ID, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
		}) >= 0 {
			return errors.New("архив содержит недопустимый идентификатор книги")
		}
		if seen[book.ID] {
			return errors.New("архив содержит повторяющийся идентификатор книги")
		}
		if strings.TrimSpace(book.Title) == "" {
			return errors.New("введите название книги")
		}
		seen[book.ID] = true
	}
	return nil
}

func writeProjectArchive(out io.Writer, metadata projectManifest, books []Book, extra []*zip.File) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	return writeArchiveContents(out, data, books, extra)
}

func writeArchiveContents(out io.Writer, data []byte, books []Book, extra []*zip.File) error {
	if len(data) > maxManifestSize {
		return errors.New("слишком большой список названий проекта и книг")
	}
	archive := zip.NewWriter(out)
	manifest, err := archive.Create(manifestName)
	if err != nil {
		return err
	}
	if _, err := manifest.Write(data); err != nil {
		return err
	}
	for _, book := range books {
		entry, err := archive.Create(bookEntry{ID: book.ID}.filename())
		if err != nil {
			return err
		}
		if _, err := io.WriteString(entry, book.HTML); err != nil {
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
	books := []Book{initialBook()}
	if metadata.FormatVersion == formatVersion {
		books = make([]Book, 0, len(metadata.Books))
		for _, book := range metadata.Books {
			data, err := readArchiveEntry(entries, book.filename(), maxBookSize)
			if err != nil {
				return Document{}, fmt.Errorf("не удалось открыть книгу %q: %w", book.Title, err)
			}
			books = append(books, Book{ID: book.ID, Title: book.Title, HTML: string(data)})
		}
	}
	return Document{
		Project:  Project{Title: metadata.Title, Path: path},
		Books:    books,
		Revision: metadata.Revision,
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
	switch metadata.FormatVersion {
	case 1:
		metadata.Books = nil
		metadata.Revision = fmt.Sprintf("%x", sha256.Sum256(data))
	case formatVersion:
		if metadata.Revision == "" {
			return projectManifest{}, errors.New("в manifest.json отсутствует ревизия проекта")
		}
		if err := validateBooks(metadata.Books); err != nil {
			return projectManifest{}, err
		}
	default:
		return projectManifest{}, fmt.Errorf("версия формата .fst %d не поддерживается", metadata.FormatVersion)
	}
	return metadata, nil
}
