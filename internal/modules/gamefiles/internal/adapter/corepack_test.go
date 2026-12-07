package adapter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type CorePackSuite struct {
	suite.Suite
	root  string
	cache string
}

func TestCorePackSuite(t *testing.T) { suite.Run(t, new(CorePackSuite)) }

func (s *CorePackSuite) SetupTest() {
	base := s.T().TempDir()
	s.root = filepath.Join(base, "Half-Life")
	s.cache = filepath.Join(base, "cache")
	s.Require().NoError(os.MkdirAll(filepath.Join(s.root, "cstrike", "sprites"), 0o750))
	s.write("cstrike/sprites/hud.txt", "hud")
}

func (s *CorePackSuite) write(rel, content string) {
	s.T().Helper()
	p := filepath.Join(s.root, filepath.FromSlash(rel))
	s.Require().NoError(os.MkdirAll(filepath.Dir(p), 0o750))
	s.Require().NoError(os.WriteFile(p, []byte(content), 0o600))
}

func (s *CorePackSuite) pack(key string) *CorePack {
	return NewCorePack(CorePackConfig{Root: os.DirFS(s.root), Key: key, CacheDir: s.cache})
}

func (s *CorePackSuite) cached() []string {
	s.T().Helper()
	names, err := filepath.Glob(filepath.Join(s.cache, "*"))
	s.Require().NoError(err)

	return names
}

func (s *CorePackSuite) TestBuildsOnceAndReusesTheFile() {
	s.Run("should keep the pack on disk and not rebuild it", func() {
		f, err := s.pack("a").Open()
		s.Require().NoError(err)
		s.Require().NoError(f.Close())
		files := s.cached()
		s.Require().Len(files, 1)
		before, err := os.Stat(files[0])
		s.Require().NoError(err)

		f, err = s.pack("a").Open()
		s.Require().NoError(err)
		s.Require().NoError(f.Close())

		after, err := os.Stat(files[0])
		s.Require().NoError(err)
		s.Equal(files, s.cached())
		s.True(before.ModTime().Equal(after.ModTime()))
	})
}

func (s *CorePackSuite) TestRebuildsWhenTheInstallChanges() {
	s.Run("should replace the old pack with a new one", func() {
		f, err := s.pack("a").Open()
		s.Require().NoError(err)
		s.Require().NoError(f.Close())
		old := s.cached()
		s.write("cstrike/sprites/new.spr", "new")

		f, err = s.pack("a").Open()
		s.Require().NoError(err)
		s.Require().NoError(f.Close())

		now := s.cached()
		s.Len(now, 1)
		s.NotEqual(old, now)
	})
}

func (s *CorePackSuite) TestVersionDependsOnTheInstallPath() {
	s.Run("should differ between install paths", func() {
		a, err := s.pack("a").Version()
		s.Require().NoError(err)
		b, err := s.pack("b").Version()
		s.Require().NoError(err)

		s.NotEqual(a, b)
	})
}

func (s *CorePackSuite) TestWithoutStockContent() {
	s.Run("should report no content", func() {
		s.Require().NoError(os.RemoveAll(filepath.Join(s.root, "cstrike", "sprites")))

		_, err := s.pack("a").Open()
		_, verr := s.pack("a").Version()

		s.Require().ErrorIs(err, ErrNoContent)
		s.Require().ErrorIs(verr, ErrNoContent)
		s.Empty(s.cached())
	})
}

func (s *CorePackSuite) TestUnwritableCache() {
	s.Run("should still serve a pack when the cache directory cannot be created", func() {
		blocker := filepath.Join(s.T().TempDir(), "file")
		s.Require().NoError(os.WriteFile(blocker, nil, 0o600))
		p := NewCorePack(CorePackConfig{
			Root: os.DirFS(s.root), Key: "a", CacheDir: filepath.Join(blocker, "cache"),
		})

		f, err := p.Open()

		s.Require().NoError(err)
		info, err := f.Stat()
		s.Require().NoError(err)
		s.Positive(info.Size())
		s.Require().NoError(f.Close())
	})
}
