package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	libraryFileName  = "library.json"
	settingsDirMode  = 0o750
	settingsFileMode = 0o600
)

type librarySettings struct {
	Folder string `json:"folder"`
}

type libraryStore struct {
	path string
}

func defaultLibraryStorePath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, configName, libraryFileName), nil
}

func (st libraryStore) load() librarySettings {
	var out librarySettings
	if st.path == "" {
		return out
	}

	data, err := os.ReadFile(st.path)
	if err != nil {
		return librarySettings{}
	}

	if err := json.Unmarshal(data, &out); err != nil {
		return librarySettings{}
	}

	return out
}

func (st libraryStore) save(settings librarySettings) error {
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
