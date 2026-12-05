package usecases

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type DetectHighlightsSuite struct {
	suite.Suite
	uc *DetectHighlightsUseCase
}

func TestDetectHighlightsSuite(t *testing.T) { suite.Run(t, new(DetectHighlightsSuite)) }

func (s *DetectHighlightsSuite) SetupTest() { s.uc = NewDetectHighlightsUseCase() }

func (s *DetectHighlightsSuite) run(m *md.Match) []domain.Highlight {
	s.T().Helper()
	got, err := s.uc.Execute(context.Background(), DetectInput{Match: m})
	s.Require().NoError(err)
	return got
}

func (s *DetectHighlightsSuite) match() *md.Match {
	return fx.NewMatch().
		Round(1, ct, elm, // 4K with AK-47 in a clean chain, an ace is not reached.
			fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(12, 1, 8, "ak47"),
			fx.K(13, 1, 9, "ak47"), fx.K(40, 2, 10, "ak47")).
		Round(2, ter, elm, fx.K(10, 6, 1, "ak47"), fx.K(15, 6, 2, "ak47")).
		Round(3, ct, elm, fx.K(10, 1, 6, "knife")).
		Round(4, ct, elm,
			fx.K(10, 1, 6, "ak47"), fx.K(30, 1, 7, "ak47"), fx.K(50, 1, 8, "awp"),
			fx.K(60, 1, 9, "ak47"), fx.K(70, 1, 10, "ak47")).
		Build()
}

func (s *DetectHighlightsSuite) TestRanksByScoreThenTime() {
	got := s.run(s.match())

	s.Require().Len(got, 3)
	s.Equal(domain.KindAce, got[0].Kind)
	s.Equal(4, got[0].Round)
	s.Equal(domain.KindQuadKill, got[1].Kind)
	s.Equal("4K with AK-47", got[1].Title)
	s.Equal(domain.KindKnifeKill, got[2].Kind)
	s.Equal(3, got[2].Round)
	for _, h := range got {
		s.Equal(fx.RecorderSlot, h.Player)
		s.NotEmpty(h.ID)
		s.Less(h.Start, h.End)
	}
}

func (s *DetectHighlightsSuite) TestIDsAreDeterministicAndUnique() {
	a, b := s.run(s.match()), s.run(s.match())

	s.Equal(a, b)
	seen := map[string]bool{}
	for _, h := range a {
		s.False(seen[h.ID])
		seen[h.ID] = true
	}
}

func (s *DetectHighlightsSuite) TestEqualScoresSortByTime() {
	m := fx.NewMatch().
		Round(1, ct, elm, fx.K(10, 1, 6, "knife")).
		Round(2, ct, elm, fx.K(10, 1, 6, "knife")).Build()

	got := s.run(m)

	s.Require().Len(got, 2)
	s.Equal(1, got[0].Round)
	s.Equal(2, got[1].Round)
}

func (s *DetectHighlightsSuite) TestDefaultPlayerIsRecorderAndExplicitPlayerWins() {
	m := fx.NewMatch().Round(1, ter, elm, fx.K(10, 6, 1, "knife")).Build()

	s.Empty(s.run(m))

	got, err := s.uc.Execute(context.Background(), DetectInput{Match: m, Player: 6})
	s.Require().NoError(err)
	s.Require().Len(got, 1)
	s.Equal(md.Slot(6), got[0].Player)
}

func (s *DetectHighlightsSuite) TestMinScoreFiltersAndMergeKeepsOpeningKills() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(50, 2, 7, "ak47")).Build()

	s.Empty(s.run(m), "an opening kill alone is below the minimum score")

	m = fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "knife")).Build()
	got := s.run(m)

	s.Require().Len(got, 1)
	s.Equal([]domain.Kind{
		domain.KindKnifeKill, domain.KindDoubleKill, domain.KindRoundWinningKill,
		domain.KindOpeningKill,
	}, got[0].Kinds)
	s.InDelta(50, got[0].Score, 0)
}

func (s *DetectHighlightsSuite) TestMergeBonusDoesNotPromoteWeakClips() {
	// The player makes the first and the last kill of the round, 5 s apart: the opening kill
	// (8) and the round winning kill (9) merge to 14, but neither is a highlight on its own.
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(12, 2, 7, "ak47"), fx.K(13, 3, 8, "ak47"),
		fx.K(14, 4, 9, "ak47"), fx.K(15, 1, 10, "ak47")).Build()

	s.Empty(s.run(m))
}

func (s *DetectHighlightsSuite) TestCustomSettings() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 6, "knife")).Build()
	set := domain.DefaultSettings()
	set.PreRoll, set.PostRoll, set.MinScore = sec(1), sec(1), 50

	got, err := s.uc.Execute(context.Background(), DetectInput{Match: m, Settings: set})

	s.Require().NoError(err)
	s.Empty(got)

	set.MinScore = 0
	got, err = s.uc.Execute(context.Background(), DetectInput{Match: m, Settings: set})
	s.Require().NoError(err)
	s.Require().Len(got, 1)
	s.Equal(sec(9)+fx.RoundStart(1), got[0].Start)
	s.Equal(sec(11)+fx.RoundStart(1), got[0].End)
}

func (s *DetectHighlightsSuite) TestErrors() {
	bad := domain.DefaultSettings()
	bad.PreRoll = -1
	noRecorder := fx.NewMatch().Build()
	noRecorder.Recorder = md.World
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	cases := []struct {
		name string
		ctx  context.Context
		in   DetectInput
		want error
	}{
		{"nil match", context.Background(), DetectInput{}, domain.ErrNilMatch},
		{"no player", context.Background(), DetectInput{Match: noRecorder}, domain.ErrNoPlayer},
		{
			"invalid settings", context.Background(),
			DetectInput{Match: fx.NewMatch().Build(), Settings: bad}, domain.ErrInvalidSettings,
		},
		{
			"cancelled", cancelled,
			DetectInput{Match: s.match()}, context.Canceled,
		},
	}
	for _, c := range cases {
		s.Run("should fail on "+c.name, func() {
			_, err := s.uc.Execute(c.ctx, c.in)

			s.ErrorIs(err, c.want)
		})
	}
}

type stubRule struct{ cands []Candidate }

func (r stubRule) Evaluate(*RoundContext) []Candidate { return r.cands }

func (s *DetectHighlightsSuite) TestCustomRulesAreUsedAndEmptyCandidatesIgnored() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 6, "ak47")).Build()
	kill := m.Kills[0]
	uc := NewDetectHighlightsUseCase(stubRule{cands: []Candidate{
		{Kind: "custom", Kills: []md.Kill{kill}, Score: 50, Title: "Custom"},
		{Kind: "empty", Score: 99},
	}})

	got, err := uc.Execute(context.Background(), DetectInput{Match: m})

	s.Require().NoError(err)
	s.Require().Len(got, 1)
	s.Equal(domain.Kind("custom"), got[0].Kind)
}

func (s *DetectHighlightsSuite) TestMatchWithoutRoundsOrKills() {
	s.Empty(s.run(fx.NewMatch().Build()))
	s.Empty(s.run(fx.NewMatch().Round(1, ct, elm).Build()))
}

func (s *DetectHighlightsSuite) TestClutchAcrossRealisticRound() {
	m := fx.NewMatch().Round(7, ct, elm,
		fx.K(1, 2, 9, "ak47"), fx.K(2, 3, 10, "ak47"),
		fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 7, 4, "ak47"),
		fx.K(13, 7, 5, "ak47"),
		fx.K(20, 1, 6, "ak47").Headshot(), fx.K(24, 1, 7, "ak47").Headshot(),
		fx.K(28, 1, 8, "ak47").Headshot()).Build()

	got := s.run(m)

	s.Require().Len(got, 1)
	h := got[0]
	s.Equal(domain.KindClutch, h.Kind)
	s.Equal("1v3 clutch", h.Title)
	s.Contains(h.Kinds, domain.KindHeadshotStreak)
	s.Contains(h.Kinds, domain.KindRoundWinningKill)
	s.Equal(7, h.Round)
	s.Equal(fx.RoundStart(7)+sec(17), h.Start)
	s.Equal(fx.RoundStart(7)+sec(30), h.End)
	s.Greater(h.Score, 75.0)
}

func (s *DetectHighlightsSuite) TestNonRoundBasedMatchHasNoBogusAce() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
		fx.K(12, 1, 6, "ak47"), fx.K(300, 1, 7, "ak47"), fx.K(600, 1, 8, "ak47"),
		fx.K(900, 1, 9, "ak47"), fx.K(1100, 1, 10, "ak47")).Build()

	s.Empty(s.run(m))
}

func (s *DetectHighlightsSuite) TestNonRoundBasedKeepsMultiKillsAndCapsClips() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
		fx.K(100, 1, 6, "ak47"), fx.K(101, 1, 7, "ak47"), fx.K(300, 1, 8, "knife")).Build()

	got := s.run(m)

	s.Require().Len(got, 2)
	for _, h := range got {
		s.LessOrEqual(h.Duration(), sec(30))
		s.NotEqual(domain.KindAce, h.Kind)
	}
}

func (s *DetectHighlightsSuite) TestRoundEndingKillAfterRoundEndKeepsItsPostRoll() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(50, 1, 6, "ak47"), fx.K(50.02, 1, 7, "knife")).
		Round(2, ct, elm).RoundEndAt(1, 50).Build()

	got := s.run(m)

	s.Require().Len(got, 1)
	s.GreaterOrEqual(got[0].End, fx.RoundStart(1)+sec(52.02))
	s.LessOrEqual(got[0].End, fx.RoundStart(2))
}

func (s *DetectHighlightsSuite) TestPoolServerFiveKillsIsA5KNotAnAce() {
	b := fx.NewMatch()
	for slot := md.Slot(11); slot <= 15; slot++ {
		b.AddPlayer(slot, ter)
	}
	b.Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(30, 1, 7, "ak47"), fx.K(50, 1, 8, "ak47"),
		fx.K(60, 1, 9, "ak47"), fx.K(70, 1, 10, "ak47")).AutoRoster()

	got := s.run(b.Build())

	s.Require().Len(got, 1)
	s.Equal(domain.KindPentaKill, got[0].Kind)
}

func (s *DetectHighlightsSuite) TestRoundWinningKillAloneIsBelowMinScore() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 2, 7, "ak47"), fx.K(50, 1, 6, "ak47")).Build()

	s.Empty(s.run(m))
}

func (s *DetectHighlightsSuite) TestLongChainQuadTrimmedByMaxClipKeepsEveryKill() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(1, 2, 10, "ak47"), fx.K(10, 1, 6, "ak47"), fx.K(20, 1, 7, "ak47"),
		fx.K(29, 1, 8, "ak47"), fx.K(38, 1, 9, "ak47"), fx.K(60, 2, 9, "ak47")).Build()

	got := s.run(m)

	s.Require().Len(got, 1)
	s.Equal(domain.KindQuadKill, got[0].Kind)
	s.Len(got[0].Kills, 4)
	s.Equal(sec(30), got[0].End-got[0].Start)
	s.LessOrEqual(got[0].Start, got[0].Kills[0].Time)
	s.GreaterOrEqual(got[0].End, got[0].Kills[3].Time)
}
