package main

import (
	"archive/zip"
	"bytes"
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
	formatVersion    = 1
	maxManifestSize  = 64 * 1024
)

type Project struct {
	Title string `json:"title"`
	Path  string `json:"path"`
}

type projectManifest struct {
	FormatVersion int    `json:"formatVersion"`
	Title         string `json:"title"`
}

func createProject(title, directory string) (Project, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Project{}, errors.New("введите название проекта")
	}
	if !filepath.IsAbs(directory) {
		return Project{}, errors.New("выберите папку проекта")
	}

	var archive bytes.Buffer
	if err := writeProjectArchive(&archive, title); err != nil {
		return Project{}, fmt.Errorf("не удалось подготовить файл проекта: %w", err)
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return Project{}, fmt.Errorf("не удалось создать папку проекта: %w", err)
	}

	path := filepath.Join(directory, projectFilename(title))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return Project{}, fmt.Errorf("файл %q уже существует в этой папке", filepath.Base(path))
	}
	if err != nil {
		return Project{}, fmt.Errorf("не удалось создать файл проекта: %w", err)
	}
	_, writeErr := file.Write(archive.Bytes())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return Project{}, fmt.Errorf("не удалось записать файл проекта: %w", err)
	}
	return Project{Title: title, Path: path}, nil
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

func writeProjectArchive(out io.Writer, title string) error {
	data, err := json.MarshalIndent(projectManifest{FormatVersion: formatVersion, Title: title}, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > maxManifestSize {
		return errors.New("слишком длинное название проекта")
	}
	archive := zip.NewWriter(out)
	manifest, err := archive.Create(manifestName)
	if err != nil {
		return err
	}
	_, writeErr := manifest.Write(data)
	return errors.Join(writeErr, archive.Close())
}

func openProject(path string) (Project, error) {
	if !strings.EqualFold(filepath.Ext(path), projectExtension) {
		return Project{}, errors.New("выберите файл Forester с расширением .fst")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return Project{}, err
	}
	archive, err := zip.OpenReader(path)
	if archive != nil {
		defer archive.Close()
	}
	if errors.Is(err, os.ErrNotExist) {
		return Project{}, errors.New("файл проекта не найден. Если он был перемещён, откройте его по новому пути")
	}
	if err != nil {
		return Project{}, fmt.Errorf("не удалось открыть архив проекта: %w", err)
	}
	var manifest *zip.File
	for _, entry := range archive.File {
		if entry.Name == manifestName {
			if manifest != nil {
				return Project{}, errors.New("в архиве несколько файлов manifest.json")
			}
			manifest = entry
		}
	}
	if manifest == nil {
		return Project{}, errors.New("в архиве проекта отсутствует manifest.json")
	}
	reader, err := manifest.Open()
	if err != nil {
		return Project{}, fmt.Errorf("не удалось открыть manifest.json: %w", err)
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, maxManifestSize+1))
	if err != nil {
		return Project{}, fmt.Errorf("не удалось прочитать manifest.json: %w", err)
	}
	if len(data) > maxManifestSize {
		return Project{}, errors.New("файл manifest.json слишком большой")
	}
	var metadata projectManifest
	if err := json.Unmarshal(data, &metadata); err != nil {
		return Project{}, fmt.Errorf("не удалось прочитать manifest.json: %w", err)
	}
	if metadata.FormatVersion != formatVersion {
		return Project{}, fmt.Errorf("версия формата .fst %d не поддерживается", metadata.FormatVersion)
	}
	title := strings.TrimSpace(metadata.Title)
	if title == "" {
		return Project{}, errors.New("в manifest.json отсутствует название проекта")
	}
	return Project{Title: title, Path: path}, nil
}
