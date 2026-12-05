// Package adapter implements the library ports. DemoReader is the only place that imports the
// goldsrc demo container reader.
package adapter

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
)

const ctxCheckEvery = 1 << 14

// DemoReader reads the header and, when the demo has a directory, trusts it. Only demos
// without a directory (recording not closed cleanly) have their frames scanned.
type DemoReader struct{}

func NewDemoReader() *DemoReader { return &DemoReader{} }

func (DemoReader) Read(
	ctx context.Context, src io.ReadSeeker, size int64,
) (domain.Metadata, error) {
	h, dir, err := demo.ReadHeader(&seekerAt{s: src}, size)
	switch {
	case errors.Is(err, demo.ErrUnsupportedProtocol):
		return headerMetadata(h), nil
	case errors.Is(err, demo.ErrBadMagic), errors.Is(err, demo.ErrShortHeader):
		return domain.Metadata{}, fmt.Errorf("%w: %w", domain.ErrNotADemo, err)
	case err != nil:
		return domain.Metadata{}, err
	}
	m := headerMetadata(h)
	m.Server = readServerName(src, h)
	if dir != nil {
		m.HasDirectory = true
		applyDirectory(&m, dir)
		return m, nil
	}
	if _, err := src.Seek(demo.HeaderSize, io.SeekStart); err != nil {
		return domain.Metadata{}, fmt.Errorf("seek frames: %w", err)
	}
	return m, scanFrames(ctx, src, h, &m)
}

func headerMetadata(h demo.Header) domain.Metadata {
	return domain.Metadata{
		Map:          h.MapName,
		GameDir:      h.GameDir,
		DemoProtocol: h.DemoProtocol,
		NetProtocol:  h.NetProtocol,
	}
}

// applyDirectory takes the last non-empty Playback entry: some demos carry an empty extra
// segment between LOADING and Playback, and one has only LOADING (no playback at all).
func applyDirectory(m *domain.Metadata, dir []demo.DirEntry) {
	for i := len(dir) - 1; i >= 0; i-- {
		if dir[i].Type == 0 || dir[i].FrameCount <= 0 {
			continue
		}
		m.PlaybackFrames = int(dir[i].FrameCount)
		m.Duration = seconds(dir[i].TrackTime)
		return
	}
}

// scanFrames sums playback time across restarts: a map change inside playback restarts frame
// time at 0, so the duration is the sum of every run, not the last frame time.
func scanFrames(
	ctx context.Context, src io.Reader, h demo.Header, m *domain.Metadata,
) error {
	fr := demo.NewFrameReader(src, h)
	var (
		total, last float32
		n           int
	)
	for fr.Next() {
		n++
		if n%ctxCheckEvery == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		f := fr.Frame()
		if f.Segment == 0 || f.Type == demo.FrameNextSection {
			continue
		}
		if f.Type == demo.FrameNetMessage {
			m.PlaybackFrames++
		}
		if f.Time < last {
			total += last
		}
		last = f.Time
	}
	m.Truncated = fr.Truncated()
	m.Duration = seconds(total + last)
	if err := fr.Err(); err != nil {
		return fmt.Errorf("scan frames: %w", err)
	}
	return nil
}

func seconds(s float32) time.Duration {
	if s <= 0 {
		return 0
	}
	return time.Duration(float64(s) * float64(time.Second))
}

// seekerAt gives ReadHeader random access over a plain ReadSeeker.
type seekerAt struct {
	mu sync.Mutex
	s  io.ReadSeeker
}

func (a *seekerAt) ReadAt(p []byte, off int64) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.s.Seek(off, io.SeekStart); err != nil {
		return 0, err
	}
	n, err := io.ReadFull(a.s, p)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		err = io.EOF
	}
	return n, err
}
