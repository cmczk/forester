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
	Connections    []CharacterConnection    `json:"connections,omitempty"`
}

type CharacterCanvasPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type CharacterConnectionSide string

const (
	CharacterConnectionTop    CharacterConnectionSide = "top"
	CharacterConnectionRight  CharacterConnectionSide = "right"
	CharacterConnectionBottom CharacterConnectionSide = "bottom"
	CharacterConnectionLeft   CharacterConnectionSide = "left"
)

type CharacterConnection struct {
	TargetID string                  `json:"targetId"`
	FromSide CharacterConnectionSide `json:"fromSide"`
	ToSide   CharacterConnectionSide `json:"toSide"`
	Text     string                  `json:"text"`
	Color    IdeaNoteColor           `json:"color,omitempty"`
	Width    int                     `json:"width,omitempty"`
	Height   int                     `json:"height,omitempty"`
}

func (side CharacterConnectionSide) valid() bool {
	switch side {
	case CharacterConnectionTop, CharacterConnectionRight, CharacterConnectionBottom, CharacterConnectionLeft:
		return true
	default:
		return false
	}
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
	pairs := make(map[[2]string]bool)
	for _, character := range characters {
		for _, connection := range character.Connections {
			target := connection.TargetID
			pair := [2]string{min(character.ID, target), max(character.ID, target)}
			if target == character.ID || !characterIDs[target] || pairs[pair] ||
				!connection.FromSide.valid() || !connection.ToSide.valid() || !connection.Color.valid() ||
				connection.Width < 0 || connection.Height < 0 {
				return errors.New(i18n.Text("native_archive_character_connection_invalid"))
			}
			pairs[pair] = true
		}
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
