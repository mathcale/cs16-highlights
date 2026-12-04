package usecases

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SweepStaleWorkDirs removes the job directories under root (os.TempDir when empty) that were
// last modified more than maxAge before now, left behind by a render that was killed before
// it could clean up. It returns how many it removed.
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
