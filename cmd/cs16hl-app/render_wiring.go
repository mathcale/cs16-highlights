package main

import (
	"fmt"
	"io/fs"
	"log"
	"os/exec"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/mathcale/cs16-highlights/frontend"
	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles"
	"github.com/mathcale/cs16-highlights/internal/modules/render"
	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

const engineDir = "dist/xash"

// frontendEngine is the engine and library the frontend build embeds, which the capture page
// loads. It fails when the frontend was not built before this binary.
func frontendEngine() (fs.FS, error) {
	engine, err := fs.Sub(frontend.Dist, engineDir)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(engine, "lib/index.js"); err != nil {
		return nil, fmt.Errorf(
			"the frontend build is not embedded (cd frontend && npm run build): %w", err)
	}
	return engine, nil
}

// newRenderService wires the render module to the Wails app: events go to every window and
// the output dialog is the native save dialog.
func newRenderService(files *gamefiles.Module) (*RenderService, error) {
	settingsPath, err := defaultSettingsPath()
	if err != nil {
		log.Printf("no settings location, the music is not remembered: %v", err)
	}
	engine, err := frontendEngine()
	if err != nil {
		return nil, err
	}
	mod := render.New(render.Config{
		Engine: engine,
		Files:  files.Handler,
		GPU:    domain.GPUAuto,
		Logf:   log.Printf,
	})
	return NewRenderService(RenderDeps{
		Renderer:     mod.Render,
		FindChromium: func() (string, error) { return render.FindChromium("") },
		Emit: func(name string, data any) {
			application.Get().Event.Emit(name, data)
		},
		Output:    OutputPaths{Dir: defaultVideosDir(), Pick: pickSavePath},
		OpenDir:   openDir,
		PickMusic: pickMusicPath,
		Settings:  settingsStore{path: settingsPath},
	}), nil
}

func pickSavePath(in PickInput) (string, error) {
	return application.Get().Dialog.SaveFile().
		SetMessage("Save the video").
		SetDirectory(in.Dir).
		SetFilename(in.Filename).
		AddFilter("MP4 video", "*.mp4").
		CanCreateDirectories(true).
		PromptForSingleSelection()
}

func pickMusicPath(dir string) (string, error) {
	patterns := make([]string, len(domain.MusicExtensions))
	for i, ext := range domain.MusicExtensions {
		patterns[i] = "*" + ext
	}
	return application.Get().Dialog.OpenFile().
		SetTitle("Choose the background music").
		SetDirectory(dir).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Audio files", strings.Join(patterns, ";")).
		PromptForSingleSelection()
}

func openDir(dir string) error {
	cmd := exec.Command("xdg-open", dir) //nolint:gosec // dir is the folder of a video we wrote
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
