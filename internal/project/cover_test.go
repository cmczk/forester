package project

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectCoverTravelsWithArchive(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "Мир.fst")
	const sharedName = "world/locations.json"
	const sharedData = `[{"name":"Застава"}]`
	archive, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(archive)
	for name, content := range map[string]string{
		manifestName: `{"formatVersion":1,"title":"Мир"}`,
		sharedName:   sharedData,
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	opened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if preview, err := CoverPreview(path); preview != "" || err != nil {
		t.Fatalf("legacy archive preview: %q, %v", preview, err)
	}

	imagePath := filepath.Join(directory, "Обложка.png")
	writeImage := func(fill color.Color) []byte {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 320, 480))
		draw.Draw(img, img.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
		var data bytes.Buffer
		if err := png.Encode(&data, img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(imagePath, data.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		return data.Bytes()
	}
	writeImage(color.NRGBA{R: 190, A: 255})
	first, err := SetCover(path, imagePath)
	if err != nil || first == "" {
		t.Fatalf("adding a cover: %v", err)
	}
	opened.Books[0].HTML = "<p>Продолжение истории</p>"
	if _, err := Save(path, opened.Revision, opened.Books); err != nil {
		t.Fatal(err)
	}
	if got, err := CoverPreview(path); got != first || err != nil {
		t.Fatalf("saving books changed the cover: %v", err)
	}

	original := writeImage(color.NRGBA{B: 190, A: 255})
	replacement, err := SetCover(path, imagePath)
	if err != nil || replacement == "" || replacement == first {
		t.Fatalf("replacing the cover: %v", err)
	}
	if err := os.WriteFile(imagePath, []byte("не изображение"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := SetCover(path, imagePath); err == nil {
		t.Fatal("accepted a non-image cover")
	}
	if err := os.Remove(imagePath); err != nil {
		t.Fatal(err)
	}

	renamed, err := Rename(path, "Трилогия")
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "Копия.fst")
	data, err := os.ReadFile(renamed.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(moved, data, 0600); err != nil {
		t.Fatal(err)
	}
	if preview, err := CoverPreview(moved); preview != replacement || err != nil {
		t.Fatalf("copied archive lost its new cover: %v", err)
	}
	reopened, err := Open(moved)
	if err != nil || len(reopened.Books) != 1 || reopened.Books[0] != opened.Books[0] {
		t.Fatalf("book contents changed: %+v, %v", reopened.Books, err)
	}
	zipped, err := zip.OpenReader(moved)
	if err != nil {
		t.Fatal(err)
	}
	defer zipped.Close()
	entries, err := indexArchive(&zipped.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := readArchiveEntry(entries, coverOriginalName, maxCoverSize); !bytes.Equal(got, original) || err != nil {
		t.Fatalf("archive does not contain the original replacement image: %v", err)
	}
	if got, err := readArchiveEntry(entries, sharedName, 1024); string(got) != sharedData || err != nil {
		t.Fatalf("shared file changed: %q, %v", got, err)
	}
}
