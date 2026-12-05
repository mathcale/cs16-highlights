package usecases

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type clip struct {
	Candidate
	kinds      []domain.Kind
	start, end time.Duration
	// base is the score of the best candidate in the clip, before any merge bonus.
	base float64
}

// capped reports whether MaxClip applies to a kind. In a round-based match an ace, a 5K or a
// clutch may legitimately stretch over the whole round, so only the windowed kinds are capped.
func capped(rc *RoundContext, kind domain.Kind) bool {
	if !rc.RoundBased {
		return true
	}
	switch kind {
	case domain.KindAce, domain.KindPentaKill, domain.KindClutch:
		return false
	default:
		return true
	}
}

// pad turns a candidate into a clip: first kill minus pre-roll to last kill plus post-roll.
// The start is clamped to the round start. The end is clamped to the next round start (or the
// demo end), not to the round end: the round-ending kill arrives a few milliseconds after the
// round end and must keep its post-roll. A capped clip is trimmed to MaxClip, pre-roll first.
func pad(c Candidate, rc *RoundContext, duration time.Duration) clip {
	first, last := c.Kills[0].Time, c.Kills[len(c.Kills)-1].Time
	start := max(first-rc.Settings.PreRoll, rc.Start, 0)
	end := last + rc.Settings.PostRoll
	limit := rc.Limit
	if duration > 0 && (limit == 0 || duration < limit) {
		limit = duration
	}
	if limit > 0 {
		end = min(end, max(limit, last))
	}
	start = min(start, end)
	if excess := end - start - rc.Settings.MaxClip; capped(rc, c.Kind) && excess > 0 {
		cut := min(excess, max(first-start, 0))
		start += cut
		end -= min(excess-cut, max(end-last, 0))
	}
	return clip{
		Candidate: c, kinds: []domain.Kind{c.Kind}, start: start, end: max(end, start),
		base: c.Score,
	}
}

// dropDominated removes multi-kill candidates whose kills all belong to a better multi-kill
// candidate (a 4K inside an ace), so combined kinds are not inflated.
func dropDominated(cs []Candidate) []Candidate {
	out := make([]Candidate, 0, len(cs))
	for i, c := range cs {
		dominated := false
		if c.Kind.IsMultiKill() {
			for j, o := range cs {
				if i != j && o.Kind.IsMultiKill() && o.Score > c.Score && containsKills(o, c) {
					dominated = true
					break
				}
			}
		}
		if !dominated {
			out = append(out, c)
		}
	}
	return out
}

func containsKills(outer, inner Candidate) bool {
	for _, k := range inner.Kills {
		if !slices.Contains(outer.Kills, k) {
			return false
		}
	}
	return true
}

// mergeClips merges clips of one round that overlap or are at most gap apart. The result
// scores the best clip plus bonus per extra distinct kind. A merge never grows past maxClip
// (0 means no limit).
func mergeClips(clips []clip, gap time.Duration, bonus float64, maxClip time.Duration) []clip {
	sort.SliceStable(clips, func(i, j int) bool { return clips[i].start < clips[j].start })

	var out []clip
	var group []clip
	flush := func() {
		if len(group) > 0 {
			out = append(out, combine(group, bonus))
			group = nil
		}
	}
	var groupEnd time.Duration
	for _, c := range clips {
		if len(group) > 0 && (c.start > groupEnd+gap ||
			maxClip > 0 && max(groupEnd, c.end)-group[0].start > maxClip) {
			flush()
		}
		if len(group) == 0 || c.end > groupEnd {
			groupEnd = c.end
		}
		group = append(group, c)
	}
	flush()
	return out
}

func combine(group []clip, bonus float64) clip {
	best := group[0]
	for _, c := range group[1:] {
		if c.Score > best.Score {
			best = c
		}
	}
	res := clip{Candidate: Candidate{Kind: best.Kind, Title: best.Title}, start: group[0].start}

	top := map[domain.Kind]float64{}
	for _, c := range group {
		if s, ok := top[c.Kind]; !ok || c.Score > s {
			top[c.Kind] = c.Score
		}
	}
	for _, c := range group {
		res.end = max(res.end, c.end)
		res.start = min(res.start, c.start)
		res.Kills = unionKills(res.Kills, c.Kills)
		res.Tags = append(res.Tags, c.Tags...)
		if !slices.Contains(res.kinds, c.Kind) {
			res.kinds = append(res.kinds, c.Kind)
		}
	}
	slices.SortStableFunc(res.kinds, func(a, b domain.Kind) int { return cmp.Compare(top[b], top[a]) })
	res.base = best.Score
	res.Score = best.Score + bonus*float64(len(res.kinds)-1)
	res.Tags = uniqueSorted(res.Tags)
	return res
}

func unionKills(a, b []md.Kill) []md.Kill {
	for _, k := range b {
		if !slices.Contains(a, k) {
			a = append(a, k)
		}
	}
	slices.SortStableFunc(a, func(x, y md.Kill) int { return cmp.Compare(x.Time, y.Time) })
	return a
}

func uniqueSorted(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

func highlightID(player md.Slot, round int, first time.Duration, kind domain.Kind) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%d|%s", player, round, first, kind)))
	return hex.EncodeToString(sum[:8])
}
