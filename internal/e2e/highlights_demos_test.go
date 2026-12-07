//go:build demos

// Package e2e wires the match and highlight modules the way a composition root does and runs
// them over the real demos. It must live outside internal/modules (for example internal/e2e)
// because a module may not import another module's use cases.
package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight"
	hl "github.com/mathcale/cs16-highlights/internal/modules/highlight/usecases"
	"github.com/mathcale/cs16-highlights/internal/modules/match"
	"github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

const recentDemos = 10

func recent(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	var paths []string

	mod := map[string]time.Time{}

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".dem" {
			continue
		}

		fi, err := e.Info()
		require.NoError(t, err)

		p := filepath.Join(dir, e.Name())
		paths = append(paths, p)
		mod[p] = fi.ModTime()
	}

	sort.Slice(paths, func(i, j int) bool { return mod[paths[i]].After(mod[paths[j]]) })

	return paths[:min(recentDemos, len(paths))]
}

func clock(d time.Duration) string {
	d = d.Round(time.Second)

	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func TestHighlightsOnRecentDemos(t *testing.T) {
	dir := os.Getenv("CS16_DEMO_DIR")
	if dir == "" {
		t.Skip("CS16_DEMO_DIR is not set")
	}

	matches := match.New(match.Deps{})
	highlights := highlight.New()

	for _, p := range recent(t, dir) {
		out, err := matches.AnalyzeDemo.Execute(
			context.Background(),
			usecases.AnalyzeInput{Path: p},
		)
		require.NoError(t, err, p)

		if len(out.Matches) == 0 {
			t.Logf("%s: no playback %v", filepath.Base(p), out.Warnings)

			continue
		}

		for i := range out.Matches {
			m := &out.Matches[i]
			hs, err := highlights.DetectHighlights.Execute(
				context.Background(), hl.DetectInput{Match: m})
			require.NoError(t, err, p)

			kills := 0

			for _, k := range m.Kills {
				if k.Killer == m.Recorder && !k.Suicide() && !k.TeamKill() {
					kills++
				}
			}

			name, _ := m.Player(m.Recorder)

			var b strings.Builder
			fmt.Fprintf(&b, "%s #%d map=%s dur=%s rounds=%d recorder=%d(%s) kills=%d highlights=%d",
				filepath.Base(p), m.Index, m.Map, clock(m.Duration), len(m.Rounds), m.Recorder,
				name.Name, kills, len(hs))

			for _, h := range hs[:min(3, len(hs))] {
				fmt.Fprintf(&b, "\n    %-28s %s-%s r%d score=%.1f", h.Title, clock(h.Start),
					clock(h.End), h.Round, h.Score)
			}

			t.Log(b.String())
		}
	}
}
