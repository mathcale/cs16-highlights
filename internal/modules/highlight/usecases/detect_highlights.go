package usecases

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type DetectInput struct {
	Match *md.Match
	// Player defaults to Match.Recorder when zero.
	Player md.Slot
	// Settings defaults to domain.DefaultSettings when it is the zero value.
	Settings domain.Settings
}

type DetectHighlightsUseCase struct {
	rules []Rule
}

// NewDetectHighlightsUseCase uses DefaultRules when none are given.
func NewDetectHighlightsUseCase(rules ...Rule) *DetectHighlightsUseCase {
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	return &DetectHighlightsUseCase{rules: rules}
}

// Execute returns the player's highlights sorted by score (descending), then by time.
func (uc *DetectHighlightsUseCase) Execute(
	ctx context.Context, in DetectInput,
) ([]domain.Highlight, error) {
	if in.Match == nil {
		return nil, domain.ErrNilMatch
	}
	player := in.Player
	if player == md.World {
		player = in.Match.Recorder
	}
	if player == md.World {
		return nil, domain.ErrNoPlayer
	}
	settings := in.Settings
	if settings == (domain.Settings{}) {
		settings = domain.DefaultSettings()
	}
	if err := settings.Validate(); err != nil {
		return nil, err
	}

	var out []domain.Highlight
	for _, rc := range BuildRoundContexts(in.Match, player, settings) {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("detect highlights: %w", err)
		}
		out = append(out, uc.round(rc, in.Match)...)
	}

	slices.SortStableFunc(out, func(a, b domain.Highlight) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Start, b.Start),
			cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

func (uc *DetectHighlightsUseCase) round(rc *RoundContext, m *md.Match) []domain.Highlight {
	var cands []Candidate
	for _, r := range uc.rules {
		for _, c := range r.Evaluate(rc) {
			if len(c.Kills) > 0 && !tooLong(rc, c) {
				cands = append(cands, c)
			}
		}
	}
	cands = dropDominated(cands)

	clips := make([]clip, 0, len(cands))
	for _, c := range cands {
		clips = append(clips, pad(c, rc, m.Duration))
	}

	var out []domain.Highlight
	for _, c := range mergeClips(clips, rc.Settings.MergeGap, rc.Settings.MergeBonus, mergeCap(rc)) {
		// A bonus must not promote clips that are each too weak to be a highlight.
		if c.base < rc.Settings.MinScore {
			continue
		}
		out = append(out, domain.Highlight{
			ID:     highlightID(rc.Player, rc.Round.Number, c.Kills[0].Time, c.Kind),
			Player: rc.Player, Round: rc.Round.Number, Kind: c.Kind, Kinds: c.kinds,
			Kills: c.Kills, Start: c.start, End: c.end, Score: c.Score, Title: c.Title,
			Tags: c.Tags,
		})
	}
	return out
}

// tooLong reports a capped candidate whose kills alone span more than MaxClip.
func tooLong(rc *RoundContext, c Candidate) bool {
	span := c.Kills[len(c.Kills)-1].Time - c.Kills[0].Time
	return capped(rc, c.Kind) && span > rc.Settings.MaxClip
}

func mergeCap(rc *RoundContext) time.Duration {
	if rc.RoundBased {
		return 0
	}
	return rc.Settings.MaxClip
}
