package domain

import (
	"time"

	matchdomain "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type Kind string

const (
	KindAce              Kind = "ace"
	KindPentaKill        Kind = "penta_kill"
	KindQuadKill         Kind = "quad_kill"
	KindTripleKill       Kind = "triple_kill"
	KindDoubleKill       Kind = "double_kill"
	KindClutch           Kind = "clutch"
	KindHeadshotStreak   Kind = "headshot_streak"
	KindKnifeKill        Kind = "knife_kill"
	KindGrenadeKill      Kind = "grenade_kill"
	KindAWPMulti         Kind = "awp_multi"
	KindOpeningKill      Kind = "opening_kill"
	KindRoundWinningKill Kind = "round_winning_kill"
)

// IsRoundScoped reports whether the kind needs a round to make sense (a count of kills against
// the roster, a clutch, the first or last kill of a round).
func (k Kind) IsRoundScoped() bool {
	switch k {
	case KindAce, KindClutch, KindOpeningKill, KindRoundWinningKill:
		return true
	default:
		return false
	}
}

// IsMultiKill reports whether the kind describes a count of kills in one round. A multi-kill
// candidate whose kills are all part of a better multi-kill candidate is redundant.
func (k Kind) IsMultiKill() bool {
	switch k {
	case KindAce, KindPentaKill, KindQuadKill, KindTripleKill, KindDoubleKill:
		return true
	default:
		return false
	}
}

// Highlight is one clip of a player. Start and End are demo time, already padded and clamped
// to the round and to the demo.
type Highlight struct {
	ID     string
	Player matchdomain.Slot
	Round  int
	Kind   Kind
	Kinds  []Kind
	Kills  []matchdomain.Kill
	Start  time.Duration
	End    time.Duration
	Score  float64
	Title  string
	Tags   []string
}

func (h Highlight) Duration() time.Duration { return h.End - h.Start }
