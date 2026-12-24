package settings

import (
	"encoding/json"
	"errors"
	"os"
)

type User struct {
	Language              string `json:"language"`
	AutoPairBrackets      bool   `json:"autoPairBrackets"`
	TypewriterSound       bool   `json:"typewriterSound,omitempty"`
	RandomIdeaHidden      bool   `json:"randomIdeaHidden,omitempty"`
	DefaultSidebarOnRight bool   `json:"defaultSidebarOnRight,omitempty"`
}

func ReadUser(path string) (User, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return User{}, nil
	}
	if err != nil {
		return User{}, err
	}
	var user User
	err = json.Unmarshal(data, &user)
	return user, err
}

func WriteUser(path string, user User) error {
	return writeJSON(path, user)
}
