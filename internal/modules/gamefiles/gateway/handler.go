// Package gateway is the HTTP face of the gamefiles module.
package gateway

import (
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles/internal/adapter"
)

const (
	demoRoute = "/files/demo"
	gameRoute = "/files/game/"
	csRoute   = "/files/cs/"

	corePackName    = "packs/cstrike-core.pk3"
	corePackVersion = "packs/cstrike-core.version"
)

type Layers interface {
	Open(rel string) (fs.File, error)
}

type CorePack interface {
	Version() (string, error)
	Open() (*os.File, error)
}

// Deps are the install the handler reads. With no Game the game routes answer not found and
// only demos are served.
type Deps struct {
	Game   fs.FS
	Layers Layers
	Pack   CorePack
}

// Handler serves local files, read only: a demo by absolute path (/files/demo?path=...), any
// file under the Half-Life install root (/files/game/<path>) and engine content looked up
// across the game layers (/files/cs/<path>). Range requests work, so a <video> or fetch can
// seek.
type Handler struct {
	deps Deps
}

func New(deps Deps) *Handler { return &Handler{deps: deps} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case r.URL.Path == demoRoute:
		h.serveDemo(w, r)
	case strings.HasPrefix(r.URL.Path, gameRoute):
		h.serveGame(w, r, strings.TrimPrefix(r.URL.Path, gameRoute))
	case strings.HasPrefix(r.URL.Path, csRoute):
		h.serveLayered(w, r, strings.TrimPrefix(r.URL.Path, csRoute))
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) serveDemo(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if p == "" || !filepath.IsAbs(p) || !strings.EqualFold(filepath.Ext(p), ".dem") {
		http.Error(w, "expected an absolute path to a .dem file", http.StatusBadRequest)
		return
	}
	f, err := os.Open(filepath.Clean(p)) //nolint:gosec // reads a .dem the user picked
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	serveFile(w, r, f)
}

func (h *Handler) serveGame(w http.ResponseWriter, r *http.Request, rel string) {
	if h.deps.Game == nil {
		http.NotFound(w, r)
		return
	}
	// fs.ValidPath rejects "..", absolute and empty elements; backslashes are refused too so a
	// path cannot mean something else on another platform.
	if !validGamePath(rel) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	f, err := h.deps.Game.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	serveFile(w, r, f)
}

func (h *Handler) serveLayered(w http.ResponseWriter, r *http.Request, rel string) {
	if h.deps.Layers == nil {
		http.NotFound(w, r)
		return
	}
	if !validGamePath(rel) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if rel == corePackName || rel == corePackVersion {
		h.serveCorePack(w, r, rel)
		return
	}
	f, err := h.deps.Layers.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	serveFile(w, r, f)
}

// serveCorePack answers the two files xash-cs-demo asks for: the pack and its version.
func (h *Handler) serveCorePack(w http.ResponseWriter, r *http.Request, rel string) {
	if rel == corePackVersion {
		version, err := h.deps.Pack.Version()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, version)
		return
	}
	f, err := h.deps.Pack.Open()
	if err != nil {
		if errors.Is(err, adapter.ErrNoContent) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "core pack unavailable", http.StatusInternalServerError)
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", "application/zip")
	serveFile(w, r, f)
}

func serveFile(w http.ResponseWriter, r *http.Request, f fs.File) {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "file is not seekable", http.StatusInternalServerError)
		return
	}
	if w.Header().Get("Content-Type") == "" {
		ctype := mime.TypeByExtension(path.Ext(info.Name()))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ctype)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, info.Name(), info.ModTime(), rs)
}

func validGamePath(rel string) bool {
	return fs.ValidPath(rel) && rel != "." && !strings.ContainsRune(rel, '\\')
}
