package project

import (
	"archive/zip"
	"encoding/base64"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"changeme/internal/i18n"
)

const (
	timerAudioPrefix = "timer-audio/"
	// Wails' bridge transports base64 in memory. Keep the encoded payload below its 64 MiB limit.
	maxTimerAudioSize = 32 * 1024 * 1024
)

func timerAudioType(name string) string {
	if name == "" || len(name) > 1024 || strings.ContainsAny(name, "/\\\x00") {
		return ""
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp3":
		return "audio/mpeg"
	case ".wav", ".wave":
		return "audio/wav"
	case ".ogg", ".oga", ".opus":
		return "audio/ogg"
	case ".m4a", ".mp4":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".flac":
		return "audio/flac"
	case ".webm":
		return "audio/webm"
	case ".aif", ".aiff":
		return "audio/aiff"
	}
	return ""
}

func TimerAudioFiles(path string) ([]string, error) {
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return nil, err
	}
	defer source.file.Close()
	var names []string
	for _, entry := range source.archive.File {
		name, found := strings.CutPrefix(entry.Name, timerAudioPrefix)
		if found && !entry.FileInfo().IsDir() && timerAudioType(name) != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

func ImportTimerAudio(path, name, encoded string) (string, error) {
	if len(name) > 1000 || timerAudioType(name) == "" {
		return "", i18n.Error("native_timer_audio_unsupported")
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(maxTimerAudioSize) {
		return "", i18n.Error("native_timer_audio_too_large")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 {
		return "", i18n.Error("native_timer_audio_unreadable")
	}
	if len(data) > maxTimerAudioSize {
		return "", i18n.Error("native_timer_audio_too_large")
	}
	source, err := openEditableProjectArchive(path)
	if err != nil {
		return "", err
	}
	defer source.file.Close()

	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(Filename(strings.TrimSuffix(name, extension), extension, "audio"), extension)
	name = stem + extension
	for suffix := 2; source.entries[timerAudioPrefix+name] != nil; suffix++ {
		name = fmt.Sprintf("%s (%d)%s", stem, suffix, extension)
	}
	manifest, err := readArchiveEntry(source.entries, manifestName, maxManifestSize)
	if err != nil {
		return "", err
	}
	extra := make([]*zip.File, 0, len(source.archive.File)-1)
	for _, entry := range source.archive.File {
		if entry.Name != manifestName {
			extra = append(extra, entry)
		}
	}
	// Like covers, audio attachments are independent of text revisions.
	if err := source.replace(func(out io.Writer) error {
		return writeArchiveContents(out, manifest, nil, extra, map[string][]byte{timerAudioPrefix + name: data})
	}); err != nil {
		return "", err
	}
	return name, nil
}

func TimerAudioSource(path, name string) (string, error) {
	mediaType := timerAudioType(name)
	if mediaType == "" {
		return "", i18n.Error("native_timer_audio_unsupported")
	}
	data, err := readProjectAsset(path, timerAudioPrefix+name, maxTimerAudioSize)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", i18n.Errorf("native_archive_entry_missing", name)
	}
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
