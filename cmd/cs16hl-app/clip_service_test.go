package main

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist"
)

type ClipServiceSuite struct {
	suite.Suite
	svc *ClipService
}

func TestClipServiceSuite(t *testing.T) { suite.Run(t, new(ClipServiceSuite)) }

func (s *ClipServiceSuite) SetupTest() {
	s.svc = NewClipService(cliplist.New(cliplist.Config{Dir: s.T().TempDir()}))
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
