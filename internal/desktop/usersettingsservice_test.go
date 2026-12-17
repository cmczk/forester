package desktop

import (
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
