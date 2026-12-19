package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type Location struct {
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

type LocationGroup struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	LocationIDs       []string `json:"locationIds"`
	ParentID          string   `json:"parentId,omitempty"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func validateLocations(locations []Location, groups []LocationGroup) error {
	locationIDs := make(map[string]bool, len(locations))
	for _, location := range locations {
		if !validItemID(location.ID) || locationIDs[location.ID] {
			return errors.New(i18n.Text("native_archive_location_id_invalid"))
		}
		if strings.TrimSpace(location.Title) == "" {
			return errors.New(i18n.Text("native_location_title_required"))
		}
		locationIDs[location.ID] = true
	}

	groupsByID := make(map[string]LocationGroup, len(groups))
	for _, group := range groups {
		if _, exists := groupsByID[group.ID]; !validItemID(group.ID) || exists {
			return errors.New(i18n.Text("native_archive_location_group_id_invalid"))
		}
		if strings.TrimSpace(group.Title) == "" {
			return errors.New(i18n.Text("native_location_group_title_required"))
		}
		groupsByID[group.ID] = group
		members := make(map[string]bool, len(group.LocationIDs))
		for _, id := range group.LocationIDs {
			if !locationIDs[id] || members[id] {
				return i18n.Errorf("native_location_group_reference_invalid", group.Title)
			}
			members[id] = true
		}
	}

	if id := invalidFolderParent(groupsByID, func(group LocationGroup) string { return group.ParentID }); id != "" {
		return i18n.Errorf("native_location_group_parent_invalid", groupsByID[id].Title)
	}
	return nil
}
