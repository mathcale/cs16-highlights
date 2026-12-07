package svc

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/delta"
)

type bitWriter struct {
	buf  []byte
	nbit uint
}

func (w *bitWriter) bits(v uint32, n uint) {
	for i := uint(0); i < n; i++ {
		if w.nbit%8 == 0 {
			w.buf = append(w.buf, 0)
		}

		if v>>i&1 == 1 {
			w.buf[len(w.buf)-1] |= 1 << (w.nbit % 8)
		}

		w.nbit++
	}
}

func (w *bitWriter) align() { w.nbit = (w.nbit + 7) &^ 7 }

func (w *bitWriter) str(s string) {
	for i := 0; i < len(s); i++ {
		w.bits(uint32(s[i]), 8)
	}

	w.bits(0, 8)
}

func u8(vs ...byte) []byte { return vs }

func u16(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }

func u32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func cat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}

	return out
}

func zstr(s string) []byte { return append([]byte(s), 0) }

func fixedName(s string) []byte {
	b := make([]byte, 16)
	copy(b, s)

	return b
}

func serverInfoMsg(proto int32, maxClients, player byte, mapFile string) []byte {
	return cat(
		u8(MsgServerInfo), u32(uint32(proto)), u32(7), u32(0xdeadbeef), make([]byte, 16),
		u8(maxClients, player, 1), zstr("cstrike"), zstr("host"), zstr(mapFile), zstr("cycle"),
		u8(0),
	)
}

func newUserMsgMsg(id, size byte, name string) []byte {
	return cat(u8(MsgNewUserMsg, id, size), fixedName(name))
}

func deltaDescMsg(name string, fields []delta.Field) []byte {
	var w bitWriter
	for _, f := range fields {
		w.bits(1, 3)
		w.bits(0b1111111, 8)
		w.bits(f.Flags, 32)
		w.str(f.Name)
		w.bits(0, 16)
		w.bits(4, 8)
		w.bits(f.Bits, 8)
		w.bits(uint32(int32(f.Multiplier*4000)), 32)
		w.bits(uint32(int32(4000)), 32)
	}

	return cat(u8(MsgDeltaDescription), zstr(name), u16(uint16(len(fields))), w.buf)
}

type ParserSuite struct{ suite.Suite }

func TestParserSuite(t *testing.T) { suite.Run(t, new(ParserSuite)) }

func (s *ParserSuite) TestSimpleMessages() {
	s.Run("should deliver time, print and setview", func() {
		var (
			gotTime  float32
			gotPrint string
			gotView  int
		)

		p := NewParser(Hooks{
			Time:    func(t float32) { gotTime = t },
			Print:   func(str string) { gotPrint = str },
			SetView: func(e int) { gotView = e },
		})
		msg := cat(
			u8(MsgTime), u32(math.Float32bits(12.5)),
			u8(MsgPrint), zstr("hello"),
			u8(MsgSetView), u16(3),
		)
		s.Require().NoError(p.Parse(msg))
		s.InDelta(12.5, gotTime, 1e-6)
		s.Equal("hello", gotPrint)
		s.Equal(3, gotView)
		s.InDelta(12.5, p.ServerTime(), 1e-6)
		st := p.Stats()
		s.Equal(uint64(1), st.Frames)
		s.Equal(uint64(len(msg)), st.Bytes)
		s.Equal(uint64(3), st.Total())
		s.Equal(uint64(1), st.Messages[MsgPrint])
	})

	s.Run("should skip messages without hooks", func() {
		p := NewParser(Hooks{})
		msg := cat(
			u8(MsgNop), u8(MsgPrint), zstr("x"), u8(MsgStuffText), zstr("cmd"),
			u8(MsgSetAngle), make([]byte, 6), u8(MsgChoke), u8(MsgLightStyle, 1), zstr("aa"),
		)
		s.Require().NoError(p.Parse(msg))
		s.Equal(uint64(6), p.Stats().Total())
	})
}

func (s *ParserSuite) TestServerInfo() {
	s.Run("should decode serverinfo and expose the recorder slot", func() {
		var si ServerInfo

		p := NewParser(Hooks{ServerInfo: func(v ServerInfo) { si = v }})
		s.Require().NoError(p.Parse(serverInfoMsg(48, 20, 4, "maps/de_dust2.bsp")))
		s.Equal("de_dust2", si.MapName)
		s.Equal(20, si.MaxClients)
		s.Equal(5, si.RecorderSlot())
		s.Equal("cstrike", si.GameDir)
		s.Equal(20, p.MaxClients())
	})

	s.Run("should reject other protocols", func() {
		err := NewParser(Hooks{}).Parse(serverInfoMsg(47, 20, 0, "maps/a.bsp"))
		s.ErrorIs(err, ErrUnsupportedProtocol)
	})

	s.Run("should reject invalid max clients", func() {
		err := NewParser(Hooks{}).Parse(serverInfoMsg(48, 0, 0, "maps/a.bsp"))
		s.ErrorIs(err, ErrBadMessage)
	})

	s.Run("should reset the user message registry on a new serverinfo", func() {
		p := NewParser(Hooks{})
		s.Require().NoError(p.Parse(newUserMsgMsg(70, 1, "Foo")))
		s.Len(p.UserMessages(), 1)
		s.Require().NoError(p.Parse(serverInfoMsg(48, 8, 0, "maps/a.bsp")))
		s.Empty(p.UserMessages())
		s.Error(p.Parse(u8(70, 1)))
	})
}

func (s *ParserSuite) TestUpdateUserInfo() {
	s.Run("should decode name, model and steam id", func() {
		var u UserInfo

		p := NewParser(Hooks{UserInfo: func(v UserInfo) { u = v }})
		info := `\name\Bob\model\leet\*sid\76561190000000000`
		msg := cat(u8(MsgUpdateUserInfo, 2), u32(9), zstr(info), make([]byte, 16))
		s.Require().NoError(p.Parse(msg))
		s.Equal(3, u.Slot)
		s.Equal(int32(9), u.UserID)
		s.Equal("Bob", u.Name)
		s.Equal("leet", u.Model)
		s.Equal("76561190000000000", u.SteamID)
		s.True(u.Active())
	})

	s.Run("should skip without a hook", func() {
		msg := cat(u8(MsgUpdateUserInfo, 2), u32(9), zstr("a"), make([]byte, 16), u8(MsgNop))
		p := NewParser(Hooks{})
		s.Require().NoError(p.Parse(msg))
		s.Equal(uint64(1), p.Stats().Messages[MsgNop])
	})
}

func (s *ParserSuite) TestUserMessages() {
	s.Run("should deliver only wanted messages and ask once", func() {
		asked := map[string]int{}

		var (
			got  []string
			data []byte
		)

		p := NewParser(Hooks{
			WantUserMessage: func(n string) bool {
				asked[n]++

				return n == "DeathMsg"
			},
			UserMessage: func(n string, d []byte) {
				got = append(got, n)
				data = append(data[:0], d...)
			},
		})
		msg := cat(
			newUserMsgMsg(80, 3, "DeathMsg"), newUserMsgMsg(81, 2, "Other"),
			u8(80, 1, 2, 3), u8(81, 9, 9), u8(80, 4, 5, 6),
		)
		s.Require().NoError(p.Parse(msg))
		s.Equal([]string{"DeathMsg", "DeathMsg"}, got)
		s.Equal([]byte{4, 5, 6}, data)
		s.Equal(map[string]int{"DeathMsg": 1, "Other": 1}, asked)
	})

	s.Run("should deliver everything without a want hook", func() {
		n := 0
		p := NewParser(Hooks{UserMessage: func(string, []byte) { n++ }})
		s.Require().NoError(p.Parse(cat(newUserMsgMsg(80, 1, "A"), u8(80, 1), u8(80, 2))))
		s.Equal(2, n)
	})

	s.Run("should read the length of variable size messages", func() {
		var data []byte

		p := NewParser(Hooks{UserMessage: func(_ string, d []byte) { data = append(data, d...) }})
		msg := cat(newUserMsgMsg(90, 255, "TextMsg"), u8(90, 3, 7, 8, 9), u8(90, 0))
		s.Require().NoError(p.Parse(msg))
		s.Equal([]byte{7, 8, 9}, data)
		s.Equal([]UserMessageInfo{{ID: 90, Size: -1, Name: "TextMsg"}}, p.UserMessages())
	})

	s.Run("should keep the registry across frames", func() {
		n := 0
		p := NewParser(Hooks{UserMessage: func(string, []byte) { n++ }})
		s.Require().NoError(p.Parse(newUserMsgMsg(80, 1, "A")))
		s.Require().NoError(p.Parse(u8(80, 1)))
		s.Equal(1, n)
	})

	s.Run("should reject registering an engine message id", func() {
		err := NewParser(Hooks{}).Parse(newUserMsgMsg(10, 1, "A"))
		s.ErrorIs(err, ErrBadUserMessage)
	})
}

func (s *ParserSuite) TestTempEntity() {
	s.Run("should skip every known fixed size type", func() {
		for typ := 0; typ < teTable; typ++ {
			n := teSize[typ]
			if n < 0 {
				continue
			}

			msg := cat(u8(MsgTempEntity, byte(typ)), make([]byte, n), u8(MsgNop))
			p := NewParser(Hooks{})
			s.Require().NoError(p.Parse(msg), "type %d", typ)
			s.Equal(uint64(1), p.Stats().Messages[MsgNop], "type %d", typ)
		}
	})

	s.Run("should handle bsp decals with and without a model", func() {
		short := cat(u8(MsgTempEntity, teBSPDecal), make([]byte, 8), u16(0), u8(MsgNop))

		long := cat(u8(MsgTempEntity, teBSPDecal), make([]byte, 8), u16(5), u16(1), u8(MsgNop))
		for _, m := range [][]byte{short, long} {
			p := NewParser(Hooks{})
			s.Require().NoError(p.Parse(m))
			s.Equal(uint64(1), p.Stats().Messages[MsgNop])
		}
	})

	s.Run("should handle text messages with the fade effect", func() {
		for _, effect := range []byte{0, 2} {
			head := cat(u8(MsgTempEntity, teTextMessage, 1), u16(0), u16(0), u8(effect))

			msg := cat(head, make([]byte, 14))
			if effect == 2 {
				msg = cat(msg, u16(0))
			}

			msg = cat(msg, zstr("text"), u8(MsgNop))
			p := NewParser(Hooks{})
			s.Require().NoError(p.Parse(msg))
			s.Equal(uint64(1), p.Stats().Messages[MsgNop])
		}
	})

	s.Run("should reject unknown types", func() {
		err := NewParser(Hooks{}).Parse(u8(MsgTempEntity, 26))
		s.ErrorIs(err, ErrBadMessage)
	})
}

func (s *ParserSuite) TestBitMessages() {
	s.Run("should align after pings", func() {
		var w bitWriter
		w.bits(1, 1)
		w.bits(3, 24)
		w.bits(0, 1)
		w.align()

		p := NewParser(Hooks{})
		s.Require().NoError(p.Parse(cat(u8(MsgPings), w.buf, u8(MsgNop))))
		s.Equal(uint64(1), p.Stats().Messages[MsgNop])
	})

	s.Run("should register delta descriptions", func() {
		fields := []delta.Field{
			{Name: "a", Flags: delta.TypeInteger, Bits: 12, Multiplier: 1},
			{Name: "b", Flags: delta.TypeString, Bits: 8, Multiplier: 1},
		}
		p := NewParser(Hooks{})
		s.Require().NoError(p.Parse(cat(deltaDescMsg("thing_t", fields), u8(MsgNop))))
		d := p.Deltas().Lookup("thing_t")
		s.Require().NotNil(d)
		s.Equal(2, d.NumFields())
		s.Equal(uint64(1), p.Stats().Messages[MsgNop])
	})
}

func (s *ParserSuite) TestErrors() {
	s.Run("should reject unknown message ids", func() {
		err := NewParser(Hooks{}).Parse(u8(200))
		s.ErrorIs(err, ErrUnknownMessage)
	})

	s.Run("should report id, name and offset", func() {
		err := NewParser(Hooks{}).Parse(cat(u8(MsgNop, MsgNop), u8(MsgTime), u8(1)))

		var me *MessageError
		s.Require().ErrorAs(err, &me)
		s.Equal(MsgTime, me.ID)
		s.Equal(2, me.Offset)
		s.NotEmpty(me.Name)
		s.Contains(err.Error(), "byte offset 2")
	})

	s.Run("should fail on truncated messages", func() {
		for _, msg := range [][]byte{
			cat(u8(MsgSetView), u8(1)),
			cat(u8(MsgNewUserMsg, 80, 1), []byte("short")),
			cat(u8(MsgTempEntity, 0), make([]byte, 5)),
		} {
			s.Error(NewParser(Hooks{}).Parse(msg))
		}
	})

	s.Run("should accept an empty frame", func() {
		s.NoError(NewParser(Hooks{}).Parse(nil))
	})
}

func FuzzParser(f *testing.F) {
	f.Add([]byte{})
	f.Add(cat(u8(MsgTime), u32(1), u8(MsgPrint), zstr("a")))
	f.Add(serverInfoMsg(48, 8, 1, "maps/a.bsp"))
	f.Add(cat(newUserMsgMsg(80, 255, "DeathMsg"), u8(80, 2, 1, 2)))
	f.Add(cat(u8(MsgTempEntity, teTextMessage, 1), make([]byte, 20)))
	f.Add(deltaDescMsg("entity_state_t", []delta.Field{
		{Name: "a", Flags: delta.TypeInteger, Bits: 9, Multiplier: 1},
	}))
	f.Add(cat(u8(MsgPings, 0xff, 0xff, 0xff, 0xff), u8(MsgSpawnBaseline, 0xff, 0xff)))
	f.Add(cat(u8(MsgDeltaPacketEntities, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0xff)))
	f.Fuzz(func(_ *testing.T, data []byte) {
		p := NewParser(Hooks{})
		_ = p.Parse(cat(serverInfoMsg(48, 16, 0, "maps/a.bsp"), newUserMsgMsg(80, 255, "A")))
		_ = p.Parse(data)
		_ = p.Parse(data)
	})
}
