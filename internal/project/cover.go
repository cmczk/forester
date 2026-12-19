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
	maxImageSize        = 20 * 1024 * 1024
	maxImagePixels      = 32_000_000
	maxCoverPreviewSize = 512 * 1024
)

func CoverPreview(path string) (string, error) {
	preview, err := readProjectAsset(path, coverPreviewName, maxCoverPreviewSize)
	if err != nil || preview == nil {
		return "", err
	}
	return imageDataURL("png", preview), nil
}

func CoverOriginal(path string) (string, error) {
	original, err := readProjectAsset(path, coverOriginalName, maxImageSize)
	if err != nil {
		return "", err
	}
	if original == nil {
		return "", errors.New(i18n.Text("native_cover_original_missing"))
	}
	_, format, err := imageConfig(original)
	if err != nil {
		return "", err
	}
	return imageDataURL(format, original), nil
}

func readProjectAsset(path, name string, limit int64) ([]byte, error) {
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
	preview, err := makeImagePreview(data, 224, 336)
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
	return imageDataURL("png", preview), nil
}

func readCoverImage(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New(i18n.Text("native_image_file_required"))
	}
	if info.Size() > maxImageSize {
		return nil, errors.New(i18n.Text("native_cover_file_too_large"))
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageSize {
		return nil, errors.New(i18n.Text("native_cover_file_too_large"))
	}
	return data, nil
}

func imageConfig(data []byte) (image.Config, string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return config, "", errors.New(i18n.Text("native_image_format_invalid"))
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxImagePixels/config.Height {
		return config, "", errors.New(i18n.Text("native_image_resolution_too_high"))
	}
	return config, format, nil
}

func makeImagePreview(data []byte, maxWidth, maxHeight float64) ([]byte, error) {
	config, _, err := imageConfig(data)
	if err != nil {
		return nil, err
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New(i18n.Text("native_image_read_failed"))
	}

	scale := min(1, maxWidth/float64(config.Width), maxHeight/float64(config.Height))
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

func imageDataURL(format string, data []byte) string {
	return "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)
}
