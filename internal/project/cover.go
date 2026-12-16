package project

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"image"

	"changeme/internal/i18n"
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
	preview, err := readProjectCover(path, coverPreviewName, maxCoverPreviewSize)
	if err != nil || preview == nil {
		return "", err
	}
	return coverDataURL("png", preview), nil
}

func CoverOriginal(path string) (string, error) {
	original, err := readProjectCover(path, coverOriginalName, maxCoverSize)
	if err != nil {
		return "", err
	}
	if original == nil {
		return "", errors.New(i18n.Text("native_cover_original_missing"))
	}
	_, format, err := coverImageConfig(original)
	if err != nil {
		return "", err
	}
	return coverDataURL(format, original), nil
}

func readProjectCover(path, name string, limit int64) ([]byte, error) {
	if err := ValidatePath(path); err != nil {
		return nil, err
	}
	archive, err := zip.OpenReader(path)
	if archive != nil {
		defer archive.Close()
	}
	if err != nil {
		return nil, err
	}
	entries, err := indexArchive(&archive.Reader)
	if err != nil || entries[name] == nil {
		return nil, err
	}
	return readArchiveEntry(entries, name, limit)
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
	return coverDataURL("png", preview), nil
}

func readCoverImage(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New(i18n.Text("native_image_file_required"))
	}
	if info.Size() > maxCoverSize {
		return nil, errors.New(i18n.Text("native_cover_file_too_large"))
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
		return nil, errors.New(i18n.Text("native_cover_file_too_large"))
	}
	return data, nil
}

func coverImageConfig(data []byte) (image.Config, string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return config, "", errors.New(i18n.Text("native_cover_format_invalid"))
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxCoverPixels/config.Height {
		return config, "", errors.New(i18n.Text("native_cover_resolution_too_high"))
	}
	return config, format, nil
}

func makeCoverPreview(data []byte) ([]byte, error) {
	config, _, err := coverImageConfig(data)
	if err != nil {
		return nil, err
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New(i18n.Text("native_image_read_failed"))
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

func coverDataURL(format string, data []byte) string {
	return "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)
}
