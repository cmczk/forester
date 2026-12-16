package desktop

import (
	"errors"
	"log"
	"sync"

	"changeme/internal/i18n"
	"changeme/internal/settings"
)

type UserSettingsService struct {
	path string
	mu   sync.Mutex
}

func newUserSettingsService(path string) *UserSettingsService {
	user, err := settings.ReadUser(path)
	if err != nil {
		log.Printf("Could not read Forester user settings: %v", err)
	}
	if err != nil || !i18n.Supports(user.Language) {
		user.Language = i18n.DefaultLocale
	}
	i18n.SetLocale(user.Language)
	return &UserSettingsService{path: path}
}

func (s *UserSettingsService) Language() string {
	return i18n.Locale()
}

func (s *UserSettingsService) SetLanguage(language string) error {
	if !i18n.Supports(language) {
		return errors.New(i18n.Text("native_language_unsupported"))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := settings.WriteUser(s.path, settings.User{Language: language}); err != nil {
		return err
	}
	i18n.SetLocale(language)
	return nil
}
