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
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

type Module struct {
	Render *usecases.RenderUseCase
}

type Config struct {
	Engine       fs.FS
	Files        http.Handler
	ChromiumPath string
	FFmpegPath   string
	GPU          domain.GPUMode
	Logf         func(format string, args ...any)
}

const staleWorkDirAge = 24 * time.Hour

func New(cfg Config) *Module {
	if n := usecases.SweepStaleWorkDirs("", staleWorkDirAge, time.Now()); n > 0 && cfg.Logf != nil {
		cfg.Logf("removed %d stale render directories", n)
	}

	capturer := chromium.NewCapturer(chromium.Config{
		ChromiumPath: cfg.ChromiumPath,
		FFmpegPath:   cfg.FFmpegPath,
		GPU:          cfg.GPU,
		Engine:       cfg.Engine,
		Files:        cfg.Files,
		Logf:         cfg.Logf,
	})

	composer := ffmpeg.NewComposer(cfg.FFmpegPath)

	return &Module{Render: usecases.NewRenderUseCase(capturer, composer)}
}

func FindChromium(explicit string) (string, error) {
	home, _ := os.UserHomeDir()

	return chromium.FindChromium(explicit, home)
}
