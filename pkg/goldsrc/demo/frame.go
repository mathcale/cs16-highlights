package demo

import "strconv"

// FrameType is the type byte of a frame header.
type FrameType uint8

const (
	// FrameNetStart is a network message frame written while the connection is set up.
	FrameNetStart FrameType = iota
	// FrameNetMessage is a regular network message frame.
	FrameNetMessage
	FrameDemoStart
	FrameConsoleCommand
	FrameClientData
	// FrameNextSection ends a segment.
	FrameNextSection
	FrameEvent
	FrameWeaponAnim
	FrameSound
	FrameBuffer

	maxFrameType = FrameBuffer
)

var frameTypeNames = [...]string{
	"NetStart", "NetMessage", "DemoStart", "ConsoleCommand", "ClientData", "NextSection",
	"Event", "WeaponAnim", "Sound", "Buffer",
}

func (t FrameType) String() string {
	if t > maxFrameType {
		return "FrameType(" + strconv.Itoa(int(t)) + ")"
	}

	return frameTypeNames[t]
}

// Frame is the current frame of a FrameReader. The reader owns it and overwrites it on every
// Next, including everything it points to: callers that keep data must copy it.
type Frame struct {
	Type FrameType
	Time float32
	// Index is the frame number from the frame header.
	Index int32
	// Segment is 0 for LOADING, 1 for Playback, and so on. A NextSection frame belongs to the
	// segment it ends.
	Segment int
	// Offset is the file offset of the frame header.
	Offset int64

	// Net is set for FrameNetStart and FrameNetMessage.
	Net            *NetFrame
	ConsoleCommand string
	ClientData     *ClientData
	Event          *Event
	WeaponAnim     *WeaponAnim
	Sound          *Sound
	// Buffer is the payload of a FrameBuffer frame, valid until the next call to Next.
	Buffer []byte
}

// NetFrame is a network message frame: the client state at that moment plus the raw message.
type NetFrame struct {
	Info                     DemoInfo
	IncomingSequence         int32
	IncomingAcknowledged     int32
	IncomingReliableAck      int32
	IncomingReliableSequence int32
	OutgoingSequence         int32
	ReliableSequence         int32
	LastReliableSequence     int32
	// Msg is the engine message payload (svc_* and user messages), valid until the next call to
	// Next.
	Msg []byte
}

// DemoInfo is the demo_info block of a network message frame (436 bytes).
type DemoInfo struct {
	Timestamp float32
	RefParams RefParams
	UserCmd   UserCmd
	MoveVars  MoveVars
	View      [3]float32
	ViewModel int32
}

// RefParams is ref_params_t from the Half-Life SDK (232 bytes). PtrCmd and PtrMoveVars are
// pointers in the recording process and carry no meaning.
type RefParams struct {
	ViewOrigin     [3]float32
	ViewAngles     [3]float32
	Forward        [3]float32
	Right          [3]float32
	Up             [3]float32
	FrameTime      float32
	Time           float32
	Intermission   int32
	Paused         int32
	Spectator      int32
	OnGround       int32
	WaterLevel     int32
	SimVel         [3]float32
	SimOrg         [3]float32
	ViewHeight     [3]float32
	IdealPitch     float32
	ClViewAngles   [3]float32
	Health         int32
	CrosshairAngle [3]float32
	ViewSize       float32
	PunchAngle     [3]float32
	MaxClients     int32
	ViewEntity     int32
	PlayerNum      int32
	MaxEntities    int32
	DemoPlayback   int32
	Hardware       int32
	Smoothing      int32
	PtrCmd         int32
	PtrMoveVars    int32
	Viewport       [4]int32
	NextView       int32
	OnlyClientDraw int32
}

// UserCmd is usercmd_t from the Half-Life SDK (52 bytes with its padding).
type UserCmd struct {
	LerpMsec       int16
	Msec           uint8
	ViewAngles     [3]float32
	ForwardMove    float32
	SideMove       float32
	UpMove         float32
	LightLevel     uint8
	Buttons        uint16
	Impulse        uint8
	WeaponSelect   uint8
	ImpactIndex    int32
	ImpactPosition [3]float32
}

// MoveVars is movevars_t from the Half-Life SDK (132 bytes).
type MoveVars struct {
	Gravity           float32
	StopSpeed         float32
	MaxSpeed          float32
	SpectatorMaxSpeed float32
	Accelerate        float32
	AirAccelerate     float32
	WaterAccelerate   float32
	Friction          float32
	EdgeFriction      float32
	WaterFriction     float32
	EntGravity        float32
	Bounce            float32
	StepSize          float32
	MaxVelocity       float32
	ZMax              float32
	WaveHeight        float32
	Footsteps         int32
	SkyName           [32]byte
	RollAngle         float32
	RollSpeed         float32
	SkyColor          [3]float32
	SkyVec            [3]float32
}

// SkyNameString returns the sky name without the trailing zero bytes.
func (m *MoveVars) SkyNameString() string { return cString(m.SkyName[:]) }

// ClientData is a FrameClientData payload (32 bytes).
type ClientData struct {
	Origin     [3]float32
	ViewAngles [3]float32
	WeaponBits int32
	FOV        float32
}

// Event is a FrameEvent payload (84 bytes).
type Event struct {
	Flags int32
	Index int32
	Delay float32
	Args  EventArgs
}

// EventArgs is event_args_t from the Half-Life SDK (72 bytes).
type EventArgs struct {
	Flags       int32
	EntityIndex int32
	Origin      [3]float32
	Angles      [3]float32
	Velocity    [3]float32
	Ducking     int32
	FParam1     float32
	FParam2     float32
	IParam1     int32
	IParam2     int32
	BParam1     int32
	BParam2     int32
}

// WeaponAnim is a FrameWeaponAnim payload (8 bytes).
type WeaponAnim struct {
	Anim int32
	Body int32
}

// Sound is a FrameSound payload: channel, length-prefixed sample name, then four 4-byte fields.
type Sound struct {
	Channel     int32
	Sample      string
	Attenuation float32
	Volume      float32
	Flags       int32
	Pitch       int32
}
