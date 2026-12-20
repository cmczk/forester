package project

import (
	"encoding/base64"
	"slices"
	"testing"
)

func TestTimerAudioSurvivesProjectSaveAndDuplicate(t *testing.T) {
	created, err := Create("Writing", t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	path := created.Project.Path
	if files, err := TimerAudioFiles(path); err != nil || len(files) != 0 {
		t.Fatalf("new project audio = %v, %v", files, err)
	}

	first := base64.StdEncoding.EncodeToString([]byte("first audio"))
	second := base64.StdEncoding.EncodeToString([]byte("second audio"))
	name, err := ImportTimerAudio(path, "Свеча.MP3", first)
	if err != nil || name != "Свеча.MP3" {
		t.Fatalf("first import = %q, %v", name, err)
	}
	name, err = ImportTimerAudio(path, "Свеча.MP3", second)
	if err != nil || name != "Свеча (2).MP3" {
		t.Fatalf("second import = %q, %v", name, err)
	}
	if _, err := ImportTimerAudio(path, "../escape.mp3", first); err == nil {
		t.Fatal("import accepted a path instead of a filename")
	}
	if _, err := ImportTimerAudio(path, "invalid.mp3", "invalid!"); err == nil {
		t.Fatal("import accepted invalid base64")
	}
	if _, err := Save(path, created.Revision, []Text{{ID: "story", Title: "Draft", Kind: TextKindShortStory, HTML: "<p>Text</p>"}},
		nil, []RootItem{{ID: "story"}}, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("save after audio import: %v", err)
	}
	duplicate, err := Duplicate(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, projectPath := range []string{path, duplicate.Path} {
		files, err := TimerAudioFiles(projectPath)
		if err != nil || !slices.Equal(files, []string{"Свеча.MP3", "Свеча (2).MP3"}) {
			t.Fatalf("audio in %s = %v, %v", projectPath, files, err)
		}
		for i, encoded := range []string{first, second} {
			data, err := TimerAudioSource(projectPath, files[i])
			if err != nil || data != "data:audio/mpeg;base64,"+encoded {
				t.Fatalf("audio from %s = %q, %v", projectPath, data, err)
			}
		}
	}
}
