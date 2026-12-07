package demo

import (
	"encoding/binary"
	"math"
)

const (
	frameHeaderSize = 9

	demoInfoSize = 436
	// Seven sequence numbers and the message length follow the demo info.
	netFixedSize = frameHeaderSize + demoInfoSize + 7*4 + 4
	// netLenOffset is the offset of the message length inside a network message frame.
	netLenOffset = netFixedSize - 4

	consoleCommandSize = 64
	clientDataSize     = 32
	eventSize          = 84
	weaponAnimSize     = 8
	// A sound frame has a 4-byte channel and a 4-byte sample length before the sample, and four
	// 4-byte fields after it.
	soundHeadSize  = frameHeaderSize + 8
	soundTailSize  = 16
	bufferHeadSize = frameHeaderSize + 4
)

// cursor reads little endian values from the front of a slice that the caller already sized.
type cursor struct{ b []byte }

func (c *cursor) u32() uint32 {
	v := binary.LittleEndian.Uint32(c.b)
	c.b = c.b[4:]

	return v
}

func (c *cursor) i32() int32 { return int32(c.u32()) }

func (c *cursor) f32() float32 { return math.Float32frombits(c.u32()) }

func (c *cursor) u16() uint16 {
	v := binary.LittleEndian.Uint16(c.b)
	c.b = c.b[2:]

	return v
}

func (c *cursor) u8() uint8 {
	v := c.b[0]
	c.b = c.b[1:]

	return v
}

func (c *cursor) skip(n int) { c.b = c.b[n:] }

func (c *cursor) vec3(v *[3]float32) {
	v[0], v[1], v[2] = c.f32(), c.f32(), c.f32()
}

func (c *cursor) decodeNet(n *NetFrame) {
	c.decodeDemoInfo(&n.Info)
	n.IncomingSequence = c.i32()
	n.IncomingAcknowledged = c.i32()
	n.IncomingReliableAck = c.i32()
	n.IncomingReliableSequence = c.i32()
	n.OutgoingSequence = c.i32()
	n.ReliableSequence = c.i32()
	n.LastReliableSequence = c.i32()
	c.skip(4)
}

func (c *cursor) decodeDemoInfo(d *DemoInfo) {
	d.Timestamp = c.f32()
	c.decodeRefParams(&d.RefParams)
	c.decodeUserCmd(&d.UserCmd)
	c.decodeMoveVars(&d.MoveVars)
	c.vec3(&d.View)
	d.ViewModel = c.i32()
}

func (c *cursor) decodeRefParams(p *RefParams) {
	c.vec3(&p.ViewOrigin)
	c.vec3(&p.ViewAngles)
	c.vec3(&p.Forward)
	c.vec3(&p.Right)
	c.vec3(&p.Up)
	p.FrameTime = c.f32()
	p.Time = c.f32()
	p.Intermission = c.i32()
	p.Paused = c.i32()
	p.Spectator = c.i32()
	p.OnGround = c.i32()
	p.WaterLevel = c.i32()
	c.vec3(&p.SimVel)
	c.vec3(&p.SimOrg)
	c.vec3(&p.ViewHeight)
	p.IdealPitch = c.f32()
	c.vec3(&p.ClViewAngles)
	p.Health = c.i32()
	c.vec3(&p.CrosshairAngle)
	p.ViewSize = c.f32()
	c.vec3(&p.PunchAngle)
	p.MaxClients = c.i32()
	p.ViewEntity = c.i32()
	p.PlayerNum = c.i32()
	p.MaxEntities = c.i32()
	p.DemoPlayback = c.i32()
	p.Hardware = c.i32()
	p.Smoothing = c.i32()
	p.PtrCmd = c.i32()

	p.PtrMoveVars = c.i32()
	for i := range p.Viewport {
		p.Viewport[i] = c.i32()
	}

	p.NextView = c.i32()
	p.OnlyClientDraw = c.i32()
}

// decodeUserCmd skips the compiler padding of usercmd_t: one byte after msec, one after
// lightlevel and two after weaponselect.
func (c *cursor) decodeUserCmd(u *UserCmd) {
	u.LerpMsec = int16(c.u16())
	u.Msec = c.u8()
	c.skip(1)
	c.vec3(&u.ViewAngles)
	u.ForwardMove = c.f32()
	u.SideMove = c.f32()
	u.UpMove = c.f32()
	u.LightLevel = c.u8()
	c.skip(1)
	u.Buttons = c.u16()
	u.Impulse = c.u8()
	u.WeaponSelect = c.u8()
	c.skip(2)
	u.ImpactIndex = c.i32()
	c.vec3(&u.ImpactPosition)
}

func (c *cursor) decodeMoveVars(m *MoveVars) {
	m.Gravity = c.f32()
	m.StopSpeed = c.f32()
	m.MaxSpeed = c.f32()
	m.SpectatorMaxSpeed = c.f32()
	m.Accelerate = c.f32()
	m.AirAccelerate = c.f32()
	m.WaterAccelerate = c.f32()
	m.Friction = c.f32()
	m.EdgeFriction = c.f32()
	m.WaterFriction = c.f32()
	m.EntGravity = c.f32()
	m.Bounce = c.f32()
	m.StepSize = c.f32()
	m.MaxVelocity = c.f32()
	m.ZMax = c.f32()
	m.WaveHeight = c.f32()
	m.Footsteps = c.i32()
	copy(m.SkyName[:], c.b[:len(m.SkyName)])
	c.skip(len(m.SkyName))
	m.RollAngle = c.f32()
	m.RollSpeed = c.f32()
	c.vec3(&m.SkyColor)
	c.vec3(&m.SkyVec)
}

func (c *cursor) decodeClientData(d *ClientData) {
	c.vec3(&d.Origin)
	c.vec3(&d.ViewAngles)
	d.WeaponBits = c.i32()
	d.FOV = c.f32()
}

func (c *cursor) decodeEvent(e *Event) {
	e.Flags = c.i32()
	e.Index = c.i32()
	e.Delay = c.f32()
	a := &e.Args
	a.Flags = c.i32()
	a.EntityIndex = c.i32()
	c.vec3(&a.Origin)
	c.vec3(&a.Angles)
	c.vec3(&a.Velocity)
	a.Ducking = c.i32()
	a.FParam1 = c.f32()
	a.FParam2 = c.f32()
	a.IParam1 = c.i32()
	a.IParam2 = c.i32()
	a.BParam1 = c.i32()
	a.BParam2 = c.i32()
}

// internString returns prev when it equals b, so repeated values do not allocate.
func internString(prev string, b []byte) string {
	if prev == string(b) {
		return prev
	}

	return string(b)
}
