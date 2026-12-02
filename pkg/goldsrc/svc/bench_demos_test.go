//go:build demos

package svc

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
)

func largestDemo(b *testing.B) (string, int64) {
	b.Helper()
	dir := os.Getenv("CS16_DEMO_DIR")
	if dir == "" {
		b.Skip("CS16_DEMO_DIR is not set")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.dem"))
	if err != nil || len(paths) == 0 {
		b.Skipf("no demos in %s", dir)
	}
	var best string
	var size int64
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && fi.Size() > size { //nolint:gosec // test reads demo paths from the operator's CS16_DEMO_DIR
			best, size = p, fi.Size()
		}
	}
	return best, size
}

// BenchmarkParseLargestDemo streams the largest demo through the frame reader and the svc
// parser, asking only for DeathMsg. It reports MB/s of demo file.
func BenchmarkParseLargestDemo(b *testing.B) {
	path, size := largestDemo(b)
	b.SetBytes(size)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		kills := benchParse(b, path)
		if kills == 0 {
			b.Fatal("no DeathMsg seen")
		}
	}
}

func benchParse(b *testing.B, path string) int {
	b.Helper()
	f, err := os.Open(path) //nolint:gosec // test reads demo paths from the operator's CS16_DEMO_DIR
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		b.Fatal(err)
	}
	h, _, err := demo.ReadHeader(f, info.Size())
	if err != nil {
		b.Fatal(err)
	}
	if _, err := f.Seek(demo.HeaderSize, io.SeekStart); err != nil {
		b.Fatal(err)
	}
	kills := 0
	p := NewParser(Hooks{
		WantUserMessage: func(name string) bool { return name == "DeathMsg" },
		UserMessage:     func(string, []byte) { kills++ },
	})
	fr := demo.NewFrameReader(f, h)
	for fr.Next() {
		if n := fr.Frame().Net; n != nil {
			if err := p.Parse(n.Msg); err != nil {
				b.Fatal(err)
			}
		}
	}
	if err := fr.Err(); err != nil {
		b.Fatal(err)
	}
	return kills
}

// BenchmarkFrameReaderLargestDemo is the baseline: reading the frames without decoding them.
func BenchmarkFrameReaderLargestDemo(b *testing.B) {
	path, size := largestDemo(b)
	b.SetBytes(size)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f, err := os.Open(path) //nolint:gosec // test reads demo paths from the operator's CS16_DEMO_DIR
		if err != nil {
			b.Fatal(err)
		}
		h, _, err := demo.ReadHeader(f, size)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := f.Seek(demo.HeaderSize, io.SeekStart); err != nil {
			b.Fatal(err)
		}
		fr := demo.NewFrameReader(f, h)
		for fr.Next() {
		}
		_ = f.Close()
	}
}
