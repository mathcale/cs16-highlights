package adapter

import (
	"crypto/sha1" //nolint:gosec // mirrors the store's file naming
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
)

type FileStoreSuite struct {
	suite.Suite
	dir   string
	store *FileStore
}

func TestFileStoreSuite(t *testing.T) { suite.Run(t, new(FileStoreSuite)) }

func (s *FileStoreSuite) SetupTest() {
	s.dir = filepath.Join(s.T().TempDir(), "clips")
	s.store = NewFileStore(s.dir)
}

func key(path string) domain.ListKey { return domain.ListKey{DemoPath: path} }

func sampleList() domain.ClipList {
	return domain.ClipList{Clips: []domain.Clip{
		{
			ID:     "h1",
			Start:  12345 * time.Millisecond,
			End:    20 * time.Second,
			Label:  "Ace",
			Source: "r3-ace",
			Transition: domain.Transition{
				Name:     domain.TransitionFade,
				Duration: 500 * time.Millisecond,
			},
		},
		{
			ID: "m1", Start: 30 * time.Second, End: 40 * time.Second,
			Source: domain.ManualSource, Transition: domain.Transition{Name: domain.TransitionNone},
		},
	}}
}

func (s *FileStoreSuite) TestRoundTrip() {
	want := sampleList()

	s.Require().NoError(s.store.Save(key("/demos/a.dem"), want))
	got, err := s.store.Load(key("/demos/a.dem"))

	s.Require().NoError(err)
	s.Equal(want, got)
}

func (s *FileStoreSuite) TestMissingListIsNotFound() {
	_, err := s.store.Load(key("/demos/none.dem"))

	s.Require().ErrorIs(err, domain.ErrNotFound)
}

func (s *FileStoreSuite) TestFileIsNamedAfterTheAbsolutePathHash() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))

	sum := sha1.Sum([]byte("/demos/a.dem")) //nolint:gosec // see the import
	_, err := os.Stat(filepath.Join(s.dir, hex.EncodeToString(sum[:])+".json"))

	s.Require().NoError(err)
}

func (s *FileStoreSuite) TestDemosDoNotShareLists() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))

	_, err := s.store.Load(key("/demos/b.dem"))

	s.Require().ErrorIs(err, domain.ErrNotFound)
}

func (s *FileStoreSuite) TestSaveReplacesAndLeavesNoTempFiles() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), domain.ClipList{}))

	got, err := s.store.Load(key("/demos/a.dem"))
	entries, readErr := os.ReadDir(s.dir)

	s.Require().NoError(err)
	s.Empty(got.Clips)
	s.Require().NoError(readErr)
	s.Len(entries, 1)
}

func (s *FileStoreSuite) TestCorruptFileIsAnError() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))
	entries, err := os.ReadDir(s.dir)
	s.Require().NoError(err)
	s.Require().NoError(os.WriteFile(filepath.Join(s.dir, entries[0].Name()), []byte("{"), 0o600))

	_, err = s.store.Load(key("/demos/a.dem"))

	s.Require().Error(err)
	s.NotErrorIs(err, domain.ErrNotFound)
}

func (s *FileStoreSuite) TestMatchesDoNotShareLists() {
	second := domain.ListKey{DemoPath: "/demos/a.dem", Match: 1}

	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))

	_, err := s.store.Load(second)
	s.Require().ErrorIs(err, domain.ErrNotFound)

	s.Require().NoError(s.store.Save(second, domain.ClipList{}))
	first, err := s.store.Load(key("/demos/a.dem"))
	s.Require().NoError(err)
	s.Equal(sampleList(), first)
}

func (s *FileStoreSuite) TestOnlyLaterMatchesAreSuffixed() {
	s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: "/demos/a.dem", Match: 2},
		sampleList()))

	sum := sha1.Sum([]byte("/demos/a.dem#2")) //nolint:gosec // see the import
	_, err := os.Stat(filepath.Join(s.dir, hex.EncodeToString(sum[:])+".json"))

	s.Require().NoError(err)
}

func (s *FileStoreSuite) writeLegacy(path string, match int, list domain.ClipList) string {
	s.T().Helper()
	s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: path, Match: match}, list))
	file := filepath.Join(s.dir, fileName(path, match))

	data, err := os.ReadFile(file) //nolint:gosec // a file in the test directory
	s.Require().NoError(err)

	var raw map[string]any
	s.Require().NoError(json.Unmarshal(data, &raw))
	delete(raw, "demo")

	data, err = json.Marshal(raw)
	s.Require().NoError(err)
	s.Require().NoError(os.WriteFile(file, data, 0o600))

	return file
}

func (s *FileStoreSuite) TestSaveStoresTheDemoPath() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))

	data, err := os.ReadFile(filepath.Join(s.dir, fileName("/demos/a.dem", 0)))

	s.Require().NoError(err)
	s.Contains(string(data), `"demo": "/demos/a.dem"`)
}

func (s *FileStoreSuite) TestEmptyListRoundTrips() {
	s.Require().NoError(s.store.Save(key("/demos/a.dem"), domain.ClipList{}))

	got, err := s.store.Load(key("/demos/a.dem"))

	s.Require().NoError(err)
	s.NotNil(got.Clips)
	s.Empty(got.Clips)
}

func (s *FileStoreSuite) TestList() {
	s.Run("should be empty when the directory is missing", func() {
		got, err := s.store.List(nil)

		s.Require().NoError(err)
		s.NotNil(got)
		s.Empty(got)
	})

	s.Run("should merge the matches of a demo", func() {
		s.SetupTest()
		s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))
		s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: "/demos/a.dem", Match: 3},
			sampleList()))
		s.Require().NoError(s.store.Save(key("/demos/b.dem"), domain.ClipList{}))

		got, err := s.store.List(nil)

		s.Require().NoError(err)
		s.Require().Len(got, 2)

		byPath := map[string]domain.Project{got[0].DemoPath: got[0], got[1].DemoPath: got[1]}
		a := byPath["/demos/a.dem"]
		s.Equal(4, a.Clips)
		s.Equal(2*sampleList().Total(), a.Total)
		s.Equal(0, byPath["/demos/b.dem"].Clips)
	})

	s.Run("should list the newest first and use the newest file time", func() {
		s.SetupTest()
		s.Require().NoError(s.store.Save(key("/demos/old.dem"), sampleList()))
		s.Require().NoError(s.store.Save(key("/demos/new.dem"), sampleList()))
		s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: "/demos/old.dem", Match: 1},
			sampleList()))

		base := time.Now().Add(-time.Hour).Truncate(time.Second)
		touch := func(path string, match int, at time.Time) {
			s.Require().NoError(os.Chtimes(filepath.Join(s.dir, fileName(path, match)), at, at))
		}
		touch("/demos/old.dem", 0, base)
		touch("/demos/old.dem", 1, base.Add(time.Minute))
		touch("/demos/new.dem", 0, base.Add(30*time.Second))

		got, err := s.store.List(nil)

		s.Require().NoError(err)
		s.Require().Len(got, 2)
		s.Equal("/demos/old.dem", got[0].DemoPath)
		s.True(got[0].SavedAt.Equal(base.Add(time.Minute)))
		s.Equal("/demos/new.dem", got[1].DemoPath)
	})

	s.Run("should resolve legacy files from the known demos", func() {
		s.SetupTest()
		s.writeLegacy("/demos/a.dem", 0, sampleList())
		s.writeLegacy("/demos/a.dem", 31, sampleList())
		s.writeLegacy("/demos/lost.dem", 0, sampleList())

		got, err := s.store.List([]string{"/demos/a.dem"})

		s.Require().NoError(err)
		s.Require().Len(got, 1)
		s.Equal("/demos/a.dem", got[0].DemoPath)
		s.Equal(4, got[0].Clips)
	})

	s.Run("should skip corrupt files, temp files and folders", func() {
		s.SetupTest()
		s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))
		s.Require().NoError(os.WriteFile(filepath.Join(s.dir, "bad.json"), []byte("{"), 0o600))
		s.Require().NoError(os.WriteFile(filepath.Join(s.dir, ".clips-1.tmp"), []byte("{}"), 0o600))
		s.Require().NoError(os.Mkdir(filepath.Join(s.dir, "sub.json"), 0o750))

		got, err := s.store.List(nil)

		s.Require().NoError(err)
		s.Len(got, 1)
	})
}

func (s *FileStoreSuite) TestDelete() {
	s.Run("should remove every match of the demo and nothing else", func() {
		s.Require().NoError(s.store.Save(key("/demos/a.dem"), sampleList()))
		s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: "/demos/a.dem", Match: 2},
			sampleList()))
		s.Require().NoError(s.store.Save(domain.ListKey{DemoPath: "/demos/a.dem", Match: 40},
			sampleList()))
		legacy := s.writeLegacy("/demos/a.dem", 1, sampleList())
		s.Require().NoError(s.store.Save(key("/demos/b.dem"), sampleList()))

		s.Require().NoError(s.store.Delete("/demos/a.dem"))

		s.NoFileExists(legacy)

		got, err := s.store.List(nil)

		s.Require().NoError(err)
		s.Require().Len(got, 1)
		s.Equal("/demos/b.dem", got[0].DemoPath)
	})

	s.Run("should not touch the demo file", func() {
		demo := filepath.Join(s.T().TempDir(), "a.dem")
		s.Require().NoError(os.WriteFile(demo, []byte("x"), 0o600))
		s.Require().NoError(s.store.Save(key(demo), sampleList()))

		s.Require().NoError(s.store.Delete(demo))

		s.FileExists(demo)
	})

	s.Run("should accept an unknown demo or a missing directory", func() {
		s.SetupTest()

		s.Require().NoError(s.store.Delete("/demos/none.dem"))
	})
}
