package usecases

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/match/internal/fixtures"
)

const (
	ct  = domain.TeamCT
	ter = domain.TeamTerrorist
)

type MatchBuilderSuite struct {
	suite.Suite
}

func TestMatchBuilderSuite(t *testing.T) { suite.Run(t, new(MatchBuilderSuite)) }

func (s *MatchBuilderSuite) build(sc *fx.Script) (*MatchBuilder, []domain.Match) {
	b := NewMatchBuilder("a.dem")
	for _, ev := range sc.Events() {
		b.Apply(ev)
	}

	return b, b.Finish()
}

func (s *MatchBuilderSuite) one(sc *fx.Script) domain.Match {
	s.T().Helper()
	_, ms := s.build(sc)
	s.Require().Len(ms, 1)

	return ms[0]
}

func (s *MatchBuilderSuite) live() *fx.Script {
	return fx.NewScript().Match("de_dust2").Ten().Playback()
}

func (s *MatchBuilderSuite) TestRounds() {
	s.Run("should build ordered rounds with winner, reason and kill attribution", func() {
		m := s.one(s.live().
			RoundStart(1).
			Kill(10, 1, 6, "ak47").Kill(14, 7, 2, "m4a1").
			End(20, ct, domain.RoundEndElimination).
			RoundStart(25).
			Kill(40, 8, 3, "awp").
			End(45, ter, domain.RoundEndBombExploded).
			Finish(50))

		s.Require().Len(m.Rounds, 2)
		s.Equal(domain.Round{
			Number: 1, Start: fx.Sec(1.03), End: fx.Sec(20), Winner: ct,
			Reason: domain.RoundEndElimination, Roster: tenRoster(),
		}, m.Rounds[0])
		s.Equal(2, m.Rounds[1].Number)
		s.Equal(ter, m.Rounds[1].Winner)
		s.Equal(domain.RoundEndBombExploded, m.Rounds[1].Reason)
		s.Equal([]int{1, 1, 2}, []int{m.Kills[0].Round, m.Kills[1].Round, m.Kills[2].Round})
		s.Equal(fx.Sec(50), m.Duration)
		s.Equal("de_dust2", m.Map)
		s.Equal(fx.Recorder, m.Recorder)
	})

	s.Run("should merge text and audio announcements and let the text one win", func() {
		cases := []struct {
			name   string
			script func(*fx.Script) *fx.Script
		}{
			{"audio then text", func(sc *fx.Script) *fx.Script {
				return sc.Audio(20, ter).End(20.02, ter, domain.RoundEndBombExploded)
			}},
			{"text then audio", func(sc *fx.Script) *fx.Script {
				return sc.End(20, ter, domain.RoundEndBombExploded).Audio(20.02, ter)
			}},
		}
		for _, c := range cases {
			m := s.one(c.script(s.live().RoundStart(1)).RoundStart(25).Finish(30))
			s.Require().Len(m.Rounds, 2, c.name)
			s.Equal(domain.RoundEndBombExploded, m.Rounds[0].Reason, c.name)
			s.Equal(ter, m.Rounds[0].Winner, c.name)
			s.Empty(m.Warnings, c.name)
		}
	})

	s.Run("should end a round on the audio announcement alone", func() {
		m := s.one(s.live().RoundStart(1).Audio(20, ct).RoundStart(25).Finish(30))

		s.Equal(ct, m.Rounds[0].Winner)
		s.Equal(domain.RoundEndElimination, m.Rounds[0].Reason)
		s.Equal(fx.Sec(20), m.Rounds[0].End)
	})

	s.Run("should extend the end to the latest late kill but not past the next start", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ter, domain.RoundEndBombExploded).
			Kill(20.01, 6, 2, "knife").Kill(22.9, 7, 3, "knife").
			RoundStart(25).Kill(30, 1, 6, "ak47").Finish(40))

		s.Equal(fx.Sec(22.9), m.Rounds[0].End)
		s.Less(m.Rounds[0].End, m.Rounds[1].Start)
		s.Equal([]int{1, 1, 2}, []int{m.Kills[0].Round, m.Kills[1].Round, m.Kills[2].Round})
	})

	s.Run("should not move the end for a kill before the announcement", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).
			Finish(30))

		s.Equal(fx.Sec(20), m.Rounds[0].End)
	})

	s.Run("should map draw, defuse and rescue ends", func() {
		cases := []struct {
			winner domain.Team
			reason domain.RoundEnd
		}{
			{domain.TeamUnassigned, domain.RoundEndDraw},
			{ct, domain.RoundEndBombDefused},
			{ct, domain.RoundEndHostagesRescued},
			{ct, domain.RoundEndTimeExpired},
		}
		sc := s.live()

		for i, c := range cases {
			start := float64(i) * 100
			sc.RoundStart(start+1).End(start+60, c.winner, c.reason)
		}

		m := s.one(sc.Finish(500))

		s.Require().Len(m.Rounds, len(cases))

		for i, c := range cases {
			s.Equal(c.winner, m.Rounds[i].Winner)
			s.Equal(c.reason, m.Rounds[i].Reason)
		}
	})

	s.Run("should keep a late kill with the round that just ended", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ter, domain.RoundEndBombExploded).
			Kill(21, 6, 2, "knife").
			RoundStart(25).Kill(30, 1, 6, "ak47").Finish(40))

		s.Equal(1, m.Kills[0].Round)
		s.Equal(2, m.Kills[1].Round)
		s.Equal(fx.Sec(21), m.Rounds[0].End)
	})

	s.Run("should ignore a stray end with no running round", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ct, domain.RoundEndElimination).
			End(40, ter, domain.RoundEndElimination).Finish(50))

		s.Len(m.Rounds, 1)
		s.Contains(m.Warnings[0], "without a running round")
	})

	s.Run("should split a round when the clock jumps up without an end", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").Timer(30, 55).
			Timer(60, 0).Timer(60, fx.RoundTime).Kill(70, 1, 7, "ak47").
			End(80, ct, domain.RoundEndElimination).Finish(90))

		s.Require().Len(m.Rounds, 2)
		s.Equal(domain.RoundEndUnknown, m.Rounds[0].Reason)
		s.Equal(domain.TeamUnassigned, m.Rounds[0].Winner)
		s.Equal(fx.Sec(60), m.Rounds[0].End)
		s.Equal(fx.Sec(60), m.Rounds[1].Start)
		s.Equal([]int{1, 2}, []int{m.Kills[0].Round, m.Kills[1].Round})
	})

	s.Run("should not split on a clock that jumps up without the zero of a round start", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").Timer(30, 55).
			ResetHUD(60).Timer(60, 70).Timer(60, 70).Timer(61, 54).Kill(70, 1, 7, "ak47").
			End(80, ct, domain.RoundEndElimination).Finish(90))

		s.Len(m.Rounds, 1)
		s.Equal(domain.RoundEndElimination, m.Rounds[0].Reason)
		s.Equal(fx.Sec(80), m.Rounds[0].End)
	})

	s.Run("should not split on respawns or a falling clock", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").ResetHUD(20).Timer(21, 40).Timer(22, 39).
			End(30, ct, domain.RoundEndElimination).Finish(40))

		s.Len(m.Rounds, 1)
	})
}

func tenRoster() []domain.RosterEntry {
	var r []domain.RosterEntry

	for slot := domain.Slot(1); slot <= 10; slot++ {
		team := ct
		if slot > 5 {
			team = ter
		}

		r = append(r, domain.RosterEntry{Slot: slot, Team: team})
	}

	return r
}

func (s *MatchBuilderSuite) TestRoundBased() {
	s.Run("should be true when a round ended with an announcement", func() {
		m := s.one(s.live().RoundStart(1).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.True(m.RoundBased)
	})

	s.Run("should be true for an audio only announcement", func() {
		m := s.one(s.live().RoundStart(1).Audio(20, ct).Finish(30))
		s.True(m.RoundBased)
	})

	s.Run("should be false when the only round was cut", func() {
		m := s.one(s.live().Kill(5, 1, 6, "ak47").Kill(9, 7, 2, "ak47").Finish(30))
		s.Require().Len(m.Rounds, 1)
		s.Equal(domain.RoundEndCut, m.Rounds[0].Reason)
		s.False(m.RoundBased)
	})

	s.Run("should be false when rounds only closed unknown", func() {
		m := s.one(s.live().
			RoundStart(1).Timer(5, 70).Kill(6, 1, 6, "ak47").Timer(40, 75).Finish(60))
		s.False(m.RoundBased)
	})
}

func (s *MatchBuilderSuite) TestRoster() {
	s.Run("should list every playing slot at the round start sorted by slot", func() {
		m := s.one(s.live().RoundStart(1).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Equal(tenRoster(), m.Rounds[0].Roster)
	})

	s.Run("should skip spectators, unassigned and unknown slots", func() {
		m := s.one(fx.NewScript().Match("de_dust2").
			Player(1, "a", ct).Player(2, "b", ter).Player(3, "c", domain.TeamSpectator).
			Player(4, "d", domain.TeamUnassigned).Team(0, 9, ct).
			Playback().RoundStart(1).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Equal([]domain.RosterEntry{{Slot: 1, Team: ct}, {Slot: 2, Team: ter}},
			m.Rounds[0].Roster)
	})

	s.Run("should drop players who left before the round start", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ct, domain.RoundEndElimination).
			Left(22, 6).Left(22, 7).
			RoundStart(25).End(40, ct, domain.RoundEndElimination).Finish(50))
		s.Len(m.Rounds[0].Roster, 10)
		s.Len(m.Rounds[1].Roster, 8)
		s.Equal(domain.Slot(8), m.Rounds[1].Roster[5].Slot)
	})

	s.Run("should keep a player who left during the round in that round", func() {
		m := s.one(s.live().
			RoundStart(1).Left(5, 6).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Len(m.Rounds[0].Roster, 10)
		p, _ := m.Player(6)
		s.Equal(ter, p.Team)
	})

	s.Run("should not give a new occupant the previous team of a slot", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ct, domain.RoundEndElimination).
			Left(22, 6).Join(23, 6, "new").
			RoundStart(25).End(40, ct, domain.RoundEndElimination).Finish(50))
		s.Len(m.Rounds[1].Roster, 9)
		s.Equal(domain.Slot(7), m.Rounds[1].Roster[5].Slot)
	})

	s.Run("should leave out a slot that joins a playing team during the round", func() {
		m := s.one(s.live().
			Player(11, "late", domain.TeamSpectator).
			RoundStart(1).Team(10, 11, ter).Kill(12, 1, 6, "ak47").
			End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Equal(tenRoster(), m.Rounds[0].Roster)
	})

	s.Run("should list a mid round joiner in the next round", func() {
		m := s.one(s.live().
			Player(11, "late", domain.TeamSpectator).
			RoundStart(1).Team(10, 11, ter).End(20, ct, domain.RoundEndElimination).
			RoundStart(25).End(40, ct, domain.RoundEndElimination).Finish(50))
		s.Len(m.Rounds[0].Roster, 10)
		s.Require().Len(m.Rounds[1].Roster, 11)
		s.Equal(domain.RosterEntry{Slot: 11, Team: ter}, m.Rounds[1].Roster[10])
	})

	s.Run("should keep a joiner announced with the round start broadcast", func() {
		m := s.one(s.live().
			Player(11, "late", domain.TeamSpectator).
			RoundStart(1).Team(1.03, 11, ter).End(20, ct, domain.RoundEndElimination).
			Finish(30))
		s.Equal(domain.RosterEntry{Slot: 11, Team: ter}, m.Rounds[0].Roster[10])
	})

	s.Run("should keep a joiner announced right after ResetHUD at the same instant", func() {
		m := s.one(s.live().
			Player(11, "late", domain.TeamSpectator).
			ResetHUD(1).Team(1, 11, ter).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Equal(domain.RosterEntry{Slot: 11, Team: ter}, m.Rounds[0].Roster[10])
		s.Equal(time.Second, m.Rounds[0].Start)
	})

	s.Run("should keep a joiner announced right before ResetHUD at the same instant", func() {
		m := s.one(s.live().
			Player(11, "late", domain.TeamSpectator).
			Team(1, 11, ter).ResetHUD(1).End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Equal(domain.RosterEntry{Slot: 11, Team: ter}, m.Rounds[0].Roster[10])
		s.Equal(time.Second, m.Rounds[0].Start)
	})

	s.Run("should keep the start team of a slot that switches team during the round", func() {
		m := s.one(s.live().
			RoundStart(1).Team(10, 6, ct).End(20, ter, domain.RoundEndElimination).
			RoundStart(25).End(40, ct, domain.RoundEndElimination).Finish(50))
		s.Equal(tenRoster(), m.Rounds[0].Roster)
		s.Contains(m.Rounds[1].Roster, domain.RosterEntry{Slot: 6, Team: ct})
	})

	s.Run("should follow a team switch made between rounds", func() {
		m := s.one(s.live().
			RoundStart(1).End(20, ct, domain.RoundEndElimination).
			Team(22, 6, ct).Team(22, 1, ter).
			RoundStart(25).End(40, ct, domain.RoundEndElimination).Finish(50))
		s.Equal(tenRoster(), m.Rounds[0].Roster)
		s.Contains(m.Rounds[1].Roster, domain.RosterEntry{Slot: 6, Team: ct})
		s.Contains(m.Rounds[1].Roster, domain.RosterEntry{Slot: 1, Team: ter})
		s.Len(m.Rounds[1].Roster, 10)
	})

	s.Run("should apply a team switch announced right after the round start signal", func() {
		m := s.one(s.live().
			RoundStart(25).Team(25.03, 6, ct).End(40, ct, domain.RoundEndElimination).
			Finish(50))
		s.Contains(m.Rounds[0].Roster, domain.RosterEntry{Slot: 6, Team: ct})
	})

	s.Run("should add kill participants missing from the roster", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(5, 12, 13, "ak47").End(20, ct, domain.RoundEndElimination).
			Finish(30))
		s.Len(m.Rounds[0].Roster, 10)

		m = s.one(fx.NewScript().Match("de_dust2").Playback().
			RoundStart(1).Kill(5, 3, 4, "ak47").Kill(6, domain.World, 3, "worldspawn").
			End(20, ct, domain.RoundEndElimination).Finish(30))
		s.Empty(m.Rounds[0].Roster)
	})

	s.Run("should place a fighter whose team was unknown by its final team", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Playback().
			Join(0, 3, "a").Join(0, 4, "b").
			RoundStart(1).Kill(5, 3, 4, "ak47").End(20, ct, domain.RoundEndElimination).
			Team(30, 3, ct).Team(30, 4, ter).Finish(40))
		s.Equal([]domain.RosterEntry{{Slot: 3, Team: ct}, {Slot: 4, Team: ter}},
			m.Rounds[0].Roster)
	})

	s.Run("should infer a missing team as the opposite of a known opponent", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Playback().
			Join(0, 3, "a").Join(0, 4, "b").Join(0, 5, "c").Team(0, 3, ct).
			RoundStart(1).Kill(5, 3, 4, "ak47").Kill(6, 5, 4, "ak47").
			End(20, ct, domain.RoundEndElimination).Finish(40))
		s.Equal(
			[]domain.RosterEntry{{Slot: 3, Team: ct}, {Slot: 4, Team: ter}, {Slot: 5, Team: ct}},
			m.Rounds[0].Roster,
		)
	})

	s.Run("should fall back to the last playing team of a player who died into spectators", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Playback().
			Join(0, 3, "a").Join(0, 4, "b").
			RoundStart(1).Team(2, 3, ct).Kill(5, 4, 3, "ak47").Team(6, 3, domain.TeamSpectator).
			End(20, ter, domain.RoundEndElimination).Finish(40))
		s.Contains(m.Rounds[0].Roster, domain.RosterEntry{Slot: 3, Team: ct})
	})

	s.Run("should not let a dropped round overwrite the roster of a kept one", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(5, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).
			RoundStart(25).Left(26, 7).Kill(27, 1, 8, "ak47").Restart(30).
			RoundStart(35).Kill(40, 2, 8, "ak47").End(50, ct, domain.RoundEndElimination).
			Finish(60))
		s.Require().Len(m.Rounds, 2)
		s.Equal(tenRoster(), m.Rounds[0].Roster)
		s.Len(m.Rounds[1].Roster, 9)
	})

	s.Run("should drop unplaced fighters of a round thrown away by a restart", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Playback().
			Join(0, 3, "a").Join(0, 4, "b").Join(0, 5, "c").Team(0, 5, ct).
			RoundStart(1).Kill(5, 3, 4, "ak47").Restart(10).
			RoundStart(12).Kill(15, 5, 5, "world").End(20, ct, domain.RoundEndElimination).
			Team(30, 3, ct).Team(30, 4, ter).Finish(40))
		s.Equal([]domain.RosterEntry{{Slot: 5, Team: ct}}, m.Rounds[0].Roster)
	})

	s.Run("should include a late kill of the ended round", func() {
		m := s.one(s.live().
			Player(11, "x", domain.TeamSpectator).
			RoundStart(1).End(20, ct, domain.RoundEndElimination).
			Team(20.005, 11, ter).Kill(20.01, 11, 2, "knife").
			RoundStart(25).Finish(40))
		s.Contains(m.Rounds[0].Roster, domain.RosterEntry{Slot: 11, Team: ter})
	})

	s.Run("should recompute the roster when the round start moves forward", func() {
		m := s.one(s.live().
			RoundStart(1).Left(2, 6).RoundStart(3).End(20, ct, domain.RoundEndElimination).
			Finish(30))
		s.Len(m.Rounds[0].Roster, 9)
	})
}

func (s *MatchBuilderSuite) TestMidRoundJoin() {
	s.Run("should open an implicit round at 0 for a kill before any round signal", func() {
		m := s.one(s.live().
			Kill(3, 1, 6, "ak47").Kill(5, 7, 2, "m4a1").
			End(9, ct, domain.RoundEndElimination).
			RoundStart(14).Finish(30))

		s.Require().Len(m.Rounds, 2)
		s.Equal(time.Duration(0), m.Rounds[0].Start)
		s.Equal(fx.Sec(9), m.Rounds[0].End)
		s.Equal([]int{1, 1}, []int{m.Kills[0].Round, m.Kills[1].Round})
	})

	s.Run("should move the start of a round that has no kill when the clock is resent", func() {
		m := s.one(s.live().
			ResetHUD(0.14).Timer(0.14, 72).ResetHUD(1.13).Timer(1.13, 71).Timer(1.13, 71).
			Kill(10, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).Finish(30))

		s.Require().Len(m.Rounds, 1)
		s.Equal(fx.Sec(1.13), m.Rounds[0].Start)
	})

	s.Run("should keep the start once the round has a kill", func() {
		m := s.one(s.live().
			Kill(0.5, 1, 6, "ak47").ResetHUD(1).Timer(1, 70).
			End(20, ct, domain.RoundEndElimination).Finish(30))

		s.Equal(time.Duration(0), m.Rounds[0].Start)
		s.Len(m.Rounds, 1)
	})

	s.Run("should open an implicit round for an end announcement at match start", func() {
		m := s.one(s.live().End(4, ter, domain.RoundEndElimination).RoundStart(9).Finish(20))

		s.Require().Len(m.Rounds, 2)
		s.Equal(time.Duration(0), m.Rounds[0].Start)
		s.Equal(fx.Sec(4), m.Rounds[0].End)
	})

	s.Run("should ignore round signals and kills sent while the map loads", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Ten().
			ResetHUD(0).Timer(0, 73).Kill(0, 1, 6, "ak47").
			Playback().RoundStart(1).Finish(10))

		s.Empty(m.Kills)
		s.Len(m.Rounds, 1)
	})
}

func (s *MatchBuilderSuite) TestRestarts() {
	s.Run("should drop the round in progress and keep completed rounds", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).
			RoundStart(25).Kill(30, 7, 2, "m4a1").
			Restart(35).
			Kill(35.5, 1, 8, "ak47").
			RoundStart(38).Kill(50, 1, 9, "ak47").End(60, ct, domain.RoundEndElimination).
			Finish(70))

		s.Require().Len(m.Rounds, 2)
		s.Equal([]int{1, 2}, []int{m.Rounds[0].Number, m.Rounds[1].Number})
		s.Equal(fx.Sec(38.03), m.Rounds[1].Start)
		s.Require().Len(m.Kills, 2)
		s.Equal([]int{1, 2}, []int{m.Kills[0].Round, m.Kills[1].Round})
		s.Equal([]time.Duration{fx.Sec(35)}, m.Restarts)
		s.Contains(m.Warnings[0], "restarted 1 times")
		s.Contains(m.Warnings[0], "1 interrupted rounds and 2 kills")
	})

	s.Run("should record one restart for a countdown and its commencing message", func() {
		m := s.one(s.live().
			RoundStart(1).Restart(5).Restart(5.5).RoundStart(8).
			End(20, ct, domain.RoundEndElimination).Restart(60).Finish(70))

		s.Equal([]time.Duration{fx.Sec(5), fx.Sec(60)}, m.Restarts)
		s.Len(m.Rounds, 1)
	})

	s.Run("should drop the false start a restart countdown leaves behind", func() {
		m := s.one(s.live().
			ResetHUD(0.14).Timer(0.14, 72).
			RoundStart(94.61).Timer(94.65, 74).
			Restart(95).ResetHUD(95).Timer(95, 74).
			RoundStart(96.01).Kill(100, 1, 6, "ak47").
			End(110, ct, domain.RoundEndElimination).Finish(120))

		s.Require().Len(m.Rounds, 1)
		s.Equal(fx.Sec(96.04), m.Rounds[0].Start)
		s.Equal(1, m.Kills[0].Round)
		s.Equal([]time.Duration{fx.Sec(95)}, m.Restarts)
	})
}

func (s *MatchBuilderSuite) TestMatchEnd() {
	s.Run("should cut the round that is still open", func() {
		m := s.one(s.live().RoundStart(1).Kill(10, 1, 6, "ak47").Finish(33))

		s.Equal(domain.RoundEndCut, m.Rounds[0].Reason)
		s.Equal(domain.TeamUnassigned, m.Rounds[0].Winner)
		s.Equal(fx.Sec(33), m.Rounds[0].End)
		s.Equal(fx.Sec(33), m.Duration)
	})

	s.Run("should warn about a truncated demo", func() {
		m := s.one(s.live().RoundStart(1).Truncate(33))

		s.Contains(m.Warnings[0], "truncated")
		s.Equal(domain.RoundEndCut, m.Rounds[0].Reason)
	})

	s.Run("should not cut a round that already ended", func() {
		m := s.one(s.live().RoundStart(1).End(20, ct, domain.RoundEndElimination).Finish(40))

		s.Equal(domain.RoundEndElimination, m.Rounds[0].Reason)
		s.Equal(fx.Sec(40), m.Duration)
	})

	s.Run("should close a match the source forgot to end", func() {
		b, ms := s.build(s.live().RoundStart(1).Kill(10, 1, 6, "ak47"))

		s.Require().Len(ms, 1)
		s.Contains(ms[0].Warnings, "demo ended without closing the match")
		s.Equal(fx.Sec(10), ms[0].Duration)
		s.Empty(b.Warnings())
	})

	s.Run("should carry adapter notes as match warnings", func() {
		m := s.one(s.live().RoundStart(1).Note(5, "something odd").Finish(10))

		s.Equal([]string{"something odd"}, m.Warnings)
	})
}

func (s *MatchBuilderSuite) TestMapChange() {
	s.Run("should build one match per map with its own clock and numbering", func() {
		sc := s.live().
			RoundStart(1).Kill(10, 1, 6, "ak47").End(20, ct, domain.RoundEndElimination).
			Finish(30).
			Match("de_inferno").Ten().Playback().
			RoundStart(2).Kill(8, 1, 7, "awp").End(15, ct, domain.RoundEndElimination).
			Finish(25)
		_, ms := s.build(sc)

		s.Require().Len(ms, 2)
		s.Equal([]string{"de_dust2", "de_inferno"}, []string{ms[0].Map, ms[1].Map})
		s.Equal([]int{0, 1}, []int{ms[0].Index, ms[1].Index})
		s.Equal(fx.Sec(30), ms[0].Duration)
		s.Equal(fx.Sec(25), ms[1].Duration)
		s.Equal(1, ms[1].Rounds[0].Number)
		s.Equal(fx.Sec(8), ms[1].Kills[0].Time)
		s.Equal("a.dem", ms[1].DemoPath)
	})

	s.Run("should skip a map that never played and warn", func() {
		sc := s.live().RoundStart(1).Kill(10, 1, 6, "ak47").Finish(30).
			Match("de_rocinha").Ten().Finish(31)
		b, ms := s.build(sc)

		s.Require().Len(ms, 1)
		s.Equal("de_dust2", ms[0].Map)
		s.Require().Len(b.Warnings(), 1)
		s.Contains(b.Warnings()[0], "de_rocinha")
	})

	s.Run("should close the previous match when a map starts without an end", func() {
		sc := s.live().RoundStart(1).Kill(10, 1, 6, "ak47").
			Match("de_inferno").Ten().Playback().RoundStart(1).Finish(20)
		_, ms := s.build(sc)

		s.Require().Len(ms, 2)
		s.Contains(ms[0].Warnings[0], "next map started")
	})

	s.Run("should not leak teams between maps", func() {
		sc := s.live().RoundStart(1).Finish(30).
			Match("de_inferno").Playback().Kill(5, 1, 6, "ak47").Finish(20)
		_, ms := s.build(sc)

		s.Require().Len(ms, 2)
		s.Equal(domain.TeamUnassigned, ms[1].Kills[0].KillerTeam)
	})

	s.Run("should ignore events outside a match", func() {
		b := NewMatchBuilder("a.dem")
		for _, ev := range fx.NewScript().Kill(1, 1, 2, "ak47").RoundStart(2).Events() {
			b.Apply(ev)
		}

		s.Empty(b.Finish())
	})
}

func (s *MatchBuilderSuite) TestKills() {
	s.Run("should stamp teams from the state at kill time", func() {
		m := s.one(s.live().
			RoundStart(1).
			Kill(10, 1, 6, "ak47").
			Team(11, 6, ct).
			Kill(12, 1, 6, "ak47").
			End(20, ct, domain.RoundEndElimination).Finish(30))

		first, second := m.Kills[0], m.Kills[1]
		s.Equal([]domain.Team{ct, ter}, []domain.Team{first.KillerTeam, first.VictimTeam})
		s.Equal([]domain.Team{ct, ct}, []domain.Team{second.KillerTeam, second.VictimTeam})
		s.True(second.TeamKill())
	})

	s.Run("should keep world kills with an unassigned killer team", func() {
		m := s.one(s.live().
			RoundStart(1).Kill(10, domain.World, 6, "worldspawn").Finish(30))

		k := m.Kills[0]
		s.Equal(domain.World, k.Killer)
		s.Equal(domain.TeamUnassigned, k.KillerTeam)
		s.Equal(ter, k.VictimTeam)
		s.True(k.Suicide())
	})

	s.Run("should keep the weapon, headshot flag and time", func() {
		m := s.one(s.live().RoundStart(1).Headshot(10.5, 1, 6, "deagle").Finish(30))

		k := m.Kills[0]
		s.Equal("deagle", k.Weapon)
		s.True(k.Headshot)
		s.Equal(fx.Sec(10.5), k.Time)
	})
}

func (s *MatchBuilderSuite) TestPlayers() {
	s.Run("should list one entry per slot with the latest name, team and score", func() {
		m := s.one(fx.NewScript().Match("de_dust2").
			Player(1, "old", ct).SteamID(1, "new", "STEAM_0:1:42").
			Player(6, "bob", ter).
			Playback().
			Team(10, 6, ct).Score(11, 6, 7, 3).Score(12, 6, 8, 3).
			RoundStart(1).Finish(30))

		s.Require().Len(m.Players, 2)
		p1, _ := m.Player(1)
		s.Equal("new", p1.Name)
		s.Equal("STEAM_0:1:42", p1.SteamID)
		s.Equal(ct, p1.Team)

		p6, _ := m.Player(6)
		s.Equal(ct, p6.Team)
		s.Equal([]int{8, 3}, []int{p6.Frags, p6.Deaths})
		s.Equal(int32(106), p6.UserID)
	})

	s.Run("should apply a team that arrived before the userinfo", func() {
		m := s.one(fx.NewScript().Match("de_dust2").
			Team(0, 4, ter).SteamID(4, "late", "").Playback().Finish(5))

		p, ok := m.Player(4)
		s.Require().True(ok)
		s.Equal(ter, p.Team)
	})

	s.Run("should not invent players for slots that only got a team or score", func() {
		m := s.one(fx.NewScript().Match("de_dust2").
			Team(0, 9, ct).Score(0, 9, 1, 1).Playback().Finish(5))

		s.Empty(m.Players)
	})

	s.Run("should add a nameless entry for a slot only seen in a kill", func() {
		m := s.one(fx.NewScript().Match("de_dust2").Playback().
			RoundStart(1).Kill(2, 3, 4, "ak47").Finish(5))

		killer, _ := m.Player(3)
		victim, _ := m.Player(4)

		s.Empty(killer.Name)
		s.Equal(domain.Slot(4), victim.Slot)

		_, world := m.Player(domain.World)
		s.False(world)
	})
}
