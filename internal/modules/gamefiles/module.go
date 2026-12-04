// Package gamefiles serves the game files of a local Half-Life install (maps, models, sounds,
// the demo to play) over HTTP for the XashJS engine, read only. The desktop app hands the
// handler to its webview and the render pipeline hands it to headless Chromium.
package gamefiles

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles/gateway"
	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles/internal/adapter"
)

const cacheName = "cs16-highlights"

// Config names the Half-Life install root (the folder that holds cstrike and valve) and the
// directory where the built core pack is kept between runs. An empty CacheDir means the user
// cache directory.
type Config struct {
	GameRoot string
	CacheDir string
}

type Module struct {
	// Handler answers /files/cs/..., /files/game/... and /files/demo?path=...
	Handler http.Handler
}

func New(cfg Config) *Module {
	deps := gateway.Deps{}
	if cfg.GameRoot != "" {
		deps.Game = os.DirFS(cfg.GameRoot)
		deps.Layers = adapter.NewLayered(deps.Game)
		deps.Pack = adapter.NewCorePack(adapter.CorePackConfig{
			Root:     deps.Game,
			Key:      filepath.Clean(cfg.GameRoot),
			CacheDir: cacheDir(cfg.CacheDir),
		})
	}
	return &Module{Handler: gateway.New(deps)}
}

func cacheDir(dir string) string {
	if dir != "" {
		return dir
	}
	if base, err := os.UserCacheDir(); err == nil {
		return filepath.Join(base, cacheName)
	}
	return filepath.Join(os.TempDir(), cacheName)
}
