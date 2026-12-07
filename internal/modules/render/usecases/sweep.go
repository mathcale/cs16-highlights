package usecases

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func SweepStaleWorkDirs(root string, maxAge time.Duration, now time.Time) int {
	if root == "" {
		root = os.TempDir()
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}

	removed := 0

	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), WorkDirPrefix) {
			continue
		}

		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) <= maxAge {
			continue
		}

		if os.RemoveAll(filepath.Join(root, e.Name())) == nil {
			removed++
		}
	}

	return removed
}
