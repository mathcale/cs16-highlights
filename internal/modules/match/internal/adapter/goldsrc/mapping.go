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
