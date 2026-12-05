package main

import (
	"context"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/mathcale/cs16-highlights/internal/modules/library"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

// LibraryService lists the demos of a directory for the UI.
type LibraryService struct {
	scan     *usecases.ScanLibraryUseCase
	settings libraryStore
	// pickFolder and pickDemo show the native dialogs starting in dir and return the chosen
	// path, empty when the user cancels.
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

// DemoSummary is the row the library list shows. ModTime is Unix seconds.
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

// DefaultDir is the folder the library opens with: the one the user chose last when it still
// exists, otherwise the Steam install.
func (s *LibraryService) DefaultDir() string {
	if dir := s.settings.load().Folder; dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return defaultDemoDir()
}

// ChooseFolder opens the native folder dialog where the library is now and remembers the
// choice for the next start. It returns an empty string when the user cancels.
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

// ChooseDemo opens the native file dialog, filtered to .dem, where the library is now. It
// returns an empty string when the user cancels. The demo may live outside the library folder.
func (s *LibraryService) ChooseDemo(current string) (string, error) {
	if current == "" {
		current = s.DefaultDir()
	}
	return s.pickDemo(current)
}

// Scan lists the demos of dir, newest first, without the junk ones. An empty dir means the
// default one.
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
