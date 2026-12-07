package usermsg

import (
	"bytes"
	"errors"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"
)

// ErrTruncated reports a payload that ends before the last expected field.
var ErrTruncated = errors.New("usermsg: truncated payload")

// cstring reads a zero terminated string without allocating and returns its bytes, which alias
// buf. It must be given the same buffer the reader was built on.
func cstring(r *bitio.Reader, buf []byte) []byte {
	if r.Err() != nil {
		return nil
	}

	rest := buf[r.BytePos():]
	if len(rest) == 0 {
		r.ReadBytes(1) // sets the sticky overflow error

		return nil
	}

	i := bytes.IndexByte(rest, 0)
	if i < 0 {
		return r.ReadBytes(len(rest))
	}

	return r.ReadBytes(i + 1)[:i]
}

func finish(name string, r *bitio.Reader) error {
	if r.Err() != nil {
		return wrapTruncated(name)
	}

	return nil
}

type truncatedError struct{ name string }

func (e truncatedError) Error() string { return "usermsg: " + e.name + ": truncated payload" }

func (e truncatedError) Is(target error) bool { return target == ErrTruncated }

func wrapTruncated(name string) error { return truncatedError{name: name} }
