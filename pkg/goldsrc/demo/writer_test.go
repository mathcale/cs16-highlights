package demo

import (
	"bytes"
	"encoding/binary"
	"math"
)

// builder writes demos for the tests, mirroring the on-disk layout the reader parses.
type builder struct {
	bytes.Buffer
}

func (b *builder) u8(v uint8) { b.WriteByte(v) }

func (b *builder) i32(v int32) {
	var t [4]byte
	binary.LittleEndian.PutUint32(t[:], uint32(v))
	b.Write(t[:])
}

func (b *builder) u16(v uint16) {
	var t [2]byte
	binary.LittleEndian.PutUint16(t[:], v)
	b.Write(t[:])
}

func (b *builder) f32(v float32) { b.i32(int32(math.Float32bits(v))) }

func (b *builder) vec3(v [3]float32) {
	for _, f := range v {
		b.f32(f)
	}
}

func (b *builder) pad(n int) { b.Write(make([]byte, n)) }

func (b *builder) cstr(s string, size int) {
	t := make([]byte, size)
	copy(t, s)
	b.Write(t)
}

func (b *builder) header(h Header) {
	b.Write(magic[:])
	b.i32(h.DemoProtocol)
	b.i32(h.NetProtocol)
	b.cstr(h.MapName, 260)
	b.cstr(h.GameDir, 260)
	b.i32(int32(h.MapChecksum))
	b.i32(h.DirectoryOffset)
}

func (b *builder) frameHead(t FrameType, time float32, index int32) {
	b.u8(uint8(t))
	b.f32(time)
	b.i32(index)
}

func (b *builder) demoInfo(d DemoInfo) {
	b.f32(d.Timestamp)
	p := d.RefParams
	b.vec3(p.ViewOrigin)
	b.vec3(p.ViewAngles)
	b.vec3(p.Forward)
	b.vec3(p.Right)
	b.vec3(p.Up)
	b.f32(p.FrameTime)
	b.f32(p.Time)
	for _, v := range []int32{p.Intermission, p.Paused, p.Spectator, p.OnGround, p.WaterLevel} {
		b.i32(v)
	}
	b.vec3(p.SimVel)
	b.vec3(p.SimOrg)
	b.vec3(p.ViewHeight)
	b.f32(p.IdealPitch)
	b.vec3(p.ClViewAngles)
	b.i32(p.Health)
	b.vec3(p.CrosshairAngle)
	b.f32(p.ViewSize)
	b.vec3(p.PunchAngle)
	for _, v := range []int32{
		p.MaxClients, p.ViewEntity, p.PlayerNum, p.MaxEntities, p.DemoPlayback, p.Hardware,
		p.Smoothing, p.PtrCmd, p.PtrMoveVars,
	} {
		b.i32(v)
	}
	for _, v := range p.Viewport {
		b.i32(v)
	}
	b.i32(p.NextView)
	b.i32(p.OnlyClientDraw)
	b.userCmd(d.UserCmd)
	b.moveVars(d.MoveVars)
	b.vec3(d.View)
	b.i32(d.ViewModel)
}

func (b *builder) userCmd(u UserCmd) {
	b.u16(uint16(u.LerpMsec))
	b.u8(u.Msec)
	b.pad(1)
	b.vec3(u.ViewAngles)
	b.f32(u.ForwardMove)
	b.f32(u.SideMove)
	b.f32(u.UpMove)
	b.u8(u.LightLevel)
	b.pad(1)
	b.u16(u.Buttons)
	b.u8(u.Impulse)
	b.u8(u.WeaponSelect)
	b.pad(2)
	b.i32(u.ImpactIndex)
	b.vec3(u.ImpactPosition)
}

func (b *builder) moveVars(m MoveVars) {
	for _, v := range []float32{
		m.Gravity, m.StopSpeed, m.MaxSpeed, m.SpectatorMaxSpeed, m.Accelerate, m.AirAccelerate,
		m.WaterAccelerate, m.Friction, m.EdgeFriction, m.WaterFriction, m.EntGravity, m.Bounce,
		m.StepSize, m.MaxVelocity, m.ZMax, m.WaveHeight,
	} {
		b.f32(v)
	}
	b.i32(m.Footsteps)
	b.Write(m.SkyName[:])
	b.f32(m.RollAngle)
	b.f32(m.RollSpeed)
	b.vec3(m.SkyColor)
	b.vec3(m.SkyVec)
}

func (b *builder) netFrame(t FrameType, time float32, index int32, n NetFrame) {
	b.frameHead(t, time, index)
	b.demoInfo(n.Info)
	for _, v := range []int32{
		n.IncomingSequence, n.IncomingAcknowledged, n.IncomingReliableAck,
		n.IncomingReliableSequence, n.OutgoingSequence, n.ReliableSequence,
		n.LastReliableSequence,
	} {
		b.i32(v)
	}
	b.i32(int32(len(n.Msg)))
	b.Write(n.Msg)
}

func (b *builder) simple(t FrameType, time float32, index int32) { b.frameHead(t, time, index) }

func (b *builder) console(time float32, index int32, cmd string) {
	b.frameHead(FrameConsoleCommand, time, index)
	b.cstr(cmd, consoleCommandSize)
}

func (b *builder) clientData(time float32, index int32, d ClientData) {
	b.frameHead(FrameClientData, time, index)
	b.vec3(d.Origin)
	b.vec3(d.ViewAngles)
	b.i32(d.WeaponBits)
	b.f32(d.FOV)
}

func (b *builder) event(time float32, index int32, e Event) {
	b.frameHead(FrameEvent, time, index)
	b.i32(e.Flags)
	b.i32(e.Index)
	b.f32(e.Delay)
	a := e.Args
	b.i32(a.Flags)
	b.i32(a.EntityIndex)
	b.vec3(a.Origin)
	b.vec3(a.Angles)
	b.vec3(a.Velocity)
	b.i32(a.Ducking)
	b.f32(a.FParam1)
	b.f32(a.FParam2)
	b.i32(a.IParam1)
	b.i32(a.IParam2)
	b.i32(a.BParam1)
	b.i32(a.BParam2)
}

func (b *builder) weaponAnim(time float32, index int32, w WeaponAnim) {
	b.frameHead(FrameWeaponAnim, time, index)
	b.i32(w.Anim)
	b.i32(w.Body)
}

func (b *builder) sound(time float32, index int32, s Sound) {
	b.frameHead(FrameSound, time, index)
	b.i32(s.Channel)
	b.i32(int32(len(s.Sample)))
	b.WriteString(s.Sample)
	b.f32(s.Attenuation)
	b.f32(s.Volume)
	b.i32(s.Flags)
	b.i32(s.Pitch)
}

func (b *builder) buffer(time float32, index int32, data []byte) {
	b.frameHead(FrameBuffer, time, index)
	b.i32(int32(len(data)))
	b.Write(data)
}

func (b *builder) directory(entries []DirEntry) {
	b.i32(int32(len(entries)))
	for _, e := range entries {
		b.i32(e.Type)
		b.cstr(e.Description, 64)
		b.i32(e.Flags)
		b.i32(e.CDTrack)
		b.f32(e.TrackTime)
		b.i32(e.FrameCount)
		b.i32(e.Offset)
		b.i32(e.FileLength)
	}
}

// demoFile is a complete demo: header, two segments of frames and a directory.
func demoFile(withDirectory bool) (data []byte, h Header) {
	h = Header{
		DemoProtocol: 5, NetProtocol: 48, MapName: "de_dust2", GameDir: "cstrike",
		MapChecksum: 0xdeadbeef,
	}
	var frames builder
	frames.simple(FrameDemoStart, 0, 0)
	frames.netFrame(FrameNetStart, 0.1, 1, NetFrame{Msg: []byte{1, 2, 3}})
	frames.simple(FrameNextSection, 0.2, 2)
	frames.netFrame(FrameNetMessage, 1, 3, NetFrame{Msg: []byte{4, 5}})
	frames.console(1.1, 4, "stop")
	frames.simple(FrameNextSection, 1.2, 5)

	if withDirectory {
		h.DirectoryOffset = int32(HeaderSize + frames.Len())
	}
	var b builder
	b.header(h)
	b.Write(frames.Bytes())
	if withDirectory {
		b.directory([]DirEntry{
			{Type: 0, Description: "LOADING", FrameCount: 3, Offset: HeaderSize},
			{Type: 1, Description: "Playback", FrameCount: 3, Offset: HeaderSize + 100},
		})
	}
	return b.Bytes(), h
}
