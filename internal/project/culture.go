package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type CulturalPhenomenon struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

type CulturalPhenomenonGroup struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	PhenomenonIDs     []string `json:"phenomenonIds"`
	ParentID          string   `json:"parentId,omitempty"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func validateCulture(phenomena []CulturalPhenomenon, groups []CulturalPhenomenonGroup) error {
	phenomenonIDs := make(map[string]bool, len(phenomena))
	for _, phenomenon := range phenomena {
		if !validItemID(phenomenon.ID) || phenomenonIDs[phenomenon.ID] {
			return errors.New(i18n.Text("native_archive_cultural_phenomenon_id_invalid"))
		}
		if strings.TrimSpace(phenomenon.Title) == "" {
			return errors.New(i18n.Text("native_cultural_phenomenon_title_required"))
		}
		phenomenonIDs[phenomenon.ID] = true
	}

	groupsByID := make(map[string]CulturalPhenomenonGroup, len(groups))
	for _, group := range groups {
		if _, exists := groupsByID[group.ID]; !validItemID(group.ID) || exists {
			return errors.New(i18n.Text("native_archive_cultural_phenomenon_group_id_invalid"))
		}
		if strings.TrimSpace(group.Title) == "" {
			return errors.New(i18n.Text("native_cultural_phenomenon_group_title_required"))
		}
		groupsByID[group.ID] = group
		members := make(map[string]bool, len(group.PhenomenonIDs))
		for _, id := range group.PhenomenonIDs {
			if !phenomenonIDs[id] || members[id] {
				return i18n.Errorf("native_cultural_phenomenon_group_reference_invalid", group.Title)
			}
			members[id] = true
		}
	}

	if id := invalidFolderParent(groupsByID, func(group CulturalPhenomenonGroup) string { return group.ParentID }); id != "" {
		return i18n.Errorf("native_cultural_phenomenon_group_parent_invalid", groupsByID[id].Title)
	}
	return nil
}
