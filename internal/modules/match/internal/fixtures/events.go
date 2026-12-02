// Package fixtures builds event sequences that mimic what a demo says, for the tests of the
// match module.
package fixtures

import (
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
)

const (
	Recorder domain.Slot = 1
	// RoundTime is the clock a round starts with.
	RoundTime = 75
)

// Sec converts seconds to a demo time.
func Sec(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// Script is a fluent builder of event sequences. Every method takes the demo time in seconds.
type Script struct {
	events []port.Event
}

func NewScript() *Script { return &Script{} }

func (s *Script) add(ev port.Event) *Script {
	s.events = append(s.events, ev)
	return s
}

func stamp(sec float64) port.Stamp { return port.Stamp{Time: Sec(sec)} }

// Events returns the sequence built so far.
func (s *Script) Events() []port.Event { return s.events }

// Match opens a match on mapName with Recorder as the recorder, at time 0.
func (s *Script) Match(mapName string) *Script {
	return s.add(port.MatchStarted{Map: mapName, Recorder: Recorder, MaxClients: 32})
}

func (s *Script) Playback() *Script { return s.add(port.PlaybackStarted{}) }

// Player adds a roster entry: userinfo and team, at time 0.
func (s *Script) Player(slot domain.Slot, name string, team domain.Team) *Script {
	s.add(port.PlayerInfo{Slot: slot, UserID: int32(slot) + 100, Name: name})
	return s.add(port.TeamChanged{Slot: slot, Team: team})
}

// Left is the userinfo clear of a disconnecting player.
func (s *Script) Left(sec float64, slot domain.Slot) *Script {
	return s.add(port.PlayerLeft{Stamp: stamp(sec), Slot: slot})
}

// Join is a new player taking a slot at the given time, team unknown until Team is called.
func (s *Script) Join(sec float64, slot domain.Slot, name string) *Script {
	return s.add(port.PlayerInfo{Stamp: stamp(sec), Slot: slot, UserID: int32(slot) + 200, Name: name})
}

func (s *Script) SteamID(slot domain.Slot, name, id string) *Script {
	return s.add(port.PlayerInfo{Slot: slot, UserID: int32(slot) + 100, Name: name, SteamID: id})
}

func (s *Script) Team(sec float64, slot domain.Slot, team domain.Team) *Script {
	return s.add(port.TeamChanged{Stamp: stamp(sec), Slot: slot, Team: team})
}

func (s *Script) Score(sec float64, slot domain.Slot, frags, deaths int) *Script {
	return s.add(port.Score{Stamp: stamp(sec), Slot: slot, Frags: frags, Deaths: deaths})
}

// RoundStart is what a real round start looks like: ResetHUD, a zero clock and the full clock.
func (s *Script) RoundStart(sec float64) *Script {
	s.add(port.ResetHUD{Stamp: stamp(sec)})
	s.add(port.RoundTimer{Stamp: stamp(sec), Seconds: 0})
	return s.add(port.RoundTimer{Stamp: stamp(sec + 0.03), Seconds: RoundTime})
}

func (s *Script) Timer(sec float64, seconds int) *Script {
	return s.add(port.RoundTimer{Stamp: stamp(sec), Seconds: seconds})
}

func (s *Script) ResetHUD(sec float64) *Script { return s.add(port.ResetHUD{Stamp: stamp(sec)}) }

func (s *Script) Kill(sec float64, killer, victim domain.Slot, weapon string) *Script {
	return s.add(port.Kill{Stamp: stamp(sec), Killer: killer, Victim: victim, Weapon: weapon})
}

func (s *Script) Headshot(sec float64, killer, victim domain.Slot, weapon string) *Script {
	return s.add(port.Kill{
		Stamp: stamp(sec), Killer: killer, Victim: victim, Weapon: weapon, Headshot: true,
	})
}

// End is the text announcement of a round end.
func (s *Script) End(sec float64, winner domain.Team, reason domain.RoundEnd) *Script {
	return s.add(port.RoundEnded{
		Stamp: stamp(sec), Winner: winner, Reason: reason, Source: port.RoundEndFromText,
	})
}

// Audio is the radio sentence sent with a round end: it knows the winner, not the reason.
func (s *Script) Audio(sec float64, winner domain.Team) *Script {
	reason := domain.RoundEndElimination
	if winner == domain.TeamUnassigned {
		reason = domain.RoundEndDraw
	}
	return s.add(port.RoundEnded{
		Stamp: stamp(sec), Winner: winner, Reason: reason, Source: port.RoundEndFromAudio,
	})
}

func (s *Script) Restart(sec float64) *Script {
	return s.add(port.RoundEnded{
		Stamp: stamp(sec), Reason: domain.RoundEndUnknown, ResetsScores: true,
	})
}

func (s *Script) Note(sec float64, text string) *Script {
	return s.add(port.Note{Stamp: stamp(sec), Text: text})
}

func (s *Script) Finish(sec float64) *Script { return s.add(port.MatchEnded{Stamp: stamp(sec)}) }

func (s *Script) Truncate(sec float64) *Script {
	return s.add(port.MatchEnded{Stamp: stamp(sec), Truncated: true})
}

// Ten adds a 5v5 roster: slots 1-5 CT (the recorder is slot 1), 6-10 T.
func (s *Script) Ten() *Script {
	for slot := domain.Slot(1); slot <= 10; slot++ {
		team := domain.TeamCT
		if slot > 5 {
			team = domain.TeamTerrorist
		}
		s.Player(slot, "p"+string(rune('a'+slot)), team)
	}
	return s
}
