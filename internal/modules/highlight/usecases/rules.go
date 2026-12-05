package usecases

import (
	"fmt"
	"slices"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

// AceRule: every enemy killed by the player in one round, judged against the round roster.
// With an enemy team of 3 to 5 players that is one kill per enemy (score 100). With more than
// 5 enemies (a 10v10 pool server) five distinct victims are a "5K" instead (score 85). Teams
// of 1 or 2 never produce an ace. When the round has no roster the enemy team is assumed to be
// 5. Skipped in matches without rounds.
type AceRule struct{}

func (AceRule) Evaluate(rc *RoundContext) []Candidate {
	if !rc.RoundBased {
		return nil
	}
	victims := uniqueVictims(rc.PlayerKills)
	if len(victims) < aceNeed(rc) {
		return nil
	}
	if rc.EnemyStart > 5 {
		kills := victims[:5]
		return []Candidate{{
			Kind: domain.KindPentaKill, Kills: kills, Score: 85, Title: "5K",
			Tags: weaponTags(kills),
		}}
	}
	return []Candidate{{
		Kind: domain.KindAce, Kills: victims, Score: 100, Title: "Ace", Tags: weaponTags(victims),
	}}
}

func aceNeed(rc *RoundContext) int {
	if rc.EnemyStart >= 3 && rc.EnemyStart <= 5 {
		return rc.EnemyStart
	}
	return 5
}

func uniqueVictims(kills []md.Kill) []md.Kill {
	seen := map[md.Slot]bool{}
	out := make([]md.Kill, 0, len(kills))
	for _, k := range kills {
		if !seen[k.Victim] {
			seen[k.Victim] = true
			out = append(out, k)
		}
	}
	return out
}

// chains splits kills (time ordered) into runs where consecutive kills are at most window
// apart.
func chains(kills []md.Kill, window time.Duration) [][]md.Kill {
	var out [][]md.Kill
	for i, k := range kills {
		if i > 0 && k.Time-kills[i-1].Time <= window {
			out[len(out)-1] = append(out[len(out)-1], k)
			continue
		}
		out = append(out, []md.Kill{k})
	}
	return out
}

var multiKillKinds = map[int]struct {
	kind  domain.Kind
	score float64
}{
	2: {domain.KindDoubleKill, 20},
	3: {domain.KindTripleKill, 45},
	4: {domain.KindQuadKill, 70},
	5: {domain.KindPentaKill, 85},
}

// MultiKillRule: 2, 3 or 4 player kills. A double needs its two kills within
// Settings.MultiKillWindow; a chain of three or more may pause up to
// Settings.MultiKillLongWindow between kills, because a 4K in one round is a highlight even when
// the kills are 5 to 10 seconds apart. Without rounds nothing bounds a chain, so only the
// double window applies. Scores 20, 45 and 70. A chain of five or more that AceRule already
// covers is left to it. In a round-based match any other long chain yields its first four
// kills as a 4K, so the 4K inside it is not lost. In a match without rounds there is no
// AceRule and a chain of 5 or more is a "5K" (score 85).
type MultiKillRule struct{}

func (MultiKillRule) Evaluate(rc *RoundContext) []Candidate {
	var out []Candidate
	for _, c := range chains(rc.PlayerKills, rc.Settings.MultiKillWindow) {
		if cand, ok := multiKill(rc, c); ok {
			out = append(out, cand)
		}
	}
	if !rc.RoundBased {
		return out
	}
	for _, c := range chains(rc.PlayerKills, rc.Settings.MultiKillLongWindow) {
		if len(c) < 3 {
			continue
		}
		if cand, ok := multiKill(rc, c); ok && !slices.ContainsFunc(out, func(o Candidate) bool {
			return slices.Equal(o.Kills, cand.Kills)
		}) {
			out = append(out, cand)
		}
	}
	return out
}

func multiKill(rc *RoundContext, c []md.Kill) (Candidate, bool) {
	if len(c) >= 5 {
		if !rc.RoundBased {
			c = c[:5]
		} else if len(uniqueVictims(c)) >= aceNeed(rc) {
			return Candidate{}, false
		} else {
			c = c[:4]
		}
	}
	mk, ok := multiKillKinds[len(c)]
	if !ok {
		return Candidate{}, false
	}
	return Candidate{
		Kind: mk.kind, Kills: c, Score: mk.score, Title: killsTitle(c), Tags: weaponTags(c),
	}, true
}

// ClutchRule: the player became the last one alive on their team against at least
// Settings.ClutchMinEnemies (2) living enemies, their team won the round, and they got at
// least one kill from that moment on. 1v1 is not a highlight. Score 60 for 1v2, plus 15 per
// extra enemy. A clutch won without kills (a defuse, a timeout) has no kill to clip, so it
// is skipped.
type ClutchRule struct{}

func (ClutchRule) Evaluate(rc *RoundContext) []Candidate {
	la := rc.LastAlive
	if !rc.RoundBased || la == nil || la.Enemies < rc.Settings.ClutchMinEnemies || !rc.PlayerWon() {
		return nil
	}
	var kills []md.Kill
	for _, k := range rc.PlayerKills {
		if k.Time >= la.At {
			kills = append(kills, k)
		}
	}
	if len(kills) == 0 {
		return nil
	}
	return []Candidate{{
		Kind: domain.KindClutch, Kills: kills,
		Score: 60 + 15*float64(la.Enemies-2),
		Title: fmt.Sprintf("1v%d clutch", la.Enemies),
		Tags:  append([]string{fmt.Sprintf("1v%d", la.Enemies)}, weaponTags(kills)...),
	}}
}

// HeadshotStreakRule: a run of at least Settings.HeadshotStreakMin (3) consecutive player
// kills that were all headshots. Score 30, plus 5 per extra headshot. In a match without
// rounds a streak also ends when two headshots are more than Settings.HeadshotStreakGap apart
// and is split before it would exceed Settings.MaxClip.
type HeadshotStreakRule struct{}

func (HeadshotStreakRule) Evaluate(rc *RoundContext) []Candidate {
	var out []Candidate
	var run []md.Kill

	flush := func() {
		if len(run) >= rc.Settings.HeadshotStreakMin {
			out = append(out, Candidate{
				Kind: domain.KindHeadshotStreak, Kills: run,
				Score: 30 + 5*float64(len(run)-3),
				Title: fmt.Sprintf("%d headshots in a row", len(run)),
				Tags:  append([]string{"headshot"}, weaponTags(run)...),
			})
		}
		run = nil
	}
	for _, k := range rc.PlayerKills {
		if !k.Headshot {
			flush()
			continue
		}
		if len(run) > 0 && !rc.RoundBased &&
			(k.Time-run[len(run)-1].Time > rc.Settings.HeadshotStreakGap ||
				k.Time-run[0].Time > rc.Settings.MaxClip) {
			flush()
		}
		run = append(run, k)
	}
	flush()
	return out
}

// AWPMultiRule: two or more AWP kills, each within Settings.AWPKillWindow of the previous
// AWP kill. Score 35, plus 10 per extra kill.
type AWPMultiRule struct{}

func (AWPMultiRule) Evaluate(rc *RoundContext) []Candidate {
	var awp []md.Kill
	for _, k := range rc.PlayerKills {
		if normalizeWeapon(k.Weapon) == weaponAWP {
			awp = append(awp, k)
		}
	}
	var out []Candidate
	for _, c := range chains(awp, rc.Settings.AWPKillWindow) {
		if len(c) < 2 {
			continue
		}
		out = append(out, Candidate{
			Kind: domain.KindAWPMulti, Kills: c, Score: 35 + 10*float64(len(c)-2),
			Title: fmt.Sprintf("AWP %dK", len(c)), Tags: []string{weaponAWP},
		})
	}
	return out
}

// WeaponKillRule: every player kill made with Weapon becomes one candidate. It serves the
// knife (score 35) and the HE grenade (score 30).
type WeaponKillRule struct {
	Weapon string
	Kind   domain.Kind
	Score  float64
	Title  string
}

func (r WeaponKillRule) Evaluate(rc *RoundContext) []Candidate {
	var out []Candidate
	for _, k := range rc.PlayerKills {
		if normalizeWeapon(k.Weapon) != r.Weapon {
			continue
		}
		out = append(out, Candidate{
			Kind: r.Kind, Kills: []md.Kill{k}, Score: r.Score, Title: r.Title,
			Tags: []string{r.Weapon},
		})
	}
	return out
}

// OpeningKillRule: the first kill of the round, if the player made it. Score 8, below the
// default MinScore, so it only survives when merged with another highlight. Skipped in
// matches without rounds.
type OpeningKillRule struct{}

func (OpeningKillRule) Evaluate(rc *RoundContext) []Candidate {
	if !rc.RoundBased || len(rc.Kills) == 0 || len(rc.PlayerKills) == 0 {
		return nil
	}
	first, mine := rc.Kills[0], rc.PlayerKills[0]
	if first != mine {
		return nil
	}
	return []Candidate{{
		Kind: domain.KindOpeningKill, Kills: []md.Kill{mine}, Score: 8,
		Title: "Opening kill", Tags: []string{"opening"},
	}}
}

// RoundWinningKillRule: the last kill of the round, made by the player, whose team won.
// Score 9, below the
// default MinScore, so it only survives when merged with another highlight. Skipped in
// matches without rounds.
type RoundWinningKillRule struct{}

func (RoundWinningKillRule) Evaluate(rc *RoundContext) []Candidate {
	if !rc.RoundBased || len(rc.Kills) == 0 || len(rc.PlayerKills) == 0 || !rc.PlayerWon() {
		return nil
	}
	last, mine := rc.Kills[len(rc.Kills)-1], rc.PlayerKills[len(rc.PlayerKills)-1]
	if last != mine {
		return nil
	}
	return []Candidate{{
		Kind: domain.KindRoundWinningKill, Kills: []md.Kill{mine}, Score: 9,
		Title: "Round winning kill", Tags: []string{"round_winner"},
	}}
}
