// Package demo reads the GoldSrc demo container (.dem): the 544-byte header, the directory and
// the frames, for demo protocol 5 and network protocol 48 (Counter-Strike 1.6). It does not
// decode the network messages inside a frame, it hands each payload out as bytes for the svc
// decoder.
//
// ReadHeader reads the header and the directory with random access. FrameReader then streams the
// frames sequentially from offset 544 through every segment, reusing all per-frame storage so
// that Next does not allocate in steady state.
//
// The frame layout was checked against two permissively licensed readers: skyrim/hlviewer.js
// (MIT, src/Replay/Replay.ts) and YaLTeR/hldemo-rs (MIT or Apache-2.0, src/parse/frame), and
// against the Half-Life SDK structs ref_params_t (common/ref_params.h), usercmd_t
// (common/usercmd.h) and movevars_t (pm_shared/pm_movevars.h).
package demo

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

const (
	// HeaderSize is the size of the file header, and the offset of the first frame.
	HeaderSize = 544
	// DirEntrySize is the size of one directory entry.
	DirEntrySize = 92
	// SupportedDemoProtocol is the only demo protocol this package reads.
	SupportedDemoProtocol = 5

	maxDirEntries = 1024
	maxCStringLen = 260
)

var (
	ErrBadMagic            = errors.New("demo: bad magic, not a GoldSrc demo")
	ErrUnsupportedProtocol = errors.New("demo: unsupported demo protocol")
	ErrShortHeader         = errors.New("demo: file shorter than the header")
)

var magic = [8]byte{'H', 'L', 'D', 'E', 'M', 'O', 0, 0}

// Header is the file header.
type Header struct {
	DemoProtocol    int32
	NetProtocol     int32
	MapName         string
	GameDir         string
	MapChecksum     uint32
	DirectoryOffset int32
}

// DirEntry is one directory entry, usually LOADING (type 0) and Playback (type 1).
type DirEntry struct {
	Type        int32
	Description string
	Flags       int32
	CDTrack     int32
	TrackTime   float32
	FrameCount  int32
	Offset      int32
	FileLength  int32
}

// ReadHeader reads the header and the directory of a demo of the given size. The directory is
// nil when it is missing or does not fit in the file (a recording that was not closed cleanly),
// which is not an error: FrameReader reads such demos sequentially.
func ReadHeader(r io.ReaderAt, size int64) (Header, []DirEntry, error) {
	var buf [HeaderSize]byte

	n, err := r.ReadAt(buf[:], 0)
	if n < HeaderSize {
		if err != nil && !errors.Is(err, io.EOF) {
			return Header{}, nil, fmt.Errorf("demo: read header: %w", err)
		}

		return Header{}, nil, ErrShortHeader
	}

	if !bytes.Equal(buf[:8], magic[:]) {
		return Header{}, nil, ErrBadMagic
	}

	le := binary.LittleEndian

	h := Header{
		DemoProtocol:    int32(le.Uint32(buf[8:])),
		NetProtocol:     int32(le.Uint32(buf[12:])),
		MapName:         cString(buf[16:276]),
		GameDir:         cString(buf[276:536]),
		MapChecksum:     le.Uint32(buf[536:]),
		DirectoryOffset: int32(le.Uint32(buf[540:])),
	}
	if h.DemoProtocol != SupportedDemoProtocol {
		return h, nil, fmt.Errorf("%w: %d", ErrUnsupportedProtocol, h.DemoProtocol)
	}

	return h, readDirectory(r, size, h.DirectoryOffset), nil
}

func readDirectory(r io.ReaderAt, size int64, offset int32) []DirEntry {
	if offset <= HeaderSize || int64(offset)+4 > size {
		return nil
	}

	var cnt [4]byte
	if _, err := r.ReadAt(cnt[:], int64(offset)); err != nil {
		return nil
	}

	count := int32(binary.LittleEndian.Uint32(cnt[:]))
	if count <= 0 || count > maxDirEntries {
		return nil
	}

	if int64(offset)+4+int64(count)*DirEntrySize > size {
		return nil
	}

	raw := make([]byte, int(count)*DirEntrySize)
	if _, err := r.ReadAt(raw, int64(offset)+4); err != nil {
		return nil
	}

	le := binary.LittleEndian

	entries := make([]DirEntry, count)
	for i := range entries {
		b := raw[i*DirEntrySize:]
		entries[i] = DirEntry{
			Type:        int32(le.Uint32(b)),
			Description: cString(b[4:68]),
			Flags:       int32(le.Uint32(b[68:])),
			CDTrack:     int32(le.Uint32(b[72:])),
			TrackTime:   math.Float32frombits(le.Uint32(b[76:])),
			FrameCount:  int32(le.Uint32(b[80:])),
			Offset:      int32(le.Uint32(b[84:])),
			FileLength:  int32(le.Uint32(b[88:])),
		}
	}

	return entries
}

func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}

	if len(b) > maxCStringLen {
		b = b[:maxCStringLen]
	}

	return string(b)
}
