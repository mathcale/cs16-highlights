package adapter

import (
	"crypto/sha1" //nolint:gosec // mirrors the store's file naming
	"encoding/hex"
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
