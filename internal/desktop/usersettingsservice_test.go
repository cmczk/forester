package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"changeme/internal/i18n"
	"changeme/internal/project"
)

func TestUserSettingsLanguagePersists(t *testing.T) {
	initialLocale := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocale(initialLocale) })
	path := filepath.Join(t.TempDir(), "Forester", "settings.json")
	service := newUserSettingsService(path)
	if got := service.Language(); got != "en" {
		t.Fatalf("default language = %q, want en", got)
	}
	for _, test := range []struct {
		language string
		message  string
	}{
		{"ru", "неверный путь к файлу проекта"},
		{"be", "недапушчальны шлях да файла праекта"},
		{"pl", "nieprawidłowa ścieżka do pliku projektu"},
	} {
		t.Run(test.language, func(t *testing.T) {
			if err := service.SetLanguage(test.language); err != nil {
				t.Fatal(err)
			}
			i18n.SetLocale("en")
			restarted := newUserSettingsService(path)
			if got := restarted.Language(); got != test.language {
				t.Fatalf("saved language = %q, want %q", got, test.language)
			}
			if got := project.ValidatePath("invalid").Error(); got != test.message {
				t.Fatalf("native validation message = %q, want %q", got, test.message)
			}
			if err := restarted.SetLanguage("fr"); err == nil || restarted.Language() != test.language {
				t.Fatal("unsupported language should leave the saved language unchanged")
			}
		})
	}
}

func TestAutoPairBracketsPersistsAlongsideLanguage(t *testing.T) {
	initialLocale := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocale(initialLocale) })
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"language":"ru"}`), 0600); err != nil {
		t.Fatal(err)
	}

	service := newUserSettingsService(path)
	if service.AutoPairBrackets() {
		t.Fatal("auto pair brackets should default to off for existing settings")
	}
	if err := service.SetAutoPairBrackets(true); err != nil {
		t.Fatal(err)
	}
	service = newUserSettingsService(path)
	if !service.AutoPairBrackets() || service.Language() != "ru" {
		t.Fatal("enabling auto pair brackets should persist without changing the saved language")
	}
	if err := service.SetLanguage("pl"); err != nil {
		t.Fatal(err)
	}
	service = newUserSettingsService(path)
	if !service.AutoPairBrackets() || service.Language() != "pl" {
		t.Fatal("changing the saved language should preserve auto pair brackets")
	}
	if err := service.SetAutoPairBrackets(false); err != nil {
		t.Fatal(err)
	}
	service = newUserSettingsService(path)
	if service.AutoPairBrackets() || service.Language() != "pl" {
		t.Fatal("disabling auto pair brackets should persist without changing the saved language")
	}
}

func TestDefaultSidebarPositionPersists(t *testing.T) {
	initialLocale := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocale(initialLocale) })
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"language":"ru","autoPairBrackets":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	service := newUserSettingsService(path)
	if service.DefaultSidebarOnRight() {
		t.Fatal("sidebar should default to the left for older settings")
	}
	for _, onRight := range []bool{true, false} {
		if err := service.SetDefaultSidebarOnRight(onRight); err != nil {
			t.Fatal(err)
		}
		service = newUserSettingsService(path)
		if service.DefaultSidebarOnRight() != onRight || service.Language() != "ru" || !service.AutoPairBrackets() {
			t.Fatalf("sidebar position did not persist alongside user settings: %+v", service.user)
		}
	}
}

func TestRandomIdeaVisibilityPersistsAlongsideUserSettings(t *testing.T) {
	initialLocale := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocale(initialLocale) })
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"language":"ru","autoPairBrackets":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	service := newUserSettingsService(path)
	if service.RandomIdeaHidden() {
		t.Fatal("random notes should be visible with older settings")
	}
	for _, hidden := range []bool{true, false} {
		if err := service.SetRandomIdeaHidden(hidden); err != nil {
			t.Fatal(err)
		}
		service = newUserSettingsService(path)
		if service.RandomIdeaHidden() != hidden || service.Language() != "ru" || !service.AutoPairBrackets() {
			t.Fatalf("random note visibility did not persist alongside user settings: %+v", service.user)
		}
	}
}

func TestTypewriterSoundPersistsAlongsideUserSettings(t *testing.T) {
	initialLocale := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocale(initialLocale) })
	path := filepath.Join(t.TempDir(), "settings.json")
	if newUserSettingsService(path).TypewriterSound() {
		t.Fatal("typewriter sound should default to off for a new installation")
	}
	if err := os.WriteFile(path, []byte(`{"language":"ru","autoPairBrackets":true,"randomIdeaHidden":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	service := newUserSettingsService(path)
	if service.TypewriterSound() {
		t.Fatal("typewriter sound should default to off for existing settings")
	}
	for _, enabled := range []bool{true, false} {
		if err := service.SetTypewriterSound(enabled); err != nil {
			t.Fatal(err)
		}
		service = newUserSettingsService(path)
		if service.TypewriterSound() != enabled || service.Language() != "ru" || !service.AutoPairBrackets() || !service.RandomIdeaHidden() {
			t.Fatalf("typewriter sound did not persist alongside user settings: %+v", service.user)
		}
	}
}
