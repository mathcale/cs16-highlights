package usermsg

import "github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"

// DeathMsg is a kill. Killer is 0 for world kills. Weapon is the weapon name without the
// "weapon_" prefix (for example "ak47", "knife", "grenade"). Extra fields appended by modified
// servers are ignored.
type DeathMsg struct {
	Killer   uint8
	Victim   uint8
	Headshot bool
	Weapon   string
}

// DecodeDeathMsg: byte killer, byte victim, byte headshot, string weapon.
func DecodeDeathMsg(payload []byte) (DeathMsg, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := DeathMsg{
		Killer:   r.ReadUint8(),
		Victim:   r.ReadUint8(),
		Headshot: r.ReadUint8() != 0,
	}
	m.Weapon = knownWeapons.get(cstring(&r, payload))

	return m, finish(NameDeathMsg, &r)
}

// TeamInfo assigns Slot to the team named Team (TERRORIST, CT, SPECTATOR, UNASSIGNED).
type TeamInfo struct {
	Slot uint8
	Team string
}

// DecodeTeamInfo: byte slot, string team.
func DecodeTeamInfo(payload []byte) (TeamInfo, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := TeamInfo{Slot: r.ReadUint8()}
	m.Team = knownTeams.get(cstring(&r, payload))

	return m, finish(NameTeamInfo, &r)
}

// ID returns the team as an enum.
func (m TeamInfo) ID() Team { return ParseTeam(m.Team) }

// ScoreInfo is a scoreboard row. ClassID is 0 in cstrike. TeamID is the numeric team
// (1 TERRORIST, 2 CT, 3 SPECTATOR, 0 unassigned).
type ScoreInfo struct {
	Slot    uint8
	Frags   int16
	Deaths  int16
	ClassID int16
	TeamID  int16
}

// DecodeScoreInfo: byte slot, short frags, short deaths, short class, short team (9 bytes).
func DecodeScoreInfo(payload []byte) (ScoreInfo, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := ScoreInfo{
		Slot:    r.ReadUint8(),
		Frags:   r.ReadInt16(),
		Deaths:  r.ReadInt16(),
		ClassID: r.ReadInt16(),
		TeamID:  r.ReadInt16(),
	}

	return m, finish(NameScoreInfo, &r)
}

// Team returns TeamID as an enum.
func (m ScoreInfo) Team() Team { return TeamFromID(m.TeamID) }

// ScoreAttrib flag bits (SCORE_STATUS_*).
const (
	ScoreFlagDead   uint8 = 1 << 0
	ScoreFlagBomb   uint8 = 1 << 1
	ScoreFlagVIP    uint8 = 1 << 2
	ScoreFlagDefKit uint8 = 1 << 3
)

// ScoreAttrib carries the scoreboard status bits of a player.
type ScoreAttrib struct {
	Slot  uint8
	Flags uint8
}

// DecodeScoreAttrib: byte slot, byte flags (2 bytes).
func DecodeScoreAttrib(payload []byte) (ScoreAttrib, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := ScoreAttrib{Slot: r.ReadUint8(), Flags: r.ReadUint8()}

	return m, finish(NameScoreAttrib, &r)
}

func (m ScoreAttrib) Dead() bool   { return m.Flags&ScoreFlagDead != 0 }
func (m ScoreAttrib) Bomb() bool   { return m.Flags&ScoreFlagBomb != 0 }
func (m ScoreAttrib) VIP() bool    { return m.Flags&ScoreFlagVIP != 0 }
func (m ScoreAttrib) DefKit() bool { return m.Flags&ScoreFlagDefKit != 0 }

// TextMsg destinations (HUD_PRINT*).
const (
	HudPrintNotify  uint8 = 1
	HudPrintConsole uint8 = 2
	HudPrintTalk    uint8 = 3
	HudPrintCenter  uint8 = 4
	HudPrintRadio   uint8 = 5
)

// MaxTextMsgArgs is the number of format arguments after the key in a TextMsg.
const MaxTextMsgArgs = 4

// TextMsg is a localised text. Text is the key or format (for example "#Terrorists_Win"),
// Args[:ArgCount] the substitution strings.
type TextMsg struct {
	Dest     uint8
	Text     string
	Args     [MaxTextMsgArgs]string
	ArgCount int
}

// DecodeTextMsg: byte dest, then up to 5 strings. Missing strings are empty. Strings past the
// fifth are ignored.
func DecodeTextMsg(payload []byte) (TextMsg, error) {
	var r bitio.Reader
	r.Reset(payload)

	m := TextMsg{Dest: r.ReadUint8()}
	if r.BytesLeft() > 0 {
		m.Text = knownTextKeys.get(cstring(&r, payload))
	}

	for m.ArgCount < MaxTextMsgArgs && r.Err() == nil && r.BytesLeft() > 0 {
		m.Args[m.ArgCount] = knownTextKeys.get(cstring(&r, payload))
		m.ArgCount++
	}

	return m, finish(NameTextMsg, &r)
}

// SendAudio is a radio or sound sentence. Sender is 0 for broadcasts, Code looks like
// "%!MRAD_terwin".
type SendAudio struct {
	Sender uint8
	Code   string
	Pitch  int16
}

var knownAudio = newInternTable(
	"%!MRAD_terwin", "%!MRAD_ctwin", "%!MRAD_rounddraw", "%!MRAD_MOVEOUT", "%!MRAD_LETSGO",
	"%!MRAD_LOCKNLOAD", "%!MRAD_GO", "%!MRAD_ELIM", "%!MRAD_GETOUT", "%!MRAD_VIP",
	"%!MRAD_BOMBPL", "%!MRAD_BOMBDEF", "%!MRAD_HOSDOWN", "%!MRAD_FIREINHOLE",
)

// DecodeSendAudio: byte sender, string code, short pitch.
func DecodeSendAudio(payload []byte) (SendAudio, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := SendAudio{Sender: r.ReadUint8()}
	m.Code = knownAudio.get(cstring(&r, payload))
	m.Pitch = r.ReadInt16()

	return m, finish(NameSendAudio, &r)
}

// RoundTime is the time left in the round in seconds. It is sent at every round start (new
// freeze period) and when a player joins.
type RoundTime struct{ Seconds int16 }

// DecodeRoundTime: short seconds.
func DecodeRoundTime(payload []byte) (RoundTime, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := RoundTime{Seconds: r.ReadInt16()}

	return m, finish(NameRoundTime, &r)
}

// ResetHUD has an empty payload and is sent to a player at every respawn.
type ResetHUD struct{}

// DecodeResetHUD accepts any payload, as the message carries no data.
func DecodeResetHUD(_ []byte) (ResetHUD, error) { return ResetHUD{}, nil }

// Health is the client health, clamped to a byte by the server.
type Health struct{ HP uint8 }

// DecodeHealth: byte health.
func DecodeHealth(payload []byte) (Health, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := Health{HP: r.ReadUint8()}

	return m, finish(NameHealth, &r)
}

// Money is the recorder's account. Track is set when the HUD should show the change.
type Money struct {
	Amount int32
	Track  bool
}

// DecodeMoney: long amount, byte track (5 bytes).
func DecodeMoney(payload []byte) (Money, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := Money{Amount: r.ReadInt32(), Track: r.ReadUint8() != 0}

	return m, finish(NameMoney, &r)
}

// StatusValue is a status bar field (SBAR_*): Flag selects the field, Value is its value
// (for example the id of the player under the crosshair).
type StatusValue struct {
	Flag  uint8
	Value int16
}

// DecodeStatusValue: byte flag, short value.
func DecodeStatusValue(payload []byte) (StatusValue, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := StatusValue{Flag: r.ReadUint8(), Value: r.ReadInt16()}

	return m, finish(NameStatusValue, &r)
}

// BombDrop flags.
const (
	BombFlagDropped uint8 = 0
	BombFlagPlanted uint8 = 1
)

// BombDrop reports the bomb on the ground. Flag is BombFlagPlanted when the bomb was planted
// (the position is then zero). The game sends it per player (MSG_ONE), so a POV demo only
// contains the copies sent to the recorder.
type BombDrop struct {
	X, Y, Z float32
	Flag    uint8
}

// Planted reports whether the bomb was planted rather than dropped.
func (m BombDrop) Planted() bool { return m.Flag == BombFlagPlanted }

// DecodeBombDrop: three coords (short, 1/8 units), byte flag (7 bytes).
func DecodeBombDrop(payload []byte) (BombDrop, error) {
	var r bitio.Reader
	r.Reset(payload)
	m := BombDrop{X: r.ReadCoord(), Y: r.ReadCoord(), Z: r.ReadCoord(), Flag: r.ReadUint8()}

	return m, finish(NameBombDrop, &r)
}

// BombPickup has an empty payload and means the bomb was picked up.
type BombPickup struct{}

// DecodeBombPickup accepts any payload, as the message carries no data.
func DecodeBombPickup(_ []byte) (BombPickup, error) { return BombPickup{}, nil }
