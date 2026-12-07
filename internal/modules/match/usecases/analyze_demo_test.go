package usecases

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/match/internal/fixtures"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/mocks"
)

type AnalyzeDemoSuite struct {
	suite.Suite
	source *mocks.EventSource
	uc     *AnalyzeDemoUseCase
}

func TestAnalyzeDemoSuite(t *testing.T) { suite.Run(t, new(AnalyzeDemoSuite)) }

func (s *AnalyzeDemoSuite) SetupTest() {
	s.source = new(mocks.EventSource)
	s.uc = NewAnalyzeDemoUseCase(s.source)
}

func (s *AnalyzeDemoSuite) script() *fx.Script {
	return fx.NewScript().Match("de_dust2").Ten().Playback().
		RoundStart(1).Kill(5, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).Finish(30)
}

func (s *AnalyzeDemoSuite) TestExecute() {
	s.Run("should return the matches of the demo", func() {
		s.source.Events = s.script().Events()
		s.source.On("Stream", mock.Anything, "x.dem").Return(nil).Once()

		out, err := s.uc.Execute(context.Background(), AnalyzeInput{Path: "x.dem"})

		s.Require().NoError(err)
		s.Require().Len(out.Matches, 1)
		s.Equal("x.dem", out.Matches[0].DemoPath)
		s.Len(out.Matches[0].Kills, 1)
		s.source.AssertExpectations(s.T())
	})

	s.Run("should return no matches and a warning for a demo without playback", func() {
		s.source.Events = fx.NewScript().Match("fy_pool_day").Finish(1).Events()
		s.source.On("Stream", mock.Anything, "x.dem").Return(nil).Once()

		out, err := s.uc.Execute(context.Background(), AnalyzeInput{Path: "x.dem"})

		s.Require().NoError(err)
		s.Empty(out.Matches)
		s.Require().Len(out.Warnings, 1)
	})

	s.Run("should keep what was built when the demo turns corrupt", func() {
		corrupt := fmt.Errorf("%w: frame 9", domain.ErrCorruptDemo)
		s.source.Events = fx.NewScript().Match("de_dust2").Ten().Playback().
			RoundStart(1).Kill(5, 1, 6, "ak47").Truncate(8).Events()
		s.source.On("Stream", mock.Anything, "x.dem").Return(corrupt).Once()

		out, err := s.uc.Execute(context.Background(), AnalyzeInput{Path: "x.dem"})

		s.Require().NoError(err)
		s.Require().Len(out.Matches, 1)
		s.Contains(out.Warnings[len(out.Warnings)-1], "frame 9")
	})
}

func (s *AnalyzeDemoSuite) TestErrors() {
	cases := []struct {
		name string
		err  error
		kind apperror.Kind
		is   error
	}{
		{"missing", domain.ErrDemoNotFound, apperror.KindNotFound, domain.ErrDemoNotFound},
		{"not a demo", domain.ErrNotADemo, apperror.KindInvalid, domain.ErrNotADemo},
		{"unsupported", domain.ErrUnsupportedDemo, apperror.KindInvalid, domain.ErrUnsupportedDemo},
		{"corrupt without matches", domain.ErrCorruptDemo, apperror.KindInvalid,
			domain.ErrCorruptDemo},
		{"io", errors.New("disk on fire"), apperror.KindInternal, nil},
	}
	for _, c := range cases {
		s.Run("should map "+c.name, func() {
			source := new(mocks.EventSource)
			source.On("Stream", mock.Anything, "x.dem").Return(c.err).Once()

			_, err := NewAnalyzeDemoUseCase(source).Execute(
				context.Background(), AnalyzeInput{Path: "x.dem"})

			s.Require().Error(err)
			s.Equal(c.kind, apperror.KindOf(err))

			if c.is != nil {
				s.ErrorIs(err, c.is)
			}
		})
	}

	s.Run("should return the context error untouched", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := s.uc.Execute(ctx, AnalyzeInput{Path: "x.dem"})

		s.Require().ErrorIs(err, context.Canceled)
		s.source.AssertNotCalled(s.T(), "Stream", mock.Anything, mock.Anything)
	})

	s.Run("should pass a cancellation raised while streaming through", func() {
		source := new(mocks.EventSource)
		source.On("Stream", mock.Anything, "x.dem").Return(context.DeadlineExceeded).Once()

		_, err := NewAnalyzeDemoUseCase(source).Execute(
			context.Background(), AnalyzeInput{Path: "x.dem"})

		s.Require().ErrorIs(err, context.DeadlineExceeded)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
	})
}
