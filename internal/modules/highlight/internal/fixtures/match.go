// Package fixtures builds realistic matches for highlight tests.
package fixtures

import (
	"fmt"
	"time"

	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

const (
	RecorderSlot md.Slot = 1
	RoundLength          = 100 * time.Second
	RoundStride          = 120 * time.Second
)

// KillSpec is a kill at an offset (seconds) from the round start.
type KillSpec struct {
	At     float64
	Killer md.Slot
	Victim md.Slot
	Weapon string
	HS     bool
}

func K(at float64, killer, victim md.Slot, weapon string) KillSpec {
	return KillSpec{At: at, Killer: killer, Victim: victim, Weapon: weapon}
}

func (k KillSpec) Headshot() KillSpec {
	k.HS = true
	return k
}

type MatchBuilder struct {
	m     *md.Match
	teams map[md.Slot]md.Team
}

// NewMatch returns a 5v5 match: slots 1-5 are CT (slot 1 is the recorder), 6-10 are T.
func NewMatch() *MatchBuilder {
	b := &MatchBuilder{
		m:     &md.Match{Map: "de_dust2", Recorder: RecorderSlot, RoundBased: true},
		teams: map[md.Slot]md.Team{},
	}
	for s := md.Slot(1); s <= 5; s++ {
		b.AddPlayer(s, md.TeamCT)
	}
	for s := md.Slot(6); s <= 10; s++ {
		b.AddPlayer(s, md.TeamTerrorist)
	}
	return b
}

// Empty returns a builder with no players, for small team sizes.
func Empty() *MatchBuilder {
	return &MatchBuilder{
		m:     &md.Match{Map: "de_dust2", Recorder: RecorderSlot, RoundBased: true},
		teams: map[md.Slot]md.Team{},
	}
}

func (b *MatchBuilder) AddPlayer(s md.Slot, t md.Team) *MatchBuilder {
	b.teams[s] = t
	b.m.Players = append(b.m.Players, md.Player{
		Slot: s, UserID: int32(s), Name: fmt.Sprintf("p%d", s), Team: t,
	})
	return b
}

func (b *MatchBuilder) ClearPlayers() *MatchBuilder {
	b.m.Players = nil
	return b
}

// NonRoundBased marks the match as one without round ends (deathmatch).
func (b *MatchBuilder) NonRoundBased() *MatchBuilder {
	b.m.RoundBased = false
	return b
}

// Roster sets who played round n.
func (b *MatchBuilder) Roster(n int, entries ...md.RosterEntry) *MatchBuilder {
	for i := range b.m.Rounds {
		if b.m.Rounds[i].Number == n {
			b.m.Rounds[i].Roster = entries
		}
	}
	return b
}

// AutoRoster gives every round the current players, on their current teams, as its roster.
func (b *MatchBuilder) AutoRoster() *MatchBuilder {
	var entries []md.RosterEntry
	for _, p := range b.m.Players {
		entries = append(entries, md.RosterEntry{Slot: p.Slot, Team: p.Team})
	}
	for i := range b.m.Rounds {
		b.m.Rounds[i].Roster = append([]md.RosterEntry(nil), entries...)
	}
	return b
}

// RoundEndAt sets the end of round n to offset seconds from its start.
func (b *MatchBuilder) RoundEndAt(n int, offset float64) *MatchBuilder {
	for i := range b.m.Rounds {
		if b.m.Rounds[i].Number == n {
			b.m.Rounds[i].End = at(n, offset)
		}
	}
	return b
}

func RoundStart(n int) time.Duration { return time.Duration(n-1) * RoundStride }

func at(n int, offset float64) time.Duration {
	return RoundStart(n) + time.Duration(offset*float64(time.Second))
}

// Round appends round n (1-based, in order) won by winner, with the given kills.
func (b *MatchBuilder) Round(
	n int, winner md.Team, reason md.RoundEnd, kills ...KillSpec,
) *MatchBuilder {
	b.m.Rounds = append(b.m.Rounds, md.Round{
		Number: n, Start: RoundStart(n), End: RoundStart(n) + RoundLength,
		Winner: winner, Reason: reason,
	})
	for _, k := range kills {
		b.m.Kills = append(b.m.Kills, md.Kill{
			Time: at(n, k.At), Round: n, Killer: k.Killer, Victim: k.Victim,
			KillerTeam: b.teams[k.Killer], VictimTeam: b.teams[k.Victim],
			Weapon: k.Weapon, Headshot: k.HS,
		})
	}
	b.m.Duration = RoundStart(n) + RoundStride
	return b
}

// Match returns the match under construction, for tests that tweak it.
func (b *MatchBuilder) Match() *md.Match { return b.m }

func (b *MatchBuilder) Build() *md.Match { return b.m }

// Synthetic builds a long 5v5 match where the recorder gets a few kills per round.
func Synthetic(rounds int) *md.Match {
	b := NewMatch()
	for n := 1; n <= rounds; n++ {
		b.Round(n, md.TeamCT, md.RoundEndElimination,
			K(10, 1, 6, "ak47"), K(12, 1, 7, "ak47").Headshot(),
			K(15, 2, 8, "m4a1"), K(30, 1, 9, "awp"), K(31, 3, 10, "m4a1"))
	}
	return b.Build()
}
