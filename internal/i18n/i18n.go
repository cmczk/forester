package i18n

import (
	"fmt"
	"sync/atomic"

	"changeme/frontend/messages"
)

const DefaultLocale = "en"

var catalogs = map[string]map[string]string{
	DefaultLocale: loadCatalog(DefaultLocale),
	"ru":          loadCatalog("ru"),
	"be":          loadCatalog("be"),
	"pl":          loadCatalog("pl"),
}

// The desktop app uses one interface language for all native dialogs and messages.
var currentLocale atomic.Value

func Supports(locale string) bool {
	_, supported := catalogs[locale]
	return supported
}

func SetLocale(locale string) {
	currentLocale.Store(locale)
}

func Locale() string {
	if locale := currentLocale.Load(); locale != nil {
		return locale.(string)
	}
	return DefaultLocale
}

func loadCatalog(locale string) map[string]string {
	catalog, err := messages.Load(locale)
	if err != nil {
		panic(err)
	}
	return catalog
}

func Text(key string) string {
	if message, ok := catalogs[Locale()][key]; ok {
		return message
	}
	return catalogs[DefaultLocale][key]
}

func Format(key string, args ...any) string {
	return fmt.Sprintf(Text(key), args...)
}

func Errorf(key string, args ...any) error {
	return fmt.Errorf(Text(key), args...)
}

// Error keeps sentinel identity while rendering its message in the current locale.
type Error string

func (err Error) Error() string {
	return Text(string(err))
}
