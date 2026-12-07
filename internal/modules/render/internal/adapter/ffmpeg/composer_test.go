package ffmpeg

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

type ComposerSuite struct {
	suite.Suite
}

func TestComposerSuite(t *testing.T) { suite.Run(t, new(ComposerSuite)) }

func request(durations []time.Duration, ts ...domain.Transition) port.ComposeRequest {
	req := port.ComposeRequest{
		Transitions: ts,
		Output:      domain.Output{Path: "/o.mp4", Width: 1280, Height: 720, FPS: 60},
		Dest:        "/tmp/j.mp4",
	}
	for i, d := range durations {
		req.Segments = append(req.Segments, port.Segment{
			Path: "/tmp/c" + strconv.Itoa(i) + ".mp4", Duration: d,
		})
	}

	return req
}

func norm(i int) string {
	n := strconv.Itoa(i)

	return "[" + n + ":v]settb=AVTB,fps=60,setsar=1,format=yuv420p[v" + n + "];[" + n +
		":a]aresample=48000,aformat=sample_fmts=fltp:channel_layouts=stereo[a" + n + "]"
}

func (s *ComposerSuite) TestFilterGraph() {
	fade := domain.Transition{Kind: domain.TransitionFade, Duration: 500 * time.Millisecond}
	cut := domain.Transition{Kind: domain.TransitionNone}
	zoom := domain.Transition{Kind: domain.TransitionZoomIn, Duration: time.Second}

	tests := []struct {
		name string
		req  port.ComposeRequest
		want string
	}{
		{
			"should concat in one filter when every join is a hard cut",
			request([]time.Duration{8 * time.Second, 5 * time.Second, 4 * time.Second}, cut, cut),
			norm(0) + ";" + norm(1) + ";" + norm(2) +
				";[v0][a0][v1][a1][v2][a2]concat=n=3:v=1:a=1[vout][aout]",
		},
		{
			"should concat when no transitions are named",
			request([]time.Duration{8 * time.Second, 5 * time.Second}),
			norm(0) + ";" + norm(1) + ";[v0][a0][v1][a1]concat=n=2:v=1:a=1[vout][aout]",
		},
		{
			"should fade two clips with the offset at the end of the first minus the overlap",
			request([]time.Duration{8 * time.Second, 5 * time.Second}, fade),
			norm(0) + ";" + norm(1) +
				";[v0][v1]xfade=transition=fade:duration=0.500:offset=7.500[vout]" +
				";[a0][a1]acrossfade=d=0.500[aout]",
		},
		{
			"should advance the offset by the length of the video so far",
			request([]time.Duration{8 * time.Second, 5 * time.Second, 6 * time.Second}, fade, zoom),
			norm(0) + ";" + norm(1) + ";" + norm(2) +
				";[v0][v1]xfade=transition=fade:duration=0.500:offset=7.500[vx1]" +
				";[a0][a1]acrossfade=d=0.500[ax1]" +
				";[vx1][v2]xfade=transition=zoomin:duration=1.000:offset=11.500[vout]" +
				";[ax1][a2]acrossfade=d=1.000[aout]",
		},
		{
			"should mix a hard cut and a transition",
			request([]time.Duration{8 * time.Second, 5 * time.Second, 6 * time.Second}, cut, fade),
			norm(0) + ";" + norm(1) + ";" + norm(2) +
				";[v0][v1]concat=n=2:v=1:a=0[vx1]" +
				";[a0][a1]concat=n=2:v=0:a=1[ax1]" +
				";[vx1][v2]xfade=transition=fade:duration=0.500:offset=12.500[vout]" +
				";[ax1][a2]acrossfade=d=0.500[aout]",
		},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, filterGraph(tt.req))
		})
	}
}

func (s *ComposerSuite) TestBuildArgs() {
	s.Run("should copy streams when there is a single clip", func() {
		args := buildArgs(request([]time.Duration{8 * time.Second}))

		s.Equal([]string{
			"-y", "-nostdin", "-loglevel", "error", "-i", "/tmp/c0.mp4",
			"-c", "copy", "-movflags", "+faststart", "/tmp/j.mp4",
		}, args)
	})

	s.Run("should list every input, map the joined streams and encode", func() {
		req := request([]time.Duration{8 * time.Second, 5 * time.Second})

		args := buildArgs(req)

		s.Equal([]string{"-y", "-nostdin", "-loglevel", "error",
			"-i", "/tmp/c0.mp4", "-i", "/tmp/c1.mp4",
			"-filter_complex", filterGraph(req),
			"-map", "[vout]", "-map", "[aout]",
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "192k",
			"-movflags", "+faststart", "/tmp/j.mp4",
		}, args)
	})
}

func (s *ComposerSuite) TestCompose() {
	s.Run("should refuse an empty request", func() {
		err := NewComposer("").Compose(context.Background(), port.ComposeRequest{})

		s.Require().ErrorIs(err, domain.ErrNoClips)
	})

	s.Run("should report a missing ffmpeg binary", func() {
		c := NewComposer("/definitely/not/ffmpeg")

		err := c.Compose(context.Background(), request([]time.Duration{time.Second}))

		s.Require().ErrorContains(err, "ffmpeg join")
	})

	s.Run("should report a cancelled context as such", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := NewComposer("sleep").Compose(ctx, request([]time.Duration{time.Second}))

		s.Require().ErrorIs(err, context.Canceled)
	})
}

func (s *ComposerSuite) TestGameVolume() {
	s.Run("should lower the game and keep the video of one clip", func() {
		req := request([]time.Duration{10 * time.Second})
		req.GameVolume = 0.5

		args := buildArgs(req)

		s.Equal([]string{"-y", "-nostdin", "-loglevel", "error", "-i", "/tmp/c0.mp4",
			"-filter_complex", "[0:a]volume=0.500[amix]",
			"-map", "0:v", "-map", "[amix]",
			"-c:v", "copy", "-c:a", "aac", "-b:a", "192k",
			"-movflags", "+faststart", "/tmp/j.mp4",
		}, args)
	})

	s.Run("should append the volume to the join graph and map it", func() {
		req := request([]time.Duration{8 * time.Second, 5 * time.Second})
		req.GameVolume = 0.5

		args := buildArgs(req)

		s.Contains(args, filterGraph(req)+";[aout]volume=0.500[amix]")
		s.Contains(args, "[amix]")
	})

	s.Run("should leave the arguments alone with a default volume", func() {
		for _, game := range []float64{0, 1} {
			req := request([]time.Duration{8 * time.Second})
			req.GameVolume = game

			args := buildArgs(req)

			s.Contains(args, "copy")
			s.NotContains(args, "-filter_complex")
		}
	})
}
