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
	user settings.User
}

func newUserSettingsService(path string) *UserSettingsService {
	user, err := settings.ReadUser(path)
	if err != nil {
		log.Printf("Could not read Forester user settings: %v", err)
		user = settings.User{}
	}
	if !i18n.Supports(user.Language) {
		user.Language = i18n.DefaultLocale
	}
	i18n.SetLocale(user.Language)
	return &UserSettingsService{path: path, user: user}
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
	user := s.user
	user.Language = language
	if err := s.save(user); err != nil {
		return err
	}
	i18n.SetLocale(language)
	return nil
}

func (s *UserSettingsService) DefaultSidebarOnRight() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user.DefaultSidebarOnRight
}

func (s *UserSettingsService) SetDefaultSidebarOnRight(onRight bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user := s.user
	user.DefaultSidebarOnRight = onRight
	return s.save(user)
}

func (s *UserSettingsService) AutoPairBrackets() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user.AutoPairBrackets
}

func (s *UserSettingsService) SetAutoPairBrackets(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user := s.user
	user.AutoPairBrackets = enabled
	return s.save(user)
}

func (s *UserSettingsService) TypewriterSound() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user.TypewriterSound
}

func (s *UserSettingsService) SetTypewriterSound(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user := s.user
	user.TypewriterSound = enabled
	return s.save(user)
}

func (s *UserSettingsService) RandomIdeaHidden() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.user.RandomIdeaHidden
}

func (s *UserSettingsService) SetRandomIdeaHidden(hidden bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user := s.user
	user.RandomIdeaHidden = hidden
	return s.save(user)
}

func (s *UserSettingsService) save(user settings.User) error {
	if err := settings.WriteUser(s.path, user); err != nil {
		return err
	}
	s.user = user
	return nil
}
