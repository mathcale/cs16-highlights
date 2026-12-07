package svc

import (
	"bytes"
	"fmt"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/delta"
)

const (
	protocolVersion = 48
	maxEntityBits   = 11
	maxClientsLimit = 32
)

type userMessage struct {
	used bool
	want bool
	size int
	name string
}

// entityDescs caches the descriptions the entity decoders use, so the hot path avoids map
// lookups. They are rebound whenever the server (re)sends a description of that name.
type entityDescs struct {
	state      *delta.Description
	player     *delta.Description
	custom     *delta.Description
	clientData *delta.Description
	weaponData *delta.Description
	event      *delta.Description
}

// Parser decodes the frames of one demo. It is not safe for concurrent use.
type Parser struct {
	hooks  Hooks
	r      bitio.Reader
	msg    []byte
	deltas *delta.Registry
	descs  entityDescs
	users  [256]userMessage

	maxClients int
	instanced  int
	serverTime float32

	frames uint64
	bytes  uint64
	counts [256]uint64
}

type handler func(p *Parser) error

// NewParser returns a Parser with no delta descriptions and no user messages registered.
func NewParser(h Hooks) *Parser {
	return &Parser{hooks: h, deltas: delta.NewRegistry()}
}

// Stats returns a copy of the message counters.
func (p *Parser) Stats() Stats {
	return Stats{Frames: p.frames, Bytes: p.bytes, Messages: p.counts}
}

// Deltas returns the registry of delta descriptions the server has sent so far.
func (p *Parser) Deltas() *delta.Registry { return p.deltas }

// MaxClients is the client count of the current server, 0 before svc_serverinfo.
func (p *Parser) MaxClients() int { return p.maxClients }

// ServerTime is the last svc_time value.
func (p *Parser) ServerTime() float32 { return p.serverTime }

// UserMessages lists the registered user messages in id order.
func (p *Parser) UserMessages() []UserMessageInfo {
	var out []UserMessageInfo

	for id := range p.users {
		if u := &p.users[id]; u.used {
			out = append(out, UserMessageInfo{ID: id, Size: u.size, Name: u.name})
		}
	}

	return out
}

// Parse decodes one frame payload. Frames must be passed in demo order since later frames
// depend on the state earlier ones set up. Errors are *MessageError and say which message
// failed; after an error the parser state is unreliable and the demo should be abandoned.
func (p *Parser) Parse(msg []byte) error {
	p.msg = msg
	p.r.Reset(msg)
	p.frames++

	p.bytes += uint64(len(msg))
	for p.r.BitsLeft() >= 8 {
		start := p.r.BytePos()
		id := int(p.r.ReadUint8())
		p.counts[id]++

		var err error
		if id <= LastEngineMessage {
			err = handlers[id](p)
		} else {
			err = p.userMessage(id)
		}

		if err == nil {
			err = p.r.Err()
		}

		if err != nil {
			return &MessageError{ID: id, Name: p.messageName(id), Offset: start, Err: err}
		}
	}

	return nil
}

func (p *Parser) messageName(id int) string {
	if id <= LastEngineMessage {
		return names[id]
	}

	if u := &p.users[id&0xff]; u.used {
		return u.name
	}

	return "unregistered user message"
}

func (p *Parser) userMessage(id int) error {
	u := &p.users[id&0xff]
	if !u.used {
		return ErrUnknownMessage
	}

	size := u.size
	if size < 0 {
		size = int(p.r.ReadUint8())
	}

	data := p.r.ReadBytes(size)
	if u.want && p.hooks.UserMessage != nil && p.r.Err() == nil {
		p.hooks.UserMessage(u.name, data)
	}

	return nil
}

// skipString consumes a zero-terminated string without allocating. A missing terminator at
// the end of the frame ends the string, as the engine does.
func (p *Parser) skipString() {
	if p.r.Err() != nil {
		return
	}

	pos := p.r.BytePos()
	if pos > len(p.msg) {
		p.r.Skip(1)

		return
	}

	i := bytes.IndexByte(p.msg[pos:], 0)
	if i < 0 {
		p.r.Skip(len(p.msg) - pos)

		return
	}

	p.r.Skip(i + 1)
}

func fixed(n int) handler {
	return func(p *Parser) error {
		p.r.Skip(n)

		return nil
	}
}

func fixedThenString(n int) handler {
	return func(p *Parser) error {
		p.r.Skip(n)
		p.skipString()

		return nil
	}
}

func stringThenFixed(n int) handler {
	return func(p *Parser) error {
		p.skipString()
		p.r.Skip(n)

		return nil
	}
}

func unsupported(_ *Parser) error {
	return fmt.Errorf("%w: id %d is not valid in protocol 48", ErrBadMessage, MsgBad)
}

var handlers = [LastEngineMessage + 1]handler{
	MsgBad:                 unsupported,
	MsgNop:                 fixed(0),
	MsgDisconnect:          fixedThenString(0),
	MsgEvent:               (*Parser).event,
	MsgVersion:             fixed(4),
	MsgSetView:             (*Parser).setView,
	MsgSound:               (*Parser).sound,
	MsgTime:                (*Parser).time,
	MsgPrint:               (*Parser).print,
	MsgStuffText:           fixedThenString(0),
	MsgSetAngle:            fixed(6),
	MsgServerInfo:          (*Parser).serverInfo,
	MsgLightStyle:          fixedThenString(1),
	MsgUpdateUserInfo:      (*Parser).updateUserInfo,
	MsgDeltaDescription:    (*Parser).deltaDescription,
	MsgClientData:          (*Parser).clientData,
	MsgStopSound:           fixed(2),
	MsgPings:               (*Parser).pings,
	MsgParticle:            fixed(11),
	MsgDamage:              fixed(0),
	MsgSpawnStatic:         (*Parser).spawnStatic,
	MsgEventReliable:       (*Parser).eventReliable,
	MsgSpawnBaseline:       (*Parser).spawnBaseline,
	MsgTempEntity:          (*Parser).tempEntity,
	MsgSetPause:            fixed(1),
	MsgSignOnNum:           fixed(1),
	MsgCenterPrint:         fixedThenString(0),
	MsgKilledMonster:       fixed(0),
	MsgFoundSecret:         fixed(0),
	MsgSpawnStaticSound:    fixed(14),
	MsgIntermission:        fixed(0),
	MsgFinale:              fixedThenString(0),
	MsgCDTrack:             fixed(2),
	MsgRestore:             (*Parser).restore,
	MsgCutscene:            fixedThenString(0),
	MsgWeaponAnim:          fixed(2),
	MsgDecalName:           fixedThenString(1),
	MsgRoomType:            fixed(2),
	MsgAddAngle:            fixed(2),
	MsgNewUserMsg:          (*Parser).newUserMsg,
	MsgPacketEntities:      func(p *Parser) error { return p.packetEntities(false) },
	MsgDeltaPacketEntities: func(p *Parser) error { return p.packetEntities(true) },
	MsgChoke:               fixed(0),
	MsgResourceList:        (*Parser).resourceList,
	MsgNewMoveVars:         newMoveVars,
	MsgResourceRequest:     fixed(8),
	MsgCustomization:       (*Parser).customization,
	MsgCrosshairAngle:      fixed(2),
	MsgSoundFade:           fixed(4),
	MsgFileTxferFailed:     fixedThenString(0),
	MsgHLTV:                (*Parser).hltv,
	MsgDirector:            (*Parser).director,
	MsgVoiceInit:           stringThenFixed(1),
	MsgVoiceData:           (*Parser).voiceData,
	MsgSendExtraInfo:       stringThenFixed(1),
	MsgTimeScale:           fixed(4),
	MsgResourceLocation:    fixedThenString(0),
	MsgSendCvarValue:       fixedThenString(0),
	MsgSendCvarValue2:      fixedThenString(4),
}
