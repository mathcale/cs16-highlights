// Package fixtures builds GoldSrc demo bytes for the library tests. It writes only the frame
// types the metadata reader cares about (network message, net start, demo start, next section).
package fixtures

import (
	"bytes"
	"encoding/binary"
	"math"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

const (
	headerSize = 544
	frameHead  = 9
	// netFrameSize is a network message frame with an empty message: frame header, demo info
	// (436), seven sequence numbers and the message length.
	netFrameSize = frameHead + 436 + 7*4 + 4
)

type frameKind uint8

const (
	kindNetStart   frameKind = 0
	kindNetMessage frameKind = 1
	kindDemoStart  frameKind = 2
)

type Frame struct {
	kind frameKind
	time float32
	msg  []byte
}

func Net(t float32) Frame      { return Frame{kind: kindNetMessage, time: t} }
func NetStart(t float32) Frame { return Frame{kind: kindNetStart, time: t} }

// NetMsg is a network message frame that carries msg.
func NetMsg(t float32, msg []byte) Frame { return Frame{kindNetMessage, t, msg} }

func DemoStart(t float32) Frame {
	return Frame{kind: kindDemoStart, time: t}
}

type segment struct {
	frames []Frame
}

type Demo struct {
	mapName      string
	gameDir      string
	demoProtocol int32
	netProtocol  int32
	segments     []segment
	directory    bool
	cut          int
}

func New() *Demo {
	return &Demo{mapName: "de_dust2", gameDir: "cstrike", demoProtocol: 5, netProtocol: 48}
}

func (d *Demo) Map(name string) *Demo      { d.mapName = name; return d }
func (d *Demo) GameDir(dir string) *Demo   { d.gameDir = dir; return d }
func (d *Demo) DemoProtocol(p int32) *Demo { d.demoProtocol = p; return d }
func (d *Demo) NetProtocol(p int32) *Demo  { d.netProtocol = p; return d }

// Segment appends a segment closed by a NextSection frame. The first one is LOADING.
func (d *Demo) Segment(frames ...Frame) *Demo {
	d.segments = append(d.segments, segment{frames: frames})
	return d
}

// WithDirectory writes the directory after the last segment and points the header at it.
func (d *Demo) WithDirectory() *Demo { d.directory = true; return d }

// Cut removes n bytes from the end, as a recording that stopped mid-frame.
func (d *Demo) Cut(n int) *Demo { d.cut = n; return d }

func (d *Demo) Bytes() []byte {
	var body bytes.Buffer
	entries := make([]entry, len(d.segments))
	for i, seg := range d.segments {
		entries[i] = entry{offset: headerSize + body.Len()}
		var last float32
		for j, f := range seg.frames {
			writeFrame(&body, f, j)
			if f.kind == kindNetMessage {
				entries[i].frames++
			}
			last = f.time
		}
		writeHead(&body, 5, last, len(seg.frames))
		entries[i].track = last
		entries[i].length = headerSize + body.Len() - entries[i].offset
	}

	var out bytes.Buffer
	dirOffset := 0
	if d.directory {
		dirOffset = headerSize + body.Len()
	}
	d.writeHeader(&out, dirOffset)
	out.Write(body.Bytes())
	if d.directory {
		writeDirectory(&out, entries)
	}
	b := out.Bytes()
	return b[:len(b)-min(d.cut, len(b))]
}

type entry struct {
	frames, offset, length int
	track                  float32
}

func (d *Demo) writeHeader(b *bytes.Buffer, dirOffset int) {
	b.Write([]byte{'H', 'L', 'D', 'E', 'M', 'O', 0, 0})
	putInt(b, int(d.demoProtocol))
	putInt(b, int(d.netProtocol))
	putCString(b, d.mapName, 260)
	putCString(b, d.gameDir, 260)
	putInt(b, 0)
	putInt(b, dirOffset)
}

func writeDirectory(b *bytes.Buffer, entries []entry) {
	putInt(b, len(entries))
	for i, e := range entries {
		typ, name := int32(1), "Playback"
		if i == 0 {
			typ, name = 0, "LOADING"
		}
		putInt(b, int(typ))
		putCString(b, name, 64)
		putInt(b, 0)
		putInt(b, 0)
		putU32(b, math.Float32bits(e.track))
		putInt(b, e.frames)
		putInt(b, e.offset)
		putInt(b, e.length)
	}
}

func writeFrame(b *bytes.Buffer, f Frame, index int) {
	writeHead(b, uint8(f.kind), f.time, index)
	if f.kind == kindDemoStart {
		return
	}
	b.Write(make([]byte, netFrameSize-frameHead-4))
	putInt(b, len(f.msg))
	b.Write(f.msg)
}

func writeHead(b *bytes.Buffer, typ uint8, t float32, index int) {
	b.WriteByte(typ)
	putU32(b, math.Float32bits(t))
	putInt(b, index)
}

func putU32(b *bytes.Buffer, v uint32) { b.Write(binary.LittleEndian.AppendUint32(nil, v)) }

func putInt(b *bytes.Buffer, v int) {
	putU32(b, uint32(v)) //nolint:gosec // fixture values are small and non-negative
}

func putCString(b *bytes.Buffer, s string, size int) {
	t := make([]byte, size)
	copy(t, s)
	b.Write(t)
}

// Frames returns n network message frames, one every step, starting at start.
func Frames(n int, start float32, step float32) []Frame {
	out := make([]Frame, n)
	for i := range out {
		out[i] = Net(start + float32(i)*step)
	}
	return out
}

// Info builds the domain.FileInfo of a demo that exists only in memory.
func Info(name string, size int64, modTime time.Time) domain.FileInfo {
	return domain.FileInfo{Path: "/demos/" + name, Name: name, Size: size, ModTime: modTime}
}

// ServerInfoMsg encodes an svc_serverinfo message (protocol 48) with the given hostname.
func ServerInfoMsg(hostname string) []byte {
	var b bytes.Buffer
	b.WriteByte(11)
	putInt(&b, 48)
	putInt(&b, 1)
	putInt(&b, 0)
	b.Write(make([]byte, 16))
	b.Write([]byte{16, 0, 1})
	for _, s := range []string{"cstrike", hostname, "maps/de_dust2.bsp", "mapcycle.txt"} {
		b.WriteString(s)
		b.WriteByte(0)
	}
	b.WriteByte(0)
	return b.Bytes()
}
