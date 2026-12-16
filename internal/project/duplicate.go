package project

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"changeme/internal/i18n"
)

func Duplicate(path string) (Project, error) {
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return Project{}, err
	}
	defer source.file.Close()

	directory := filepath.Dir(path)
	var copy Project
	for number := 1; ; number++ {
		title := i18n.Format("native_project_copy_title", source.manifest.Title)
		if number > 1 {
			title = i18n.Format("native_project_copy_title_numbered", source.manifest.Title, number)
		}
		destination := filepath.Join(directory, projectFilename(title))
		if _, err := os.Lstat(destination); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return Project{}, err
		}
		copy = Project{Title: title, Path: destination}
		break
	}

	staged, err := source.stage(directory, func(out io.Writer) error {
		return source.writeWithTitle(out, copy.Title)
	})
	if err != nil {
		return Project{}, err
	}
	defer os.Remove(staged)
	if _, err := publishProjectArchive(staged, copy.Path); err != nil {
		return Project{}, err
	}
	return copy, nil
}
