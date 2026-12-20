package project

import (
	"slices"
	"testing"
)

func TestIdeaNotesSurviveProjectSavesAndCopies(t *testing.T) {
	created, err := Create("Ideas", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	path := created.Project.Path
	notes := []IdeaNote{
		{ID: "outline", Text: "Глава 1\nOpening scene", X: -120, Y: 42, Width: 320, Height: 192, Color: IdeaNoteColorLilac},
		{ID: "draft", X: 230, Y: -36, Width: 205, Height: 120, Trashed: true},
	}
	save := func(revision string, options ...SaveOptions) string {
		t.Helper()
		updated, err := Save(path, revision, created.Texts, created.Collections, created.RootOrder,
			nil, nil, nil, nil, nil, nil, nil, nil, options...)
		if err != nil {
			t.Fatal(err)
		}
		return updated
	}
	checkNotes := func(path string, want []IdeaNote) {
		t.Helper()
		opened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(opened.IdeaNotes, want) {
			t.Fatalf("notes = %+v, want %+v", opened.IdeaNotes, want)
		}
	}

	revision := save(created.Revision, SaveOptions{IdeaNotes: &notes})
	revision = save(revision, SaveOptions{})
	checkNotes(path, notes)

	copy, err := Duplicate(path)
	if err != nil {
		t.Fatal(err)
	}
	empty := []IdeaNote{}
	save(revision, SaveOptions{IdeaNotes: &empty})
	checkNotes(path, nil)
	checkNotes(copy.Path, notes)
}
