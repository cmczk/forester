package project

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"

	"changeme/internal/i18n"
)

const (
	entityImagePreviewSide = 480
	maxEntityImagePreview  = 2 * 1024 * 1024
	entityPrimaryPreview   = "primary.png"
)

func EntityImagePreview(path, id string) (string, error) {
	if !validItemID(id) {
		return "", errors.New(i18n.Text("native_image_read_failed"))
	}
	preview, err := readProjectAsset(path, entityImagePath(id)+"preview.png", maxEntityImagePreview)
	if err != nil {
		return "", err
	}
	if preview == nil {
		return "", errors.New(i18n.Text("native_image_read_failed"))
	}
	return imageDataURL("png", preview), nil
}

func EntityPrimaryImagePreview(path, id string) (string, error) {
	if !validItemID(id) {
		return "", errors.New(i18n.Text("native_image_read_failed"))
	}
	preview, err := readProjectAsset(path, entityImagePath(id)+entityPrimaryPreview, maxEntityImagePreview)
	if err != nil {
		return "", err
	}
	if preview == nil {
		return EntityImagePreview(path, id)
	}
	return imageDataURL("png", preview), nil
}

func EntityImageOriginal(path, id string) (string, error) {
	if !validItemID(id) {
		return "", errors.New(i18n.Text("native_image_read_failed"))
	}
	original, err := readProjectAsset(path, entityImagePath(id)+"original", maxImageSize)
	if err != nil {
		return "", err
	}
	return entityImageOriginalDataURL(original)
}

func entityImageOriginalDataURL(original []byte) (string, error) {
	if original == nil {
		return "", errors.New(i18n.Text("native_image_read_failed"))
	}
	_, format, err := imageConfig(original)
	if err != nil {
		return "", err
	}
	return imageDataURL(format, original), nil
}

type PreparedEntityImage struct {
	original       []byte
	preview        []byte
	primaryPreview []byte
}

func (image PreparedEntityImage) PreviewDataURL() string {
	return imageDataURL("png", image.preview)
}

func (image PreparedEntityImage) OriginalDataURL() (string, error) {
	return entityImageOriginalDataURL(image.original)
}

func (image PreparedEntityImage) WithPrimaryPreview(encoded string) (PreparedEntityImage, error) {
	invalid := errors.New(i18n.Text("native_image_read_failed"))
	if len(encoded) > base64.StdEncoding.EncodedLen(maxEntityImagePreview) {
		return image, invalid
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > maxEntityImagePreview {
		return image, invalid
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width != config.Height || config.Width < 1 || config.Width > entityImagePreviewSide {
		return image, invalid
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return image, invalid
	}
	image.primaryPreview = data
	return image, nil
}

func PrepareEntityImage(encoded string) (PreparedEntityImage, error) {
	if len(encoded) > base64.StdEncoding.EncodedLen(maxImageSize) {
		return PreparedEntityImage{}, errors.New(i18n.Text("native_image_file_too_large"))
	}
	original, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return PreparedEntityImage{}, errors.New(i18n.Text("native_image_read_failed"))
	}
	if len(original) > maxImageSize {
		return PreparedEntityImage{}, errors.New(i18n.Text("native_image_file_too_large"))
	}
	preview, err := makeImagePreview(original, entityImagePreviewSide, entityImagePreviewSide)
	if err != nil {
		return PreparedEntityImage{}, err
	}
	return PreparedEntityImage{original: original, preview: preview}, nil
}

func entityImagePath(id string) string { return "entity-images/" + id + "/" }

func (metadata projectManifest) imageIDs() map[string]bool {
	ids := make(map[string]bool)
	add := func(legacy string, gallery []string, primary *string) {
		// A nil primary uses the old image or the first gallery entry. An empty primary explicitly clears the card.
		if primary != nil {
			if *primary != "" {
				ids[*primary] = true
			}
		} else if len(gallery) == 0 && legacy != "" {
			ids[legacy] = true
		}
		for _, id := range gallery {
			ids[id] = true
		}
	}
	for _, collection := range metadata.Collections {
		add(collection.ImageID, collection.ImageIDs, collection.PrimaryImageID)
	}
	for _, character := range metadata.Characters {
		add(character.ImageID, character.ImageIDs, character.PrimaryImageID)
	}
	for _, group := range metadata.CharacterGroups {
		add(group.ImageID, group.ImageIDs, group.PrimaryImageID)
	}
	for _, location := range metadata.Locations {
		add(location.ImageID, location.ImageIDs, location.PrimaryImageID)
	}
	for _, group := range metadata.LocationGroups {
		add(group.ImageID, group.ImageIDs, group.PrimaryImageID)
	}
	for _, phenomenon := range metadata.CulturalPhenomena {
		add(phenomenon.ImageID, phenomenon.ImageIDs, phenomenon.PrimaryImageID)
	}
	for _, group := range metadata.CulturalPhenomenonGroups {
		add(group.ImageID, group.ImageIDs, group.PrimaryImageID)
	}
	for _, artifact := range metadata.Artifacts {
		add(artifact.ImageID, artifact.ImageIDs, artifact.PrimaryImageID)
	}
	for _, group := range metadata.ArtifactGroups {
		add(group.ImageID, group.ImageIDs, group.PrimaryImageID)
	}
	for _, event := range metadata.HistoryEvents {
		add(event.ImageID, event.ImageIDs, event.PrimaryImageID)
	}
	for _, group := range metadata.HistoryEventGroups {
		add(group.ImageID, group.ImageIDs, group.PrimaryImageID)
	}
	return ids
}

func (source *editableProjectArchive) prepareEntityImages(metadata projectManifest, uploads map[string]PreparedEntityImage) (map[string][]byte, error) {
	previous := source.manifest.imageIDs()
	current := metadata.imageIDs()
	added := make(map[string][]byte)
	for id := range current {
		if !validItemID(id) {
			return nil, errors.New(i18n.Text("native_image_read_failed"))
		}
		if previous[id] {
			continue
		}
		originalName := entityImagePath(id) + "original"
		previewName := entityImagePath(id) + "preview.png"
		primaryName := entityImagePath(id) + entityPrimaryPreview
		if source.entries[originalName] != nil || source.entries[previewName] != nil || source.entries[primaryName] != nil {
			return nil, i18n.Errorf("native_archive_path_in_use", entityImagePath(id))
		}
		image, ok := uploads[id]
		if !ok || len(image.original) == 0 || len(image.preview) == 0 {
			return nil, errors.New(i18n.Text("native_image_read_failed"))
		}
		added[originalName] = image.original
		added[previewName] = image.preview
		if len(image.primaryPreview) > 0 {
			added[primaryName] = image.primaryPreview
		}
	}
	for id := range previous {
		if !current[id] && validItemID(id) {
			delete(source.entries, entityImagePath(id)+"original")
			delete(source.entries, entityImagePath(id)+"preview.png")
			delete(source.entries, entityImagePath(id)+entityPrimaryPreview)
		}
	}
	return added, nil
}
