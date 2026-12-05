package domain

import "time"

type Team uint8

const (
	TeamUnassigned Team = iota
	TeamTerrorist
	TeamCT
	TeamSpectator
)

func (t Team) String() string {
	switch t {
	case TeamTerrorist:
		return "T"
	case TeamCT:
		return "CT"
	case TeamSpectator:
		return "SPEC"
	default:
		return "UNASSIGNED"
	}
}

func (t Team) Playing() bool { return t == TeamTerrorist || t == TeamCT }

func (t Team) Opponent() Team {
	switch t {
	case TeamTerrorist:
		return TeamCT
	case TeamCT:
		return TeamTerrorist
	default:
		return TeamUnassigned
	}
}

// Slot is the 1-based player entity index used by the engine and by DeathMsg. Slot 0 is the
// world (falling damage, the bomb, triggers).
type Slot uint8

const World Slot = 0

type Player struct {
	Slot    Slot
	UserID  int32
	Name    string
	SteamID string
	Team    Team
	// Frags and Deaths are the last scoreboard values seen for the slot (0 when never sent).
	Frags  int
	Deaths int
}

type RoundEnd uint8

const (
	RoundEndUnknown RoundEnd = iota
	RoundEndElimination
	RoundEndBombExploded
	RoundEndBombDefused
	RoundEndHostagesRescued
	RoundEndTimeExpired
	RoundEndDraw
	RoundEndCut
)

type RosterEntry struct {
	Slot Slot
	Team Team
}

type Round struct {
	Number int
	Start  time.Duration
	End    time.Duration
	Winner Team
	Reason RoundEnd
	// Roster is who played the round: every slot on a playing team at the round start, plus
	// any slot that took part in a kill during the round. A slot that joined a playing team once
	// the round was running spawns dead, so it is not listed until the next round.
	Roster []RosterEntry
}

func (r Round) TeamSize(t Team) int {
	n := 0
	for _, e := range r.Roster {
		if e.Team == t {
			n++
		}
	}
	return n
}

type Kill struct {
	Time       time.Duration
	Round      int
	Killer     Slot
	Victim     Slot
	KillerTeam Team
	VictimTeam Team
	Weapon     string
	Headshot   bool
}

func (k Kill) Suicide() bool { return k.Killer == World || k.Killer == k.Victim }

func (k Kill) TeamKill() bool {
	return !k.Suicide() && k.KillerTeam.Playing() && k.KillerTeam == k.VictimTeam
}

// Match is everything a demo says about the game that highlight rules need. All times are
// demo playback time from the start of the Playback segment, which is what a player seeks to.
type Match struct {
	DemoPath string
	// Index is the position of the match among the matches of the demo (0-based): one demo can
	// hold several maps.
	Index    int
	Map      string
	Duration time.Duration
	// Restarts are the times the game restarted and reset the scoreboard (Game_Commencing,
	// sv_restart). Rounds and kills before a restart are kept, the round that was in progress
	// at the restart is not.
	Restarts []time.Duration
	Recorder Slot
	// RoundBased is false when the server never announced a round end (deathmatch, gun game,
	// some fun maps): the match is then one long cut round and round-scoped highlights are
	// meaningless.
	RoundBased bool
	Players    []Player
	Rounds     []Round
	Kills      []Kill
	Warnings   []string
}

func (m *Match) Player(s Slot) (Player, bool) {
	for _, p := range m.Players {
		if p.Slot == s {
			return p, true
		}
	}
	return Player{}, false
}

// RoundAt returns the round whose [Start, End] contains t, falling back to the last round
// that started before t.
func (m *Match) RoundAt(t time.Duration) (Round, bool) {
	var found Round
	ok := false
	for _, r := range m.Rounds {
		if r.Start > t {
			break
		}
		found, ok = r, true
		if t <= r.End {
			break
		}
	}
	return found, ok
}
