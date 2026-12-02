package usermsg

// Team is a cstrike team. The numeric values match the team ids used by ScoreInfo.
type Team uint8

const (
	TeamUnassigned Team = 0
	TeamTerrorist  Team = 1
	TeamCT         Team = 2
	TeamSpectator  Team = 3
)

// ParseTeam maps a TeamInfo team name to a Team. Unknown names map to TeamUnassigned.
func ParseTeam(name string) Team {
	switch name {
	case "TERRORIST":
		return TeamTerrorist
	case "CT":
		return TeamCT
	case "SPECTATOR":
		return TeamSpectator
	default:
		return TeamUnassigned
	}
}

func (t Team) String() string {
	switch t {
	case TeamTerrorist:
		return "TERRORIST"
	case TeamCT:
		return "CT"
	case TeamSpectator:
		return "SPECTATOR"
	default:
		return "UNASSIGNED"
	}
}

// TeamFromID maps the numeric team of ScoreInfo (m_iTeam) to a Team.
func TeamFromID(id int16) Team {
	switch id {
	case 1:
		return TeamTerrorist
	case 2:
		return TeamCT
	case 3:
		return TeamSpectator
	default:
		return TeamUnassigned
	}
}
