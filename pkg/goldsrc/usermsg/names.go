package usermsg

// Names of the user messages registered by the cstrike game library (svc_newusermsg).
const (
	NameDeathMsg    = "DeathMsg"
	NameTeamInfo    = "TeamInfo"
	NameScoreInfo   = "ScoreInfo"
	NameScoreAttrib = "ScoreAttrib"
	NameTextMsg     = "TextMsg"
	NameSendAudio   = "SendAudio"
	NameRoundTime   = "RoundTime"
	NameResetHUD    = "ResetHUD"
	NameHealth      = "Health"
	NameMoney       = "Money"
	NameStatusValue = "StatusValue"
	NameBombDrop    = "BombDrop"
	NameBombPickup  = "BombPickup"
)

// Names lists every message name this package can decode.
func Names() []string {
	return []string{
		NameDeathMsg, NameTeamInfo, NameScoreInfo, NameScoreAttrib, NameTextMsg, NameSendAudio,
		NameRoundTime, NameResetHUD, NameHealth, NameMoney, NameStatusValue, NameBombDrop,
		NameBombPickup,
	}
}
