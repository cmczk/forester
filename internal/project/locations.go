package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type Location struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Trashed bool   `json:"trashed,omitempty"`
}

type LocationGroup struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	LocationIDs []string `json:"locationIds"`
	ParentID    string   `json:"parentId,omitempty"`
	Trashed     bool     `json:"trashed,omitempty"`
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

	// Follow each parent chain once, including groups in the trash.
	visitedFrom := make(map[string]string, len(groups))
	for _, group := range groups {
		for current := group; ; {
			if start, visited := visitedFrom[current.ID]; visited {
				if start == group.ID {
					return i18n.Errorf("native_location_group_parent_invalid", current.Title)
				}
				break
			}
			visitedFrom[current.ID] = group.ID
			if current.ParentID == "" {
				break
			}
			parent, exists := groupsByID[current.ParentID]
			if !exists {
				return i18n.Errorf("native_location_group_parent_invalid", current.Title)
			}
			current = parent
		}
	}
	return nil
}
