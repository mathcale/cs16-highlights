package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist"
)

type ClipServiceSuite struct {
	suite.Suite
	svc *ClipService
	dir string
}

func TestClipServiceSuite(t *testing.T) { suite.Run(t, new(ClipServiceSuite)) }

func (s *ClipServiceSuite) SetupTest() {
	s.dir = s.T().TempDir()
	s.svc = NewClipService(cliplist.New(cliplist.Config{Dir: s.dir}))
}

func (s *ClipServiceSuite) TestRoundTrip() {
	list := ClipList{Clips: []ClipDTO{
		{
			ID: "hl-a", Start: 12.5, End: 20, Label: "Ace", Source: "a",
			Transition: "fade", TransitionDuration: 0.5,
		},
		{ID: "manual-1", Start: 30, End: 40, Source: "manual", Transition: "none"},
	}}

	s.Require().NoError(s.svc.Save("/d.dem", 0, list))
	got, err := s.svc.Load("/d.dem", 0)

	s.Require().NoError(err)
	s.Equal(list, got)
}

func (s *ClipServiceSuite) TestLoadWithoutSaveIsEmptyNotNil() {
	got, err := s.svc.Load("/new.dem", 0)

	s.Require().NoError(err)
	s.NotNil(got.Clips)
	s.Empty(got.Clips)
}

func (s *ClipServiceSuite) TestSaveRejectsAnInvalidClip() {
	bad := ClipList{Clips: []ClipDTO{{ID: "x", Start: 5, End: 1, Source: "manual"}}}

	s.Require().Error(s.svc.Save("/d.dem", 0, bad))
}

func (s *ClipServiceSuite) TestMatchesKeepSeparateLists() {
	list := ClipList{
		Clips: []ClipDTO{{ID: "a", Start: 1, End: 5, Source: "manual", Transition: "none"}},
	}

	s.Require().NoError(s.svc.Save("/d.dem", 1, list))
	first, err := s.svc.Load("/d.dem", 0)
	s.Require().NoError(err)
	second, err := s.svc.Load("/d.dem", 1)
	s.Require().NoError(err)

	s.Empty(first.Clips)
	s.Equal(list, second)
}

func (s *ClipServiceSuite) TestNegativeMatchIsRejected() {
	_, err := s.svc.Load("/d.dem", -1)

	s.Require().Error(err)
}

func (s *ClipServiceSuite) TestEmptyListCreatesAProject() {
	demo := filepath.Join(s.T().TempDir(), "d.dem")

	s.Require().NoError(s.svc.Save(demo, 0, ClipList{}))
	loaded, err := s.svc.Load(demo, 0)
	projects, listErr := s.svc.Projects(nil)

	s.Require().NoError(err)
	s.NotNil(loaded.Clips)
	s.Empty(loaded.Clips)
	s.Require().NoError(listErr)
	s.Require().Len(projects, 1)
	s.Equal(demo, projects[0].DemoPath)
	s.Zero(projects[0].Clips)
}

func (s *ClipServiceSuite) TestProjects() {
	s.Run("should never return a nil slice", func() {
		got, err := s.svc.Projects(nil)

		s.Require().NoError(err)
		s.NotNil(got)
		s.Empty(got)
	})

	s.Run("should sum the clips of all matches and flag a missing demo", func() {
		dir := s.T().TempDir()
		present := filepath.Join(dir, "present.dem")
		gone := filepath.Join(dir, "gone.dem")

		s.Require().NoError(os.WriteFile(present, []byte("x"), 0o600))

		list := ClipList{Clips: []ClipDTO{
			{ID: "a", Start: 1, End: 11, Source: "manual", Transition: "none"},
		}}
		s.Require().NoError(s.svc.Save(present, 0, list))
		s.Require().NoError(s.svc.Save(present, 1, list))
		s.Require().NoError(s.svc.Save(gone, 0, list))

		got, err := s.svc.Projects(nil)

		s.Require().NoError(err)
		s.Require().Len(got, 2)

		byPath := map[string]ProjectDTO{got[0].DemoPath: got[0], got[1].DemoPath: got[1]}
		s.Equal(2, byPath[present].Clips)
		s.InDelta(20, byPath[present].TotalSeconds, 0)
		s.False(byPath[present].Missing)
		s.Positive(byPath[present].SavedAt)
		s.True(byPath[gone].Missing)
	})
}

func (s *ClipServiceSuite) TestDeleteProject() {
	demo := filepath.Join(s.T().TempDir(), "d.dem")
	s.Require().NoError(os.WriteFile(demo, []byte("x"), 0o600))
	s.Require().NoError(s.svc.Save(demo, 0, ClipList{}))

	s.Run("should remove the project and keep the demo", func() {
		s.Require().NoError(s.svc.DeleteProject(demo))

		got, err := s.svc.Projects(nil)

		s.Require().NoError(err)
		s.Empty(got)
		s.FileExists(demo)
	})

	s.Run("should accept an unknown demo", func() {
		s.Require().NoError(s.svc.DeleteProject("/none.dem"))
	})

	s.Run("should reject an empty path", func() {
		s.Require().Error(s.svc.DeleteProject(""))
	})
}

func (s *ClipServiceSuite) TestLegacyFileOfAHiddenDemoIsReachable() {
	demos := s.T().TempDir()
	demo := filepath.Join(demos, "junk.dem")
	s.Require().NoError(os.WriteFile(demo, []byte("x"), 0o600))
	s.Require().NoError(s.svc.Save(demo, 0, ClipList{Clips: []ClipDTO{
		{ID: "a", Start: 1, End: 11, Source: "manual", Transition: "none"},
	}}))

	files, err := filepath.Glob(filepath.Join(s.dir, "*.json"))
	s.Require().NoError(err)
	s.Require().Len(files, 1)

	data, err := os.ReadFile(files[0])
	s.Require().NoError(err)

	var raw map[string]any
	s.Require().NoError(json.Unmarshal(data, &raw))
	delete(raw, "demo")

	data, err = json.Marshal(raw)
	s.Require().NoError(err)
	s.Require().NoError(os.WriteFile(files[0], data, 0o600))

	s.Run("should stay hidden when the demo is not among the known ones", func() {
		got, listErr := s.svc.Projects(nil)

		s.Require().NoError(listErr)
		s.Empty(got)
	})

	s.Run("should appear when matched against every demo file of the folder", func() {
		paths, pathsErr := (&LibraryService{}).DemoPaths(demos)
		s.Require().NoError(pathsErr)

		got, listErr := s.svc.Projects(paths)

		s.Require().NoError(listErr)
		s.Require().Len(got, 1)
		s.Equal(demo, got[0].DemoPath)
		s.Equal(1, got[0].Clips)
	})
}
