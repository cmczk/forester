package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type Character struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	ShortDescription       string   `json:"shortDescription,omitempty"`
	Description            string   `json:"description,omitempty"`
	ImageID                string   `json:"imageId,omitempty"`
	ImageIDs               []string `json:"imageIds,omitempty"`
	PrimaryImageID         *string  `json:"primaryImageId,omitempty"`
	ApparentAge            string   `json:"apparentAge,omitempty"`
	HeightAndBuild         string   `json:"heightAndBuild,omitempty"`
	FaceAndEyes            string   `json:"faceAndEyes,omitempty"`
	Hair                   string   `json:"hair,omitempty"`
	DistinguishingFeatures string   `json:"distinguishingFeatures,omitempty"`
	ClothingAndAccessories string   `json:"clothingAndAccessories,omitempty"`
	PostureAndGait         string   `json:"postureAndGait,omitempty"`
	Goal                   string   `json:"goal,omitempty"`
	Desire                 string   `json:"desire,omitempty"`
	Flaw                   string   `json:"flaw,omitempty"`
	Need                   string   `json:"need,omitempty"`
	InternalConflict       string   `json:"internalConflict,omitempty"`
	ExternalConflict       string   `json:"externalConflict,omitempty"`
	RelationshipConflict   string   `json:"relationshipConflict,omitempty"`
	EnvironmentalConflict  string   `json:"environmentalConflict,omitempty"`
	Trashed                bool     `json:"trashed,omitempty"`
	TrashedWithParent      bool     `json:"trashedWithParent,omitempty"`

	FieldHeights   map[string]int           `json:"fieldHeights,omitempty"`
	CanvasPosition *CharacterCanvasPosition `json:"canvasPosition,omitempty"`
}

type CharacterCanvasPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type CharacterGroup struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	CharacterIDs      []string `json:"characterIds"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func validateCharacters(characters []Character, groups []CharacterGroup) error {
	characterIDs := make(map[string]bool, len(characters))
	for _, character := range characters {
		if !validItemID(character.ID) || characterIDs[character.ID] {
			return errors.New(i18n.Text("native_archive_character_id_invalid"))
		}
		if strings.TrimSpace(character.Name) == "" {
			return errors.New(i18n.Text("native_character_name_required"))
		}
		characterIDs[character.ID] = true
	}

	groupIDs := make(map[string]bool, len(groups))
	for _, group := range groups {
		if !validItemID(group.ID) || groupIDs[group.ID] {
			return errors.New(i18n.Text("native_archive_character_group_id_invalid"))
		}
		if strings.TrimSpace(group.Title) == "" {
			return errors.New(i18n.Text("native_character_group_title_required"))
		}
		groupIDs[group.ID] = true
		members := make(map[string]bool, len(group.CharacterIDs))
		for _, id := range group.CharacterIDs {
			if !characterIDs[id] || members[id] {
				return i18n.Errorf("native_character_group_reference_invalid", group.Title)
			}
			members[id] = true
		}
	}
	return nil
}
