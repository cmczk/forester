package project

import (
	"errors"

	"changeme/internal/i18n"
)

type IdeaNoteColor string

const (
	IdeaNoteColorDefault IdeaNoteColor = ""
	IdeaNoteColorRose    IdeaNoteColor = "rose"
	IdeaNoteColorCopper  IdeaNoteColor = "copper"
	IdeaNoteColorAmber   IdeaNoteColor = "amber"
	IdeaNoteColorMoss    IdeaNoteColor = "moss"
	IdeaNoteColorTeal    IdeaNoteColor = "teal"
	IdeaNoteColorLilac   IdeaNoteColor = "lilac"
)

func (color IdeaNoteColor) valid() bool {
	switch color {
	case IdeaNoteColorDefault, IdeaNoteColorRose, IdeaNoteColorCopper, IdeaNoteColorAmber, IdeaNoteColorMoss, IdeaNoteColorTeal, IdeaNoteColorLilac:
		return true
	default:
		return false
	}
}

type IdeaNote struct {
	ID      string        `json:"id"`
	Text    string        `json:"text"`
	X       int           `json:"x"`
	Y       int           `json:"y"`
	Width   int           `json:"width"`
	Height  int           `json:"height"`
	Color   IdeaNoteColor `json:"color,omitempty"`
	Trashed bool          `json:"trashed,omitempty"`
}

// ReadIdeaNotes reads the project manifest without loading works or assets.
func ReadIdeaNotes(path string) ([]IdeaNote, error) {
	archive, err := openEditableProjectArchive(path)
	if err != nil {
		return nil, err
	}
	defer archive.file.Close()
	return archive.manifest.IdeaNotes, nil
}

func validateIdeaNotes(notes []IdeaNote) error {
	ids := make(map[string]bool, len(notes))
	for _, note := range notes {
		if !validItemID(note.ID) || ids[note.ID] || note.Width <= 0 || note.Height <= 0 || !note.Color.valid() {
			return errors.New(i18n.Text("native_archive_idea_note_invalid"))
		}
		ids[note.ID] = true
	}
	return nil
}
