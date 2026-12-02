package usecases

import (
	"fmt"
	"strings"

	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

const (
	weaponKnife   = "knife"
	weaponGrenade = "grenade"
	weaponAWP     = "awp"
)

var weaponNames = map[string]string{
	"ak47": "AK-47", "m4a1": "M4A1", "awp": "AWP", "deagle": "Desert Eagle", "usp": "USP",
	"glock18": "Glock-18", "p228": "P228", "elite": "Dual Elites", "fiveseven": "Five-SeveN",
	"galil": "Galil", "famas": "FAMAS", "scout": "Scout", "sg552": "SG 552", "aug": "AUG",
	"sg550": "SG 550", "g3sg1": "G3SG1", "mp5navy": "MP5", "m3": "M3", "xm1014": "XM1014",
	"p90": "P90", "mac10": "MAC-10", "tmp": "TMP", "ump45": "UMP45", "m249": "M249",
	"knife": "Knife", "grenade": "HE Grenade",
}

func normalizeWeapon(w string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(w)), "weapon_")
}

func weaponDisplay(w string) string {
	n := normalizeWeapon(w)
	if d, ok := weaponNames[n]; ok {
		return d
	}
	return strings.ToUpper(n)
}

// killsTitle is "4K with AK-47" when every kill used the same weapon, else "4K".
func killsTitle(kills []md.Kill) string {
	title := fmt.Sprintf("%dK", len(kills))
	w := normalizeWeapon(kills[0].Weapon)
	if w == "" {
		return title
	}
	for _, k := range kills[1:] {
		if normalizeWeapon(k.Weapon) != w {
			return title
		}
	}
	return title + " with " + weaponDisplay(w)
}

func weaponTags(kills []md.Kill) []string {
	var tags []string
	for _, k := range kills {
		if w := normalizeWeapon(k.Weapon); w != "" {
			tags = append(tags, w)
		}
	}
	return tags
}
