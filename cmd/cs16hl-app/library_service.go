package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/mathcale/cs16-highlights/internal/modules/library"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

type LibraryService struct {
	scan       *usecases.ScanLibraryUseCase
	settings   libraryStore
	pickFolder func(dir string) (string, error)
	pickDemo   func(dir string) (string, error)
}

func NewLibraryService(mod *library.Module) *LibraryService {
	path, _ := defaultLibraryStorePath()

	return &LibraryService{
		scan:       mod.ScanLibrary,
		settings:   libraryStore{path: path},
		pickFolder: pickFolderPath,
		pickDemo:   pickDemoPath,
	}
}

type DemoSummary struct {
	Path            string  `json:"path"`
	Name            string  `json:"name"`
	Size            int64   `json:"size"`
	ModTime         int64   `json:"modTime"`
	Map             string  `json:"map"`
	Server          string  `json:"server"`
	DurationSeconds float64 `json:"durationSeconds"`
	Truncated       bool    `json:"truncated"`
	Error           string  `json:"error,omitempty"`
}

func (s *LibraryService) DefaultDir() string {
	if dir := s.settings.load().Folder; dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}

	return defaultDemoDir()
}

func (s *LibraryService) ChooseFolder(current string) (string, error) {
	if current == "" {
		current = s.DefaultDir()
	}

	dir, err := s.pickFolder(current)
	if err != nil || dir == "" {
		return "", err
	}

	if err := s.settings.save(librarySettings{Folder: dir}); err != nil {
		return dir, err
	}

	return dir, nil
}

func (s *LibraryService) ChooseDemo(current string) (string, error) {
	if current == "" {
		current = s.DefaultDir()
	}

	return s.pickDemo(current)
}

func (s *LibraryService) Scan(dir string) ([]DemoSummary, error) {
	if dir == "" {
		dir = s.DefaultDir()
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

// DemoPaths lists every .dem file of the folder, junk included. Saved work of a demo the New
// project list hides stays reachable by matching legacy clip files against these paths.
func (s *LibraryService) DemoPaths(dir string) ([]string, error) {
	if dir == "" {
		dir = s.DefaultDir()
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(entries))

	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".dem") {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}

	return paths, nil
}

func summarize(d domain.DemoFile) DemoSummary {
	return DemoSummary{
		Path:            d.Path,
		Name:            d.Name,
		Size:            d.Size,
		ModTime:         d.ModTime.Unix(),
		Map:             d.Map,
		Server:          d.Server,
		DurationSeconds: d.Duration.Seconds(),
		Truncated:       d.Truncated,
		Error:           d.Err,
	}
}

func pickFolderPath(dir string) (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Choose the demo folder").
		SetDirectory(dir).
		CanChooseFiles(false).
		CanChooseDirectories(true).
		PromptForSingleSelection()
}

func pickDemoPath(dir string) (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Open a demo").
		SetDirectory(dir).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Demos", "*.dem").
		PromptForSingleSelection()
}
