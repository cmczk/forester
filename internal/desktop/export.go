package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"changeme/internal/i18n"
	"changeme/internal/project"
)

type ExportFormat struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Extension string `json:"extension"`
}

type TextExportOptions struct {
	Directory string         `json:"directory"`
	Filename  string         `json:"filename"`
	Formats   []ExportFormat `json:"formats"`
}

type TextExportResult struct {
	Written bool   `json:"written"`
	Warning string `json:"warning"`
}

type textExportFormat struct {
	ExportFormat
	encode func(project.Text) ([]byte, error)
}

var textExportFormats = []textExportFormat{
	{ExportFormat{ID: "markdown", Label: "Markdown", Extension: ".md"}, encodeMarkdown},
	{ExportFormat{ID: "pdf", Label: "PDF", Extension: ".pdf"}, encodePDF},
	{ExportFormat{ID: "html", Label: "HTML", Extension: ".html"}, encodeHTML},
}

func (s *ProjectService) TextExportOptions(path, title string) (TextExportOptions, error) {
	if err := project.ValidatePath(path); err != nil {
		return TextExportOptions{}, err
	}
	formats := make([]ExportFormat, len(textExportFormats))
	for i, format := range textExportFormats {
		formats[i] = format.ExportFormat
	}
	return TextExportOptions{
		Directory: existingDirectory(filepath.Dir(path)),
		Filename:  project.Filename(title, "", i18n.Text("native_untitled_work_filename")),
		Formats:   formats,
	}, nil
}

func (s *ProjectService) SelectExportDirectory(directory string) (string, error) {
	return s.selectDirectory(strings.TrimSpace(directory), i18n.Text("native_choose_export_folder"))
}

// ExportText returns an empty result without an error if the destination needs overwrite confirmation.
func (s *ProjectService) ExportText(text project.Text, formatID, directory, filename string, overwrite, reveal bool) (TextExportResult, error) {
	index := slices.IndexFunc(textExportFormats, func(format textExportFormat) bool { return format.ID == formatID })
	if index < 0 {
		return TextExportResult{}, errors.New(i18n.Text("native_unknown_export_format"))
	}
	format := textExportFormats[index]
	directory, err := expandHomeDirectory(strings.TrimSpace(directory))
	if err != nil {
		return TextExportResult{}, err
	}
	if !filepath.IsAbs(directory) {
		return TextExportResult{}, errors.New(i18n.Text("native_absolute_export_directory_required"))
	}
	filename = strings.TrimSpace(filename)
	if filename == "." || !filepath.IsLocal(filename) || strings.ContainsAny(filename, `<>:"/\|?*`) ||
		strings.ContainsFunc(filename, unicode.IsControl) {
		return TextExportResult{}, errors.New(i18n.Text("native_valid_export_filename_required"))
	}
	if !strings.HasSuffix(strings.ToLower(filename), format.Extension) {
		filename += format.Extension
	}
	path := filepath.Join(directory, filename)
	info, err := os.Lstat(path)
	switch {
	case err == nil && !info.Mode().IsRegular():
		return TextExportResult{}, i18n.Errorf("native_export_path_in_use", path)
	case err == nil && !overwrite:
		return TextExportResult{}, nil
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return TextExportResult{}, i18n.Errorf("native_export_stat_failed", err)
	}

	data, err := format.encode(text)
	if err != nil {
		return TextExportResult{}, i18n.Errorf("native_export_prepare_failed", err)
	}
	if info != nil {
		err = replaceExport(path, data, info.Mode().Perm())
	} else {
		err = createExport(path, data)
		if errors.Is(err, os.ErrExist) {
			return TextExportResult{}, nil
		}
	}
	if err != nil {
		return TextExportResult{}, i18n.Errorf("native_export_save_failed", err)
	}
	result := TextExportResult{Written: true}
	if reveal {
		if err := showFileInFileManager(path); err != nil {
			result.Warning = i18n.Format("native_export_reveal_warning", filename, err)
		}
	}
	return result, nil
}

func createExport(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func replaceExport(path string, data []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".forester-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := file.Chmod(mode); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := errors.Join(file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
