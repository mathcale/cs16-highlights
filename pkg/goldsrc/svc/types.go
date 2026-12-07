package svc

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrUnknownMessage means a message id is neither an engine message nor a registered user
	// message, which always means the stream is out of sync.
	ErrUnknownMessage = errors.New("svc: unknown message id")
	// ErrUnsupportedProtocol means svc_serverinfo announced a network protocol other than 48.
	ErrUnsupportedProtocol = errors.New("svc: unsupported network protocol")
	// ErrBadUserMessage means a svc_newusermsg registered an id that clashes with an engine
	// message.
	ErrBadUserMessage = errors.New("svc: bad user message registration")
	// ErrBadEntityHeader means a packet entities header could not be decoded.
	ErrBadEntityHeader = errors.New("svc: bad entity header")
	// ErrBadMessage means a message is structurally invalid.
	ErrBadMessage = errors.New("svc: malformed message")
)

// MessageError reports which message of a frame failed. Offset is the byte offset of the
// message id within the frame payload.
type MessageError struct {
	ID     int
	Name   string
	Offset int
	Err    error
}

func (e *MessageError) Error() string {
	return fmt.Sprintf("svc: message %d (%s) at byte offset %d: %v", e.ID, e.Name, e.Offset, e.Err)
}

func (e *MessageError) Unwrap() error { return e.Err }

// ServerInfo is the decoded svc_serverinfo, sent at the start of every map.
type ServerInfo struct {
	Protocol   int32
	SpawnCount int32
	// MapChecksum is the map CRC as sent. The server obfuscates it with the player number.
	MapChecksum   uint32
	ClientDLLHash [16]byte
	MaxClients    int
	// PlayerNum is the recorder's 0-based client index. The recorder's entity number, and the
	// 1-based slot used by messages such as DeathMsg and TeamInfo, is PlayerNum+1.
	PlayerNum int
	// Deathmatch is the coop/deathmatch byte (a Quake leftover).
	Deathmatch byte
	GameDir    string
	Hostname   string
	// MapFile is the map path as sent, for example "maps/de_dust2.bsp".
	MapFile string
	// MapName is MapFile without the directory and extension, for example "de_dust2".
	MapName  string
	MapCycle string
	Secure   bool
}

// RecorderSlot is the 1-based slot of the player who recorded the demo.
func (s ServerInfo) RecorderSlot() int { return s.PlayerNum + 1 }

// UserInfo is a decoded svc_updateuserinfo.
type UserInfo struct {
	// Slot is the 1-based client slot (the engine sends it 0-based). It is the entity number of
	// the player and the id user messages like DeathMsg use.
	Slot   int
	UserID int32
	// Info is the raw userinfo string, for example "\name\x\model\gign\...". It is empty when
	// the client disconnected.
	Info string
	Name string
	// Model is the player model, which maps to a team (see usermsg).
	Model string
	// SteamID is the value of the "*sid" key, empty when the server does not send it.
	SteamID string
	// HLTV is true for the HLTV proxy client.
	HLTV bool
	// CDKeyHash is the hashed CD key the client sent.
	CDKeyHash [16]byte
}

// Active reports whether the slot holds a connected player (non-empty info and name).
func (u UserInfo) Active() bool { return u.Info != "" && u.Name != "" }

// Hooks selects what the Parser reports. Every field is optional. Callbacks must not retain
// their arguments' backing memory (the data slice of UserMessage) after returning.
type Hooks struct {
	ServerInfo func(ServerInfo)
	UserInfo   func(UserInfo)
	// Time receives svc_time, the server clock in seconds. It is not the demo frame time.
	Time  func(float32)
	Print func(string)
	// SetView receives svc_setview, the entity the client camera follows (the recorder's own
	// entity, or the player being spectated).
	SetView func(entity int)
	// WantUserMessage is asked once per svc_newusermsg registration. Only wanted messages reach
	// UserMessage. When it is nil every user message is delivered.
	WantUserMessage func(name string) bool
	// UserMessage receives the payload of a wanted user message. data is only valid during the
	// call.
	UserMessage func(name string, data []byte)
}

// Stats counts what a Parser has seen.
type Stats struct {
	Frames uint64
	Bytes  uint64
	// Messages is the number of messages per id, engine and user messages alike.
	Messages [256]uint64
}

// Total is the number of messages of all ids.
func (s Stats) Total() uint64 {
	var n uint64
	for _, c := range s.Messages {
		n += c
	}

	return n
}

// UserMessageInfo describes a registered user message.
type UserMessageInfo struct {
	ID   int
	Size int // -1 for variable length messages
	Name string
}

// infoValue returns the value of key in a "\k\v\k\v" info string.
func infoValue(info, key string) string {
	info = strings.TrimPrefix(info, "\\")
	for info != "" {
		k, rest, found := strings.Cut(info, "\\")
		if !found {
			return ""
		}

		v, next, _ := strings.Cut(rest, "\\")
		if k == key {
			return v
		}

		info = next
	}

	return ""
}
