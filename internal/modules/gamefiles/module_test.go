package gamefiles

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ModuleSuite struct {
	suite.Suite
	root string
}

func TestModuleSuite(t *testing.T) { suite.Run(t, new(ModuleSuite)) }

func (s *ModuleSuite) SetupTest() {
	s.root = filepath.Join(s.T().TempDir(), "Half-Life")
	s.Require().NoError(os.MkdirAll(filepath.Join(s.root, "cstrike", "sprites"), 0o750))
	s.Require().NoError(os.WriteFile(
		filepath.Join(s.root, "cstrike", "sprites", "hud.txt"), []byte("hud"), 0o600))
}

func (s *ModuleSuite) get(m *Module, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	m.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

	return rec
}

func (s *ModuleSuite) TestServesLayeredFilesAndTheCachedPack() {
	cache := filepath.Join(s.T().TempDir(), "cache")
	m := New(Config{GameRoot: s.root, CacheDir: cache})

	s.Run("should serve a layered file", func() {
		s.Equal(http.StatusOK, s.get(m, "/files/cs/sprites/hud.txt").Code)
	})

	s.Run("should build the core pack into the cache directory", func() {
		s.Equal(http.StatusOK, s.get(m, "/files/cs/packs/cstrike-core.pk3").Code)

		names, err := filepath.Glob(filepath.Join(cache, "cstrike-core-*.pk3"))
		s.Require().NoError(err)
		s.Len(names, 1)
	})
}

func (s *ModuleSuite) TestWithoutGameRoot() {
	m := New(Config{})

	s.Run("should answer not found for game files", func() {
		s.Equal(http.StatusNotFound, s.get(m, "/files/cs/sprites/hud.txt").Code)
		s.Equal(http.StatusNotFound, s.get(m, "/files/cs/packs/cstrike-core.pk3").Code)
	})
}

func (s *ModuleSuite) TestDefaultCacheDir() {
	s.Run("should fall back to the user cache directory", func() {
		s.Equal("/x", cacheDir("/x"))
		s.Contains(cacheDir(""), cacheName)
	})
}
