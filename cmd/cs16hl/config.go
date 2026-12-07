package main

import (
	"os"
	"path/filepath"
)

const demoDirEnv = "CS16_DEMO_DIR"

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
