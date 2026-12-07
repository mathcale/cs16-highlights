package usecases

import (
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	md "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

const (
	ct  = md.TeamCT
	ter = md.TeamTerrorist
	elm = md.RoundEndElimination
	tmo = md.RoundEndTimeExpired
)

func sec(f float64) time.Duration { return time.Duration(f * float64(time.Second)) }

func contexts(m *md.Match) []*RoundContext {
	return BuildRoundContexts(m, fx.RecorderSlot, domain.DefaultSettings())
}

func firstContext(m *md.Match) *RoundContext { return contexts(m)[0] }

func kinds(cs []Candidate) []domain.Kind {
	out := make([]domain.Kind, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Kind)
	}

	return out
}

func killTimes(kills []md.Kill, round int) []time.Duration {
	out := make([]time.Duration, 0, len(kills))
	for _, k := range kills {
		out = append(out, k.Time-fx.RoundStart(round))
	}

	return out
}

func tripleCT() *fx.MatchBuilder {
	return fx.Empty().
		AddPlayer(1, ct).AddPlayer(2, ct).AddPlayer(3, ct).
		AddPlayer(4, ter).AddPlayer(5, ter).AddPlayer(6, ter)
}
