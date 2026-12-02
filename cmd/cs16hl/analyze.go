package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight"
	hldomain "github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	hlusecases "github.com/mathcale/cs16-highlights/internal/modules/highlight/usecases"
	"github.com/mathcale/cs16-highlights/internal/modules/match"
	mdomain "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	musecases "github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

type analyzeOptions struct {
	dir      string
	player   string
	minScore float64
	json     bool
}

type analyzedMatch struct {
	Index      int                  `json:"index"`
	Map        string               `json:"map"`
	Duration   string               `json:"duration"`
	Rounds     int                  `json:"rounds"`
	Player     playerJSON           `json:"player"`
	Kills      int                  `json:"kills"`
	Highlights []highlightJSON      `json:"highlights"`
	Warnings   []string             `json:"warnings,omitempty"`
	match      *mdomain.Match       `json:"-"`
	raw        []hldomain.Highlight `json:"-"`
}

type playerJSON struct {
	Slot int    `json:"slot"`
	Name string `json:"name"`
}

type highlightJSON struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Round   int      `json:"round"`
	Start   float64  `json:"start"`
	End     float64  `json:"end"`
	Score   float64  `json:"score"`
	Kills   int      `json:"kills"`
	Tags    []string `json:"tags,omitempty"`
	Weapons []string `json:"weapons"`
}

func runAnalyze(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var opts analyzeOptions
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.dir, "dir", defaultDemoDir(), "directory used to resolve a bare demo name")
	fs.StringVar(&opts.player, "player", "",
		"player slot or part of the name (default: the demo recorder)")
	fs.Float64Var(&opts.minScore, "min-score", -1,
		"drop highlights below this score (default: the detector's own minimum)")
	fs.BoolVar(&opts.json, "json", false, "print JSON instead of a table")
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(positional) != 1 {
		_, _ = fmt.Fprintln(stderr, "analyze: expected one demo path or name")
		return exitUsage
	}

	path := resolveDemoPath(positional[0], opts.dir)
	out, err := match.New(match.Deps{}).AnalyzeDemo.Execute(ctx, musecases.AnalyzeInput{
		Path: path,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "analyze: %v\n", err)
		return exitRuntime
	}

	results, err := detect(ctx, out.Matches, opts)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "analyze: %v\n", err)
		return exitRuntime
	}

	if opts.json {
		err = writeAnalyzeJSON(stdout, filepath.Base(path), results)
	} else {
		err = writeAnalyzeTable(stdout, filepath.Base(path), results)
	}
	for _, w := range out.Warnings {
		_, _ = fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "analyze: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

func resolveDemoPath(arg, dir string) string {
	if strings.ContainsRune(arg, os.PathSeparator) || dir == "" {
		return arg
	}
	if _, err := os.Stat(arg); err == nil { //nolint:gosec // the user names a local demo to read
		return arg
	}
	if !strings.HasSuffix(arg, ".dem") {
		arg += ".dem"
	}
	return filepath.Join(dir, arg)
}

func detect(
	ctx context.Context, matches []mdomain.Match, opts analyzeOptions,
) ([]analyzedMatch, error) {
	hl := highlight.New()
	results := make([]analyzedMatch, 0, len(matches))

	for i := range matches {
		m := &matches[i]
		slot, err := pickPlayer(m, opts.player)
		if err != nil {
			return nil, err
		}
		settings := hldomain.DefaultSettings()
		if opts.minScore >= 0 {
			settings.MinScore = opts.minScore
		}
		found, err := hl.DetectHighlights.Execute(ctx, hlusecases.DetectInput{
			Match: m, Player: slot, Settings: settings,
		})
		if err != nil {
			return nil, fmt.Errorf("match %d (%s): %w", m.Index, m.Map, err)
		}
		results = append(results, newAnalyzedMatch(m, slot, found))
	}
	return results, nil
}

func pickPlayer(m *mdomain.Match, query string) (mdomain.Slot, error) {
	if query == "" {
		return m.Recorder, nil
	}
	if n, err := strconv.Atoi(query); err == nil && n > 0 && n < 256 {
		return mdomain.Slot(n), nil
	}
	q := strings.ToLower(query)
	for _, p := range m.Players {
		if strings.Contains(strings.ToLower(p.Name), q) {
			return p.Slot, nil
		}
	}
	return 0, fmt.Errorf("no player matching %q on %s", query, m.Map)
}

func newAnalyzedMatch(m *mdomain.Match, slot mdomain.Slot, hs []hldomain.Highlight) analyzedMatch {
	p, _ := m.Player(slot)
	kills := 0
	for _, k := range m.Kills {
		if k.Killer == slot && !k.Suicide() && !k.TeamKill() {
			kills++
		}
	}

	out := analyzedMatch{
		Index:      m.Index,
		Map:        m.Map,
		Duration:   formatDuration(m.Duration),
		Rounds:     len(m.Rounds),
		Player:     playerJSON{Slot: int(slot), Name: p.Name},
		Kills:      kills,
		Highlights: make([]highlightJSON, 0, len(hs)),
		Warnings:   m.Warnings,
		match:      m,
		raw:        hs,
	}
	for _, h := range hs {
		out.Highlights = append(out.Highlights, highlightJSON{
			ID:      h.ID,
			Kind:    string(h.Kind),
			Title:   h.Title,
			Round:   h.Round,
			Start:   h.Start.Seconds(),
			End:     h.End.Seconds(),
			Score:   h.Score,
			Kills:   len(h.Kills),
			Tags:    h.Tags,
			Weapons: weapons(h.Kills),
		})
	}
	return out
}

func weapons(kills []mdomain.Kill) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, k := range kills {
		if !seen[k.Weapon] {
			seen[k.Weapon] = true
			out = append(out, k.Weapon)
		}
	}
	return out
}

func writeAnalyzeJSON(w io.Writer, demo string, results []analyzedMatch) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Demo    string          `json:"demo"`
		Matches []analyzedMatch `json:"matches"`
	}{Demo: demo, Matches: results})
}

func writeAnalyzeTable(w io.Writer, demo string, results []analyzedMatch) error {
	for _, r := range results {
		if _, err := fmt.Fprintf(w, "%s  match %d  %s  %s  %d rounds  player %s (slot %d)  %d kills\n",
			demo, r.Index, r.Map, r.Duration, r.Rounds, r.Player.Name, r.Player.Slot,
			r.Kills); err != nil {
			return err
		}
		if len(r.raw) == 0 {
			if _, err := fmt.Fprintln(w, "  no highlights"); err != nil {
				return err
			}
			continue
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "  SCORE\tROUND\tCLIP\tTITLE\tTAGS")
		for _, h := range r.raw {
			_, _ = fmt.Fprintf(tw, "  %.0f\t%d\t%s-%s\t%s\t%s\n", h.Score, h.Round,
				clock(h.Start), clock(h.End), h.Title, strings.Join(h.Tags, ","))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}

func clock(d time.Duration) string {
	d = d.Round(time.Second)
	h, m, s := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
