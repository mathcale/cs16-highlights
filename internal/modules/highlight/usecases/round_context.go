package usecases

import (
	"sort"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

// LastAlive records the moment the analyzed player became the last one alive on their team.
type LastAlive struct {
	At      time.Duration
	Enemies int
}

// RoundContext is everything the rules need about one round, computed once.
type RoundContext struct {
	Round    md.Round
	Start    time.Duration
	End      time.Duration
	Player   md.Slot
	Team     md.Team
	Settings domain.Settings
	// RoundBased is false when the match has no real rounds (deathmatch): round-scoped rules
	// are skipped.
	RoundBased bool
	// Limit is the latest time a clip of this round may end: the next round start, or the end
	// of the demo (0 when unknown).
	Limit time.Duration
	// Kills are all kills of the round in time order.
	Kills []md.Kill
	// PlayerKills are the player's kills of enemies: no suicides, team kills or world kills.
	PlayerKills []md.Kill
	// EnemyStart is the number of enemies on the roster when the round began (0 if unknown).
	EnemyStart int
	// LastAlive is nil unless the player became the last one alive on a team of two or more.
	LastAlive *LastAlive
}

func (rc *RoundContext) PlayerWon() bool {
	return rc.Team.Playing() && rc.Round.Winner == rc.Team
}

// BuildRoundContexts splits the match into per-round contexts for one player.
func BuildRoundContexts(m *md.Match, player md.Slot, s domain.Settings) []*RoundContext {
	byRound := groupKills(m)
	out := make([]*RoundContext, 0, len(m.Rounds))

	for i, r := range m.Rounds {
		kills := byRound[r.Number]
		sort.SliceStable(kills, func(a, b int) bool { return kills[a].Time < kills[b].Time })

		rc := &RoundContext{
			Round: r, Player: player, Settings: s, Kills: kills,
			Start: r.Start, End: roundEnd(m, i, kills), RoundBased: m.RoundBased,
			Limit: roundLimit(m, i),
		}
		rc.analyze(m, r)
		out = append(out, rc)
	}
	return out
}

func groupKills(m *md.Match) map[int][]md.Kill {
	known := make(map[int]bool, len(m.Rounds))
	for _, r := range m.Rounds {
		known[r.Number] = true
	}

	out := make(map[int][]md.Kill, len(m.Rounds))
	for _, k := range m.Kills {
		n := k.Round
		if !known[n] {
			r, ok := m.RoundAt(k.Time)
			if !ok {
				continue
			}
			n = r.Number
		}
		out[n] = append(out[n], k)
	}
	return out
}

// roundEnd resolves a round without a usable end to the next round start, the demo end, or
// the last kill, in that order.
func roundEnd(m *md.Match, idx int, kills []md.Kill) time.Duration {
	r := m.Rounds[idx]
	if r.End > r.Start {
		return r.End
	}
	if idx+1 < len(m.Rounds) && m.Rounds[idx+1].Start > r.Start {
		return m.Rounds[idx+1].Start
	}
	if m.Duration > r.Start {
		return m.Duration
	}
	if len(kills) > 0 {
		return kills[len(kills)-1].Time
	}
	return r.Start
}

type roster struct {
	team  map[md.Slot]md.Team
	alive map[md.Team]int
	dead  map[md.Slot]bool
}

// roundLimit is the start of the next round or, for the last one, the demo duration.
func roundLimit(m *md.Match, idx int) time.Duration {
	r := m.Rounds[idx]
	if idx+1 < len(m.Rounds) && m.Rounds[idx+1].Start > r.Start {
		return m.Rounds[idx+1].Start
	}
	if m.Duration > r.Start {
		return m.Duration
	}
	return 0
}

// newRoster uses the round's roster when the match builder recorded one. Otherwise it falls
// back to the final team of every player ever seen, patched with the round's kill participants.
func newRoster(m *md.Match, round md.Round, kills []md.Kill) *roster {
	r := &roster{
		team: map[md.Slot]md.Team{}, alive: map[md.Team]int{}, dead: map[md.Slot]bool{},
	}
	if len(round.Roster) > 0 {
		for _, e := range round.Roster {
			if e.Team.Playing() {
				r.team[e.Slot] = e.Team
			}
		}
	} else {
		for _, p := range m.Players {
			if p.Team.Playing() {
				r.team[p.Slot] = p.Team
			}
		}
		// Teams seen in the round's own kills win over the final team of the player list.
		for _, k := range kills {
			if k.Killer != md.World && k.KillerTeam.Playing() {
				r.team[k.Killer] = k.KillerTeam
			}
			if k.VictimTeam.Playing() {
				r.team[k.Victim] = k.VictimTeam
			}
		}
	}
	for _, t := range r.team {
		r.alive[t]++
	}
	return r
}

func (r *roster) teamKill(k md.Kill) bool {
	if k.Suicide() {
		return false
	}
	kt, vt := r.team[k.Killer], r.team[k.Victim]
	return kt.Playing() && kt == vt
}

func (rc *RoundContext) analyze(m *md.Match, round md.Round) {
	ro := newRoster(m, round, rc.Kills)
	rc.Team = ro.team[rc.Player]
	rc.EnemyStart = ro.alive[rc.Team.Opponent()]

	for _, k := range rc.Kills {
		if k.Killer == rc.Player && !k.Suicide() && !ro.teamKill(k) {
			rc.PlayerKills = append(rc.PlayerKills, k)
		}
		rc.applyDeath(ro, k)
	}
	rc.capEnemiesToDeaths(ro, round)
}

// capEnemiesToDeaths corrects the enemy count of a clutch in a round the player's team won by
// elimination. The roster lists who was alive at the round start, but an enemy can leave the
// fight without a death: moving to spectators or disconnecting emits no kill, and a player
// parked on the class menu may be listed without ever spawning. In an elimination every enemy
// that was alive dies, so no more enemies can have been alive than died after the moment the
// player was left alone. A match that missed a death only makes the clutch smaller, never
// bigger.
func (rc *RoundContext) capEnemiesToDeaths(ro *roster, round md.Round) {
	if rc.LastAlive == nil || round.Reason != md.RoundEndElimination || !rc.PlayerWon() {
		return
	}
	died := map[md.Slot]bool{}
	for _, k := range rc.Kills {
		if k.Time >= rc.LastAlive.At && ro.team[k.Victim] == rc.Team.Opponent() {
			died[k.Victim] = true
		}
	}
	rc.LastAlive.Enemies = min(rc.LastAlive.Enemies, len(died))
}

func (rc *RoundContext) applyDeath(ro *roster, k md.Kill) {
	if ro.dead[k.Victim] {
		return
	}
	ro.dead[k.Victim] = true
	vt := ro.team[k.Victim]
	if !vt.Playing() {
		return
	}
	ro.alive[vt]--

	if rc.LastAlive != nil || !rc.Team.Playing() || vt != rc.Team || ro.dead[rc.Player] {
		return
	}
	enemies := ro.alive[rc.Team.Opponent()]
	if ro.alive[rc.Team] == 1 && enemies > 0 {
		rc.LastAlive = &LastAlive{At: k.Time, Enemies: enemies}
	}
}
