package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"changeme/internal/project"

	"github.com/benoitkugler/pdf/reader"
)

func TestExportTextMarkdown(t *testing.T) {
	directory := t.TempDir()
	service := &ProjectService{}
	text := project.Text{
		Title: "Глава / первая",
		HTML:  `<h2>Начало</h2><p style="line-height: 1.5">Текст &amp; <strong>жирный</strong>, <em>курсив</em>, <u>подчёркнутый</u> и <s>зачёркнутый</s>.</p><ol start="3"><li><p>Пункт</p><ul><li><p>Вложенный пункт</p></li></ul></li></ol><blockquote><p>Цитата</p></blockquote>`,
	}
	options, err := service.TextExportOptions(filepath.Join(directory, "Мир.fst"), text.Title)
	if err != nil || options.Directory != directory || options.Filename != "Глава - первая" {
		t.Fatalf("export options = %+v, %v", options, err)
	}
	if len(options.Formats) == 0 || options.Formats[0].ID != "markdown" || options.Formats[0].Extension != ".md" {
		t.Fatalf("unexpected export formats: %+v", options.Formats)
	}
	path := filepath.Join(directory, "Другая глава.md")
	export := func(filename string, overwrite bool) bool {
		t.Helper()
		result, err := service.ExportText(text, "markdown", directory, filename, overwrite, false)
		if err != nil || result.Warning != "" {
			t.Fatalf("export returned %+v, %v", result, err)
		}
		return result.Written
	}
	read := func() string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if !export("Другая глава", false) {
		t.Fatal("new file unexpectedly requires confirmation")
	}
	first := read()
	for _, want := range []string{
		"# Глава / первая\n\n## Начало\n\n",
		"Текст & **жирный**, *курсив*, <u>подчёркнутый</u> и ~~зачёркнутый~~.",
		"3. Пункт\n",
		"   - Вложенный пункт\n",
		"> Цитата\n",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("missing %q in exported Markdown:\n%s", want, first)
		}
	}
	text.HTML = "<p>Новая редакция</p>"
	if export(filepath.Base(path), false) || read() != first {
		t.Fatal("export replaced an existing file without confirmation")
	}
	if !export(filepath.Base(path), true) || read() != "# Глава / первая\n\nНовая редакция\n" {
		t.Fatal("confirmed replacement did not save the new text")
	}
}

func TestExportTextPDF(t *testing.T) {
	directory := t.TempDir()
	service := &ProjectService{}
	work := project.Text{
		Title: "Ліст & <глава>",
		HTML: `<h2>Начало</h2><ol start="3"><li><p>Первый пункт</p></li></ol>` +
			strings.Repeat(`<p>Тэкст з <strong>жирным</strong> і <em>курсивным</em> шрыфтам.</p>`, 60),
	}
	options, err := service.TextExportOptions(filepath.Join(directory, "Мир.fst"), work.Title)
	if err != nil {
		t.Fatal(err)
	}
	format := ExportFormat{ID: "pdf", Label: "PDF", Extension: ".pdf"}
	if !slices.Contains(options.Formats, format) {
		t.Fatalf("PDF is missing from export options: %+v", options.Formats)
	}
	result, err := service.ExportText(work, format.ID, directory, "Глава", false, false)
	if err != nil || !result.Written || result.Warning != "" {
		t.Fatalf("export returned %+v, %v", result, err)
	}
	doc, _, err := reader.ParsePDFFile(filepath.Join(directory, "Глава.pdf"), reader.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Trailer.Info.Title != work.Title {
		t.Errorf("PDF title = %q, want %q", doc.Trailer.Info.Title, work.Title)
	}
	if pages := doc.Catalog.Pages.Count(); pages < 2 {
		t.Errorf("PDF has %d pages, want at least 2", pages)
	}
}
