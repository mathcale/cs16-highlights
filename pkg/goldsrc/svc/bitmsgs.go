package svc

import (
	"fmt"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/delta"
)

// Names of the delta descriptions the engine messages depend on.
const (
	descEntityState  = "entity_state_t"
	descPlayerState  = "entity_state_player_t"
	descCustomState  = "custom_entity_state_t"
	descClientData   = "clientdata_t"
	descWeaponData   = "weapon_data_t"
	descEvent        = "event_t"
	maxEventBits     = 10
	maxWeapons       = 64
	weaponIndexBits  = 6
	soundFlagVolume  = 1 << 0
	soundFlagAttn    = 1 << 1
	soundFlagLarge   = 1 << 2
	soundFlagPitch   = 1 << 3
	soundFlagBits    = 9
	resourceCountBit = 12
	resourceIndexBit = 12
	resourceSizeBits = 24
	flagCustomMD5    = 4
	modelBitsGS      = 10
	baselineEnd      = 1<<maxEntityBits - 1
	baselineEndBits  = 5
)

func (p *Parser) bindDescription(name string, d *delta.Description) {
	switch name {
	case descEntityState:
		p.descs.state = d
	case descPlayerState:
		p.descs.player = d
	case descCustomState:
		p.descs.custom = d
	case descClientData:
		p.descs.clientData = d
	case descWeaponData:
		p.descs.weaponData = d
	case descEvent:
		p.descs.event = d
	}
}

// deltaDescription: description name, field count (16 bit), then the fields in a bit-packed
// section encoded with the built-in meta description. A repeated description replaces the
// earlier one.
func (p *Parser) deltaDescription() error {
	r := &p.r
	name := r.ReadString()

	count := int(r.ReadUint16())
	if r.Err() != nil {
		return nil
	}

	d, err := p.deltas.ReadDescription(r, name, count)
	if err != nil {
		return err
	}

	r.EndBits()
	p.bindDescription(name, d)

	return nil
}

func (p *Parser) skipDelta(d *delta.Description, name string) error {
	if d == nil {
		return fmt.Errorf("%w: %s", delta.ErrNilDesc, name)
	}

	return d.Skip(&p.r)
}

// skipBits consumes n bits (n may exceed 32).
func (p *Parser) skipBits(n uint) {
	for ; n > 32; n -= 32 {
		p.r.ReadBits(32)
	}

	p.r.ReadBits(n)
}

func (p *Parser) skipBitString() {
	for p.r.Err() == nil && p.r.ReadBits(8) != 0 {
	}
}

// event: a bit-packed list of up to 31 events. Each has an index, optionally a packet entity
// index with an optional event_t delta, and an optional fire delay.
func (p *Parser) event() error {
	r := &p.r

	n := int(r.ReadBits(5))
	for i := 0; i < n && r.Err() == nil; i++ {
		r.ReadBits(maxEventBits)

		if r.ReadBit() {
			r.ReadBits(maxEntityBits)

			if r.ReadBit() {
				if err := p.skipDelta(p.descs.event, descEvent); err != nil {
					return err
				}
			}
		}

		if r.ReadBit() {
			r.ReadBits(16)
		}
	}

	r.EndBits()

	return nil
}

// eventReliable: event index, an event_t delta that is always present, and an optional delay.
func (p *Parser) eventReliable() error {
	r := &p.r
	r.ReadBits(maxEventBits)

	if err := p.skipDelta(p.descs.event, descEvent); err != nil {
		return err
	}

	if r.ReadBit() {
		r.ReadBits(16)
	}

	r.EndBits()

	return nil
}

// sound: 9 flag bits, optional volume and attenuation, channel, entity, sound index (8 or 16
// bits), an optional position, and an optional pitch.
func (p *Parser) sound() error {
	r := &p.r

	flags := r.ReadBits(soundFlagBits)
	if flags&soundFlagVolume != 0 {
		r.ReadBits(8)
	}

	if flags&soundFlagAttn != 0 {
		r.ReadBits(8)
	}

	r.ReadBits(3)
	r.ReadBits(maxEntityBits)

	if flags&soundFlagLarge != 0 {
		r.ReadBits(16)
	} else {
		r.ReadBits(8)
	}

	r.ReadBitVec3Coord()

	if flags&soundFlagPitch != 0 {
		r.ReadBits(8)
	}

	r.EndBits()

	return nil
}

// clientData: an optional delta sequence, a clientdata_t delta, then up to 64 weapon_data_t
// deltas each preceded by a continue bit and a weapon index.
func (p *Parser) clientData() error {
	r := &p.r
	if r.ReadBit() {
		r.ReadBits(8)
	}

	if err := p.skipDelta(p.descs.clientData, descClientData); err != nil {
		return err
	}

	for i := 0; i < maxWeapons; i++ {
		if !r.ReadBit() {
			break
		}

		r.ReadBits(weaponIndexBits)

		if err := p.skipDelta(p.descs.weaponData, descWeaponData); err != nil {
			return err
		}
	}

	r.EndBits()

	return nil
}

// pings: entries of a continue bit, slot (5 bits), ping (12 bits) and loss (7 bits).
func (p *Parser) pings() error {
	r := &p.r
	for r.Err() == nil && r.ReadBit() {
		r.ReadBits(5 + 12 + 7)
	}

	r.EndBits()

	return nil
}

// resourceList: a bit-packed list of resources followed by the consistency list.
func (p *Parser) resourceList() error {
	r := &p.r

	n := int(r.ReadBits(resourceCountBit))
	for i := 0; i < n && r.Err() == nil; i++ {
		r.ReadBits(4)
		p.skipBitString()
		p.skipBits(resourceIndexBit + resourceSizeBits)

		flags := r.ReadBits(3)
		if flags&flagCustomMD5 != 0 {
			p.skipBits(128)
		}

		if r.ReadBit() {
			p.skipBits(256)
		}
	}

	if r.ReadBit() {
		for r.Err() == nil && r.ReadBit() {
			if r.ReadBit() {
				r.ReadBits(5)
			} else {
				r.ReadBits(modelBitsGS)
			}
		}
	}

	r.EndBits()

	return nil
}

const (
	entityTypeBeam = 2
	extraBaseBits  = 6
)

func (p *Parser) isPlayer(num int) bool { return num >= 1 && num <= p.maxClients }

func (p *Parser) entityDesc(num int, custom bool) (*delta.Description, string) {
	switch {
	case custom:
		return p.descs.custom, descCustomState
	case p.isPlayer(num):
		return p.descs.player, descPlayerState
	}

	return p.descs.state, descEntityState
}

// spawnBaseline: entities until an all-ones 16 bit marker, each an entity number, a 2 bit type
// and an entity delta, then up to 63 extra "instanced" baselines. The extra count changes the
// layout of later entity headers.
func (p *Parser) spawnBaseline() error {
	r := &p.r
	for r.Err() == nil {
		num := int(r.ReadBits(maxEntityBits))
		if num == baselineEnd {
			if r.ReadBits(baselineEndBits) == 1<<baselineEndBits-1 {
				break
			}

			return fmt.Errorf("%w: baseline entity %d", ErrBadMessage, num)
		}

		custom := r.ReadBits(2)&entityTypeBeam != 0

		d, name := p.entityDesc(num, custom)
		if err := p.skipDelta(d, name); err != nil {
			return err
		}
	}

	p.instanced = int(r.ReadBits(extraBaseBits))
	for i := 0; i < p.instanced && r.Err() == nil; i++ {
		if err := p.skipDelta(p.descs.state, descEntityState); err != nil {
			return err
		}
	}

	r.EndBits()

	return nil
}

type entityHeader struct {
	num    int
	remove bool
	custom bool
	end    bool
}

// header reads one entity header. The engine peeks a 16 bit word and stops at zero; here the
// bits are consumed field by field and an all-zero prefix is read ahead to detect the end.
// Header layout, with the numbering relative to the previous entity (prev):
//
//	full update:  next-entity bit, else (0, relative 6 bits) or (1, absolute 11 bits)
//	delta update: remove bit, then (0, relative 6 bits) or (1, absolute 11 bits)
//
// followed, unless the entity is removed, by the custom bit, the instanced baseline index when
// the server sent instanced baselines, and for full updates an optional 6 bit offset.
func (p *Parser) header(isDelta bool, prev int) (entityHeader, error) {
	r := &p.r

	h := entityHeader{num: prev}
	if isDelta {
		h.remove = r.ReadBit()
	} else if r.ReadBit() {
		h.num++

		return p.headerTail(h, isDelta), nil
	}

	if r.ReadBit() {
		h.num = int(r.ReadBits(maxEntityBits))

		return p.headerTail(h, isDelta), nil
	}

	inc := int(r.ReadBits(6))
	if inc == 0 && !h.remove {
		if r.ReadBits(8) == 0 {
			h.end = true

			return h, nil
		}

		return h, fmt.Errorf("%w: zero entity increment", ErrBadEntityHeader)
	}

	h.num += inc

	return p.headerTail(h, isDelta), nil
}

func (p *Parser) headerTail(h entityHeader, isDelta bool) entityHeader {
	r := &p.r

	if h.remove {
		return h
	}

	h.custom = r.ReadBit()

	instanced := false
	if p.instanced > 0 {
		if instanced = r.ReadBit(); instanced {
			r.ReadBits(6)
		}
	}

	if !isDelta && !instanced && r.ReadBit() {
		r.ReadBits(6)
	}

	return h
}

// packetEntities decodes svc_packetentities (full) and svc_deltapacketentities. Both carry a
// 16 bit entity count, delta ones also the sequence they are relative to, then a bit-packed
// list of entity updates ended by a zero word. Values are not stored: a delta's length does
// not depend on the previous state.
func (p *Parser) packetEntities(isDelta bool) error {
	r := &p.r
	r.ReadUint16()

	if isDelta {
		r.ReadUint8()
	}

	num := 0
	for r.Err() == nil {
		h, err := p.header(isDelta, num)
		if err != nil {
			return err
		}

		if h.end {
			break
		}

		num = h.num
		if h.remove {
			continue
		}

		d, name := p.entityDesc(num, h.custom)
		if err := p.skipDelta(d, name); err != nil {
			return fmt.Errorf("entity %d: %w", num, err)
		}
	}

	r.EndBits()

	return nil
}
