package main

import (
	"context"

	"github.com/mathcale/cs16-highlights/internal/modules/library"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

// LibraryService lists the demos of a directory for the UI.
type LibraryService struct {
	scan *usecases.ScanLibraryUseCase
}

func NewLibraryService(mod *library.Module) *LibraryService {
	return &LibraryService{scan: mod.ScanLibrary}
}

// DemoSummary is the row the library list shows. ModTime is Unix seconds.
type DemoSummary struct {
	Path            string  `json:"path"`
	Name            string  `json:"name"`
	Size            int64   `json:"size"`
	ModTime         int64   `json:"modTime"`
	Map             string  `json:"map"`
	DurationSeconds float64 `json:"durationSeconds"`
	Truncated       bool    `json:"truncated"`
	Error           string  `json:"error,omitempty"`
}

// DefaultDir is the folder the library opens with.
func (s *LibraryService) DefaultDir() string { return defaultDemoDir() }

// Scan lists the demos of dir, newest first, without the junk ones. An empty dir means the
// default one.
func (s *LibraryService) Scan(dir string) ([]DemoSummary, error) {
	if dir == "" {
		dir = defaultDemoDir()
	}
	demos, err := s.scan.Execute(context.Background(), usecases.ScanInput{Dir: dir})
	if err != nil {
		return nil, err
	}
	out := make([]DemoSummary, len(demos))
	for i, d := range demos {
		out[i] = summarize(d)
	}
	return out, nil
}

func summarize(d domain.DemoFile) DemoSummary {
	return DemoSummary{
		Path:            d.Path,
		Name:            d.Name,
		Size:            d.Size,
		ModTime:         d.ModTime.Unix(),
		Map:             d.Map,
		DurationSeconds: d.Duration.Seconds(),
		Truncated:       d.Truncated,
		Error:           d.Err,
	}
}
