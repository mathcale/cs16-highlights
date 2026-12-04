package main

import (
	"os"
	"path/filepath"
)

const demoDirEnv = "CS16_DEMO_DIR"

// defaultDemoDir is the Linux Steam install of Half-Life. CS16_DEMO_DIR overrides it.
func defaultDemoDir() string {
	if dir := os.Getenv(demoDirEnv); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "Steam", "steamapps", "common",
		"Half-Life", "cstrike")
}

const gameDirEnv = "CS16_GAME_DIR"

// defaultGameDir is the Linux Steam install of Half-Life. CS16_GAME_DIR overrides it.
func defaultGameDir() string {
	if dir := os.Getenv(gameDirEnv); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "Steam", "steamapps", "common", "Half-Life")
}
