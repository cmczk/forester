//go:build server || (!cgo && (darwin || (linux && !android))) || (!darwin && !linux && !windows)

package desktop

import "errors"

func systemFontFamilies() ([]string, error) {
	return nil, errors.New("системные шрифты недоступны в этой сборке")
}
