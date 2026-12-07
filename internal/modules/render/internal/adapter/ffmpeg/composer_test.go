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

const musicChain = "aresample=48000,aformat=sample_fmts=fltp:channel_layouts=stereo,"

func (s *ComposerSuite) TestAudioGraph() {
	fade := domain.Transition{Kind: domain.TransitionFade, Duration: time.Second}

	tests := []struct {
		name string
		req  port.ComposeRequest
		game string
		want string
	}{
		{
			"should loop-cut the music to the video, fade it and mix without normalizing",
			withMusic(request([]time.Duration{10 * time.Second}),
				&domain.Music{Path: "/m/a.mp3", Volume: 0.5}, 1),
			"[0:a]",
			"[1:a]" + musicChain + "atrim=start=0.000:end=10.000,asetpts=PTS-STARTPTS," +
				"volume=0.500,afade=t=in:st=0:d=1.000,afade=t=out:st=8.000:d=2.000[am]" +
				";[0:a][am]amix=inputs=2:duration=first:normalize=0:dropout_transition=0," +
				"alimiter=limit=0.95[amix]",
		},
		{
			"should size the music by the video length with its transitions and skip the offset",
			withMusic(request([]time.Duration{8 * time.Second, 6 * time.Second}, fade),
				&domain.Music{Path: "/m/a.ogg", StartOffset: 30 * time.Second}, 1),
			"[aout]",
			"[2:a]" + musicChain + "atrim=start=30.000:end=43.000,asetpts=PTS-STARTPTS," +
				"volume=0.350,afade=t=in:st=0:d=1.000,afade=t=out:st=11.000:d=2.000[am]" +
				";[aout][am]amix=inputs=2:duration=first:normalize=0:dropout_transition=0," +
				"alimiter=limit=0.95[amix]",
		},
		{
			"should lower the game before mixing",
			withMusic(request([]time.Duration{10 * time.Second}),
				&domain.Music{Path: "/m/a.wav", Volume: 0.2}, 0.6),
			"[0:a]",
			"[0:a]volume=0.600[gv];[1:a]" + musicChain +
				"atrim=start=0.000:end=10.000,asetpts=PTS-STARTPTS,volume=0.200," +
				"afade=t=in:st=0:d=1.000,afade=t=out:st=8.000:d=2.000[am]" +
				";[gv][am]amix=inputs=2:duration=first:normalize=0:dropout_transition=0," +
				"alimiter=limit=0.95[amix]",
		},
		{
			"should shorten the fades of a very short video",
			withMusic(request([]time.Duration{2 * time.Second}),
				&domain.Music{Path: "/m/a.flac", Volume: 1}, 1),
			"[0:a]",
			"[1:a]" + musicChain + "atrim=start=0.000:end=2.000,asetpts=PTS-STARTPTS," +
				"volume=1.000,afade=t=in:st=0:d=1.000,afade=t=out:st=1.000:d=1.000[am]" +
				";[0:a][am]amix=inputs=2:duration=first:normalize=0:dropout_transition=0," +
				"alimiter=limit=0.95[amix]",
		},
		{
			"should only change the volume without music",
			withMusic(request([]time.Duration{10 * time.Second}), nil, 0.5),
			"[0:a]",
			"[0:a]volume=0.500[amix]",
		},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Equal(tt.want, audioGraph(tt.req, tt.game))
		})
	}
}

func withMusic(req port.ComposeRequest, m *domain.Music, game float64) port.ComposeRequest {
	req.Music, req.GameVolume = m, game

	return req
}

func (s *ComposerSuite) TestMusicArgs() {
	track := &domain.Music{Path: "/m/a.mp3"}

	s.Run("should loop the music input after the clips and keep the video of one clip", func() {
		req := withMusic(request([]time.Duration{10 * time.Second}), track, 1)

		args := buildArgs(req)

		s.Equal([]string{"-y", "-nostdin", "-loglevel", "error",
			"-i", "/tmp/c0.mp4", "-stream_loop", "-1", "-i", "/m/a.mp3",
			"-filter_complex", audioGraph(req, "[0:a]"),
			"-map", "0:v", "-map", "[amix]",
			"-c:v", "copy", "-c:a", "aac", "-b:a", "192k",
			"-movflags", "+faststart", "/tmp/j.mp4",
		}, args)
	})

	s.Run("should append the mix to the join graph and map it", func() {
		req := withMusic(request([]time.Duration{8 * time.Second, 5 * time.Second}), track, 1)

		args := buildArgs(req)

		s.Equal([]string{"-y", "-nostdin", "-loglevel", "error",
			"-i", "/tmp/c0.mp4", "-i", "/tmp/c1.mp4", "-stream_loop", "-1", "-i", "/m/a.mp3",
			"-filter_complex", filterGraph(req) + ";" + audioGraph(req, "[aout]"),
			"-map", "[vout]", "-map", "[amix]",
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "192k",
			"-movflags", "+faststart", "/tmp/j.mp4",
		}, args)
	})

	s.Run("should leave the arguments alone without music and a default volume", func() {
		for _, game := range []float64{0, 1} {
			args := buildArgs(withMusic(request([]time.Duration{8 * time.Second}), nil, game))

			s.Contains(args, "copy")
			s.NotContains(args, "-filter_complex")
		}
	})
}
