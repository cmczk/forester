package messages

import (
	"embed"
	"encoding/json"
)

//go:embed en.json ru.json be.json pl.json
var files embed.FS

func Load(locale string) (map[string]string, error) {
	data, err := files.ReadFile(locale + ".json")
	if err != nil {
		return nil, err
	}
	var messages map[string]string
	err = json.Unmarshal(data, &messages)
	return messages, err
}
