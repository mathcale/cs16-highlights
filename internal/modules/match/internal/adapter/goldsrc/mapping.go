package goldsrc

import (
	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/usermsg"
)

func team(t usermsg.Team) domain.Team {
	switch t {
	case usermsg.TeamTerrorist:
		return domain.TeamTerrorist
	case usermsg.TeamCT:
		return domain.TeamCT
	case usermsg.TeamSpectator:
		return domain.TeamSpectator
	default:
		return domain.TeamUnassigned
	}
}

// roundEndReason collapses the protocol reasons into the domain ones. The win-by-elimination
// texts and the audio sentences (which cannot tell why) map to RoundEndElimination, and the
// bomb not exploding or the hostages not being rescued in time map to time expiry. Reasons of
// the modes nobody plays (VIP, escape) stay unknown.
func roundEndReason(r usermsg.RoundEndReason) domain.RoundEnd {
	switch r {
	case usermsg.ReasonTerroristsWin, usermsg.ReasonCTsWin:
		return domain.RoundEndElimination
	case usermsg.ReasonTargetBombed:
		return domain.RoundEndBombExploded
	case usermsg.ReasonBombDefused:
		return domain.RoundEndBombDefused
	case usermsg.ReasonAllHostagesRescued:
		return domain.RoundEndHostagesRescued
	case usermsg.ReasonTargetSaved, usermsg.ReasonHostagesNotRescued:
		return domain.RoundEndTimeExpired
	case usermsg.ReasonDraw:
		return domain.RoundEndDraw
	default:
		return domain.RoundEndUnknown
	}
}

// lower returns s lowercased, without allocating when it already is.
func lower(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}
