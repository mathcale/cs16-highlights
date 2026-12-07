package usermsg

// internTable maps byte content to a shared string so that decoding a known value does not
// allocate. Lookups with string(b) as the map key do not allocate in Go.
type internTable map[string]string

func newInternTable(values ...string) internTable {
	t := make(internTable, len(values))
	for _, v := range values {
		t[v] = v
	}

	return t
}

func (t internTable) get(b []byte) string {
	if s, ok := t[string(b)]; ok {
		return s
	}

	return string(b)
}

// knownWeapons are the DeathMsg weapon names of cstrike: the weapon classname without the
// "weapon_" prefix, plus the special names the game code uses for non weapon deaths.
var knownWeapons = newInternTable(
	"usp", "glock18", "deagle", "p228", "elite", "fiveseven",
	"mp5navy", "mac10", "tmp", "p90", "ump45",
	"m3", "xm1014",
	"famas", "galil", "ak47", "m4a1", "aug", "sg552", "sg550", "g3sg1", "scout",
	"awp", "m249",
	"knife", "hegrenade", "grenade", "c4", "world", "worldspawn", "tank", "vehicle",
	"trigger_hurt", "env_explosion", "func_door", "func_train", "func_pendulum", "door",
	"",
)

var knownTeams = newInternTable("TERRORIST", "CT", "SPECTATOR", "UNASSIGNED", "")

var knownTextKeys = newInternTable(
	"#Terrorists_Win", "#CTs_Win", "#Round_Draw", "#Target_Bombed", "#Bomb_Defused",
	"#All_Hostages_Rescued", "#Target_Saved", "#Hostages_Not_Rescued", "#Terrorists_Escaped",
	"#CTs_PreventEscape", "#VIP_Escaped", "#VIP_Assassinated",
	"#Escaping_Terrorists_Neutralized", "#VIP_Not_Escaped", "#Terrorists_Not_Escaped",
	"#Game_Commencing", "#Game_will_restart_in", "#Game_will_restart_in_console",
	"#Cstrike_Tutor_Round_Over", "#Bomb_Planted", "#Killed_Teammate", "#Game_teammate_kills",
	"#Fire_in_the_hole", "#Game_bomb_drop", "#Game_bomb_pickup", "#Game_bomb_defuse",
	"SECOND", "SECONDS",
)
