//go:build server || (!cgo && (darwin || (linux && !android))) || (!darwin && !linux && !windows)

package desktop

import (
	"errors"

	"changeme/internal/i18n"
)

func systemFontFamilies() ([]string, error) {
	return nil, errors.New(i18n.Text("native_system_fonts_unavailable"))
}
