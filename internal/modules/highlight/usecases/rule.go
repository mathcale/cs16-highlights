package usecases

import (
	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type Candidate struct {
	Kind  domain.Kind
	Kills []md.Kill
	Score float64
	Title string
	Tags  []string
}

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
		WeaponKillRule{
			Weapon: weaponKnife,
			Kind:   domain.KindKnifeKill,
			Score:  35,
			Title:  "Knife kill",
		},
		WeaponKillRule{
			Weapon: weaponGrenade, Kind: domain.KindGrenadeKill, Score: 30, Title: "Grenade kill",
		},
		OpeningKillRule{},
		RoundWinningKillRule{},
	}
}
