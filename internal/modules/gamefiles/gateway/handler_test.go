package gateway

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles/internal/adapter"
)

type HandlerSuite struct {
	suite.Suite
	root    string
	demoDir string
	handler *Handler
	cache   string
}

func TestHandlerSuite(t *testing.T) { suite.Run(t, new(HandlerSuite)) }

func (s *HandlerSuite) SetupTest() {
	base := s.T().TempDir()
	s.root = filepath.Join(base, "Half-Life")

	s.demoDir = filepath.Join(base, "demos")
	for _, d := range []string{
		filepath.Join(s.root, "cstrike", "maps"), s.demoDir,
	} {
		s.Require().NoError(os.MkdirAll(d, 0o750))
	}

	s.write(filepath.Join(s.root, "cstrike", "maps", "de_dust2.bsp"), "0123456789")
	s.write(filepath.Join(s.root, "cstrike", "autoexec.cfg"), "echo hi")
	s.write(filepath.Join(s.demoDir, "a.dem"), "HLDEMO-data")
	s.write(filepath.Join(s.demoDir, "notes.txt"), "secret")
	s.write(filepath.Join(base, "outside.txt"), "outside")
	s.cache = filepath.Join(base, "cache")
	s.handler = s.newHandler(s.root)
}

func (s *HandlerSuite) newHandler(root string) *Handler {
	if root == "" {
		return New(Deps{})
	}

	game := os.DirFS(root)

	return New(Deps{
		Game:   game,
		Layers: adapter.NewLayered(game),
		Pack: adapter.NewCorePack(adapter.CorePackConfig{
			Root: game, Key: root, CacheDir: s.cache,
		}),
	})
}

func (s *HandlerSuite) write(path, content string) {
	s.T().Helper()
	s.Require().NoError(os.WriteFile(path, []byte(content), 0o600))
}

func (s *HandlerSuite) get(target string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if len(header) == 2 {
		req.Header.Set(header[0], header[1])
	}

	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)

	return rec
}

func (s *HandlerSuite) demoURL(path string) string {
	return "/files/demo?path=" + url.QueryEscape(path)
}

func (s *HandlerSuite) TestServesADemo() {
	rec := s.get(s.demoURL(filepath.Join(s.demoDir, "a.dem")))

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("HLDEMO-data", rec.Body.String())
	s.Equal("nosniff", rec.Header().Get("X-Content-Type-Options"))
}

func (s *HandlerSuite) TestDemoSupportsRanges() {
	rec := s.get(s.demoURL(filepath.Join(s.demoDir, "a.dem")), "Range", "bytes=2-5")

	s.Equal(http.StatusPartialContent, rec.Code)
	s.Equal("DEMO", rec.Body.String())
	s.Equal("bytes 2-5/11", rec.Header().Get("Content-Range"))
}

func (s *HandlerSuite) TestDemoRejections() {
	tests := []struct {
		name   string
		target string
		want   int
	}{
		{"should refuse a path that is not a demo",
			s.demoURL(filepath.Join(s.demoDir, "notes.txt")), http.StatusBadRequest},
		{"should refuse a missing path parameter", "/files/demo", http.StatusBadRequest},
		{"should refuse a relative path", s.demoURL("a.dem"), http.StatusBadRequest},
		{"should answer not found for a missing demo",
			s.demoURL(filepath.Join(s.demoDir, "missing.dem")), http.StatusNotFound},
		{"should answer not found for a directory named like a demo",
			s.demoURL(filepath.Join(s.demoDir, "dir.dem")), http.StatusNotFound},
	}
	s.Require().NoError(os.Mkdir(filepath.Join(s.demoDir, "dir.dem"), 0o750))

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, s.get(tt.target).Code)
		})
	}
}

func (s *HandlerSuite) TestServesGameFiles() {
	rec := s.get("/files/game/cstrike/maps/de_dust2.bsp")

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("0123456789", rec.Body.String())
}

func (s *HandlerSuite) TestGameFilesSupportRanges() {
	rec := s.get("/files/game/cstrike/maps/de_dust2.bsp", "Range", "bytes=-3")

	s.Equal(http.StatusPartialContent, rec.Code)
	s.Equal("789", rec.Body.String())
}

func (s *HandlerSuite) TestGameRejections() {
	tests := []struct {
		name   string
		target string
		want   int
	}{
		{"should refuse dot dot", "/files/game/../outside.txt", http.StatusBadRequest},
		{"should refuse nested dot dot", "/files/game/cstrike/../../outside.txt",
			http.StatusBadRequest},
		{"should refuse encoded dot dot", "/files/game/cstrike/%2e%2e/%2e%2e/outside.txt",
			http.StatusBadRequest},
		{"should refuse an absolute path", "/files/game//etc/passwd", http.StatusBadRequest},
		{"should refuse a backslash", "/files/game/cstrike%5Cautoexec.cfg",
			http.StatusBadRequest},
		{"should refuse the root", "/files/game/", http.StatusBadRequest},
		{"should answer not found for a missing file", "/files/game/cstrike/none.cfg",
			http.StatusNotFound},
		{"should answer not found for a directory", "/files/game/cstrike",
			http.StatusNotFound},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, s.get(tt.target).Code)
		})
	}
}

func (s *HandlerSuite) TestNeverWrites() {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		s.Run("should refuse "+method, func() {
			req := httptest.NewRequest(method, "/files/game/cstrike/autoexec.cfg", nil)
			rec := httptest.NewRecorder()

			s.handler.ServeHTTP(rec, req)

			s.Equal(http.StatusMethodNotAllowed, rec.Code)
		})
	}
}

func (s *HandlerSuite) TestUnknownRoute() {
	s.Equal(http.StatusNotFound, s.get("/files/other").Code)
}

func (s *HandlerSuite) TestWithoutGameRoot() {
	s.handler = s.newHandler("")

	s.Equal(http.StatusNotFound, s.get("/files/game/cstrike/autoexec.cfg").Code)
}

func (s *HandlerSuite) layeredFixtures() {
	s.T().Helper()

	for _, d := range []string{
		filepath.Join(s.root, "cstrike", "models"),
		filepath.Join(s.root, "cstrike_downloads"),
		filepath.Join(s.root, "valve"),
	} {
		s.Require().NoError(os.MkdirAll(d, 0o750))
	}

	s.write(filepath.Join(s.root, "cstrike", "models", "Player.MDL"), "cs-player")
	s.write(filepath.Join(s.root, "cstrike", "gfx.wad"), "cs-gfx")
	s.write(filepath.Join(s.root, "valve", "gfx.wad"), "valve-gfx")
	s.write(filepath.Join(s.root, "valve", "decals.wad"), "valve-decals")
	s.write(filepath.Join(s.root, "cstrike_downloads", "custom.wad"), "custom")
	s.write(filepath.Join(s.root, "cstrike_downloads", "maps.txt"), "x")
}

func (s *HandlerSuite) TestLayeredLookup() {
	s.layeredFixtures()

	tests := []struct {
		name   string
		target string
		want   string
	}{
		{"should match names without regard to case", "/files/cs/models/player.mdl", "cs-player"},
		{"should prefer the first layer", "/files/cs/gfx.wad", "cs-gfx"},
		{"should fall back to a later layer", "/files/cs/decals.wad", "valve-decals"},
		{"should find a map wad at the game root", "/files/cs/wads/custom.wad", "custom"},
		{"should find a map in cstrike", "/files/cs/maps/de_dust2.bsp", "0123456789"},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			rec := s.get(tt.target)

			s.Equal(http.StatusOK, rec.Code)
			s.Equal(tt.want, rec.Body.String())
		})
	}
}

func (s *HandlerSuite) TestLayeredSupportsRanges() {
	rec := s.get("/files/cs/maps/de_dust2.bsp", "Range", "bytes=0-2")

	s.Equal(http.StatusPartialContent, rec.Code)
	s.Equal("012", rec.Body.String())
}

func (s *HandlerSuite) TestLayeredRejections() {
	s.layeredFixtures()
	s.write(filepath.Join(filepath.Dir(s.root), "outside.txt"), "outside")

	tests := []struct {
		name   string
		target string
		want   int
	}{
		{"should refuse dot dot", "/files/cs/../outside.txt", http.StatusBadRequest},
		{"should refuse encoded dot dot", "/files/cs/%2e%2e/%2e%2e/outside.txt",
			http.StatusBadRequest},
		{"should refuse an absolute path", "/files/cs//etc/passwd", http.StatusBadRequest},
		{"should refuse a backslash", "/files/cs/models%5Cplayer.mdl", http.StatusBadRequest},
		{"should refuse the root", "/files/cs/", http.StatusBadRequest},
		{"should answer not found for a missing file", "/files/cs/models/none.mdl",
			http.StatusNotFound},
		{"should answer not found for a directory", "/files/cs/models", http.StatusNotFound},
		{"should not reach a layer by name", "/files/cs/cstrike_downloads/custom.wad",
			http.StatusNotFound},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, s.get(tt.target).Code)
		})
	}
}

func (s *HandlerSuite) TestLayeredWithoutGameRoot() {
	s.handler = s.newHandler("")

	s.Equal(http.StatusNotFound, s.get("/files/cs/gfx.wad").Code)
}

func (s *HandlerSuite) corePackFixtures() {
	s.T().Helper()

	for _, d := range []string{"sprites", "sound/misc", "models"} {
		s.Require().NoError(os.MkdirAll(filepath.Join(s.root, "cstrike", d), 0o750))
	}

	s.write(filepath.Join(s.root, "cstrike", "sprites", "hud.txt"), "hud")
	s.write(filepath.Join(s.root, "cstrike", "sound", "misc", "Two.wav"), "two")
	s.write(filepath.Join(s.root, "cstrike", "models", "w_usp.mdl"), "usp")
	s.write(filepath.Join(s.root, "cstrike", "autoexec.cfg"), "not packed")
	s.Require().NoError(os.MkdirAll(filepath.Join(s.root, "valve", "sprites"), 0o750))
	s.write(filepath.Join(s.root, "valve", "sprites", "white.spr"), "valve-white")
	s.write(filepath.Join(s.root, "valve", "sprites", "HUD.txt"), "valve-hud")
}

func (s *HandlerSuite) readPack(rec *httptest.ResponseRecorder) map[string]string {
	s.T().Helper()

	body := rec.Body.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	s.Require().NoError(err)

	out := map[string]string{}

	for _, f := range zr.File {
		s.Equal(zip.Store, f.Method)
		rc, err := f.Open()
		s.Require().NoError(err)
		data, err := io.ReadAll(rc)
		s.Require().NoError(err)
		s.Require().NoError(rc.Close())

		out[f.Name] = string(data)
	}

	return out
}

func (s *HandlerSuite) TestCorePackMergesTheStockContent() {
	s.corePackFixtures()

	rec := s.get("/files/cs/packs/cstrike-core.pk3")

	s.Equal(http.StatusOK, rec.Code)
	s.Equal(map[string]string{
		"sprites/hud.txt":    "hud",
		"sprites/white.spr":  "valve-white",
		"sound/misc/Two.wav": "two",
		"models/w_usp.mdl":   "usp",
	}, s.readPack(rec))
}

func (s *HandlerSuite) TestCorePackVersionTracksTheContent() {
	s.corePackFixtures()
	first := s.get("/files/cs/packs/cstrike-core.version")
	again := s.get("/files/cs/packs/cstrike-core.version")
	s.write(filepath.Join(s.root, "cstrike", "sprites", "new.spr"), "new")

	changed := s.get("/files/cs/packs/cstrike-core.version")

	s.Equal(http.StatusOK, first.Code)
	s.NotEmpty(first.Body.String())
	s.Equal(first.Body.String(), again.Body.String())
	s.NotEqual(first.Body.String(), changed.Body.String())
}

func (s *HandlerSuite) TestCorePackIsMissingWithoutStockContent() {
	s.Equal(http.StatusNotFound, s.get("/files/cs/packs/cstrike-core.pk3").Code)
	s.Equal(http.StatusNotFound, s.get("/files/cs/packs/cstrike-core.version").Code)
}
