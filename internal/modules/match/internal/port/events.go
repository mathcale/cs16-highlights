// Package port holds the private ports of the match module. Events are neutral: they use the
// match domain vocabulary and carry no protocol detail.
package port

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type Event interface {
	At() time.Duration
}

type Stamp struct{ Time time.Duration }

func (s Stamp) At() time.Duration { return s.Time }

type MatchStarted struct {
	Stamp
	Map        string
	Recorder   domain.Slot
	MaxClients int
}

type PlaybackStarted struct{ Stamp }

type PlayerInfo struct {
	Stamp
	Slot    domain.Slot
	UserID  int32
	Name    string
	SteamID string
}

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

type Note struct {
	Stamp
	Text string
}

type MatchEnded struct {
	Stamp
	Truncated bool
}

type EventSource interface {
	Stream(ctx context.Context, path string, yield func(Event) error) error
}
