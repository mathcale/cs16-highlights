// Package port holds the private ports of the match module. Events are neutral: they use the
// match domain vocabulary and carry no protocol detail.
package port

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

// Event is one thing that happened in a demo. At is the demo time relative to the start of
// the playback of the match the event belongs to (0 for events sent while the map loads).
type Event interface {
	At() time.Duration
}

// Stamp is embedded by every event to carry its demo time.
type Stamp struct{ Time time.Duration }

func (s Stamp) At() time.Duration { return s.Time }

// MatchStarted opens a new match: the server announced a map. Events up to PlaybackStarted
// describe the state the match is in when playback begins.
type MatchStarted struct {
	Stamp
	Map        string
	Recorder   domain.Slot
	MaxClients int
}

// PlaybackStarted says the demo starts playing the match. Events before it only update the
// roster, teams and scores.
type PlaybackStarted struct{ Stamp }

type PlayerInfo struct {
	Stamp
	Slot    domain.Slot
	UserID  int32
	Name    string
	SteamID string
}

// PlayerLeft says the slot no longer holds a connected player (its userinfo was cleared).
type PlayerLeft struct {
	Stamp
	Slot domain.Slot
}

type TeamChanged struct {
	Stamp
	Slot domain.Slot
	Team domain.Team
}

type Kill struct {
	Stamp
	Killer   domain.Slot
	Victim   domain.Slot
	Headshot bool
	Weapon   string
}

// RoundTimer is the round clock sent at a round start and to players that join mid round.
type RoundTimer struct {
	Stamp
	Seconds int
}

// RoundEndSource says which announcement produced a RoundEnded. The text announcement knows
// why the round ended, the audio one only who won.
type RoundEndSource uint8

const (
	RoundEndFromText RoundEndSource = iota
	RoundEndFromAudio
)

// RoundEnded is the round-end announcement. ResetsScores is true for a game restart, which
// throws the round in progress away instead of ending it.
type RoundEnded struct {
	Stamp
	Winner       domain.Team
	Reason       domain.RoundEnd
	ResetsScores bool
	Source       RoundEndSource
}

// ResetHUD is sent to the recorder at every respawn, which includes every round start.
type ResetHUD struct{ Stamp }

type Score struct {
	Stamp
	Slot   domain.Slot
	Frags  int
	Deaths int
}

// Note carries something the source noticed that the user should know about.
type Note struct {
	Stamp
	Text string
}

// MatchEnded closes the current match. Truncated is true when the demo was cut short.
type MatchEnded struct {
	Stamp
	Truncated bool
}

// EventSource streams the events of one demo in order. yield may return an error to stop the
// stream; Stream then returns it. Errors for a missing, foreign or unsupported demo wrap the
// match domain sentinels.
type EventSource interface {
	Stream(ctx context.Context, path string, yield func(Event) error) error
}
