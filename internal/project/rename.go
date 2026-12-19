package project

import (
	"archive/zip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"changeme/internal/i18n"
)

func Rename(path, title string) (Project, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Project{}, errors.New(i18n.Text("native_project_title_required"))
	}
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return Project{}, err
	}
	defer source.file.Close()
	destination := filepath.Join(filepath.Dir(source.path), projectFilename(title))
	project := Project{Title: title, Path: destination}
	if source.path == destination {
		project.Path = path
	}
	if source.manifest.Title == title && source.path == destination {
		return project, nil
	}
	if err := source.renameTo(destination, func(out io.Writer) error {
		return source.writeWithTitle(out, title)
	}); err != nil {
		return Project{}, err
	}
	return project, nil
}

func (source *editableProjectArchive) writeWithTitle(out io.Writer, title string) error {
	data, err := readArchiveEntry(source.entries, manifestName, maxManifestSize)
	if err != nil {
		return err
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	manifest["title"], _ = json.Marshal(title)
	manifest["revision"], _ = json.Marshal(rand.Text())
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

func (source *editableProjectArchive) renameTo(destination string, write func(io.Writer) error) error {
	if destination == source.path {
		return source.replace(write)
	}
	sameEntry, err := source.caseOnlyDestination(destination)
	if err != nil {
		return err
	}
	staged, err := source.stage(filepath.Dir(destination), write)
	if err != nil {
		return err
	}
	defer os.Remove(staged)
	if sameEntry {
		stillSameEntry, err := source.caseOnlyDestination(destination)
		if err != nil {
			return err
		}
		if !stillSameEntry {
			return ErrChanged
		}
		return os.Rename(staged, destination)
	}
	published, err := publishProjectArchive(staged, destination)
	if errors.Is(err, os.ErrExist) {
		return i18n.Errorf("native_filename_exists", filepath.Base(destination))
	}
	if err != nil {
		return err
	}
	current, err := os.Lstat(destination)
	if err != nil {
		return err
	}
	if !os.SameFile(current, published) || current.Size() != published.Size() || !current.ModTime().Equal(published.ModTime()) {
		return ErrChanged
	}
	if err := source.checkUnchanged(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return errors.Join(err, removePublishedArchive(destination, published))
	}
	if err := os.Remove(source.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.Join(err, removePublishedArchive(destination, published))
	}
	return nil
}

// A case-only rename can already resolve to the source entry on some filesystems.
func (source *editableProjectArchive) caseOnlyDestination(destination string) (bool, error) {
	info, err := os.Lstat(destination)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	oldName, newName := filepath.Base(source.path), filepath.Base(destination)
	if os.SameFile(source.info, info) && strings.EqualFold(oldName, newName) {
		entries, err := os.ReadDir(filepath.Dir(destination))
		if err != nil {
			return false, err
		}
		oldEntry := slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return entry.Name() == oldName })
		newEntry := slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return entry.Name() == newName })
		if !oldEntry || !newEntry {
			return true, nil
		}
	}
	return false, i18n.Errorf("native_filename_exists", newName)
}

func publishProjectArchive(staged, destination string) (os.FileInfo, error) {
	archive, err := os.Open(staged)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	info, err := archive.Stat()
	if err != nil {
		return nil, err
	}
	if err := os.Link(staged, destination); err == nil {
		return info, nil
	} else if errors.Is(err, os.ErrExist) {
		return nil, err
	}

	// Some filesystems do not support hard links. Publish exclusively there too.
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return nil, err
	}
	created, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close(), os.Remove(destination))
	}
	_, copyErr := io.Copy(file, archive)
	completed, statErr := file.Stat()
	if err := errors.Join(copyErr, statErr, file.Sync(), file.Close()); err != nil {
		return nil, errors.Join(err, removePublishedArchive(destination, created))
	}
	return completed, nil
}

func removePublishedArchive(path string, published os.FileInfo) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !os.SameFile(info, published) {
		return ErrChanged
	}
	return os.Remove(path)
}
