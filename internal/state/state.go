package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// AppState holds lightweight persisted UX state across sessions.
type AppState struct {
	LastModel string `json:"last_model,omitempty"`
}

func defaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ollamacli_state.json"), nil
}

// LoadFrom reads state from path. Missing file returns empty state without error.
func LoadFrom(path string) (AppState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return AppState{}, nil
		}
		return AppState{}, err
	}
	var s AppState
	if err := json.Unmarshal(data, &s); err != nil {
		return AppState{}, err
	}
	s.LastModel = strings.TrimSpace(s.LastModel)
	return s, nil
}

// SaveTo writes state to path.
func SaveTo(path string, s AppState) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// GetLastModel returns the last used model from ~/.ollamacli_state.json, or "".
func GetLastModel() string {
	path, err := defaultPath()
	if err != nil {
		return ""
	}
	s, err := LoadFrom(path)
	if err != nil {
		return ""
	}
	return s.LastModel
}

// SaveLastModel persists the given model name to ~/.ollamacli_state.json.
func SaveLastModel(model string) error {
	model = strings.TrimSpace(model)
	if model == "" {
		return nil
	}
	path, err := defaultPath()
	if err != nil {
		return err
	}
	s, _ := LoadFrom(path)
	s.LastModel = model
	return SaveTo(path, s)
}

// ClearLastModel removes the persisted last-used model from ~/.ollamacli_state.json.
func ClearLastModel() error {
	path, err := defaultPath()
	if err != nil {
		return err
	}
	s, _ := LoadFrom(path)
	s.LastModel = ""
	return SaveTo(path, s)
}
