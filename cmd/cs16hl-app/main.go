// Command cs16hl-app is the desktop app composition root: it wires the modules into Wails v3
// services and serves the embedded frontend.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/mathcale/cs16-highlights/frontend"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist"
	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles"
	"github.com/mathcale/cs16-highlights/internal/modules/highlight"
	"github.com/mathcale/cs16-highlights/internal/modules/library"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match"
)

const (
	appName     = "CS 1.6 Highlights"
	appID       = "dev.mathcale.cs16hl"
	programName = "cs16hl-app"

	windowWidth     = 1280
	windowHeight    = 800
	windowMinWidth  = 960
	windowMinHeight = 600
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	clipsDir, err := clipListDir()
	if err != nil {
		return err
	}

	libraryMod := library.New(library.Config{Policy: domain.DefaultJunkPolicy()})
	matchMod := match.New(match.Deps{})
	highlightMod := highlight.New()
	clipMod := cliplist.New(cliplist.Config{Dir: clipsDir})

	files := gamefiles.New(gamefiles.Config{GameRoot: defaultGameDir()})

	renderService, err := newRenderService(files)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle("/files/", files.Handler)

	if os.Getenv(debugLogEnv) != "" {
		mux.Handle(debugLogRoute, debugLogHandler{out: os.Stderr})
	}

	if script := os.Getenv(debugEvalEnv); script != "" {
		mux.Handle(debugEvalRoute, debugEvalHandler{path: script})
	}

	mux.Handle("/", application.AssetFileServerFS(frontend.Dist))

	app := application.New(application.Options{
		Name:        appName,
		Description: "Find and render your Counter-Strike 1.6 highlights",
		Services: []application.Service{
			application.NewService(NewLibraryService(libraryMod)),
			application.NewService(NewAnalysisService(matchMod, highlightMod)),
			application.NewService(NewClipService(clipMod)),
			application.NewService(renderService),
		},
		Assets: application.AssetOptions{Handler: mux},
		Linux: application.LinuxOptions{
			ApplicationID: appID,
			ProgramName:   programName,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            appName,
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		BackgroundColour: application.NewRGB(13, 13, 14),
		URL:              "/",
	})

	return app.Run()
}
