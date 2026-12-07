package usermsg

// RoundEndReason says why a round ended (or the game restarted).
type RoundEndReason uint8

const (
	ReasonNone RoundEndReason = iota
	ReasonTerroristsWin
	ReasonCTsWin
	ReasonDraw
	ReasonTargetBombed
	ReasonBombDefused
	ReasonAllHostagesRescued
	ReasonTargetSaved
	ReasonHostagesNotRescued
	ReasonTerroristsEscaped
	ReasonCTsPreventEscape
	ReasonVIPEscaped
	ReasonVIPAssassinated
	ReasonEscapingTerroristsNeutralized
	ReasonVIPNotEscaped
	ReasonTerroristsNotEscaped
	ReasonGameCommencing
	ReasonGameRestart
	ReasonGameOver
)

// ResetsScores reports whether the end resets the match (scores, money, equipment) instead of
// awarding a round: "Game_Commencing" and the sv_restart countdown.
func (r RoundEndReason) ResetsScores() bool {
	return r == ReasonGameCommencing || r == ReasonGameRestart
}

type roundEnd struct {
	winner Team
	reason RoundEndReason
}

var textRoundEnds = map[string]roundEnd{
	"#Terrorists_Win":                  {TeamTerrorist, ReasonTerroristsWin},
	"#CTs_Win":                         {TeamCT, ReasonCTsWin},
	"#Round_Draw":                      {TeamUnassigned, ReasonDraw},
	"#Target_Bombed":                   {TeamTerrorist, ReasonTargetBombed},
	"#Bomb_Defused":                    {TeamCT, ReasonBombDefused},
	"#All_Hostages_Rescued":            {TeamCT, ReasonAllHostagesRescued},
	"#Target_Saved":                    {TeamCT, ReasonTargetSaved},
	"#Hostages_Not_Rescued":            {TeamTerrorist, ReasonHostagesNotRescued},
	"#Terrorists_Escaped":              {TeamTerrorist, ReasonTerroristsEscaped},
	"#CTs_PreventEscape":               {TeamCT, ReasonCTsPreventEscape},
	"#VIP_Escaped":                     {TeamCT, ReasonVIPEscaped},
	"#VIP_Assassinated":                {TeamTerrorist, ReasonVIPAssassinated},
	"#Escaping_Terrorists_Neutralized": {TeamCT, ReasonEscapingTerroristsNeutralized},
	"#VIP_Not_Escaped":                 {TeamTerrorist, ReasonVIPNotEscaped},
	"#Terrorists_Not_Escaped":          {TeamCT, ReasonTerroristsNotEscaped},
	"#Game_Commencing":                 {TeamUnassigned, ReasonGameCommencing},
	"#Game_will_restart_in":            {TeamUnassigned, ReasonGameRestart},
	"#Cstrike_Tutor_Round_Over":        {TeamUnassigned, ReasonGameOver},
}

// RoundEndFromTextMsg maps the key of a TextMsg to the round end it announces. winner is
// TeamUnassigned for draws and restarts. The mapping follows
// CHalfLifeMultiplay::EndRoundMessage in the game code. ok is false for any other key.
func RoundEndFromTextMsg(key string) (winner Team, reason RoundEndReason, ok bool) {
	e, ok := textRoundEnds[key]

	return e.winner, e.reason, ok
}

// RoundEnd returns the round end announced by the message, if its key is one.
func (m TextMsg) RoundEnd() (winner Team, reason RoundEndReason, ok bool) {
	return RoundEndFromTextMsg(m.Text)
}

// RoundEndFromSendAudio maps the broadcast radio sentence sent with a round end to its
// winner. The reason is ReasonTerroristsWin, ReasonCTsWin or ReasonDraw: the audio does not say
// how the round was won.
func RoundEndFromSendAudio(code string) (winner Team, reason RoundEndReason, ok bool) {
	switch code {
	case "%!MRAD_terwin":
		return TeamTerrorist, ReasonTerroristsWin, true
	case "%!MRAD_ctwin":
		return TeamCT, ReasonCTsWin, true
	case "%!MRAD_rounddraw":
		return TeamUnassigned, ReasonDraw, true
	default:
		return TeamUnassigned, ReasonNone, false
	}
}
