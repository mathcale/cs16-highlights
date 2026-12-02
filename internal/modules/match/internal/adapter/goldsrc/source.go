// Package goldsrc implements the match event source on top of the GoldSrc demo decoder
// (pkg/goldsrc). It is the only place of the match module that knows the demo format.
package goldsrc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/svc"
)

const ctxCheckEvery = 1 << 12

// File is an opened demo.
type File interface {
	io.ReaderAt
	io.Closer
}

// Opener opens a demo and reports its size. A missing file wraps fs.ErrNotExist.
type Opener func(path string) (File, int64, error)

// OSOpener opens demos from the local filesystem.
func OSOpener(path string) (File, int64, error) {
	f, err := os.Open(path) //nolint:gosec // the caller chooses the demo path
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}

// Source implements port.EventSource.
type Source struct {
	open Opener
}

// New returns a Source reading demos through open (OSOpener when nil).
func New(open Opener) *Source {
	if open == nil {
		open = OSOpener
	}
	return &Source{open: open}
}

var _ port.EventSource = (*Source)(nil)

// Stream decodes the frames of type 0 and 1 in order with one svc.Parser per demo and yields
// the events the match module needs. Each serverinfo starts a match; its playback begins at
// the next DemoStart frame, and its times are relative to that frame.
func (src *Source) Stream(ctx context.Context, path string, yield func(port.Event) error) error {
	f, size, err := src.open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: %s", domain.ErrDemoNotFound, path)
		}
		return fmt.Errorf("open demo: %w", err)
	}
	defer func() { _ = f.Close() }()

	h, _, err := demo.ReadHeader(f, size)
	switch {
	case errors.Is(err, demo.ErrBadMagic), errors.Is(err, demo.ErrShortHeader):
		return fmt.Errorf("%w: %w", domain.ErrNotADemo, err)
	case errors.Is(err, demo.ErrUnsupportedProtocol):
		return fmt.Errorf("%w: %w", domain.ErrUnsupportedDemo, err)
	case err != nil:
		return fmt.Errorf("read header: %w", err)
	}
	body := io.NewSectionReader(f, demo.HeaderSize, size-demo.HeaderSize)
	return run(ctx, demo.NewFrameReader(body, h), yield)
}

func run(ctx context.Context, fr *demo.FrameReader, yield func(port.Event) error) error {
	s := &session{yield: yield}
	parser := svc.NewParser(s.hooks())
	for n := 0; fr.Next(); n++ {
		if n%ctxCheckEvery == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		f := fr.Frame()
		s.frame(f)
		if s.err == nil && f.Net != nil {
			if err := parser.Parse(f.Net.Msg); err != nil {
				s.fail(fmt.Errorf("%w: frame %d at offset %d: %w",
					domain.ErrCorruptDemo, f.Index, f.Offset, err))
			}
		}
		if s.err != nil {
			break
		}
	}
	if s.err == nil && fr.Err() != nil {
		s.fail(fmt.Errorf("%w: %w", domain.ErrCorruptDemo, fr.Err()))
	}
	s.endMatch(fr.Truncated())
	return s.err
}
