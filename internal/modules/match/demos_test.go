//go:build demos

package match

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/adapter/goldsrc"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

func demoDir(tb testing.TB) string {
	tb.Helper()
	dir := os.Getenv("CS16_DEMO_DIR")
	if dir == "" {
		tb.Skip("CS16_DEMO_DIR is not set")
	}
	return dir
}

// scoreTap records the recorder's scoreboard per match while events flow to the use case.
type scoreTap struct {
	inner   port.EventSource
	matches []tapMatch
}

type tapMatch struct {
	recorder    domain.Slot
	first, last int
	haveFirst   bool
	playing     bool
	// steps counts scoreboard changes of exactly +1 for the recorder while playing: the
	// signature of one kill, unlike bomb points (+3) or a score reset.
	steps int
}

func (t *scoreTap) Stream(ctx context.Context, path string, yield func(port.Event) error) error {
	t.matches = nil
	return t.inner.Stream(ctx, path, func(ev port.Event) error {
		t.observe(ev)
		return yield(ev)
	})
}

func (t *scoreTap) observe(ev port.Event) {
	switch e := ev.(type) {
	case port.MatchStarted:
		t.matches = append(t.matches, tapMatch{recorder: e.Recorder})
	case port.PlaybackStarted:
		t.matches[len(t.matches)-1].playing = true
	case port.Score:
		m := &t.matches[len(t.matches)-1]
		if e.Slot != m.recorder {
			return
		}
		if !m.haveFirst {
			m.first, m.haveFirst = e.Frags, true
		} else if m.playing && e.Frags == m.last+1 {
			m.steps++
		}
		m.last = e.Frags
	case port.RoundEnded:
		m := &t.matches[len(t.matches)-1]
		if e.ResetsScores && m.playing {
			m.first, m.haveFirst, m.last = 0, true, 0
		}
	}
}

// fragsFromKills is the scoreboard change the recorder's kills since the last restart explain.
func fragsFromKills(m *domain.Match) (frags, kills int) {
	var since time.Duration
	if n := len(m.Restarts); n > 0 {
		since = m.Restarts[n-1]
	}
	for _, k := range m.Kills {
		if k.Time < since {
			continue
		}
		switch {
		case k.Killer == m.Recorder && k.Victim != m.Recorder && !k.TeamKill():
			frags++
			kills++
		case k.Killer == m.Recorder && k.TeamKill():
			frags--
		case k.Victim == m.Recorder && k.Suicide():
			frags--
		}
	}
	return frags, kills
}

func enemyKills(m *domain.Match) int {
	n := 0
	for _, k := range m.Kills {
		if k.Killer == m.Recorder && !k.Suicide() && !k.TeamKill() {
			n++
		}
	}
	return n
}

type RealDemosSuite struct {
	suite.Suite
	dir string
}

func TestRealDemosSuite(t *testing.T) { suite.Run(t, new(RealDemosSuite)) }

func (s *RealDemosSuite) SetupSuite() { s.dir = demoDir(s.T()) }

func (s *RealDemosSuite) TestInvariantsOnEveryDemo() {
	paths, err := filepath.Glob(filepath.Join(s.dir, "*.dem"))
	s.Require().NoError(err)
	s.Require().NotEmpty(paths)

	tap := &scoreTap{inner: goldsrc.New(nil)}
	uc := usecases.NewAnalyzeDemoUseCase(tap)
	diffs, stepDiffs := map[int]int{}, map[int]int{}
	var notRound []string
	var demosWithoutMatch, totalMatches, multi, nameless, withWarn int

	for _, p := range paths {
		name := filepath.Base(p)
		out, err := uc.Execute(context.Background(), usecases.AnalyzeInput{Path: p})
		s.Require().NoError(err, name)
		if len(out.Matches) == 0 {
			demosWithoutMatch++
			s.T().Logf("%s: no playback (%v)", name, out.Warnings)
		}
		if len(out.Matches) > 1 {
			multi++
		}
		for i := range out.Matches {
			m := &out.Matches[i]
			totalMatches++
			s.checkMatch(name, m)
			if !m.RoundBased {
				notRound = append(notRound, fmt.Sprintf("%s#%d(%s)", name, m.Index, m.Map))
			}
			if len(m.Warnings) > 0 {
				withWarn++
				s.T().Logf("%s #%d %s: %s", name, m.Index, m.Map, strings.Join(m.Warnings, "; "))
			}
			for _, pl := range m.Players {
				if pl.Name == "" {
					nameless++
				}
			}
			if tm := tap.matches; i < len(tm) || len(tm) > 0 {
				d, sd := s.scoreDiff(name, tap, m)
				diffs[d]++
				stepDiffs[sd]++
			}
		}
	}

	s.T().Logf("kill participants with no knowable team (not checked): %d", teamless)
	s.T().Logf("round roster: larger team size distribution: %v", rosterSizes)
	s.T().Logf("round based matches: %d of %d; not round based: %v",
		totalMatches-len(notRound), totalMatches, notRound)
	s.GreaterOrEqual(diffs[0]*100, 40*totalMatches,
		"the final scoreboard should agree with the kills for at least 40%% of the matches")
	s.T().Logf("demos=%d matches=%d multi-match demos=%d no-playback demos=%d "+
		"matches with warnings=%d nameless players=%d",
		len(paths), totalMatches, multi, demosWithoutMatch, withWarn, nameless)
	s.T().Logf("recorder enemy kills minus +1 scoreboard steps, per match: %s",
		histogram(stepDiffs))
	s.T().Logf("recorder frags from kills minus final scoreboard delta (bomb points, server "+
		"score resets and mods make this one noisy), per match: %s", histogram(diffs))
}

// scoreDiff compares the recorder's kills with the scoreboard. The tap lists every match that
// started, including those without playback, so match by position among playing ones.
func (s *RealDemosSuite) scoreDiff(name string, tap *scoreTap, m *domain.Match) (int, int) {
	s.T().Helper()
	var playing []tapMatch
	for _, tm := range tap.matches {
		if tm.playing {
			playing = append(playing, tm)
		}
	}
	s.Require().Greater(len(playing), m.Index, name)
	tm := playing[m.Index]
	frags, _ := fragsFromKills(m)
	return frags - (tm.last - tm.first), enemyKills(m) - tm.steps
}

func histogram(h map[int]int) string {
	keys := make([]int, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "[%+d: %d] ", k, h[k])
	}
	return b.String()
}

var rosterSizes = map[string]int{}

// teamless counts kill participants whose team is unknowable (see checkMatch).
var teamless int

func (s *RealDemosSuite) checkMatch(name string, m *domain.Match) {
	s.T().Helper()
	label := fmt.Sprintf("%s #%d", name, m.Index)
	s.NotEmpty(m.Map, label)
	s.Positive(m.Duration, label)
	s.NotEqual(domain.World, m.Recorder, label)

	byNumber := map[int]domain.Round{}
	var prevEnd time.Duration
	for i, r := range m.Rounds {
		s.Equal(i+1, r.Number, label)
		s.LessOrEqual(r.Start, r.End, "%s round %d", label, r.Number)
		s.GreaterOrEqual(r.Start, prevEnd, "%s round %d overlaps the previous one", label, r.Number)
		s.LessOrEqual(r.End, m.Duration, "%s round %d ends after the match", label, r.Number)
		prevEnd = r.End
		byNumber[r.Number] = r
		s.True(sort.SliceIsSorted(r.Roster, func(a, b int) bool {
			return r.Roster[a].Slot < r.Roster[b].Slot
		}), "%s round %d roster unsorted", label, r.Number)
		for _, e := range r.Roster {
			s.True(e.Team.Playing(), "%s round %d roster has %s", label, r.Number, e.Team)
		}
		rosterSizes[fmt.Sprintf("%d", max(r.TeamSize(domain.TeamTerrorist), r.TeamSize(domain.TeamCT)))]++
	}
	var prevKill time.Duration
	for _, k := range m.Kills {
		r, ok := byNumber[k.Round]
		s.True(ok, "%s kill at %s has no round %d", label, k.Time, k.Round)
		s.GreaterOrEqual(k.Time, r.Start, "%s kill before its round", label)
		s.LessOrEqual(k.Time, r.End, "%s kill at %s after the end of round %d", label, k.Time, r.Number)
		inRoster := func(sl domain.Slot) bool {
			for _, e := range r.Roster {
				if e.Slot == sl {
					return true
				}
			}
			return false
		}
		// A POV demo only carries the TeamInfo of changes it saw. A fighter whose team was never
		// announced and cannot be inferred stays out of the roster: not checkable.
		checked := func(sl domain.Slot, kt domain.Team) bool {
			p, _ := m.Player(sl)
			if !kt.Playing() && !p.Team.Playing() {
				teamless++
				return false
			}
			return true
		}
		if k.Killer != domain.World && checked(k.Killer, k.KillerTeam) {
			s.True(inRoster(k.Killer), "%s round %d: killer %d not in roster", label, r.Number, k.Killer)
		}
		if checked(k.Victim, k.VictimTeam) {
			s.True(inRoster(k.Victim), "%s round %d: victim %d not in roster", label, r.Number, k.Victim)
		}
		s.GreaterOrEqual(k.Time, prevKill, "%s kills out of order", label)
		prevKill = k.Time
		s.LessOrEqual(k.Time, m.Duration, label)
		_, killerOK := m.Player(k.Killer)
		s.True(k.Killer == domain.World || killerOK, "%s unknown killer slot %d", label, k.Killer)
		_, victimOK := m.Player(k.Victim)
		s.True(victimOK, "%s unknown victim slot %d", label, k.Victim)
		s.Equal(strings.ToLower(k.Weapon), k.Weapon, label)
	}
}

func BenchmarkAnalyzeLargestDemo(b *testing.B) {
	dir := demoDir(b)
	paths, err := filepath.Glob(filepath.Join(dir, "*.dem"))
	if err != nil || len(paths) == 0 {
		b.Skipf("no demos in %s", dir)
	}
	var best string
	var size int64
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && fi.Size() > size { //nolint:gosec // operator's demo dir
			best, size = p, fi.Size()
		}
	}
	mod := New(Deps{})
	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := mod.AnalyzeDemo.Execute(context.Background(), usecases.AnalyzeInput{Path: best})
		if err != nil || len(out.Matches) == 0 {
			b.Fatalf("analyze: %v (%d matches)", err, len(out.Matches))
		}
	}
}

// leaveTap records, per match with playback (the position Match.Index uses), when each slot's
// player disconnected or moved to spectators or off every team.
type leaveTap struct {
	inner   port.EventSource
	leaves  []map[domain.Slot][]time.Duration
	playing bool
}

func (t *leaveTap) Stream(ctx context.Context, path string, yield func(port.Event) error) error {
	t.leaves, t.playing = nil, false
	return t.inner.Stream(ctx, path, func(ev port.Event) error {
		switch e := ev.(type) {
		case port.MatchStarted:
			t.playing = false
		case port.PlaybackStarted:
			t.playing = true
			t.leaves = append(t.leaves, map[domain.Slot][]time.Duration{})
		case port.PlayerLeft:
			t.leave(e.Slot, e.At())
		case port.TeamChanged:
			if !e.Team.Playing() {
				t.leave(e.Slot, e.At())
			}
		}
		return yield(ev)
	})
}

func (t *leaveTap) leave(slot domain.Slot, at time.Duration) {
	if t.playing {
		m := t.leaves[len(t.leaves)-1]
		m[slot] = append(m[slot], at)
	}
}

func (l *leaveTap) leftDuring(match int, slot domain.Slot, r domain.Round) bool {
	if match >= len(l.leaves) {
		return false
	}
	for _, at := range l.leaves[match][slot] {
		if at >= r.Start && at <= r.End+time.Second {
			return true
		}
	}
	return false
}

// TestEliminationRosters checks that a round won by elimination has no player of the losing
// team who was never killed. Two causes are legitimate and excused: a player who disconnected
// or left the teams during the round (the roster keeps who was alive at the start; moving to
// spectators emits no death), and the first round of a
// match, where the recorder joined mid round and the players already dead are unknowable.
// A small remainder has no signal in the stream we decode: a slot that stays on a team without
// ever dying in a round the other team won by elimination, for example a player parked on the
// class menu. The test counts rounds (not survivor slots) with such a survivor and tolerates
// 2.5% of the elimination rounds (measured 2.48%; 8% before mid round joiners were kept off
// the roster). Rounds with 5 or more of them are not that remainder but a misread round
// boundary, so at most 2 are tolerated (measured 0). They used to be 4: a player joining mid
// round makes the server resend ResetHUD and a stale RoundTimer, which looked like a new round
// and cut the real one in two.
func (s *RealDemosSuite) TestEliminationRosters() {
	paths, err := filepath.Glob(filepath.Join(s.dir, "*.dem"))
	s.Require().NoError(err)
	s.Require().NotEmpty(paths)

	tap := &leaveTap{inner: goldsrc.New(nil)}
	uc := usecases.NewAnalyzeDemoUseCase(tap)
	var rounds, excused, firstRounds, badRounds, heavyRounds int
	for _, p := range paths {
		name := filepath.Base(p)
		out, err := uc.Execute(context.Background(), usecases.AnalyzeInput{Path: p})
		s.Require().NoError(err, name)
		for i := range out.Matches {
			m := &out.Matches[i]
			died := map[int]map[domain.Slot]bool{}
			for _, k := range m.Kills {
				if died[k.Round] == nil {
					died[k.Round] = map[domain.Slot]bool{}
				}
				died[k.Round][k.Victim] = true
			}
			for pos, r := range m.Rounds {
				if r.Reason != domain.RoundEndElimination {
					continue
				}
				rounds++
				var bad []domain.Slot
				for _, e := range r.Roster {
					if e.Team != r.Winner.Opponent() || died[r.Number][e.Slot] {
						continue
					}
					switch {
					case pos == 0:
						firstRounds++
					case tap.leftDuring(m.Index, e.Slot, r):
						excused++
					default:
						bad = append(bad, e.Slot)
					}
				}
				if len(bad) == 0 {
					continue
				}
				badRounds++
				if len(bad) >= 5 {
					heavyRounds++
				}
				s.T().Logf("%s #%d round %d (%s won, start %v end %v): %d survivors %v",
					name, m.Index, r.Number, r.Winner, r.Start, r.End, len(bad), bad)
			}
		}
	}
	s.T().Logf("elimination rounds=%d survivors excused: left=%d first round=%d; "+
		"rounds with unexplained survivors=%d, with 5 or more=%d",
		rounds, excused, firstRounds, badRounds, heavyRounds)
	s.LessOrEqual(badRounds*1000, rounds*25, "rounds with unexplained survivors")
	s.LessOrEqual(heavyRounds, 2, "rounds with 5 or more unexplained survivors")
}
