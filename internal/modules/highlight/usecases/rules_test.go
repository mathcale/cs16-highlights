package usecases

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type RulesSuite struct{ suite.Suite }

func TestRulesSuite(t *testing.T) { suite.Run(t, new(RulesSuite)) }

func (s *RulesSuite) TestAceRule() {
	five := []fx.KillSpec{
		fx.K(10, 1, 6, "ak47"), fx.K(30, 1, 7, "ak47"), fx.K(50, 1, 8, "awp"),
		fx.K(60, 1, 9, "ak47"), fx.K(70, 1, 10, "ak47"),
	}
	cases := []struct {
		name  string
		m     *md.Match
		count int
	}{
		{"5K is an ace even when spread out", fx.NewMatch().Round(1, ct, elm, five...).Build(), 5},
		{"4K is not", fx.NewMatch().Round(1, ct, elm, five[:4]...).Build(), 0},
		{
			"a team kill does not count", fx.NewMatch().Round(1, ct, elm,
				append(five[:4:4], fx.K(80, 1, 2, "ak47"))...).Build(), 0,
		},
		{
			"a suicide does not count", fx.NewMatch().Round(1, ct, elm,
				append(five[:4:4], fx.K(80, 1, 1, "world"))...).Build(), 0,
		},
		{
			"a world kill does not count", fx.NewMatch().Round(1, ct, elm,
				append(five[:4:4], fx.K(80, 0, 10, "world"))...).Build(), 0,
		},
		{
			"killing the whole 3 player enemy team is an ace",
			tripleCT().Round(1, ct, elm,
				fx.K(10, 1, 4, "ak47"), fx.K(20, 1, 5, "ak47"), fx.K(30, 1, 6, "ak47")).Build(), 3,
		},
		{
			"two of three enemies is not",
			tripleCT().Round(1, ct, elm, fx.K(10, 1, 4, "ak47"), fx.K(20, 1, 5, "ak47")).Build(), 0,
		},
		{
			"killing a 2 player team is not an ace",
			fx.Empty().AddPlayer(1, ct).AddPlayer(2, ct).AddPlayer(3, ter).AddPlayer(4, ter).
				Round(1, ct, elm, fx.K(10, 1, 3, "ak47"), fx.K(20, 1, 4, "ak47")).Build(), 0,
		},
		{
			"the same victim twice counts once", fx.NewMatch().Round(1, ct, elm,
				append(five[:4:4], fx.K(80, 1, 6, "ak47"))...).Build(), 0,
		},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := AceRule{}.Evaluate(firstContext(c.m))

			if c.count == 0 {
				s.Empty(got)
				return
			}
			s.Require().Len(got, 1)
			s.Len(got[0].Kills, c.count)
			s.Equal(domain.KindAce, got[0].Kind)
			s.InDelta(100, got[0].Score, 0)
			s.Equal("Ace", got[0].Title)
		})
	}
}

func (s *RulesSuite) TestMultiKillRule() {
	cases := []struct {
		name   string
		kills  []fx.KillSpec
		want   []domain.Kind
		titles []string
	}{
		{"single kill", []fx.KillSpec{fx.K(10, 1, 6, "ak47")}, nil, nil},
		{
			"double within the window",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(13.9, 1, 7, "ak47")},
			[]domain.Kind{domain.KindDoubleKill}, []string{"2K with AK-47"},
		},
		{
			"too slow for a double",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(14.1, 1, 7, "ak47")}, nil, nil,
		},
		{
			"triple chain, each kill within the window of the previous",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(13, 1, 7, "m4a1"), fx.K(16, 1, 8, "ak47")},
			[]domain.Kind{domain.KindTripleKill}, []string{"3K"},
		},
		{
			"quad",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(12, 1, 8, "ak47"),
				fx.K(13, 1, 9, "ak47"),
			},
			[]domain.Kind{domain.KindQuadKill}, []string{"4K with AK-47"},
		},
		{
			"two separate doubles",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(50, 1, 8, "ak47"),
				fx.K(51, 1, 9, "ak47"),
			},
			[]domain.Kind{domain.KindDoubleKill, domain.KindDoubleKill}, nil,
		},
		{
			"a team kill in between does not extend or count",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 2, "ak47"), fx.K(30, 1, 7, "ak47")},
			nil, nil,
		},
		{
			"triple with pauses longer than the double window",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(19.9, 1, 7, "ak47"), fx.K(29.8, 1, 8, "ak47"),
			},
			[]domain.Kind{domain.KindTripleKill}, []string{"3K with AK-47"},
		},
		{
			"a pause of exactly the long window still chains",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(20, 1, 7, "ak47"), fx.K(30, 1, 8, "ak47")},
			[]domain.Kind{domain.KindTripleKill}, []string{"3K with AK-47"},
		},
		{
			"a pause just over the long window breaks the triple",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(20.1, 1, 7, "ak47"), fx.K(30, 1, 8, "ak47"),
			},
			nil, nil,
		},
		{
			"a long chain of five without an ace keeps its 4K",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(19, 1, 7, "ak47"), fx.K(28, 1, 8, "ak47"),
				fx.K(37, 1, 9, "ak47"), fx.K(46, 1, 6, "ak47"),
			},
			[]domain.Kind{domain.KindQuadKill}, []string{"4K with AK-47"},
		},
		{
			"a slow pause inside a quad keeps the two doubles and adds the quad",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(20, 1, 8, "ak47"),
				fx.K(21, 1, 9, "ak47"),
			},
			[]domain.Kind{domain.KindDoubleKill, domain.KindDoubleKill, domain.KindQuadKill},
			nil,
		},
		{
			"a pause over the long window ends the chain",
			[]fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(21.5, 1, 8, "ak47")},
			[]domain.Kind{domain.KindDoubleKill}, nil,
		},
		{
			"five in a chain is left to the ace rule",
			[]fx.KillSpec{
				fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(12, 1, 8, "ak47"),
				fx.K(13, 1, 9, "ak47"), fx.K(14, 1, 10, "ak47"),
			},
			nil, nil,
		},
		{"kills by other players", []fx.KillSpec{fx.K(10, 2, 6, "ak47"), fx.K(11, 2, 7, "ak47")}, nil, nil},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := MultiKillRule{}.Evaluate(
				firstContext(fx.NewMatch().Round(1, ct, elm, c.kills...).Build()))

			s.Equal(c.want, nilIfEmpty(kinds(got)))
			for i, t := range c.titles {
				s.Equal(t, got[i].Title)
			}
		})
	}
}

func (s *RulesSuite) TestMultiKillLongChainKeepsTheEarliestQuad() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(19, 1, 7, "ak47"), fx.K(28, 1, 8, "ak47"),
		fx.K(37, 1, 9, "ak47"), fx.K(46, 1, 6, "ak47"), fx.K(55, 1, 7, "ak47")).Build()

	got := MultiKillRule{}.Evaluate(firstContext(m))

	s.Require().Len(got, 1)
	s.Equal(domain.KindQuadKill, got[0].Kind)
	s.Equal([]int{10, 19, 28, 37}, secondsOf(got[0].Kills, 1))
}

func (s *RulesSuite) TestMultiKillLongWindowNeedsRounds() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(19, 1, 7, "ak47"), fx.K(28, 1, 8, "ak47")).Build()

	s.Empty(MultiKillRule{}.Evaluate(firstContext(m)))
}

func nilIfEmpty(k []domain.Kind) []domain.Kind {
	if len(k) == 0 {
		return nil
	}
	return k
}

func (s *RulesSuite) TestClutchRule() {
	// Teammates 2 and 3 kill two terrorists, then the CTs die, leaving the player 1v3.
	setup := []fx.KillSpec{
		fx.K(1, 2, 9, "ak47"), fx.K(2, 3, 10, "ak47"),
		fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 7, 4, "ak47"),
		fx.K(13, 7, 5, "ak47"),
	}
	won := []fx.KillSpec{fx.K(20, 1, 6, "ak47"), fx.K(25, 1, 7, "ak47"), fx.K(30, 1, 8, "ak47")}
	oneV1 := []fx.KillSpec{
		fx.K(1, 2, 7, "ak47"), fx.K(2, 3, 8, "ak47"), fx.K(3, 4, 9, "ak47"),
		fx.K(4, 5, 10, "ak47"), fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"),
		fx.K(12, 6, 4, "ak47"), fx.K(13, 6, 5, "ak47"), fx.K(20, 1, 6, "ak47"),
	}
	cases := []struct {
		name   string
		m      *md.Match
		title  string
		score  float64
		nKills int
	}{
		{
			"1v3 won", fx.NewMatch().Round(1, ct, elm, append(setup[:6:6], won...)...).Build(),
			"1v3 clutch", 75, 3,
		},
		{
			"1v3 won with only the last kill", fx.NewMatch().Round(1, ct, md.RoundEndBombDefused,
				append(setup[:6:6], won[2])...).Build(),
			"1v3 clutch", 75, 1,
		},
		{"1v3 lost", fx.NewMatch().Round(1, ter, elm, append(setup[:6:6], won[:2]...)...).Build(), "", 0, 0},
		{"1v3 won without a kill", fx.NewMatch().Round(1, ct, md.RoundEndBombDefused, setup...).Build(), "", 0, 0},
		{"1v1 is not a clutch highlight", fx.NewMatch().Round(1, ct, elm, oneV1...).Build(), "", 0, 0},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := ClutchRule{}.Evaluate(firstContext(c.m))

			if c.score == 0 {
				s.Empty(got)
				return
			}
			s.Require().Len(got, 1)
			s.Equal(c.title, got[0].Title)
			s.InDelta(c.score, got[0].Score, 0)
			s.Len(got[0].Kills, c.nKills)
			s.Contains(got[0].Tags, "1v3")
		})
	}
}

func (s *RulesSuite) TestClutchIgnoresKillsBeforeLastAlive() {
	m := fx.NewMatch().Round(1, ct, elm, append([]fx.KillSpec{fx.K(0.5, 1, 8, "ak47")},
		append(clutchSetup(), fx.K(20, 1, 6, "ak47"), fx.K(25, 1, 7, "ak47"))...)...).Build()

	got := ClutchRule{}.Evaluate(firstContext(m))

	s.Require().Len(got, 1)
	s.Equal("1v2 clutch", got[0].Title)
	s.InDelta(60, got[0].Score, 0)
	s.Equal([]int{20, 25}, secondsOf(got[0].Kills, 1))
}

func clutchSetup() []fx.KillSpec {
	return []fx.KillSpec{
		fx.K(1, 2, 9, "ak47"), fx.K(2, 3, 10, "ak47"),
		fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 7, 4, "ak47"),
		fx.K(13, 7, 5, "ak47"),
	}
}

func (s *RulesSuite) TestClutchScalesWithEnemies() {
	// All four teammates die while five enemies live: a 1v5.
	m := fx.NewMatch().Round(1, ct, tmo,
		fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 6, 4, "ak47"),
		fx.K(13, 6, 5, "ak47"), fx.K(20, 1, 6, "ak47")).Build()

	got := ClutchRule{}.Evaluate(firstContext(m))

	s.Require().Len(got, 1)
	s.InDelta(105, got[0].Score, 0)
	s.Equal("1v5 clutch", got[0].Title)
}

func (s *RulesSuite) TestClutchAgainstOneRealEnemyAndALateJoinerIsNotAClutch() {
	b := fx.Empty().Round(1, ct, elm,
		fx.K(10, 6, 2, "ak47"), fx.K(20, 1, 6, "ak47")).
		Roster(1,
			md.RosterEntry{Slot: 1, Team: ct}, md.RosterEntry{Slot: 2, Team: ct},
			md.RosterEntry{Slot: 6, Team: ter}, md.RosterEntry{Slot: 7, Team: ter})
	b.Match().Players = nil

	s.Empty(ClutchRule{}.Evaluate(firstContext(b.Build())))
}

func (s *RulesSuite) TestClutchWhereAnEnemyDisconnectsAfterTheLastAliveIsDropped() {
	// 1v2 becomes a 1v1 when enemy 6 disconnects without a death: only one enemy dies after
	// the player is alone, so the clutch is shrunk, never invented.
	m := fx.Empty().
		AddPlayer(1, ct).AddPlayer(2, ct).AddPlayer(3, ct).
		AddPlayer(6, ter).AddPlayer(7, ter).
		Round(1, ct, elm,
			fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(20, 1, 7, "ak47")).Build()

	s.Empty(ClutchRule{}.Evaluate(firstContext(m)))
}

func (s *RulesSuite) TestClutchNeedsKnownTeam() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 6, 4, "ak47"),
		fx.K(13, 6, 5, "ak47"), fx.K(20, 1, 6, "ak47")).Build()
	m.Players = nil
	for i := range m.Kills {
		m.Kills[i].KillerTeam, m.Kills[i].VictimTeam = md.TeamUnassigned, md.TeamUnassigned
	}

	s.Empty(ClutchRule{}.Evaluate(firstContext(m)))
}

func (s *RulesSuite) TestHeadshotStreakRule() {
	hs := func(at float64, v md.Slot) fx.KillSpec { return fx.K(at, 1, v, "ak47").Headshot() }
	cases := []struct {
		name   string
		kills  []fx.KillSpec
		scores []float64
	}{
		{"two headshots", []fx.KillSpec{hs(10, 6), hs(20, 7)}, nil},
		{"three in a row", []fx.KillSpec{hs(10, 6), hs(20, 7), hs(30, 8)}, []float64{30}},
		{
			"a body shot breaks the streak",
			[]fx.KillSpec{hs(10, 6), hs(20, 7), fx.K(30, 1, 8, "ak47"), hs(40, 9)}, nil,
		},
		{
			"five in a row", []fx.KillSpec{hs(10, 6), hs(20, 7), hs(30, 8), hs(40, 9), hs(50, 10)},
			[]float64{40},
		},
		{
			"a team kill is ignored, not a break",
			[]fx.KillSpec{hs(10, 6), fx.K(15, 1, 2, "ak47"), hs(20, 7), hs(30, 8)},
			[]float64{30},
		},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := HeadshotStreakRule{}.Evaluate(
				firstContext(fx.NewMatch().Round(1, ct, elm, c.kills...).Build()))

			s.Require().Len(got, len(c.scores))
			for i, sc := range c.scores {
				s.InDelta(sc, got[i].Score, 0)
			}
		})
	}
}

func (s *RulesSuite) TestAWPMultiRule() {
	cases := []struct {
		name  string
		kills []fx.KillSpec
		want  int
	}{
		{"one awp kill", []fx.KillSpec{fx.K(10, 1, 6, "awp")}, 0},
		{"awp double", []fx.KillSpec{fx.K(10, 1, 6, "awp"), fx.K(12, 1, 7, "awp")}, 2},
		{"awp too slow", []fx.KillSpec{fx.K(10, 1, 6, "awp"), fx.K(13.5, 1, 7, "awp")}, 0},
		{"awp then ak", []fx.KillSpec{fx.K(10, 1, 6, "awp"), fx.K(11, 1, 7, "ak47")}, 0},
		{
			"awp triple", []fx.KillSpec{
				fx.K(10, 1, 6, "awp"), fx.K(12, 1, 7, "AWP"), fx.K(14, 1, 8, "weapon_awp"),
			}, 3,
		},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := AWPMultiRule{}.Evaluate(
				firstContext(fx.NewMatch().Round(1, ct, elm, c.kills...).Build()))

			if c.want == 0 {
				s.Empty(got)
				return
			}
			s.Require().Len(got, 1)
			s.Len(got[0].Kills, c.want)
			s.InDelta(35+10*float64(c.want-2), got[0].Score, 0)
		})
	}
}

func (s *RulesSuite) TestWeaponKillRules() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 1, 6, "knife"), fx.K(20, 1, 7, "grenade"), fx.K(30, 2, 8, "knife"),
		fx.K(40, 1, 2, "knife"), fx.K(50, 1, 9, "ak47")).Build()
	rc := firstContext(m)

	knife := WeaponKillRule{Weapon: "knife", Kind: domain.KindKnifeKill, Score: 35, Title: "Knife kill"}
	grenade := WeaponKillRule{Weapon: "grenade", Kind: domain.KindGrenadeKill, Score: 30, Title: "Grenade kill"}

	s.Run("should find only the player's knife kills", func() {
		got := knife.Evaluate(rc)

		s.Require().Len(got, 1)
		s.Equal(md.Slot(6), got[0].Kills[0].Victim)
		s.InDelta(35, got[0].Score, 0)
	})
	s.Run("should find grenade kills", func() {
		got := grenade.Evaluate(rc)

		s.Require().Len(got, 1)
		s.Equal(domain.KindGrenadeKill, got[0].Kind)
	})
}

func (s *RulesSuite) TestOpeningKillRule() {
	cases := []struct {
		name  string
		kills []fx.KillSpec
		want  bool
	}{
		{"player gets the first kill", []fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(20, 2, 7, "ak47")}, true},
		{"someone else gets it", []fx.KillSpec{fx.K(5, 2, 6, "ak47"), fx.K(10, 1, 7, "ak47")}, false},
		{"first kill is a team kill by the player", []fx.KillSpec{fx.K(5, 1, 2, "ak47"), fx.K(10, 1, 7, "ak47")}, false},
		{"no kills", nil, false},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := OpeningKillRule{}.Evaluate(
				firstContext(fx.NewMatch().Round(1, ct, elm, c.kills...).Build()))

			s.Equal(c.want, len(got) == 1)
			if c.want {
				s.InDelta(8, got[0].Score, 0)
			}
		})
	}
}

func (s *RulesSuite) TestRoundWinningKillRule() {
	cases := []struct {
		name   string
		winner md.Team
		kills  []fx.KillSpec
		want   bool
	}{
		{"last kill by the winner", ct, []fx.KillSpec{fx.K(10, 2, 6, "ak47"), fx.K(20, 1, 7, "ak47")}, true},
		{"team lost", ter, []fx.KillSpec{fx.K(20, 1, 7, "ak47")}, false},
		{"someone else killed last", ct, []fx.KillSpec{fx.K(10, 1, 6, "ak47"), fx.K(20, 2, 7, "ak47")}, false},
		{"draw", md.TeamUnassigned, []fx.KillSpec{fx.K(20, 1, 7, "ak47")}, false},
		{"died to the world after", ct, []fx.KillSpec{fx.K(20, 1, 7, "ak47"), fx.K(30, 0, 8, "world")}, false},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			got := RoundWinningKillRule{}.Evaluate(
				firstContext(fx.NewMatch().Round(1, c.winner, elm, c.kills...).Build()))

			s.Equal(c.want, len(got) == 1)
		})
	}
}

func (s *RulesSuite) TestWeaponDisplay() {
	s.Equal("AK-47", weaponDisplay("weapon_ak47"))
	s.Equal("FOO", weaponDisplay("foo"))
	s.Equal("1K", killsTitle([]md.Kill{{Weapon: ""}}))
}

func (s *RulesSuite) TestNonRoundBasedSkipsRoundScopedRules() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(200, 1, 7, "ak47"), fx.K(400, 1, 8, "ak47"),
		fx.K(600, 1, 9, "ak47"), fx.K(800, 1, 10, "ak47")).Build()
	rc := firstContext(m)

	s.Empty(AceRule{}.Evaluate(rc))
	s.Empty(ClutchRule{}.Evaluate(rc))
	s.Empty(OpeningKillRule{}.Evaluate(rc))
	s.Empty(RoundWinningKillRule{}.Evaluate(rc))
}

func (s *RulesSuite) TestNonRoundBasedKeepsWindowedRules() {
	m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"), fx.K(11, 1, 7, "ak47"), fx.K(12, 1, 8, "ak47"),
		fx.K(13, 1, 9, "ak47"), fx.K(14, 1, 10, "ak47")).Build()
	rc := firstContext(m)

	s.Equal([]domain.Kind{domain.KindPentaKill}, kinds(MultiKillRule{}.Evaluate(rc)))
	s.Equal(
		[]domain.Kind{domain.KindKnifeKill},
		kinds(WeaponKillRule{Weapon: weaponKnife, Kind: domain.KindKnifeKill}.Evaluate(
			firstContext(fx.NewMatch().NonRoundBased().Round(1, ct, elm,
				fx.K(10, 1, 6, "knife")).Build()))))
}

func (s *RulesSuite) TestHeadshotStreakInNonRoundBasedMatchIsTimeBounded() {
	hs := func(at float64, victim md.Slot) fx.KillSpec {
		return fx.K(at, 1, victim, "ak47").Headshot()
	}
	s.Run("should not span minutes", func() {
		m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
			hs(10, 6), hs(60, 7), hs(120, 8), hs(180, 9)).Build()

		s.Empty(HeadshotStreakRule{}.Evaluate(firstContext(m)))
	})
	s.Run("should keep a tight streak", func() {
		m := fx.NewMatch().NonRoundBased().Round(1, ct, elm,
			hs(10, 6), hs(15, 7), hs(22, 8)).Build()

		got := HeadshotStreakRule{}.Evaluate(firstContext(m))

		s.Require().Len(got, 1)
		s.Len(got[0].Kills, 3)
	})
	s.Run("should split before exceeding the max clip", func() {
		var ks []fx.KillSpec
		for i := range 8 {
			ks = append(ks, hs(float64(10+i*9), md.Slot(6+i%5)))
		}
		m := fx.NewMatch().NonRoundBased().Round(1, ct, elm, ks...).Build()

		got := HeadshotStreakRule{}.Evaluate(firstContext(m))
		s.NotEmpty(got)
		for _, c := range got {
			span := c.Kills[len(c.Kills)-1].Time - c.Kills[0].Time
			s.LessOrEqual(span, sec(30))
		}
	})
	s.Run("should not bound a round based streak", func() {
		m := fx.NewMatch().Round(1, ct, elm, hs(10, 6), hs(60, 7), hs(120, 8)).Build()

		s.Len(HeadshotStreakRule{}.Evaluate(firstContext(m)), 1)
	})
}

func (s *RulesSuite) TestAceUsesTheRoundRoster() {
	five := []fx.KillSpec{
		fx.K(10, 1, 6, "ak47"), fx.K(20, 1, 7, "ak47"), fx.K(30, 1, 8, "ak47"),
		fx.K(40, 1, 9, "ak47"), fx.K(50, 1, 10, "ak47"),
	}
	roster := func(n int, team md.Team, from md.Slot) []md.RosterEntry {
		var out []md.RosterEntry
		for i := range n {
			out = append(out, md.RosterEntry{Slot: from + md.Slot(i), Team: team})
		}
		return out
	}
	build := func(enemies int, kills ...fx.KillSpec) *RoundContext {
		b := fx.NewMatch().Round(1, ct, elm, kills...)
		b.Roster(1, append(roster(5, ct, 1), roster(enemies, ter, 6)...)...)
		return firstContext(b.Build())
	}

	s.Run("should make a 4 player enemy roster an ace on 4 kills", func() {
		got := AceRule{}.Evaluate(build(4, five[:4]...))

		s.Require().Len(got, 1)
		s.Equal(domain.KindAce, got[0].Kind)
	})
	s.Run("should not ace a partial kill of a 5 player roster", func() {
		s.Empty(AceRule{}.Evaluate(build(5, five[:4]...)))
	})
	s.Run("should make 5 kills against 10 a 5K", func() {
		got := AceRule{}.Evaluate(build(10, five...))

		s.Require().Len(got, 1)
		s.Equal(domain.KindPentaKill, got[0].Kind)
		s.Equal("5K", got[0].Title)
		s.InDelta(85, got[0].Score, 0)
		s.Len(got[0].Kills, 5)
	})
	s.Run("should not make 4 kills against 10 anything", func() {
		s.Empty(AceRule{}.Evaluate(build(10, five[:4]...)))
	})
}
