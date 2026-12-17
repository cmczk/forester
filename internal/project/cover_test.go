package project

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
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
	path := filepath.Join(directory, "Мир.forest")
	const sharedName = "world/locations.json"
	const sharedData = `[{"name":"Застава"}]`
	archive, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(archive)
	for name, content := range map[string]string{
		manifestName: `{"title":"Мир","revision":"original","texts":[],"rootOrder":[]}`,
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
		t.Fatalf("archive preview before adding a cover: %q, %v", preview, err)
	}
	if _, err := CoverOriginal(path); err == nil {
		t.Fatal("original lookup succeeded before adding a cover")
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
	texts := []Text{{ID: "text1", Title: "История", Kind: TextKindNovella, HTML: "<p>Продолжение истории</p>"}}
	if _, err := Save(path, opened.Revision, texts, nil, []RootItem{{ID: "text1"}}, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := CoverPreview(path); got != first || err != nil {
		t.Fatalf("saving texts changed the cover: %v", err)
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
	moved := filepath.Join(t.TempDir(), "Копия.forest")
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
	wantOriginal := "data:image/png;base64," + base64.StdEncoding.EncodeToString(original)
	if got, err := CoverOriginal(moved); got != wantOriginal || err != nil {
		t.Fatalf("original lookup did not return the full replacement image: %v", err)
	}
	reopened, err := Open(moved)
	if err != nil || len(reopened.Texts) != 1 || reopened.Texts[0] != texts[0] {
		t.Fatalf("text contents changed: %+v, %v", reopened.Texts, err)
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
