package demo

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	// MaxMessageLength is the largest sane network message length. Anything above it, or
	// below zero, means the frame layout is wrong.
	MaxMessageLength = 65536

	maxSampleLength = 4096
	maxBufferLength = 1 << 20
	// The read buffer must hold the largest frame: a buffer frame of maxBufferLength bytes.
	readBufferSize = 2 << 20
)

var (
	ErrBadFrameType = errors.New("demo: invalid frame type")
	ErrBadLength    = errors.New("demo: invalid frame length")
)

// FrameReader streams the frames of a demo. It reads every segment in order: a NextSection
// frame ends a segment and the next frame belongs to the following one.
//
// Reading stops cleanly at EOF, at the directory offset when the header has a valid one, or
// when a frame is cut short by EOF (Truncated reports true and Err stays nil). Malformed data
// stops it with an error that names the offset of the frame header.
type FrameReader struct {
	br       *bufio.Reader
	dirLimit int64
	pos      int64
	segment  int

	frame      Frame
	net        NetFrame
	clientData ClientData
	event      Event
	weaponAnim WeaponAnim
	sound      Sound
	command    string

	err       error
	truncated bool
	done      bool
}

// NewFrameReader returns a reader for the frames of a demo. r must be positioned right after
// the 544-byte header.
func NewFrameReader(r io.Reader, h Header) *FrameReader {
	return newFrameReader(r, h, readBufferSize)
}

func newFrameReader(r io.Reader, h Header, bufferSize int) *FrameReader {
	fr := &FrameReader{
		br:  bufio.NewReaderSize(r, bufferSize),
		pos: HeaderSize,
	}
	if h.DirectoryOffset > HeaderSize {
		fr.dirLimit = int64(h.DirectoryOffset)
	}

	return fr
}

// Next reads the next frame and reports whether there is one. It does not allocate in steady
// state.
func (fr *FrameReader) Next() bool {
	if fr.done {
		return false
	}

	if fr.dirLimit > 0 && fr.pos >= fr.dirLimit {
		fr.done = true

		return false
	}

	hdr, ok := fr.peek(frameHeaderSize)
	if !ok {
		return false
	}

	t := FrameType(hdr[0])
	if t > maxFrameType {
		return fr.fail(fmt.Errorf("%w: %d", ErrBadFrameType, hdr[0]))
	}

	fr.frame = Frame{
		Type:    t,
		Time:    (&cursor{hdr[1:]}).f32(),
		Index:   (&cursor{hdr[5:]}).i32(),
		Segment: fr.segment,
		Offset:  fr.pos,
	}

	total, ok := fr.parse(t)
	if !ok {
		return false
	}
	// Discard cannot fail: the bytes were peeked.
	_, _ = fr.br.Discard(total)

	fr.pos += int64(total)
	if t == FrameNextSection {
		fr.segment++
	}

	return true
}

// Frame returns the current frame. It is overwritten by the next call to Next.
func (fr *FrameReader) Frame() *Frame { return &fr.frame }

// Err returns the first malformed data or I/O error. It is nil at a clean end and for a
// truncated demo.
func (fr *FrameReader) Err() error { return fr.err }

// Truncated reports that the demo ended in the middle of a frame.
func (fr *FrameReader) Truncated() bool { return fr.truncated }

func (fr *FrameReader) parse(t FrameType) (int, bool) {
	switch t {
	case FrameNetStart, FrameNetMessage:
		return fr.parseNet()
	case FrameDemoStart, FrameNextSection:
		return frameHeaderSize, true
	case FrameConsoleCommand:
		return fr.parseConsoleCommand()
	case FrameClientData:
		return fr.parseClientData()
	case FrameEvent:
		return fr.parseEvent()
	case FrameWeaponAnim:
		return fr.parseWeaponAnim()
	case FrameSound:
		return fr.parseSound()
	default:
		return fr.parseBuffer()
	}
}

// payload returns the payload of a frame whose size is fixed.
func (fr *FrameReader) payload(size int) (cursor, bool) {
	p, ok := fr.peek(frameHeaderSize + size)
	if !ok {
		return cursor{}, false
	}

	return cursor{p[frameHeaderSize:]}, true
}

func (fr *FrameReader) parseClientData() (int, bool) {
	c, ok := fr.payload(clientDataSize)
	if !ok {
		return 0, false
	}

	c.decodeClientData(&fr.clientData)
	fr.frame.ClientData = &fr.clientData

	return frameHeaderSize + clientDataSize, true
}

func (fr *FrameReader) parseEvent() (int, bool) {
	c, ok := fr.payload(eventSize)
	if !ok {
		return 0, false
	}

	c.decodeEvent(&fr.event)
	fr.frame.Event = &fr.event

	return frameHeaderSize + eventSize, true
}

func (fr *FrameReader) parseWeaponAnim() (int, bool) {
	c, ok := fr.payload(weaponAnimSize)
	if !ok {
		return 0, false
	}

	fr.weaponAnim.Anim, fr.weaponAnim.Body = c.i32(), c.i32()
	fr.frame.WeaponAnim = &fr.weaponAnim

	return frameHeaderSize + weaponAnimSize, true
}

func (fr *FrameReader) parseNet() (int, bool) {
	p, ok := fr.peek(netFixedSize)
	if !ok {
		return 0, false
	}

	n := int32(binary.LittleEndian.Uint32(p[netLenOffset:]))
	if n < 0 || n > MaxMessageLength {
		return 0, fr.fail(fmt.Errorf("%w: network message length %d", ErrBadLength, n))
	}

	total := netFixedSize + int(n)
	if p, ok = fr.peek(total); !ok {
		return 0, false
	}

	(&cursor{p[frameHeaderSize:]}).decodeNet(&fr.net)
	fr.net.Msg = p[netFixedSize:total:total]
	fr.frame.Net = &fr.net

	return total, true
}

func (fr *FrameReader) parseConsoleCommand() (int, bool) {
	p, ok := fr.peek(frameHeaderSize + consoleCommandSize)
	if !ok {
		return 0, false
	}

	cmd := p[frameHeaderSize:]
	if i := bytes.IndexByte(cmd, 0); i >= 0 {
		cmd = cmd[:i]
	}

	fr.command = internString(fr.command, cmd)
	fr.frame.ConsoleCommand = fr.command

	return frameHeaderSize + consoleCommandSize, true
}

func (fr *FrameReader) parseSound() (int, bool) {
	p, ok := fr.peek(soundHeadSize)
	if !ok {
		return 0, false
	}

	n := int32(binary.LittleEndian.Uint32(p[soundHeadSize-4:]))
	if n < 0 || n > maxSampleLength {
		return 0, fr.fail(fmt.Errorf("%w: sound sample length %d", ErrBadLength, n))
	}

	total := soundHeadSize + int(n) + soundTailSize
	if p, ok = fr.peek(total); !ok {
		return 0, false
	}

	s := &fr.sound
	c := &cursor{p[frameHeaderSize:]}
	s.Channel = c.i32()
	c.skip(4)

	sample := c.b[:n]
	if i := bytes.IndexByte(sample, 0); i >= 0 {
		sample = sample[:i]
	}

	s.Sample = internString(s.Sample, sample)

	c.skip(int(n))
	s.Attenuation = c.f32()
	s.Volume = c.f32()
	s.Flags = c.i32()
	s.Pitch = c.i32()
	fr.frame.Sound = s

	return total, true
}

func (fr *FrameReader) parseBuffer() (int, bool) {
	p, ok := fr.peek(bufferHeadSize)
	if !ok {
		return 0, false
	}

	n := int32(binary.LittleEndian.Uint32(p[frameHeaderSize:]))
	if n < 0 || int(n) > fr.maxBuffer() {
		return 0, fr.fail(fmt.Errorf("%w: buffer length %d", ErrBadLength, n))
	}

	total := bufferHeadSize + int(n)
	if p, ok = fr.peek(total); !ok {
		return 0, false
	}

	fr.frame.Buffer = p[bufferHeadSize:total:total]

	return total, true
}

// maxBuffer is the largest buffer frame payload that fits in the read buffer.
func (fr *FrameReader) maxBuffer() int {
	return min(maxBufferLength, fr.br.Size()-bufferHeadSize)
}

// peek returns the next n bytes counted from the start of the frame. Hitting EOF before the
// first byte of a frame is the clean end of the demo, hitting it later means the last frame
// was cut short.
func (fr *FrameReader) peek(n int) ([]byte, bool) {
	p, err := fr.br.Peek(n)
	if err == nil {
		return p, true
	}

	fr.done = true
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		fr.truncated = len(p) > 0

		return nil, false
	}

	fr.err = fmt.Errorf("demo: read frame at offset %d: %w", fr.pos, err)

	return nil, false
}

func (fr *FrameReader) fail(err error) bool {
	fr.done = true
	fr.err = fmt.Errorf("demo: frame at offset %d: %w", fr.pos, err)

	return false
}
