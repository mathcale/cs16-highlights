package usecases

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type MergeSuite struct{ suite.Suite }

func TestMergeSuite(t *testing.T) { suite.Run(t, new(MergeSuite)) }

func cand(kind domain.Kind, score float64, times ...float64) Candidate {
	c := Candidate{Kind: kind, Score: score, Title: string(kind), Tags: []string{string(kind)}}

	const round = 1
	for i, t := range times {
		c.Kills = append(c.Kills, md.Kill{
			Time: fx.RoundStart(round) + sec(t), Round: round, Killer: 1, Victim: md.Slot(6 + i),
		})
	}

	return c
}

func (s *MergeSuite) rc() *RoundContext {
	m := fx.NewMatch().Round(1, ct, elm).Build()

	return firstContext(m)
}

func (s *MergeSuite) TestPad() {
	rc := s.rc()

	cases := []struct {
		name       string
		times      []float64
		start, end float64
		duration   float64
	}{
		{"pads both sides", []float64{10, 12}, 7, 14, 0},
		{"clamps to the round start", []float64{1}, 0, 3, 0},
		{"keeps the post-roll past the round end", []float64{99}, 96, 101, 0},
		{"clamps to the demo duration", []float64{50}, 47, 51, 51},
	}
	for _, c := range cases {
		s.Run("should "+c.name, func() {
			got := pad(cand(domain.KindDoubleKill, 20, c.times...), rc, sec(c.duration))

			s.Equal(sec(c.start), got.start)
			s.Equal(sec(c.end), got.end)
		})
	}
}

func (s *MergeSuite) TestPadKeepsPostRollForKillAfterTheRoundEnd() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(50.02, 1, 6, "ak47")).Round(2, ct, elm).
		RoundEndAt(1, 50).Build()
	rc := contexts(m)[0]

	got := pad(cand(domain.KindKnifeKill, 35, 50.02), rc, 0)

	s.Equal(sec(47.02), got.start)
	s.Equal(sec(52.02), got.end)
}

func (s *MergeSuite) TestPadStopsAtTheNextRoundStart() {
	m := fx.NewMatch().Round(1, ct, elm).Round(2, ct, elm).Build()

	got := pad(cand(domain.KindKnifeKill, 35, 119), contexts(m)[0], 0)

	s.Equal(sec(120), got.end)
}

func (s *MergeSuite) TestPadTrimsToMaxClip() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm).Build()

	got := pad(cand(domain.KindHeadshotStreak, 30, 10, 36), contexts(m)[0], 0)

	s.Equal(sec(30), got.end-got.start)
	s.Equal(sec(38), got.end)
}

func (s *MergeSuite) TestPadKeepsRoundLongKindsUncapped() {
	for _, kind := range []domain.Kind{domain.KindAce, domain.KindPentaKill, domain.KindClutch} {
		s.Run("should not trim "+string(kind)+" in a round-based match", func() {
			got := pad(cand(kind, 100, 10, 36, 60), s.rc(), 0)

			s.Equal(sec(7), got.start)
			s.Equal(sec(62), got.end)
		})
	}

	s.Run("should trim an ace when the match is not round-based", func() {
		m := fx.NewMatch().NonRoundBased().Round(1, ct, elm).Build()

		got := pad(cand(domain.KindAce, 100, 10, 36), contexts(m)[0], 0)

		s.Equal(sec(30), got.end-got.start)
	})
}

func (s *MergeSuite) TestMergeClipsStopsAtMaxClip() {
	rc := s.rc()
	mk := func(c Candidate) clip { return pad(c, rc, 0) }

	got := mergeClips([]clip{
		mk(cand(domain.KindKnifeKill, 35, 10)),
		mk(cand(domain.KindKnifeKill, 35, 20)),
		mk(cand(domain.KindKnifeKill, 35, 30)),
		mk(cand(domain.KindKnifeKill, 35, 40)),
	}, sec(5), 5, sec(30))

	s.Len(got, 2)
}

func (s *MergeSuite) TestPadWithoutRoundEndUsesResolvedEnd() {
	m := fx.NewMatch().Round(1, ct, elm).Round(2, ct, elm).Build()
	m.Rounds[0].End = 0

	got := pad(cand(domain.KindKnifeKill, 35, 118), contexts(m)[0], 0)

	s.Equal(sec(120), got.end)
}

func (s *MergeSuite) TestMergeClips() {
	rc := s.rc()
	mk := func(c Candidate) clip { return pad(c, rc, 0) }

	s.Run("should keep clips further apart than the gap", func() {
		got := mergeClips([]clip{
			mk(cand(domain.KindDoubleKill, 20, 10, 12)),
			mk(cand(domain.KindDoubleKill, 20, 20, 22)),
		}, sec(2), 5, 0)

		s.Len(got, 2)
	})

	s.Run("should merge clips closer than the gap", func() {
		got := mergeClips([]clip{
			mk(cand(domain.KindDoubleKill, 20, 10, 12)),
			mk(cand(domain.KindDoubleKill, 20, 18, 20)),
		}, sec(2), 5, 0)

		s.Require().Len(got, 1)
		s.Equal(sec(7), got[0].start)
		s.Equal(sec(22), got[0].end)
		s.Len(got[0].Kills, 4)
		s.InDelta(20, got[0].Score, 0)
	})

	s.Run("should merge overlapping clips of different kinds with a bonus", func() {
		got := mergeClips([]clip{
			mk(cand(domain.KindKnifeKill, 35, 11)),
			mk(cand(domain.KindDoubleKill, 20, 10, 12)),
			mk(cand(domain.KindOpeningKill, 8, 10)),
		}, sec(2), 5, 0)

		s.Require().Len(got, 1)
		c := got[0]
		s.Equal(domain.KindKnifeKill, c.Kind)
		s.Equal(
			[]domain.Kind{domain.KindKnifeKill, domain.KindDoubleKill, domain.KindOpeningKill},
			c.kinds,
		)
		s.InDelta(45, c.Score, 0)
		s.Len(c.Kills, 3)
		s.Equal([]string{"double_kill", "knife_kill", "opening_kill"}, c.Tags)
		s.Equal("knife_kill", c.Title)
	})

	s.Run("should chain merges through a long clip", func() {
		got := mergeClips([]clip{
			mk(cand(domain.KindClutch, 60, 10, 20, 30)),
			mk(cand(domain.KindKnifeKill, 35, 21)),
			mk(cand(domain.KindGrenadeKill, 30, 34)),
		}, sec(2), 5, 0)

		s.Len(got, 1)
	})

	s.Run("should handle no clips", func() {
		s.Empty(mergeClips(nil, sec(2), 5, 0))
	})
}

func (s *MergeSuite) TestDropDominated() {
	ace := cand(domain.KindAce, 100, 10, 20, 30, 40, 50)
	quad := Candidate{Kind: domain.KindQuadKill, Score: 70, Kills: ace.Kills[:4]}
	knife := Candidate{Kind: domain.KindKnifeKill, Score: 35, Kills: ace.Kills[:1]}

	got := dropDominated([]Candidate{quad, knife, ace})

	s.Equal([]domain.Kind{domain.KindKnifeKill, domain.KindAce}, kinds(got))
}
