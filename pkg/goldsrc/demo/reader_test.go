package demo

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/suite"
)

type FrameReaderSuite struct {
	suite.Suite
}

func TestFrameReaderSuite(t *testing.T) { suite.Run(t, new(FrameReaderSuite)) }

func snapshot(f *Frame) Frame {
	c := *f
	if f.Net != nil {
		n := *f.Net
		n.Msg = bytes.Clone(n.Msg)
		c.Net = &n
	}

	if f.ClientData != nil {
		d := *f.ClientData
		c.ClientData = &d
	}

	if f.Event != nil {
		e := *f.Event
		c.Event = &e
	}

	if f.WeaponAnim != nil {
		w := *f.WeaponAnim
		c.WeaponAnim = &w
	}

	if f.Sound != nil {
		s := *f.Sound
		c.Sound = &s
	}

	c.Buffer = bytes.Clone(f.Buffer)

	return c
}

func readFrames(r io.Reader, h Header) ([]Frame, *FrameReader) {
	fr := NewFrameReader(r, h)

	var out []Frame
	for fr.Next() {
		out = append(out, snapshot(fr.Frame()))
	}

	return out, fr
}

func (s *FrameReaderSuite) body(data []byte) io.Reader {
	return bytes.NewReader(data[HeaderSize:])
}

func (s *FrameReaderSuite) TestSegmentsAndDirectory() {
	s.Run("should read all segments and stop at the directory offset", func() {
		data, _ := demoFile(true)
		h, dir, err := ReadHeader(bytes.NewReader(data), int64(len(data)))
		s.Require().NoError(err)
		s.Require().Len(dir, 2)
		s.Equal("Playback", dir[1].Description)

		frames, fr := readFrames(s.body(data), h)
		s.Require().NoError(fr.Err())
		s.False(fr.Truncated())
		s.Require().Len(frames, 6)

		segments := make([]int, len(frames))

		types := make([]FrameType, len(frames))
		for i, f := range frames {
			segments[i], types[i] = f.Segment, f.Type
		}

		s.Equal([]int{0, 0, 0, 1, 1, 1}, segments)
		s.Equal([]FrameType{
			FrameDemoStart, FrameNetStart, FrameNextSection, FrameNetMessage,
			FrameConsoleCommand, FrameNextSection,
		}, types)
		s.Equal(int64(HeaderSize), frames[0].Offset)
		s.Equal(int64(HeaderSize+9), frames[1].Offset)
		s.InDelta(1.1, frames[4].Time, 1e-6)
		s.Equal(int32(4), frames[4].Index)
		s.Equal("stop", frames[4].ConsoleCommand)
		s.Equal([]byte{4, 5}, frames[3].Net.Msg)
	})

	s.Run("should read a demo without directory to the end", func() {
		data, _ := demoFile(false)
		h, dir, err := ReadHeader(bytes.NewReader(data), int64(len(data)))
		s.Require().NoError(err)
		s.Nil(dir)

		frames, fr := readFrames(s.body(data), h)
		s.Require().NoError(fr.Err())
		s.False(fr.Truncated())
		s.Len(frames, 6)
	})

	s.Run("should stop at the directory offset even if more bytes follow", func() {
		data, h := demoFile(true)
		frames, fr := readFrames(s.body(data), h)
		s.Require().NoError(fr.Err())
		s.Len(frames, 6)
		s.False(fr.Next())
	})
}

func (s *FrameReaderSuite) TestFrameTypes() {
	info := DemoInfo{
		Timestamp: 12.5,
		RefParams: RefParams{
			ViewOrigin: [3]float32{1, 2, 3}, ViewAngles: [3]float32{4, 5, 6},
			Forward: [3]float32{7, 8, 9}, Right: [3]float32{10, 11, 12},
			Up: [3]float32{13, 14, 15}, FrameTime: 0.013, Time: 99.5,
			Intermission: 1, Paused: 2, Spectator: 3, OnGround: 4, WaterLevel: 5,
			SimVel: [3]float32{16, 17, 18}, SimOrg: [3]float32{19, 20, 21},
			ViewHeight: [3]float32{22, 23, 24}, IdealPitch: 25,
			ClViewAngles: [3]float32{26, 27, 28}, Health: 100,
			CrosshairAngle: [3]float32{29, 30, 31}, ViewSize: 120,
			PunchAngle: [3]float32{32, 33, 34}, MaxClients: 32, ViewEntity: 7,
			PlayerNum: 6, MaxEntities: 900, DemoPlayback: 1, Hardware: 1, Smoothing: 2,
			PtrCmd: 111, PtrMoveVars: 222, Viewport: [4]int32{0, 0, 1280, 720},
			NextView: 3, OnlyClientDraw: 4,
		},
		UserCmd: UserCmd{
			LerpMsec: -7, Msec: 13, ViewAngles: [3]float32{1, 2, 3}, ForwardMove: 400,
			SideMove: -400, UpMove: 5, LightLevel: 200, Buttons: 0x8001, Impulse: 100,
			WeaponSelect: 28, ImpactIndex: -1, ImpactPosition: [3]float32{6, 7, 8},
		},
		MoveVars: MoveVars{
			Gravity: 800, StopSpeed: 75, MaxSpeed: 320, SpectatorMaxSpeed: 500,
			Accelerate: 5, AirAccelerate: 10, WaterAccelerate: 10, Friction: 4,
			EdgeFriction: 2, WaterFriction: 1, EntGravity: 1, Bounce: 1, StepSize: 18,
			MaxVelocity: 2000, ZMax: 4096, WaveHeight: 0.5, Footsteps: 1, RollAngle: 2,
			RollSpeed: 200, SkyColor: [3]float32{1, 2, 3}, SkyVec: [3]float32{4, 5, 6},
		},
		View: [3]float32{9, 8, 7}, ViewModel: 42,
	}
	copy(info.MoveVars.SkyName[:], "desert")
	net := NetFrame{
		Info: info, IncomingSequence: 1, IncomingAcknowledged: 2, IncomingReliableAck: 3,
		IncomingReliableSequence: 4, OutgoingSequence: 5, ReliableSequence: 6,
		LastReliableSequence: 7, Msg: []byte("hello"),
	}
	cd := ClientData{
		Origin: [3]float32{1, 2, 3}, ViewAngles: [3]float32{4, 5, 6}, WeaponBits: 77, FOV: 90,
	}
	ev := Event{
		Flags: 1, Index: 2, Delay: 0.5,
		Args: EventArgs{
			Flags: 3, EntityIndex: 4, Origin: [3]float32{1, 2, 3}, Angles: [3]float32{4, 5, 6},
			Velocity: [3]float32{7, 8, 9}, Ducking: 1, FParam1: 1.5, FParam2: 2.5, IParam1: 6,
			IParam2: 7, BParam1: 8, BParam2: 9,
		},
	}
	wa := WeaponAnim{Anim: 5, Body: 6}
	snd := Sound{
		Channel: 2, Sample: "weapons/ak47-1.wav", Attenuation: 0.8, Volume: 1, Flags: 4,
		Pitch: 100,
	}
	buf := []byte{9, 8, 7, 6}

	var b builder
	b.netFrame(FrameNetStart, 1, 10, net)
	b.netFrame(FrameNetMessage, 2, 11, NetFrame{})
	b.simple(FrameDemoStart, 3, 12)
	b.console(4, 13, "say gg")
	b.clientData(5, 14, cd)
	b.event(6, 15, ev)
	b.weaponAnim(7, 16, wa)
	b.sound(8, 17, snd)
	b.buffer(9, 18, buf)
	b.simple(FrameNextSection, 10, 19)

	frames, fr := readFrames(&b, Header{})
	s.Require().NoError(fr.Err())
	s.Require().Len(frames, 10)

	s.Run("should decode the network frame", func() {
		f := frames[0]
		s.Equal(FrameNetStart, f.Type)
		s.Require().NotNil(f.Net)
		s.Equal(net, *f.Net)
		s.Equal("desert", f.Net.Info.MoveVars.SkyNameString())
		s.Equal(int32(10), f.Index)
	})

	s.Run("should decode an empty network message", func() {
		s.Equal(FrameNetMessage, frames[1].Type)
		s.Empty(frames[1].Net.Msg)
		s.Nil(frames[2].Net)
	})

	s.Run("should decode the other frame types", func() {
		s.Equal("say gg", frames[3].ConsoleCommand)
		s.Equal(cd, *frames[4].ClientData)
		s.Equal(ev, *frames[5].Event)
		s.Equal(wa, *frames[6].WeaponAnim)
		s.Equal(snd, *frames[7].Sound)
		s.Equal(buf, frames[8].Buffer)
		s.Equal(FrameNextSection, frames[9].Type)
		s.Equal(0, frames[9].Segment)

		for i, f := range frames[:9] {
			s.Equal(0, f.Segment, "frame %d", i)
		}
	})
}

func (s *FrameReaderSuite) TestTruncation() {
	data, _ := demoFile(false)
	body := data[HeaderSize:]

	s.Run("should report a cut last frame as truncated without error", func() {
		var b builder
		b.netFrame(FrameNetMessage, 1, 1, NetFrame{Msg: []byte{1, 2, 3}})

		full := b.Bytes()
		for cut := 1; cut < len(full); cut++ {
			raw := full[:len(full)-cut]
			frames, fr := readFrames(bytes.NewReader(raw), Header{})
			s.Require().NoError(fr.Err(), "cut %d", cut)
			s.True(fr.Truncated(), "cut %d", cut)
			s.Empty(frames, "cut %d", cut)
		}
	})

	s.Run("should keep the complete frames before the cut", func() {
		frames, fr := readFrames(bytes.NewReader(body[:len(body)-3]), Header{})
		s.Require().NoError(fr.Err())
		s.True(fr.Truncated())
		s.Len(frames, 5)
	})

	s.Run("should not report truncation at a frame boundary", func() {
		frames, fr := readFrames(bytes.NewReader(body), Header{})
		s.Require().NoError(fr.Err())
		s.False(fr.Truncated())
		s.Len(frames, 6)
	})

	s.Run("should report a cut variable payload as truncated", func() {
		var b builder
		b.sound(1, 1, Sound{Sample: "a/b.wav"})
		b.buffer(2, 2, make([]byte, 100))

		full := b.Bytes()
		for _, cut := range []int{1, 5, 17, 30, 60, len(full) - 40 - 1} {
			_, fr := readFrames(bytes.NewReader(full[:len(full)-cut]), Header{})
			s.Require().NoError(fr.Err(), "cut %d", cut)
			s.True(fr.Truncated(), "cut %d", cut)
		}
	})
}

func (s *FrameReaderSuite) TestMalformed() {
	s.Run("should reject a bad network message length", func() {
		for _, length := range []int32{-1, MaxMessageLength + 1, 1 << 30} {
			var b builder
			b.simple(FrameDemoStart, 0, 0)
			start := b.Len()
			b.netFrame(FrameNetMessage, 1, 1, NetFrame{})
			raw := b.Bytes()
			putI32(raw[start+netLenOffset:], length)

			frames, fr := readFrames(bytes.NewReader(raw), Header{})
			s.Require().Error(fr.Err(), "length %d", length)
			s.Require().ErrorIs(fr.Err(), ErrBadLength)
			s.Contains(fr.Err().Error(), "offset 553")
			s.Len(frames, 1)
			s.False(fr.Next())
		}
	})

	s.Run("should accept the maximum network message length", func() {
		var b builder
		b.netFrame(FrameNetMessage, 1, 1, NetFrame{Msg: make([]byte, MaxMessageLength)})
		frames, fr := readFrames(&b, Header{})
		s.Require().NoError(fr.Err())
		s.Require().Len(frames, 1)
		s.Len(frames[0].Net.Msg, MaxMessageLength)
	})

	s.Run("should reject an unknown frame type", func() {
		var b builder
		b.simple(FrameDemoStart, 0, 0)
		b.u8(10)
		b.pad(8)
		_, fr := readFrames(&b, Header{})
		s.Require().ErrorIs(fr.Err(), ErrBadFrameType)
		s.Contains(fr.Err().Error(), "offset 553")
	})

	s.Run("should reject bad sound and buffer lengths", func() {
		var snd builder
		snd.frameHead(FrameSound, 0, 0)
		snd.i32(1)
		snd.i32(-5)
		snd.pad(32)
		_, fr := readFrames(&snd, Header{})
		s.Require().ErrorIs(fr.Err(), ErrBadLength)

		var buf builder
		buf.frameHead(FrameBuffer, 0, 0)
		buf.i32(1 << 30)
		buf.pad(32)
		_, fr = readFrames(&buf, Header{})
		s.Require().ErrorIs(fr.Err(), ErrBadLength)
	})

	s.Run("should surface reader errors with the offset", func() {
		boom := errors.New("boom")
		r := io.MultiReader(bytes.NewReader(make([]byte, 5)), errReader{boom})
		_, fr := readFrames(r, Header{})
		s.Require().ErrorIs(fr.Err(), boom)
		s.Contains(fr.Err().Error(), "offset 544")
	})
}

func (s *FrameReaderSuite) TestNextDoesNotAllocate() {
	var b builder

	for i := range 1500 {
		idx := int32(i)
		b.netFrame(FrameNetMessage, float32(i), idx, NetFrame{Msg: bytes.Repeat([]byte{7}, 300)})
		b.console(float32(i), idx, "+attack")
		b.clientData(float32(i), idx, ClientData{FOV: 90})
		b.event(float32(i), idx, Event{})
		b.weaponAnim(float32(i), idx, WeaponAnim{})
		b.sound(float32(i), idx, Sound{Sample: "player/pl_step1.wav"})
		b.buffer(float32(i), idx, []byte{1, 2, 3})
		b.simple(FrameNextSection, float32(i), idx)
	}

	fr := NewFrameReader(bytes.NewReader(b.Bytes()), Header{})
	allocs := testing.AllocsPerRun(1, func() {
		for range 1000 {
			if !fr.Next() {
				s.T().Fatal("ran out of frames")
			}
		}
	})
	s.Zero(allocs)
	s.NoError(fr.Err())
}

func (s *FrameReaderSuite) TestFrameTypeString() {
	s.Equal("NetMessage", FrameNetMessage.String())
	s.Equal("Buffer", FrameBuffer.String())
	s.Equal("FrameType(42)", FrameType(42).String())
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

func putI32(b []byte, v int32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}
