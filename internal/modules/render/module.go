// Package render turns a list of clips of a demo into one video. Each clip is played in
// headless Chromium on the XashJS engine and recorded frame by frame, then ffmpeg joins the
// clips with the chosen transitions.
package render

import (
	"io/fs"
	"net/http"
	"os"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/adapter/chromium"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/adapter/ffmpeg"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

type Module struct {
	Render *usecases.RenderUseCase
}

// Config wires the render pipeline.
type Config struct {
	// Engine is the xash directory of the frontend build (engine/, assets/ and lib/).
	Engine fs.FS
	// Files serves /files/cs/, /files/game/ and /files/demo (the gamefiles module's handler).
	Files http.Handler
	// ChromiumPath overrides the lookup: $CS16HL_CHROMIUM, PATH, then the newest Playwright
	// download.
	ChromiumPath string
	// FFmpegPath defaults to ffmpeg on PATH.
	FFmpegPath string
	GPU        domain.GPUMode
	// Logf receives one line per notable event (the renderer in use, a GPU fallback).
	Logf func(format string, args ...any)
}

const staleWorkDirAge = 24 * time.Hour

func New(cfg Config) *Module {
	if n := usecases.SweepStaleWorkDirs("", staleWorkDirAge, time.Now()); n > 0 && cfg.Logf != nil {
		cfg.Logf("removed %d stale render directories", n)
	}
	var capturer port.ClipCapturer = chromium.NewCapturer(chromium.Config{
		ChromiumPath: cfg.ChromiumPath,
		FFmpegPath:   cfg.FFmpegPath,
		GPU:          cfg.GPU,
		Engine:       cfg.Engine,
		Files:        cfg.Files,
		Logf:         cfg.Logf,
	})
	var composer port.Composer = ffmpeg.NewComposer(cfg.FFmpegPath)
	return &Module{Render: usecases.NewRenderUseCase(capturer, composer)}
}

// FindChromium reports the Chromium a render would launch: explicit, else $CS16HL_CHROMIUM,
// else one on PATH, else the newest Playwright download.
func FindChromium(explicit string) (string, error) {
	home, _ := os.UserHomeDir()
	return chromium.FindChromium(explicit, home)
}
