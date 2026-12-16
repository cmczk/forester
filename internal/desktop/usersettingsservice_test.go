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
	if err := service.SetLanguage("ru"); err != nil {
		t.Fatal(err)
	}
	i18n.SetLocale("en")
	restarted := newUserSettingsService(path)
	if got := restarted.Language(); got != "ru" {
		t.Fatalf("saved language = %q, want ru", got)
	}
	if got := project.ValidatePath("invalid").Error(); got != "неверный путь к файлу проекта" {
		t.Fatalf("native validation message = %q", got)
	}
	if err := restarted.SetLanguage("fr"); err == nil || restarted.Language() != "ru" {
		t.Fatal("unsupported language should leave the saved language unchanged")
	}
}
