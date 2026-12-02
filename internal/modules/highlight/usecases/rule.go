package usecases

import (
	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

// Candidate is a clip proposed by one rule, before padding, merging and filtering.
type Candidate struct {
	Kind  domain.Kind
	Kills []md.Kill
	Score float64
	Title string
	Tags  []string
}

// Rule proposes candidates for one round. Rules are independent: adding one means writing a
// type and appending it to DefaultRules.
type Rule interface {
	Evaluate(rc *RoundContext) []Candidate
}

func DefaultRules() []Rule {
	return []Rule{
		AceRule{},
		MultiKillRule{},
		ClutchRule{},
		HeadshotStreakRule{},
		AWPMultiRule{},
		WeaponKillRule{Weapon: weaponKnife, Kind: domain.KindKnifeKill, Score: 35, Title: "Knife kill"},
		WeaponKillRule{
			Weapon: weaponGrenade, Kind: domain.KindGrenadeKill, Score: 30, Title: "Grenade kill",
		},
		OpeningKillRule{},
		RoundWinningKillRule{},
	}
}
