package main

import (
	"os"
	"path/filepath"
)

const (
	demoDirEnv = "CS16_DEMO_DIR"
	gameDirEnv = "CS16_GAME_DIR"
	configName = "cs16-highlights"
)

func halfLifeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "Steam", "steamapps", "common", "Half-Life")
}

// defaultDemoDir is the cstrike folder of the Linux Steam install. CS16_DEMO_DIR overrides it.
func defaultDemoDir() string {
	if dir := os.Getenv(demoDirEnv); dir != "" {
		return dir
	}
	if root := halfLifeDir(); root != "" {
		return filepath.Join(root, "cstrike")
	}
	return ""
}

// defaultGameDir is the Half-Life install root the preview reads game files from.
// CS16_GAME_DIR overrides it.
func defaultGameDir() string {
	if dir := os.Getenv(gameDirEnv); dir != "" {
		return dir
	}
	return halfLifeDir()
}

// clipListDir is where the per-demo clip lists live, under the user config directory.
func clipListDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, configName, "clips"), nil
}
