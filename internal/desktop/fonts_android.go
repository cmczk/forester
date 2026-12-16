//go:build !server

package desktop

import (
	"encoding/xml"
	"errors"
	"os"

	"changeme/internal/i18n"
)

func systemFontFamilies() ([]string, error) {
	// Android resolves named families and aliases from the system and OEM font configurations.
	paths := []string{
		"/system/etc/font_fallback.xml",
		"/system/etc/fonts.xml",
		"/product/etc/fonts_customization.xml",
		"/vendor/etc/fonts.xml",
		"/vendor/etc/fallback_fonts.xml",
	}
	var families []string
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		type namedFamily struct {
			Name string `xml:"name,attr"`
		}
		var config struct {
			Families []namedFamily `xml:"family"`
			Lists    []namedFamily `xml:"family-list"`
			Aliases  []namedFamily `xml:"alias"`
		}
		if err := xml.Unmarshal(data, &config); err != nil {
			continue
		}
		for _, entries := range [][]namedFamily{config.Families, config.Lists, config.Aliases} {
			for _, entry := range entries {
				families = append(families, entry.Name)
			}
		}
	}
	if len(families) == 0 {
		return nil, errors.New(i18n.Text("native_android_font_config_failed"))
	}
	return families, nil
}
