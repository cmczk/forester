package project

import (
	"errors"
	"strings"

	"changeme/internal/i18n"
)

type HistoryEvent struct {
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

type HistoryEventGroup struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	ShortDescription  string   `json:"shortDescription,omitempty"`
	Description       string   `json:"description,omitempty"`
	ImageID           string   `json:"imageId,omitempty"`
	ImageIDs          []string `json:"imageIds,omitempty"`
	PrimaryImageID    *string  `json:"primaryImageId,omitempty"`
	EventIDs          []string `json:"eventIds"`
	Trashed           bool     `json:"trashed,omitempty"`
	TrashedWithParent bool     `json:"trashedWithParent,omitempty"`
}

func validateHistory(events []HistoryEvent, groups []HistoryEventGroup) error {
	eventIDs := make(map[string]bool, len(events))
	for _, event := range events {
		if !validItemID(event.ID) || eventIDs[event.ID] {
			return errors.New(i18n.Text("native_archive_history_event_id_invalid"))
		}
		if strings.TrimSpace(event.Title) == "" {
			return errors.New(i18n.Text("native_history_event_title_required"))
		}
		eventIDs[event.ID] = true
	}

	groupIDs := make(map[string]bool, len(groups))
	for _, group := range groups {
		if !validItemID(group.ID) || groupIDs[group.ID] {
			return errors.New(i18n.Text("native_archive_history_event_group_id_invalid"))
		}
		if strings.TrimSpace(group.Title) == "" {
			return errors.New(i18n.Text("native_history_event_group_title_required"))
		}
		groupIDs[group.ID] = true
		members := make(map[string]bool, len(group.EventIDs))
		for _, id := range group.EventIDs {
			if !eventIDs[id] || members[id] {
				return i18n.Errorf("native_history_event_group_reference_invalid", group.Title)
			}
			members[id] = true
		}
	}
	return nil
}
