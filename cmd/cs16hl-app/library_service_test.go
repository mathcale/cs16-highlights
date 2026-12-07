package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type LibraryServiceSuite struct {
	suite.Suite
	svc     *LibraryService
	store   libraryStore
	asked   string
	chosen  string
	pickErr error
}

func TestLibraryServiceSuite(t *testing.T) { suite.Run(t, new(LibraryServiceSuite)) }

func (s *LibraryServiceSuite) SetupTest() {
	s.T().Setenv(demoDirEnv, "/env/demos")
	s.store = libraryStore{path: filepath.Join(s.T().TempDir(), "cfg", libraryFileName)}
	s.asked, s.chosen, s.pickErr = "", "", nil
	pick := func(dir string) (string, error) {
		s.asked = dir

		return s.chosen, s.pickErr
	}
	s.svc = &LibraryService{settings: s.store, pickFolder: pick, pickDemo: pick}
}

func (s *LibraryServiceSuite) TestDefaultDir() {
	s.Run("should use the Steam default when nothing was chosen", func() {
		s.Equal("/env/demos", s.svc.DefaultDir())
	})

	s.Run("should use the remembered folder when it exists", func() {
		dir := s.T().TempDir()
		s.Require().NoError(s.store.save(librarySettings{Folder: dir}))

		s.Equal(dir, s.svc.DefaultDir())
	})

	s.Run("should fall back when the remembered folder is gone", func() {
		gone := filepath.Join(s.T().TempDir(), "gone")
		s.Require().NoError(s.store.save(librarySettings{Folder: gone}))

		s.Equal("/env/demos", s.svc.DefaultDir())
	})

	s.Run("should fall back when the remembered path is a file", func() {
		file := filepath.Join(s.T().TempDir(), "a.dem")
		s.Require().NoError(os.WriteFile(file, nil, 0o600))
		s.Require().NoError(s.store.save(librarySettings{Folder: file}))

		s.Equal("/env/demos", s.svc.DefaultDir())
	})

	s.Run("should fall back when the settings file is damaged", func() {
		s.Require().NoError(os.MkdirAll(filepath.Dir(s.store.path), 0o750))
		s.Require().NoError(os.WriteFile(s.store.path, []byte("{nope"), 0o600))

		s.Equal("/env/demos", s.svc.DefaultDir())
	})
}

func (s *LibraryServiceSuite) TestChooseFolder() {
	s.Run("should remember the chosen folder", func() {
		dir := s.T().TempDir()
		s.chosen = dir

		got, err := s.svc.ChooseFolder("/now")

		s.Require().NoError(err)
		s.Equal(dir, got)
		s.Equal("/now", s.asked)
		s.Equal(dir, s.svc.DefaultDir())
	})

	s.Run("should start in the default folder without a current one", func() {
		_, err := s.svc.ChooseFolder("")

		s.Require().NoError(err)
		s.Equal("/env/demos", s.asked)
	})

	s.Run("should keep the old folder when the user cancels", func() {
		dir := s.T().TempDir()
		s.Require().NoError(s.store.save(librarySettings{Folder: dir}))
		s.chosen = ""

		got, err := s.svc.ChooseFolder("/now")

		s.Require().NoError(err)
		s.Empty(got)
		s.Equal(dir, s.svc.DefaultDir())
	})

	s.Run("should report a dialog error", func() {
		s.pickErr = errors.New("boom")

		_, err := s.svc.ChooseFolder("/now")

		s.Require().ErrorIs(err, s.pickErr)
	})
}

func (s *LibraryServiceSuite) TestChooseDemo() {
	s.chosen = "/elsewhere/a.dem"

	got, err := s.svc.ChooseDemo("/now")

	s.Require().NoError(err)
	s.Equal("/elsewhere/a.dem", got)
	s.Equal("/now", s.asked)
}

func (s *LibraryServiceSuite) TestSummarizeCarriesTheServer() {
	d := domain.DemoFile{Path: "/d/a.dem", Map: "de_dust2", Server: "My Server",
		ModTime: time.Unix(10, 0), Duration: 90 * time.Second}

	got := summarize(d)

	s.Equal("My Server", got.Server)
	s.Equal("de_dust2", got.Map)
	s.InDelta(90, got.DurationSeconds, 0.001)
}

func (s *LibraryServiceSuite) TestDemoPaths() {
	dir := s.T().TempDir()

	for _, name := range []string{"a.dem", "B.DEM", "notes.txt"} {
		s.Require().NoError(os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}

	s.Require().NoError(os.Mkdir(filepath.Join(dir, "sub.dem"), 0o750))

	s.Run("should list every demo file and nothing else", func() {
		got, err := s.svc.DemoPaths(dir)

		s.Require().NoError(err)
		s.ElementsMatch([]string{filepath.Join(dir, "a.dem"), filepath.Join(dir, "B.DEM")}, got)
	})

	s.Run("should fail when the folder is missing", func() {
		_, err := s.svc.DemoPaths(filepath.Join(dir, "gone"))

		s.Require().Error(err)
	})
}
