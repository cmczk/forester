package desktop

import (
	"errors"
	"slices"
	"strings"
)

type FontService struct{}

// SystemFonts lists the font families exposed by the operating system.
func (*FontService) SystemFonts() ([]string, error) {
	families, err := systemFontFamilies()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(families))
	unique := make([]string, 0, len(families))
	for _, family := range families {
		family = strings.TrimSpace(family)
		key := strings.ToLower(family)
		if family != "" && !seen[key] {
			seen[key] = true
			unique = append(unique, family)
		}
	}
	if len(unique) == 0 {
		return nil, errors.New("не найдены системные шрифты")
	}
	slices.Sort(unique)
	return unique, nil
}
