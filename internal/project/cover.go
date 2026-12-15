package project

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	coverOriginalName   = "cover/original"
	coverPreviewName    = "cover/preview.png"
	maxCoverSize        = 20 * 1024 * 1024
	maxCoverPixels      = 32_000_000
	maxCoverPreviewSize = 512 * 1024
)

func CoverPreview(path string) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", err
	}
	archive, err := zip.OpenReader(path)
	if archive != nil {
		defer archive.Close()
	}
	if err != nil {
		return "", err
	}
	entries, err := indexArchive(&archive.Reader)
	if err != nil || entries[coverPreviewName] == nil {
		return "", err
	}
	preview, err := readArchiveEntry(entries, coverPreviewName, maxCoverPreviewSize)
	if err != nil {
		return "", err
	}
	return coverPreviewURL(preview), nil
}

func SetCover(path, imagePath string) (string, error) {
	data, err := readCoverImage(imagePath)
	if err != nil {
		return "", err
	}
	preview, err := makeCoverPreview(data)
	if err != nil {
		return "", err
	}
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return "", err
	}
	defer source.file.Close()

	// Covers are independent of text revisions. Save and Rename retain these entries.
	if err := source.replace(func(out io.Writer) error {
		archive := zip.NewWriter(out)
		for _, entry := range source.archive.File {
			if entry.Name != coverOriginalName && entry.Name != coverPreviewName {
				if err := archive.Copy(entry); err != nil {
					return err
				}
			}
		}
		for _, entry := range []struct {
			name string
			data []byte
		}{{coverOriginalName, data}, {coverPreviewName, preview}} {
			writer, err := archive.CreateHeader(&zip.FileHeader{Name: entry.name, Method: zip.Store})
			if err != nil {
				return err
			}
			if _, err := writer.Write(entry.data); err != nil {
				return err
			}
		}
		return archive.Close()
	}); err != nil {
		return "", err
	}
	return coverPreviewURL(preview), nil
}

func readCoverImage(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("выберите файл изображения")
	}
	if info.Size() > maxCoverSize {
		return nil, errors.New("размер файла обложки превышает 20 МБ")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxCoverSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxCoverSize {
		return nil, errors.New("размер файла обложки превышает 20 МБ")
	}
	return data, nil
}

func makeCoverPreview(data []byte) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("выберите изображение в формате JPEG, PNG, GIF или WebP")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxCoverPixels/config.Height {
		return nil, errors.New("размер изображения превышает 32 мегапикселя")
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("не удалось прочитать изображение. Возможно, файл повреждён")
	}

	scale := min(1, 224/float64(config.Width), 336/float64(config.Height))
	width := max(1, int(float64(config.Width)*scale))
	height := max(1, int(float64(config.Height)*scale))
	preview := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.ApproxBiLinear.Scale(preview, preview.Bounds(), original, original.Bounds(), draw.Src, nil)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, preview); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

func coverPreviewURL(preview []byte) string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(preview)
}
