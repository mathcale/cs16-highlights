package svc

import (
	"fmt"
	"strings"
)

func (p *Parser) setView() error {
	e := int(p.r.ReadUint16())
	if p.hooks.SetView != nil && p.r.Err() == nil {
		p.hooks.SetView(e)
	}

	return nil
}

func (p *Parser) time() error {
	t := p.r.ReadFloat32()
	if p.r.Err() != nil {
		return nil
	}

	p.serverTime = t
	if p.hooks.Time != nil {
		p.hooks.Time(t)
	}

	return nil
}

func (p *Parser) print() error {
	if p.hooks.Print == nil {
		p.skipString()

		return nil
	}

	s := p.r.ReadString()
	if p.r.Err() == nil {
		p.hooks.Print(s)
	}

	return nil
}

// A new serverinfo starts a fresh signon (map change), so per-server state is reset.
// serverInfo layout (svc_serverdata): protocol, spawn count, map checksum, client dll md5,
// max clients, player number, coop flag, game dir, host name, map file, map cycle, secure.
func (p *Parser) serverInfo() error {
	r := &p.r
	si := ServerInfo{
		Protocol:    r.ReadInt32(),
		SpawnCount:  r.ReadInt32(),
		MapChecksum: r.ReadUint32(),
	}
	copy(si.ClientDLLHash[:], r.ReadBytes(len(si.ClientDLLHash)))
	si.MaxClients = int(r.ReadUint8())
	si.PlayerNum = int(r.ReadUint8())
	si.Deathmatch = r.ReadUint8()
	si.GameDir = r.ReadString()
	si.Hostname = r.ReadString()
	si.MapFile = r.ReadString()
	si.MapCycle = r.ReadString()

	si.Secure = r.ReadUint8() != 0
	if r.Err() != nil {
		return nil
	}

	if si.Protocol != protocolVersion {
		return fmt.Errorf("%w: %d", ErrUnsupportedProtocol, si.Protocol)
	}

	if si.MaxClients < 1 || si.MaxClients > maxClientsLimit {
		return fmt.Errorf("%w: max clients %d", ErrBadMessage, si.MaxClients)
	}

	si.MapName = strings.TrimSuffix(strings.TrimPrefix(si.MapFile, "maps/"), ".bsp")
	p.maxClients = si.MaxClients
	p.instanced = 0
	p.serverTime = 0

	p.users = [256]userMessage{}
	if p.hooks.ServerInfo != nil {
		p.hooks.ServerInfo(si)
	}

	return nil
}

func (p *Parser) updateUserInfo() error {
	r := &p.r
	slot := int(r.ReadUint8())
	id := r.ReadInt32()

	if p.hooks.UserInfo == nil {
		p.skipString()
		r.Skip(16)

		return nil
	}

	info := r.ReadString()
	u := UserInfo{Slot: slot + 1, UserID: id, Info: info}
	copy(u.CDKeyHash[:], r.ReadBytes(len(u.CDKeyHash)))

	if r.Err() != nil {
		return nil
	}

	u.Name = infoValue(info, "name")
	u.Model = infoValue(info, "model")
	u.SteamID = infoValue(info, "*sid")
	u.HLTV = infoValue(info, "*hltv") != ""
	p.hooks.UserInfo(u)

	return nil
}

// newUserMsg registers a user message: id, size (255 means variable length) and a 16 byte
// zero padded name.
func (p *Parser) newUserMsg() error {
	r := &p.r
	id := int(r.ReadUint8())
	size := int(r.ReadUint8())

	raw := r.ReadBytes(16)
	if r.Err() != nil {
		return nil
	}

	if id <= LastEngineMessage {
		return fmt.Errorf("%w: id %d is an engine message", ErrBadUserMessage, id)
	}

	if size == 255 {
		size = -1
	}

	n := 0
	for n < len(raw) && raw[n] != 0 {
		n++
	}

	u := userMessage{used: true, size: size, name: string(raw[:n])}

	switch {
	case p.hooks.WantUserMessage != nil:
		u.want = p.hooks.WantUserMessage(u.name)
	default:
		u.want = true
	}

	p.users[id] = u

	return nil
}

// restore: save name, then a count and that many map names.
func (p *Parser) restore() error {
	p.skipString()

	n := int(p.r.ReadUint8())
	for i := 0; i < n && p.r.Err() == nil; i++ {
		p.skipString()
	}

	return nil
}

// spawnStatic is never sent by GoldSrc servers in practice; the layout is the Half-Life SDK
// one (also used by hlviewer.js).
func (p *Parser) spawnStatic() error {
	r := &p.r
	r.Skip(2 + 1 + 1 + 2 + 1)
	r.Skip(3 * (2 + 1))

	if r.ReadUint8() != 0 {
		r.Skip(1 + 3 + 1)
	}

	return nil
}

// customization: player, resource type, name, index, size, flags, and a 16 byte md5 when the
// custom flag (4) is set.
func (p *Parser) customization() error {
	r := &p.r
	r.Skip(2)
	p.skipString()
	r.Skip(2 + 4)

	if r.ReadUint8()&4 != 0 {
		r.Skip(16)
	}

	return nil
}

const (
	hltvStatus = 1
	hltvListen = 2
)

func (p *Parser) hltv() error {
	switch p.r.ReadUint8() {
	case hltvStatus:
		p.r.Skip(4 + 2 + 2 + 4 + 4 + 2)
	case hltvListen:
		p.skipString()
	}

	return nil
}

func (p *Parser) director() error {
	p.r.Skip(int(p.r.ReadUint8()))

	return nil
}

func (p *Parser) voiceData() error {
	p.r.Skip(1)
	p.r.Skip(int(p.r.ReadUint16()))

	return nil
}

// newMoveVars: sixteen floats, the footsteps byte, five more floats, the sky colour and sky
// vector (six floats) and the sky name.
func newMoveVars(p *Parser) error {
	p.r.Skip(16*4 + 1 + 2*4 + 6*4)
	p.skipString()

	return nil
}
