package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight"
	hldomain "github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	hlusecases "github.com/mathcale/cs16-highlights/internal/modules/highlight/usecases"
	"github.com/mathcale/cs16-highlights/internal/modules/match"
	mdomain "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	musecases "github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

const maxSlot = 255

// AnalysisService parses a demo and detects the highlights of one player. Go does all the
// work; the UI only receives the small DTOs below.
type AnalysisService struct {
	analyze *musecases.AnalyzeDemoUseCase
	detect  *hlusecases.DetectHighlightsUseCase
	mu      sync.Mutex
	byPath  map[string]analysisEntry
}

// analysisEntry is the parsed demo kept per path. It is stale when the file changes.
type analysisEntry struct {
	size     int64
	modTime  time.Time
	matches  []mdomain.Match
	warnings []string
}

func NewAnalysisService(m *match.Module, h *highlight.Module) *AnalysisService {
	return &AnalysisService{
		analyze: m.AnalyzeDemo,
		detect:  h.DetectHighlights,
		byPath:  map[string]analysisEntry{},
	}
}

type AnalysisResult struct {
	Demo     string        `json:"demo"`
	Matches  []MatchResult `json:"matches"`
	Warnings []string      `json:"warnings"`
}

type MatchResult struct {
	Index           int            `json:"index"`
	Map             string         `json:"map"`
	DurationSeconds float64        `json:"durationSeconds"`
	RoundBased      bool           `json:"roundBased"`
	Player          PlayerDTO      `json:"player"`
	Players         []PlayerDTO    `json:"players"`
	Rounds          []RoundDTO     `json:"rounds"`
	Kills           []KillDTO      `json:"kills"`
	Highlights      []HighlightDTO `json:"highlights"`
	Warnings        []string       `json:"warnings"`
}

type PlayerDTO struct {
	Slot int    `json:"slot"`
	Name string `json:"name"`
	Team string `json:"team"`
}

type RoundDTO struct {
	Number int     `json:"number"`
	Start  float64 `json:"start"`
	End    float64 `json:"end"`
	Winner string  `json:"winner"`
}

// KillDTO is one kill made by the chosen player.
type KillDTO struct {
	Time     float64 `json:"time"`
	Round    int     `json:"round"`
	Victim   string  `json:"victim"`
	Weapon   string  `json:"weapon"`
	Headshot bool    `json:"headshot"`
}

type HighlightDTO struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Round   int      `json:"round"`
	Start   float64  `json:"start"`
	End     float64  `json:"end"`
	Score   float64  `json:"score"`
	Kills   int      `json:"kills"`
	Tags    []string `json:"tags"`
	Weapons []string `json:"weapons"`
}

// Analyze parses the demo at path and finds the highlights of player, given as a slot number
// or part of a name. An empty player means the demo recorder. The parse is cached per path
// until the file changes, so switching player is cheap.
func (s *AnalysisService) Analyze(path string, player string) (AnalysisResult, error) {
	ctx := context.Background()
	entry, err := s.parsed(ctx, path)
	if err != nil {
		return AnalysisResult{}, err
	}
	res := AnalysisResult{
		Demo:     path,
		Matches:  make([]MatchResult, 0, len(entry.matches)),
		Warnings: nonNil(entry.warnings),
	}
	for i := range entry.matches {
		m := &entry.matches[i]
		slot, err := pickPlayer(m, player)
		if err != nil {
			return AnalysisResult{}, err
		}
		found, err := s.detect.Execute(ctx, hlusecases.DetectInput{
			Match: m, Player: slot, Settings: hldomain.DefaultSettings(),
		})
		if err != nil {
			return AnalysisResult{}, fmt.Errorf("match %d (%s): %w", m.Index, m.Map, err)
		}
		res.Matches = append(res.Matches, newMatchResult(m, slot, found))
	}
	return res, nil
}

func (s *AnalysisService) parsed(ctx context.Context, path string) (analysisEntry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return analysisEntry{}, fmt.Errorf("stat demo: %w", err)
	}
	s.mu.Lock()
	cached, ok := s.byPath[path]
	s.mu.Unlock()
	if ok && cached.size == info.Size() && cached.modTime.Equal(info.ModTime()) {
		return cached, nil
	}

	out, err := s.analyze.Execute(ctx, musecases.AnalyzeInput{Path: path})
	if err != nil {
		return analysisEntry{}, err
	}
	entry := analysisEntry{
		size: info.Size(), modTime: info.ModTime(), matches: out.Matches, warnings: out.Warnings,
	}
	s.mu.Lock()
	s.byPath[path] = entry
	s.mu.Unlock()
	return entry, nil
}

func pickPlayer(m *mdomain.Match, query string) (mdomain.Slot, error) {
	if query == "" {
		return m.Recorder, nil
	}
	if n, err := strconv.Atoi(query); err == nil && n > 0 && n <= maxSlot {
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

func newMatchResult(m *mdomain.Match, slot mdomain.Slot, hs []hldomain.Highlight) MatchResult {
	chosen, _ := m.Player(slot)
	res := MatchResult{
		Index:           m.Index,
		Map:             m.Map,
		DurationSeconds: m.Duration.Seconds(),
		RoundBased:      m.RoundBased,
		Player:          playerDTO(chosen),
		Players:         make([]PlayerDTO, 0, len(m.Players)),
		Rounds:          make([]RoundDTO, 0, len(m.Rounds)),
		Kills:           playerKills(m, slot),
		Highlights:      make([]HighlightDTO, 0, len(hs)),
		Warnings:        nonNil(m.Warnings),
	}
	for _, p := range m.Players {
		res.Players = append(res.Players, playerDTO(p))
	}
	for _, r := range m.Rounds {
		winner := ""
		if r.Winner.Playing() {
			winner = r.Winner.String()
		}
		res.Rounds = append(res.Rounds, RoundDTO{
			Number: r.Number, Start: r.Start.Seconds(), End: r.End.Seconds(), Winner: winner,
		})
	}
	for _, h := range hs {
		res.Highlights = append(res.Highlights, HighlightDTO{
			ID: h.ID, Kind: string(h.Kind), Title: h.Title, Round: h.Round,
			Start: h.Start.Seconds(), End: h.End.Seconds(), Score: h.Score,
			Kills: len(h.Kills), Tags: nonNil(h.Tags), Weapons: weapons(h.Kills),
		})
	}
	return res
}

func playerDTO(p mdomain.Player) PlayerDTO {
	return PlayerDTO{Slot: int(p.Slot), Name: p.Name, Team: p.Team.String()}
}

func playerKills(m *mdomain.Match, slot mdomain.Slot) []KillDTO {
	kills := []KillDTO{}
	for _, k := range m.Kills {
		if k.Killer != slot || k.Suicide() || k.TeamKill() {
			continue
		}
		victim, _ := m.Player(k.Victim)
		kills = append(kills, KillDTO{
			Time: k.Time.Seconds(), Round: k.Round, Victim: victim.Name,
			Weapon: k.Weapon, Headshot: k.Headshot,
		})
	}
	return kills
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

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
