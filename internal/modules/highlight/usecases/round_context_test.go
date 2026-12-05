package usecases

import (
	"testing"

	"github.com/stretchr/testify/suite"

	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type RoundContextSuite struct{ suite.Suite }

func TestRoundContextSuite(t *testing.T) { suite.Run(t, new(RoundContextSuite)) }

func (s *RoundContextSuite) TestPlayerKillsExcludeInvalid() {
	m := fx.NewMatch().Round(1, ct, elm,
		fx.K(10, 1, 6, "ak47"),
		fx.K(11, 1, 2, "ak47"),
		fx.K(12, 1, 1, "world"),
		fx.K(13, 0, 7, "trigger_hurt"),
		fx.K(14, 2, 8, "ak47"),
		fx.K(15, 1, 9, "ak47"),
	).Build()

	rc := firstContext(m)

	s.Require().Len(rc.PlayerKills, 2)
	s.Equal(md.Slot(6), rc.PlayerKills[0].Victim)
	s.Equal(md.Slot(9), rc.PlayerKills[1].Victim)
	s.Len(rc.Kills, 6)
	s.Equal(ct, rc.Team)
	s.Equal(5, rc.EnemyStart)
}

func (s *RoundContextSuite) TestTeamKillDetectedFromRosterWhenKillTeamsUnknown() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 2, "ak47"), fx.K(11, 1, 6, "ak47")).Build()
	for i := range m.Kills {
		m.Kills[i].KillerTeam, m.Kills[i].VictimTeam = md.TeamUnassigned, md.TeamUnassigned
	}

	rc := firstContext(m)

	s.Require().Len(rc.PlayerKills, 1)
	s.Equal(md.Slot(6), rc.PlayerKills[0].Victim)
}

func (s *RoundContextSuite) TestKillsAreSortedAndGroupedPerRound() {
	m := fx.NewMatch().
		Round(1, ct, elm, fx.K(20, 1, 6, "ak47"), fx.K(10, 1, 7, "ak47")).
		Round(2, ter, elm, fx.K(5, 6, 1, "ak47")).Build()

	rcs := contexts(m)

	s.Require().Len(rcs, 2)
	s.Equal([]int{10, 20}, secondsOf(rcs[0].Kills, 1))
	s.Len(rcs[1].Kills, 1)
	s.Empty(rcs[1].PlayerKills)
}

func secondsOf(kills []md.Kill, round int) []int {
	out := make([]int, 0, len(kills))
	for _, d := range killTimes(kills, round) {
		out = append(out, int(d.Seconds()))
	}
	return out
}

func (s *RoundContextSuite) TestKillWithUnknownRoundFallsBackToTime() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 6, "ak47")).Build()
	m.Kills[0].Round = 99

	s.Len(firstContext(m).Kills, 1)
}

func (s *RoundContextSuite) TestRoundWithoutEnd() {
	s.Run("should end at the next round start", func() {
		m := fx.NewMatch().Round(1, ct, elm).Round(2, ct, elm).Build()
		m.Rounds[0].End = 0

		s.Equal(fx.RoundStart(2), contexts(m)[0].End)
	})
	s.Run("should end at the demo end for the last round", func() {
		m := fx.NewMatch().Round(1, ct, elm).Build()
		m.Rounds[0].End = 0

		s.Equal(m.Duration, firstContext(m).End)
	})
}

func (s *RoundContextSuite) TestLastAlive() {
	cases := []struct {
		name    string
		kills   []fx.KillSpec
		enemies int
	}{
		{
			"1v3", []fx.KillSpec{
				fx.K(1, 2, 9, "ak47"), fx.K(2, 3, 10, "ak47"),
				fx.K(10, 6, 2, "ak47"), fx.K(11, 6, 3, "ak47"), fx.K(12, 7, 4, "ak47"),
				fx.K(13, 7, 5, "ak47"),
			}, 3,
		},
		{
			"player dies before the last teammate", []fx.KillSpec{
				fx.K(10, 6, 1, "ak47"), fx.K(11, 6, 2, "ak47"), fx.K(12, 6, 3, "ak47"),
				fx.K(13, 6, 4, "ak47"), fx.K(14, 6, 5, "ak47"),
			}, 0,
		},
		{"nobody dies", nil, 0},
		{
			"duplicate death message is ignored", []fx.KillSpec{
				fx.K(10, 6, 2, "ak47"), fx.K(10.1, 7, 2, "ak47"), fx.K(11, 6, 3, "ak47"),
				fx.K(12, 6, 4, "ak47"),
			}, 0,
		},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			rc := firstContext(fx.NewMatch().Round(1, ct, tmo, c.kills...).Build())

			if c.enemies == 0 {
				s.Nil(rc.LastAlive)
				return
			}
			s.Require().NotNil(rc.LastAlive)
			s.Equal(c.enemies, rc.LastAlive.Enemies)
		})
	}
}

func (s *RoundContextSuite) TestUnknownTeams() {
	m := fx.NewMatch().Round(1, ct, elm, fx.K(10, 1, 6, "ak47")).Build()
	m.Players = nil
	for i := range m.Kills {
		m.Kills[i].KillerTeam, m.Kills[i].VictimTeam = md.TeamUnassigned, md.TeamUnassigned
	}

	rc := firstContext(m)

	s.Equal(md.TeamUnassigned, rc.Team)
	s.False(rc.PlayerWon())
	s.Nil(rc.LastAlive)
	s.Len(rc.PlayerKills, 1)
}

func (s *RoundContextSuite) TestRosterDrivesTeamsAndEnemyCount() {
	b := fx.Empty().Round(1, ct, elm, fx.K(10, 1, 4, "ak47"))
	b.Roster(1,
		md.RosterEntry{Slot: 1, Team: ct}, md.RosterEntry{Slot: 2, Team: ct},
		md.RosterEntry{Slot: 3, Team: ct}, md.RosterEntry{Slot: 4, Team: ter},
		md.RosterEntry{Slot: 5, Team: ter}, md.RosterEntry{Slot: 6, Team: ter})
	b.Match().Players = nil

	rc := firstContext(b.Build())

	s.Equal(ct, rc.Team)
	s.Equal(3, rc.EnemyStart)
	s.Len(rc.PlayerKills, 1)
}

func (s *RoundContextSuite) TestClutchCountsUseTheRoster() {
	b := fx.Empty().Round(1, ct, tmo,
		fx.K(5, 6, 2, "ak47"), fx.K(6, 6, 3, "ak47"), fx.K(7, 6, 4, "ak47"))
	b.Roster(1,
		md.RosterEntry{Slot: 1, Team: ct}, md.RosterEntry{Slot: 2, Team: ct},
		md.RosterEntry{Slot: 3, Team: ct}, md.RosterEntry{Slot: 4, Team: ct},
		md.RosterEntry{Slot: 6, Team: ter}, md.RosterEntry{Slot: 7, Team: ter},
		md.RosterEntry{Slot: 8, Team: ter})
	b.Match().Players = nil

	rc := firstContext(b.Build())

	s.Require().NotNil(rc.LastAlive)
	s.Equal(3, rc.LastAlive.Enemies)
}

// A player who joins a team mid-round is on the round roster but stays dead until the next
// round, so a clutch against the roster would count an enemy that never existed.
func (s *RoundContextSuite) TestClutchIgnoresEnemiesThatNeverDied() {
	roster := []md.RosterEntry{
		{Slot: 1, Team: ct}, {Slot: 2, Team: ct}, {Slot: 3, Team: ct},
		{Slot: 6, Team: ter}, {Slot: 7, Team: ter}, {Slot: 8, Team: ter},
	}
	kills := []fx.KillSpec{
		fx.K(10, 6, 2, "ak47"), fx.K(11, 7, 3, "ak47"),
		fx.K(20, 1, 6, "ak47"), fx.K(25, 1, 7, "ak47"),
	}
	cases := []struct {
		name    string
		reason  md.RoundEnd
		enemies int
	}{
		{"elimination drops the enemy that never died", elm, 2},
		{"a defuse keeps the roster count", md.RoundEndBombDefused, 3},
	}
	for _, c := range cases {
		s.Run("should handle: "+c.name, func() {
			b := fx.Empty().Round(1, ct, c.reason, kills...).Roster(1, roster...)
			b.Match().Players = nil

			rc := firstContext(b.Build())

			s.Require().NotNil(rc.LastAlive)
			s.Equal(c.enemies, rc.LastAlive.Enemies)
		})
	}
}

func (s *RoundContextSuite) TestRoundBasedAndLimit() {
	m := fx.NewMatch().Round(1, ct, elm).Round(2, ct, elm).NonRoundBased().Build()

	rcs := contexts(m)

	s.False(rcs[0].RoundBased)
	s.Equal(fx.RoundStart(2), rcs[0].Limit)
	s.Equal(m.Duration, rcs[1].Limit)
}
