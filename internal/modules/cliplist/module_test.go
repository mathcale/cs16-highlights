package cliplist

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/usecases"
)

type ModuleSuite struct{ suite.Suite }

func TestModuleSuite(t *testing.T) { suite.Run(t, new(ModuleSuite)) }

func (s *ModuleSuite) TestSavedListComesBack() {
	mod := New(Config{Dir: filepath.Join(s.T().TempDir(), "clips")})
	list := domain.ClipList{Clips: []domain.Clip{{
		ID: "a", Start: time.Second, End: 11 * time.Second, Source: domain.ManualSource,
		Transition: domain.Transition{Name: domain.TransitionNone},
	}}}
	ctx := context.Background()

	s.Require().NoError(mod.SaveClipList.Execute(ctx,
		usecases.SaveInput{DemoPath: "/d.dem", List: list}))
	got, err := mod.LoadClipList.Execute(ctx, usecases.LoadInput{DemoPath: "/d.dem"})

	s.Require().NoError(err)
	s.Equal(list, got)
}

func (s *ModuleSuite) TestUnknownDemoLoadsEmpty() {
	mod := New(Config{Dir: s.T().TempDir()})

	got, err := mod.LoadClipList.Execute(context.Background(),
		usecases.LoadInput{DemoPath: "/none.dem"})

	s.Require().NoError(err)
	s.Empty(got.Clips)
}

func (s *ModuleSuite) TestMatchesKeepSeparateLists() {
	mod := New(Config{Dir: s.T().TempDir()})
	list := domain.ClipList{Clips: []domain.Clip{{
		ID: "a", Start: time.Second, End: 11 * time.Second, Source: domain.ManualSource,
		Transition: domain.Transition{Name: domain.TransitionNone},
	}}}
	ctx := context.Background()

	s.Require().NoError(mod.SaveClipList.Execute(ctx,
		usecases.SaveInput{DemoPath: "/d.dem", Match: 1, List: list}))
	first, err := mod.LoadClipList.Execute(ctx, usecases.LoadInput{DemoPath: "/d.dem"})
	s.Require().NoError(err)
	second, err := mod.LoadClipList.Execute(ctx, usecases.LoadInput{DemoPath: "/d.dem", Match: 1})
	s.Require().NoError(err)

	s.Empty(first.Clips)
	s.Equal(list, second)
}

func (s *ModuleSuite) TestProjectsLifecycle() {
	mod := New(Config{Dir: s.T().TempDir()})
	ctx := context.Background()

	s.Require().NoError(mod.SaveClipList.Execute(ctx,
		usecases.SaveInput{DemoPath: "/d.dem", List: domain.ClipList{}}))
	got, err := mod.ListProjects.Execute(ctx, usecases.ListProjectsInput{})

	s.Require().NoError(err)
	s.Require().Len(got, 1)
	s.Equal("/d.dem", got[0].DemoPath)

	s.Require().NoError(mod.DeleteProject.Execute(ctx,
		usecases.DeleteProjectInput{DemoPath: "/d.dem"}))
	got, err = mod.ListProjects.Execute(ctx, usecases.ListProjectsInput{})

	s.Require().NoError(err)
	s.Empty(got)
}
