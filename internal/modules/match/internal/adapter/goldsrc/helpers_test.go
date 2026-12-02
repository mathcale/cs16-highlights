package goldsrc

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/svc"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/usermsg"
)

const (
	netFrameFixed = 9 + 436 + 7*4 + 4
	varSize       = 255
)

func cat(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func u8(v ...byte) []byte { return v }

func u16(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }

func u32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func zstr(s string) []byte { return append([]byte(s), 0) }

func fixedName(s string) []byte {
	b := make([]byte, 16)
	copy(b, s)
	return b
}

// demoBuilder writes demos with the on-disk layout the frame reader parses: a header without
// a directory, then frames.
type demoBuilder struct {
	bytes.Buffer
	index int32
}

func newDemo(protocol int32) *demoBuilder {
	b := &demoBuilder{}
	b.Write([]byte{'H', 'L', 'D', 'E', 'M', 'O', 0, 0})
	b.Write(u32(uint32(protocol))) //nolint:gosec // test protocol numbers are small
	b.Write(u32(48))
	b.Write(make([]byte, 260+260+4+4))
	return b
}

func (b *demoBuilder) head(t demo.FrameType, at float32) {
	b.WriteByte(byte(t))
	b.Write(u32(math.Float32bits(at)))
	b.Write(u32(uint32(b.index))) //nolint:gosec // test frame counts are small
	b.index++
}

func (b *demoBuilder) net(t demo.FrameType, at float32, msgs ...[]byte) *demoBuilder {
	msg := cat(msgs...)
	b.head(t, at)
	b.Write(make([]byte, netFrameFixed-9-4))
	b.Write(u32(uint32(len(msg)))) //nolint:gosec // test messages are small
	b.Write(msg)
	return b
}

func (b *demoBuilder) demoStart(at float32) *demoBuilder {
	b.head(demo.FrameDemoStart, at)
	return b
}

func (b *demoBuilder) nextSection(at float32) *demoBuilder {
	b.head(demo.FrameNextSection, at)
	return b
}

func (b *demoBuilder) bytes() []byte { return b.Bytes() }

func serverInfoMsg(player byte, mapFile string) []byte {
	return cat(
		u8(svc.MsgServerInfo), u32(48), u32(7), u32(0xdeadbeef), make([]byte, 16),
		u8(32, player, 1), zstr("cstrike"), zstr("host"), zstr(mapFile), zstr("cycle"), u8(0),
	)
}

// userMsgIDs are the ids the fixtures register the user messages under.
var userMsgIDs = map[string]byte{
	usermsg.NameDeathMsg: 100, usermsg.NameTeamInfo: 101, usermsg.NameScoreInfo: 102,
	usermsg.NameTextMsg: 103, usermsg.NameSendAudio: 104, usermsg.NameRoundTime: 105,
	usermsg.NameResetHUD: 106, usermsg.NameHealth: 107,
}

func registerMsgs() []byte {
	var out []byte
	for name, id := range userMsgIDs {
		size := byte(varSize)
		if name == usermsg.NameResetHUD {
			size = 0
		}
		out = append(out, cat(u8(svc.MsgNewUserMsg, id, size), fixedName(name))...)
	}
	return out
}

func userMsg(name string, payload []byte) []byte {
	if name == usermsg.NameResetHUD {
		return u8(userMsgIDs[name])
	}
	return cat(u8(userMsgIDs[name], byte(len(payload))), payload) //nolint:gosec // test payloads are small
}

func userInfoMsg(slot0 byte, id uint32, info string) []byte {
	return cat(u8(svc.MsgUpdateUserInfo, slot0), u32(id), zstr(info), make([]byte, 16))
}

func deathMsg(killer, victim byte, hs bool, weapon string) []byte {
	h := byte(0)
	if hs {
		h = 1
	}
	return userMsg(usermsg.NameDeathMsg, cat(u8(killer, victim, h), zstr(weapon)))
}

func teamInfoMsg(slot byte, team string) []byte {
	return userMsg(usermsg.NameTeamInfo, cat(u8(slot), zstr(team)))
}

func scoreInfoMsg(slot byte, frags, deaths uint16) []byte {
	return userMsg(usermsg.NameScoreInfo, cat(u8(slot), u16(frags), u16(deaths), u16(0), u16(1)))
}

func textMsg(key string) []byte {
	return userMsg(usermsg.NameTextMsg, cat(u8(4), zstr(key)))
}

func audioMsg(code string) []byte {
	return userMsg(usermsg.NameSendAudio, cat(u8(0), zstr(code), u16(100)))
}

func roundTimeMsg(sec uint16) []byte { return userMsg(usermsg.NameRoundTime, u16(sec)) }

func resetHUDMsg() []byte { return userMsg(usermsg.NameResetHUD, nil) }

// collect streams the demo bytes and returns every event.
func collect(
	t *testing.T, data []byte, yield func(port.Event) error,
) ([]port.Event, error) {
	t.Helper()
	var events []port.Event
	src := New(func(string) (File, int64, error) {
		return nopFile{bytes.NewReader(data)}, int64(len(data)), nil
	})
	err := src.Stream(t.Context(), "x.dem", func(ev port.Event) error {
		events = append(events, ev)
		if yield != nil {
			return yield(ev)
		}
		return nil
	})
	return events, err
}

type nopFile struct{ io.ReaderAt }

func (nopFile) Close() error { return nil }
