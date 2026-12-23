package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type Artifact struct {
	ID                string         `json:"id"`
	Title             string         `json:"title"`
	ShortDescription  string         `json:"shortDescription,omitempty"`
	Description       string         `json:"description,omitempty"`
	Owner             *ArtifactOwner `json:"owner,omitempty"`
	ImageID           string         `json:"imageId,omitempty"`
	ImageIDs          []string       `json:"imageIds,omitempty"`
	PrimaryImageID    *string        `json:"primaryImageId,omitempty"`
	Trashed           bool           `json:"trashed,omitempty"`
	TrashedWithParent bool           `json:"trashedWithParent,omitempty"`
}

type ArtifactOwnerKind string

const (
	ArtifactOwnerCharacter      ArtifactOwnerKind = "character"
	ArtifactOwnerCharacterGroup ArtifactOwnerKind = "character-group"
)

type ArtifactOwner struct {
	Kind ArtifactOwnerKind `json:"kind"`
	ID   string            `json:"id"`
}

type ArtifactGroup struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	ArtifactIDs       []string `json:"artifactIds"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func validateArtifacts(artifacts []Artifact, groups []ArtifactGroup, characters []Character, characterGroups []CharacterGroup) error {
	owners := make(map[ArtifactOwner]bool, len(characters)+len(characterGroups))
	for _, character := range characters {
		owners[ArtifactOwner{Kind: ArtifactOwnerCharacter, ID: character.ID}] = true
	}
	for _, group := range characterGroups {
		owners[ArtifactOwner{Kind: ArtifactOwnerCharacterGroup, ID: group.ID}] = true
	}

	artifactIDs := make(map[string]bool, len(artifacts))
	for _, artifact := range artifacts {
		if !validItemID(artifact.ID) || artifactIDs[artifact.ID] {
			return errors.New(i18n.Text("native_archive_artifact_id_invalid"))
		}
		if strings.TrimSpace(artifact.Title) == "" {
			return errors.New(i18n.Text("native_artifact_title_required"))
		}
		if artifact.Owner != nil && !owners[*artifact.Owner] {
			return i18n.Errorf("native_artifact_owner_invalid", artifact.Title)
		}
		artifactIDs[artifact.ID] = true
	}

	groupIDs := make(map[string]bool, len(groups))
	for _, group := range groups {
		if !validItemID(group.ID) || groupIDs[group.ID] {
			return errors.New(i18n.Text("native_archive_artifact_group_id_invalid"))
		}
		if strings.TrimSpace(group.Title) == "" {
			return errors.New(i18n.Text("native_artifact_group_title_required"))
		}
		groupIDs[group.ID] = true
		members := make(map[string]bool, len(group.ArtifactIDs))
		for _, id := range group.ArtifactIDs {
			if !artifactIDs[id] || members[id] {
				return i18n.Errorf("native_artifact_group_reference_invalid", group.Title)
			}
			members[id] = true
		}
	}
	return nil
}
