//go:build demos

package demo

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type DemoFilesSuite struct {
	suite.Suite
	dir string
}

func TestDemoFilesSuite(t *testing.T) { suite.Run(t, new(DemoFilesSuite)) }

func (s *DemoFilesSuite) SetupSuite() {
	s.dir = os.Getenv("CS16_DEMO_DIR")
	if s.dir == "" {
		s.T().Skip("CS16_DEMO_DIR is not set")
	}
}

func (s *DemoFilesSuite) demos() []string {
	s.T().Helper()
	paths, err := filepath.Glob(filepath.Join(s.dir, "*.dem"))
	s.Require().NoError(err)
	s.Require().NotEmpty(paths, "no demos in %s", s.dir)
	return paths
}

type demoStats struct {
	// netMessages counts FrameNetMessage frames per segment: that is what the directory counts.
	netMessages map[int]int32
	segments    int
	segStart    map[int]int64
	types       [maxFrameType + 1]int
	maxMsg      int
	truncated   bool
}

func readDemo(path string) (Header, []DirEntry, demoStats, error) {
	var st demoStats
	f, err := os.Open(path) //nolint:gosec // the demo directory comes from CS16_DEMO_DIR
	if err != nil {
		return Header{}, nil, st, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return Header{}, nil, st, err
	}
	h, dir, err := ReadHeader(f, info.Size())
	if err != nil {
		return h, dir, st, err
	}
	st.netMessages = map[int]int32{}
	st.segStart = map[int]int64{}
	var lastTime float32
	curSegment := 0
	fr := NewFrameReader(io.NewSectionReader(f, HeaderSize, info.Size()-HeaderSize), h)
	for fr.Next() {
		fm := fr.Frame()
		st.segments = max(st.segments, fm.Segment+1)
		if _, ok := st.segStart[fm.Segment]; !ok {
			st.segStart[fm.Segment] = fm.Offset
		}
		if fm.Type == FrameNetMessage {
			st.netMessages[fm.Segment]++
		}
		st.types[fm.Type]++
		if fm.Net != nil {
			st.maxMsg = max(st.maxMsg, len(fm.Net.Msg))
		}
		if fm.Segment != curSegment {
			curSegment, lastTime = fm.Segment, 0
		}
		// A map change inside Playback restarts the clock with NetStart and DemoStart frames.
		if fm.Type == FrameNetStart || fm.Type == FrameDemoStart {
			lastTime = 0
		}
		if fm.Segment >= 1 {
			if fm.Time < lastTime-0.01 {
				return h, dir, st, &timeError{fm.Offset, fm.Time, lastTime}
			}
			lastTime = max(lastTime, fm.Time)
		}
	}
	st.truncated = fr.Truncated()
	return h, dir, st, fr.Err()
}

type timeError struct {
	offset  int64
	t, prev float32
}

func (e *timeError) Error() string {
	return "playback frame time went backwards at offset " + itoa(e.offset)
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; v > 0; v /= 10 {
		i--
		b[i] = byte('0' + v%10)
	}
	return string(b[i:])
}

func (s *DemoFilesSuite) TestEveryDemoReadsToTheEnd() {
	for _, path := range s.demos() {
		s.Run(filepath.Base(path), func() { s.checkDemo(path) })
	}
}

func (s *DemoFilesSuite) checkDemo(path string) {
	s.T().Helper()
	h, dir, st, err := readDemo(path)
	s.Require().NoError(err)
	s.Equal(int32(5), h.DemoProtocol)
	s.Equal(int32(48), h.NetProtocol)
	s.LessOrEqual(st.maxMsg, MaxMessageLength)
	s.Positive(st.types[FrameNetStart]+st.types[FrameNetMessage], "no net frames")

	if st.truncated {
		s.T().Log("truncated last frame")
	}
	if dir == nil {
		s.T().Logf("no directory, %d segments", st.segments)
		return
	}
	// Some demos have an empty second segment (a lone NextSection frame) that the directory
	// counts inside LOADING, so frames are matched to directory entries by offset.
	perEntry := make([]int32, len(dir))
	for seg, start := range st.segStart {
		entry := 0
		for i, e := range dir {
			if int64(e.Offset) <= start {
				entry = i
			}
		}
		perEntry[entry] += st.netMessages[seg]
	}
	for i, e := range dir {
		tolerance := max(1, e.FrameCount/100)
		s.InDelta(e.FrameCount, perEntry[i], float64(tolerance),
			"entry %d (%s): directory says %d frames, read %d",
			i, e.Description, e.FrameCount, perEntry[i])
	}
}

func BenchmarkFrameReaderLargestDemo(b *testing.B) {
	dir := os.Getenv("CS16_DEMO_DIR")
	if dir == "" {
		b.Skip("CS16_DEMO_DIR is not set")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.dem"))
	if err != nil || len(paths) == 0 {
		b.Skip("no demos")
	}
	var largest string
	var size int64
	for _, p := range paths {
		info, err := os.Stat(p) //nolint:gosec // paths come from filepath.Glob on CS16_DEMO_DIR
		if err == nil && info.Size() > size {
			largest, size = p, info.Size()
		}
	}
	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		f, err := os.Open(largest) //nolint:gosec // path comes from CS16_DEMO_DIR
		if err != nil {
			b.Fatal(err)
		}
		h, _, err := ReadHeader(f, size)
		if err != nil {
			b.Fatal(err)
		}
		fr := NewFrameReader(io.NewSectionReader(f, HeaderSize, size-HeaderSize), h)
		for fr.Next() {
		}
		if fr.Err() != nil {
			b.Fatal(fr.Err())
		}
		_ = f.Close()
	}
}
