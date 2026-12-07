package usermsg

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/suite"
)

type payload []byte

func (p payload) u8(v uint8) payload { return append(p, v) }

func (p payload) i16(v int16) payload { return binary.LittleEndian.AppendUint16(p, uint16(v)) }

func (p payload) i32(v int32) payload { return binary.LittleEndian.AppendUint32(p, uint32(v)) }

func (p payload) str(s string) payload { return append(append(p, s...), 0) }

type MessagesSuite struct{ suite.Suite }

func TestMessagesSuite(t *testing.T) { suite.Run(t, new(MessagesSuite)) }

func (s *MessagesSuite) TestDeathMsg() {
	valid := payload{}.u8(3).u8(7).u8(1).str("ak47")

	s.Run("should decode a valid message", func() {
		m, err := DecodeDeathMsg(valid)
		s.Require().NoError(err)
		s.Equal(DeathMsg{Killer: 3, Victim: 7, Headshot: true, Weapon: "ak47"}, m)
	})

	s.Run("should decode a world kill with an unknown weapon", func() {
		m, err := DecodeDeathMsg(payload{}.u8(0).u8(2).u8(0).str("custom"))
		s.Require().NoError(err)
		s.Equal(DeathMsg{Victim: 2, Weapon: "custom"}, m)
	})

	s.Run("should ignore extra bytes from modified servers", func() {
		m, err := DecodeDeathMsg(append(append(payload{}, valid...), 1, 0, 0, 0))
		s.Require().NoError(err)
		s.Equal("ak47", m.Weapon)
	})

	s.Run("should accept a missing terminator at the end", func() {
		m, err := DecodeDeathMsg([]byte{1, 2, 0, 'a', 'w', 'p'})
		s.Require().NoError(err)
		s.Equal("awp", m.Weapon)
	})

	s.Run("should fail on every truncation", func() {
		for n := 0; n < 4; n++ {
			_, err := DecodeDeathMsg(valid[:n])
			s.Require().ErrorIs(err, ErrTruncated, "len %d", n)
		}
	})
}

func (s *MessagesSuite) TestTeamInfo() {
	for _, tc := range []struct {
		name string
		want Team
	}{
		{"TERRORIST", TeamTerrorist}, {"CT", TeamCT}, {"SPECTATOR", TeamSpectator},
		{"UNASSIGNED", TeamUnassigned}, {"weird", TeamUnassigned},
	} {
		s.Run("should map "+tc.name, func() {
			m, err := DecodeTeamInfo(payload{}.u8(5).str(tc.name))
			s.Require().NoError(err)
			s.Equal(uint8(5), m.Slot)
			s.Equal(tc.name, m.Team)
			s.Equal(tc.want, m.ID())
		})
	}

	s.Run("should fail when truncated", func() {
		_, err := DecodeTeamInfo([]byte{5})
		s.Require().ErrorIs(err, ErrTruncated)
		_, err = DecodeTeamInfo(nil)
		s.Require().ErrorIs(err, ErrTruncated)
	})

	s.Run("should ignore extra bytes", func() {
		m, err := DecodeTeamInfo(payload{}.u8(1).str("CT").u8(9))
		s.Require().NoError(err)
		s.Equal(TeamCT, m.ID())
	})
}

func (s *MessagesSuite) TestScoreInfo() {
	valid := payload{}.u8(4).i16(12).i16(-1).i16(0).i16(2)

	s.Run("should decode a valid message", func() {
		m, err := DecodeScoreInfo(valid)
		s.Require().NoError(err)
		s.Equal(ScoreInfo{Slot: 4, Frags: 12, Deaths: -1, TeamID: 2}, m)
		s.Equal(TeamCT, m.Team())
	})

	s.Run("should fail on truncation", func() {
		for n := 0; n < len(valid); n++ {
			_, err := DecodeScoreInfo(valid[:n])
			s.Require().ErrorIs(err, ErrTruncated, "len %d", n)
		}
	})

	s.Run("should ignore extra bytes", func() {
		_, err := DecodeScoreInfo(append(append(payload{}, valid...), 0xff))
		s.Require().NoError(err)
	})
}

func (s *MessagesSuite) TestScoreAttrib() {
	m, err := DecodeScoreAttrib([]byte{9, ScoreFlagDead | ScoreFlagVIP})
	s.Require().NoError(err)
	s.True(m.Dead())
	s.True(m.VIP())
	s.False(m.Bomb())
	s.False(m.DefKit())
	m, err = DecodeScoreAttrib([]byte{9, ScoreFlagBomb | ScoreFlagDefKit, 7})
	s.Require().NoError(err)
	s.True(m.Bomb())
	s.True(m.DefKit())

	_, err = DecodeScoreAttrib([]byte{9})
	s.Require().ErrorIs(err, ErrTruncated)
}

func (s *MessagesSuite) TestTextMsg() {
	s.Run("should decode a key only", func() {
		m, err := DecodeTextMsg(payload{}.u8(HudPrintCenter).str("#CTs_Win"))
		s.Require().NoError(err)
		s.Equal(TextMsg{Dest: HudPrintCenter, Text: "#CTs_Win"}, m)
		w, r, ok := m.RoundEnd()
		s.True(ok)
		s.Equal(TeamCT, w)
		s.Equal(ReasonCTsWin, r)
	})

	s.Run("should decode arguments", func() {
		m, err := DecodeTextMsg(
			payload{}.u8(HudPrintCenter).str("#Game_will_restart_in").str("3").str("SECONDS"))
		s.Require().NoError(err)
		s.Equal(2, m.ArgCount)
		s.Equal("3", m.Args[0])
		s.Equal("SECONDS", m.Args[1])
	})

	s.Run("should cap strings at five", func() {
		m, err := DecodeTextMsg(
			payload{}.u8(3).str("a").str("b").str("c").str("d").str("e").str("f"),
		)
		s.Require().NoError(err)
		s.Equal(4, m.ArgCount)
		s.Equal("e", m.Args[3])
	})

	s.Run("should accept a dest only payload", func() {
		m, err := DecodeTextMsg([]byte{2})
		s.Require().NoError(err)
		s.Equal(uint8(2), m.Dest)
		s.Empty(m.Text)
	})

	s.Run("should fail on an empty payload", func() {
		_, err := DecodeTextMsg(nil)
		s.Require().ErrorIs(err, ErrTruncated)
	})
}

func (s *MessagesSuite) TestSendAudio() {
	valid := payload{}.u8(0).str("%!MRAD_terwin").i16(100)

	s.Run("should decode a valid message", func() {
		m, err := DecodeSendAudio(valid)
		s.Require().NoError(err)
		s.Equal(SendAudio{Code: "%!MRAD_terwin", Pitch: 100}, m)
	})

	s.Run("should fail on truncation", func() {
		for _, n := range []int{0, 1, 5, len(valid) - 1} {
			_, err := DecodeSendAudio(valid[:n])
			s.Require().ErrorIs(err, ErrTruncated, "len %d", n)
		}
	})

	s.Run("should ignore extra bytes", func() {
		_, err := DecodeSendAudio(append(append(payload{}, valid...), 1))
		s.Require().NoError(err)
	})
}

func (s *MessagesSuite) TestSmallMessages() {
	s.Run("RoundTime", func() {
		m, err := DecodeRoundTime(payload{}.i16(115))
		s.Require().NoError(err)
		s.Equal(int16(115), m.Seconds)

		_, err = DecodeRoundTime([]byte{1})
		s.Require().ErrorIs(err, ErrTruncated)
		_, err = DecodeRoundTime([]byte{1, 0, 9})
		s.Require().NoError(err)
	})

	s.Run("ResetHUD and BombPickup accept anything", func() {
		_, err := DecodeResetHUD(nil)
		s.Require().NoError(err)
		_, err = DecodeBombPickup([]byte{1, 2})
		s.Require().NoError(err)
	})

	s.Run("Health", func() {
		m, err := DecodeHealth([]byte{87})
		s.Require().NoError(err)
		s.Equal(uint8(87), m.HP)

		_, err = DecodeHealth(nil)
		s.Require().ErrorIs(err, ErrTruncated)
	})

	s.Run("Money", func() {
		m, err := DecodeMoney(payload{}.i32(16000).u8(1))
		s.Require().NoError(err)
		s.Equal(Money{Amount: 16000, Track: true}, m)

		_, err = DecodeMoney(payload{}.i32(1))
		s.Require().ErrorIs(err, ErrTruncated)
	})

	s.Run("StatusValue", func() {
		m, err := DecodeStatusValue(payload{}.u8(2).i16(-5))
		s.Require().NoError(err)
		s.Equal(StatusValue{Flag: 2, Value: -5}, m)

		_, err = DecodeStatusValue([]byte{2, 0})
		s.Require().ErrorIs(err, ErrTruncated)
	})

	s.Run("BombDrop", func() {
		m, err := DecodeBombDrop(payload{}.i16(80).i16(-16).i16(4).u8(BombFlagPlanted))
		s.Require().NoError(err)
		s.Equal(BombDrop{X: 10, Y: -2, Z: 0.5, Flag: 1}, m)
		s.True(m.Planted())

		_, err = DecodeBombDrop(make([]byte, 6))
		s.Require().ErrorIs(err, ErrTruncated)
	})
}

type RoundEndSuite struct{ suite.Suite }

func TestRoundEndSuite(t *testing.T) { suite.Run(t, new(RoundEndSuite)) }

func (s *RoundEndSuite) TestTextKeys() {
	for _, tc := range []struct {
		key    string
		winner Team
		reason RoundEndReason
	}{
		{"#Terrorists_Win", TeamTerrorist, ReasonTerroristsWin},
		{"#CTs_Win", TeamCT, ReasonCTsWin},
		{"#Round_Draw", TeamUnassigned, ReasonDraw},
		{"#Target_Bombed", TeamTerrorist, ReasonTargetBombed},
		{"#Bomb_Defused", TeamCT, ReasonBombDefused},
		{"#All_Hostages_Rescued", TeamCT, ReasonAllHostagesRescued},
		{"#Target_Saved", TeamCT, ReasonTargetSaved},
		{"#Hostages_Not_Rescued", TeamTerrorist, ReasonHostagesNotRescued},
		{"#Terrorists_Escaped", TeamTerrorist, ReasonTerroristsEscaped},
		{"#CTs_PreventEscape", TeamCT, ReasonCTsPreventEscape},
		{"#VIP_Escaped", TeamCT, ReasonVIPEscaped},
		{"#VIP_Assassinated", TeamTerrorist, ReasonVIPAssassinated},
		{"#Escaping_Terrorists_Neutralized", TeamCT, ReasonEscapingTerroristsNeutralized},
		{"#VIP_Not_Escaped", TeamTerrorist, ReasonVIPNotEscaped},
		{"#Terrorists_Not_Escaped", TeamCT, ReasonTerroristsNotEscaped},
		{"#Game_Commencing", TeamUnassigned, ReasonGameCommencing},
		{"#Game_will_restart_in", TeamUnassigned, ReasonGameRestart},
	} {
		s.Run("should map "+tc.key, func() {
			w, r, ok := RoundEndFromTextMsg(tc.key)
			s.True(ok)
			s.Equal(tc.winner, w)
			s.Equal(tc.reason, r)
		})
	}

	s.Run("should reject unknown keys", func() {
		_, _, ok := RoundEndFromTextMsg("#Fire_in_the_hole")
		s.False(ok)
	})

	s.Run("should flag score resets", func() {
		s.True(ReasonGameCommencing.ResetsScores())
		s.True(ReasonGameRestart.ResetsScores())
		s.False(ReasonCTsWin.ResetsScores())
	})
}

func (s *RoundEndSuite) TestSendAudio() {
	w, r, ok := RoundEndFromSendAudio("%!MRAD_terwin")
	s.True(ok)
	s.Equal(TeamTerrorist, w)
	s.Equal(ReasonTerroristsWin, r)
	w, r, ok = RoundEndFromSendAudio("%!MRAD_ctwin")
	s.True(ok)
	s.Equal(TeamCT, w)
	s.Equal(ReasonCTsWin, r)
	_, r, ok = RoundEndFromSendAudio("%!MRAD_rounddraw")
	s.True(ok)
	s.Equal(ReasonDraw, r)

	_, _, ok = RoundEndFromSendAudio("%!MRAD_GO")
	s.False(ok)
}

type TeamSuite struct{ suite.Suite }

func TestTeamSuite(t *testing.T) { suite.Run(t, new(TeamSuite)) }

func (s *TeamSuite) TestRoundTrip() {
	for _, t := range []Team{TeamTerrorist, TeamCT, TeamSpectator, TeamUnassigned} {
		s.Equal(t, ParseTeam(t.String()))
		s.Equal(t, TeamFromID(int16(t)))
	}

	s.Equal(TeamUnassigned, TeamFromID(99))
}

func (s *TeamSuite) TestNames() {
	s.Len(Names(), 13)
}

func FuzzDecoders(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte(payload{}.u8(3).u8(7).u8(1).str("ak47")))
	f.Add([]byte(payload{}.u8(4).str("#Game_will_restart_in").str("3").str("SECONDS")))
	f.Add([]byte(payload{}.u8(0).str("%!MRAD_ctwin").i16(100)))
	f.Add([]byte(payload{}.u8(4).i16(12).i16(-1).i16(0).i16(2)))
	f.Fuzz(func(_ *testing.T, b []byte) {
		_, _ = DecodeDeathMsg(b)
		_, _ = DecodeTeamInfo(b)
		_, _ = DecodeScoreInfo(b)
		_, _ = DecodeScoreAttrib(b)
		_, _ = DecodeTextMsg(b)
		_, _ = DecodeSendAudio(b)
		_, _ = DecodeRoundTime(b)
		_, _ = DecodeHealth(b)
		_, _ = DecodeMoney(b)
		_, _ = DecodeStatusValue(b)
		_, _ = DecodeBombDrop(b)
	})
}

func FuzzDeathMsg(f *testing.F) {
	f.Add([]byte(payload{}.u8(3).u8(7).u8(1).str("ak47")))
	f.Add([]byte{1, 2, 3})
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := DecodeDeathMsg(b)
		if err == nil && len(b) < 4 {
			t.Fatalf("decoded %+v from %d bytes", m, len(b))
		}
	})
}

func FuzzTextMsg(f *testing.F) {
	f.Add([]byte(payload{}.u8(4).str("#CTs_Win")))
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := DecodeTextMsg(b)
		if err == nil && (m.ArgCount < 0 || m.ArgCount > MaxTextMsgArgs) {
			t.Fatalf("bad arg count %d", m.ArgCount)
		}
	})
}

func BenchmarkDeathMsg(b *testing.B) {
	p := payload{}.u8(3).u8(7).u8(1).str("ak47")

	b.ReportAllocs()
	b.SetBytes(int64(len(p)))

	for b.Loop() {
		if _, err := DecodeDeathMsg(p); err != nil {
			b.Fatal(err)
		}
	}
}

func (s *MessagesSuite) TestDeathMsgDoesNotAllocateForKnownWeapons() {
	p := payload{}.u8(3).u8(7).u8(1).str("awp")
	allocs := testing.AllocsPerRun(100, func() { _, _ = DecodeDeathMsg(p) })
	s.Zero(allocs)
}
