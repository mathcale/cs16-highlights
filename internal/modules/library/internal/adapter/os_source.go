package adapter

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

// OSSource reads demos from the local filesystem. It never writes.
type OSSource struct{}

func NewOSSource() *OSSource { return &OSSource{} }

func (OSSource) List(dir string) ([]domain.FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list demos: %w", err)
	}
	files := make([]domain.FileInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".dem") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo(filepath.Join(dir, e.Name()), info))
	}
	return files, nil
}

func (OSSource) Stat(path string) (domain.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return domain.FileInfo{}, fmt.Errorf("stat demo: %w", err)
	}
	return fileInfo(path, info), nil
}

func (OSSource) Open(path string) (io.ReadSeekCloser, int64, error) {
	f, err := os.Open(path) //nolint:gosec // demo paths come from the user's library
	if err != nil {
		return nil, 0, fmt.Errorf("open demo: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, 0, fmt.Errorf("stat demo: %w", err)
	}
	return f, info.Size(), nil
}

func fileInfo(path string, info os.FileInfo) domain.FileInfo {
	return domain.FileInfo{
		Path:    path,
		Name:    info.Name(),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
}
