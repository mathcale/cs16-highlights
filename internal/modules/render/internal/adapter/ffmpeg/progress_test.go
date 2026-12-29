package ffmpeg

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

type ProgressSuite struct {
	suite.Suite
	frames []int
	totals []int
}

func TestProgressSuite(t *testing.T) { suite.Run(t, new(ProgressSuite)) }

func (s *ProgressSuite) record(frame, frames int) {
	s.frames = append(s.frames, frame)
	s.totals = append(s.totals, frames)
}

// writer reports on a two second video at 60 fps, 120 frames.
func (s *ProgressSuite) writer() *progressWriter {
	s.frames, s.totals = nil, nil

	return newProgressWriter(domain.Output{FPS: 60}, 2*time.Second, s.record)
}

func (s *ProgressSuite) TestParsing() {
	out := "frame=1\nout_time_us=500000\nprogress=continue\nout_time_us=1000000\r\n" +
		"progress=end\n"

	for _, size := range []int{1, 3, 7, len(out)} {
		s.Run("should join lines split across writes", func() {
			w := s.writer()

			for rest := out; rest != ""; {
				n := min(size, len(rest))
				written, err := w.Write([]byte(rest[:n]))
				s.Require().NoError(err)
				s.Require().Equal(n, written)
				rest = rest[n:]
			}

			s.Equal([]int{30, 60, 120}, s.frames)
			s.Equal([]int{120, 120, 120}, s.totals)
		})
	}

	s.Run("should ignore N/A, negative and junk values", func() {
		w := s.writer()

		_, err := w.Write([]byte(
			"out_time_us=N/A\nout_time_us=-22000\nout_time_us=\nnoise\nprogress=continue\n"))

		s.Require().NoError(err)
		s.Empty(s.frames)
	})

	s.Run("should only go up and stop at the total", func() {
		w := s.writer()

		_, err := w.Write([]byte("out_time_us=1000000\nout_time_us=500000\n" +
			"out_time_us=1000000\nout_time_us=9000000\nprogress=end\n"))

		s.Require().NoError(err)
		s.Equal([]int{60, 120}, s.frames)
	})

	s.Run("should drop an endless line without growing", func() {
		w := s.writer()

		for range 100 {
			_, err := w.Write([]byte(strings.Repeat("x", maxLine)))
			s.Require().NoError(err)
		}

		s.LessOrEqual(len(w.line), maxLine)

		_, err := w.Write([]byte("\nout_time_us=500000\n"))

		s.Require().NoError(err)
		s.Equal([]int{30}, s.frames)
	})
}

func (s *ProgressSuite) TestJoinedDuration() {
	fade := domain.Transition{Kind: domain.TransitionFade, Duration: 500 * time.Millisecond}
	cut := domain.Transition{Kind: domain.TransitionNone, Duration: time.Second}
	clips := []time.Duration{8 * time.Second, 5 * time.Second, 6 * time.Second}

	tests := []struct {
		name string
		req  port.ComposeRequest
		want time.Duration
	}{
		{"should add the clips without transitions", request(clips), 19 * time.Second},
		{"should take the overlaps away", request(clips, fade, fade), 18 * time.Second},
		{"should ignore the duration of a hard cut", request(clips, cut, fade),
			18500 * time.Millisecond},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, joinedDuration(tt.req))
		})
	}
}

func (s *ProgressSuite) TestRealFFmpeg() {
	bin, err := exec.LookPath(defaultBinary)
	if err != nil {
		s.T().Skip("ffmpeg is not installed")
	}

	dir := s.T().TempDir()
	clip := func(name string) string {
		path := filepath.Join(dir, name)
		out, err := exec.Command(bin, "-y", "-loglevel", "error", //nolint:gosec // test clips
			"-f", "lavfi", "-i", "testsrc2=s=640x360:r=30:d=4",
			"-f", "lavfi", "-i", "sine=d=4",
			"-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac", "-shortest", path,
		).CombinedOutput()
		s.Require().NoError(err, string(out))

		return path
	}

	s.Run("should report rising frames that end at the total", func() {
		s.frames, s.totals = nil, nil
		req := port.ComposeRequest{
			Segments: []port.Segment{
				{Path: clip("a.mp4"), Duration: 4 * time.Second},
				{Path: clip("b.mp4"), Duration: 4 * time.Second},
			},
			Transitions: []domain.Transition{
				{Kind: domain.TransitionFade, Duration: time.Second},
			},
			Output:  domain.Output{Width: 640, Height: 360, FPS: 30},
			Dest:    filepath.Join(dir, "joined.mp4"),
			OnFrame: s.record,
		}

		s.Require().NoError(NewComposer(bin).Compose(context.Background(), req))

		s.Require().NotEmpty(s.frames)
		s.IsIncreasing(s.frames)
		s.Equal(210, s.frames[len(s.frames)-1])
		s.Equal(210, s.totals[0])
		s.FileExists(req.Dest)
	})
}
