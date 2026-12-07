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

func (k Kind) IsRoundScoped() bool {
	switch k {
	case KindAce, KindClutch, KindOpeningKill, KindRoundWinningKill:
		return true
	default:
		return false
	}
}

func (k Kind) IsMultiKill() bool {
	switch k {
	case KindAce, KindPentaKill, KindQuadKill, KindTripleKill, KindDoubleKill:
		return true
	default:
		return false
	}
}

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
