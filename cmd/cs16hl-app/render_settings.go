package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

const (
	settingsFileName = "render.json"
	settingsDirMode  = 0o750
	settingsFileMode = 0o600
)

// RenderSettings is what the Render panel remembers between sessions.
type RenderSettings struct {
	MusicPath   string  `json:"musicPath"`
	MusicVolume float64 `json:"musicVolume"`
}

// settingsStore keeps RenderSettings in one JSON file under the user config directory.
type settingsStore struct {
	path string
}

func defaultSettingsPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, configName, settingsFileName), nil
}

// load returns the defaults when nothing was saved yet or the file is unreadable: a damaged
// settings file must never stop a render.
func (st settingsStore) load() RenderSettings {
	defaults := RenderSettings{MusicVolume: domain.DefaultMusicVolume}
	if st.path == "" {
		return defaults
	}
	data, err := os.ReadFile(st.path)
	if err != nil {
		return defaults
	}
	out := defaults
	if err := json.Unmarshal(data, &out); err != nil || out.MusicVolume <= 0 || out.MusicVolume > 1 {
		return defaults
	}
	return out
}

// save writes through a sibling file so a crash never leaves half a file.
func (st settingsStore) save(settings RenderSettings) error {
	if st.path == "" {
		return errors.New("no settings location")
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(st.path), settingsDirMode); err != nil {
		return err
	}
	part := st.path + ".part"
	if err = os.WriteFile(part, data, settingsFileMode); err != nil {
		return err
	}
	if err = os.Rename(part, st.path); err != nil {
		_ = os.Remove(part)
		return err
	}
	return nil
}
