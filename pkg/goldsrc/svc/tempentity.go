package svc

import "fmt"

const (
	teBSPDecal    = 13
	teTextMessage = 29
	teUnknown     = -1
	teSpecial     = -2
	teTable       = 128
)

// teSize holds the number of bytes that follow the type byte of each svc_temp_entity type,
// per the Half-Life SDK (common/const.h TE_ constants and the engine message writers).
var teSize = func() [teTable]int8 {
	var t [teTable]int8
	for i := range t {
		t[i] = teUnknown
	}

	for typ, n := range map[int]int8{
		0: 24, 1: 20, 2: 6, 3: 11, 4: 6, 5: 10, 6: 12, 7: 17, 8: 16, 9: 6, 10: 6, 11: 6,
		12: 8, 14: 9, 15: 19, 17: 10, 18: 16, 19: 24, 20: 24, 21: 24, 22: 10, 23: 11,
		24: 16, 25: 19, 27: 12, 28: 16, 30: 17, 31: 17, 99: 2, 100: 10, 101: 14, 102: 12,
		103: 14, 104: 9, 105: 5, 106: 17, 107: 13, 108: 24, 109: 9, 110: 17, 111: 7,
		112: 10, 113: 19, 114: 19, 115: 12, 116: 7, 117: 7, 118: 9, 119: 16, 120: 18,
		121: 6, 122: 10, 123: 13, 124: 7, 125: 1, 126: 18, 127: 15,
	} {
		t[typ] = n
	}

	t[teBSPDecal] = teSpecial
	t[teTextMessage] = teSpecial

	return t
}()

func (p *Parser) tempEntity() error {
	r := &p.r

	typ := int(r.ReadUint8())
	if r.Err() != nil {
		return nil
	}

	if typ >= teTable || teSize[typ] == teUnknown {
		return fmt.Errorf("%w: temp entity type %d", ErrBadMessage, typ)
	}

	switch typ {
	case teBSPDecal:
		// position, decal index, entity, and the model index only when the entity is set
		r.Skip(6 + 2)

		if r.ReadUint16() != 0 {
			r.Skip(2)
		}
	case teTextMessage:
		p.textMessage()
	default:
		r.Skip(int(teSize[typ]))
	}

	return nil
}

// textMessage: channel, x, y, effect, two RGBA colours, fade in, fade out, hold, the effect
// time only for effect 2 (fade in/out), and the text.
func (p *Parser) textMessage() {
	r := &p.r
	r.Skip(1 + 2 + 2)
	effect := r.ReadUint8()
	r.Skip(8 + 6)

	if effect == 2 {
		r.Skip(2)
	}

	p.skipString()
}
