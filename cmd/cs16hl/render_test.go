package main

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

type RenderCLISuite struct {
	suite.Suite
	stdout, stderr bytes.Buffer
}

func TestRenderCLISuite(t *testing.T) { suite.Run(t, new(RenderCLISuite)) }

func (s *RenderCLISuite) run(args ...string) int {
	s.stdout.Reset()
	s.stderr.Reset()

	return run(context.Background(), append([]string{"render"}, args...), &s.stdout, &s.stderr)
}

func (s *RenderCLISuite) TestParseClips() {
	s.Run("should read start-end pairs in seconds", func() {
		got, err := parseClips("377.9-385.4, 500-510")

		s.Require().NoError(err)
		s.Equal([]domain.Clip{
			{Start: 377900 * time.Millisecond, End: 385400 * time.Millisecond},
			{Start: 500 * time.Second, End: 510 * time.Second},
		}, got)
	})

	for _, bad := range []string{"", "5", "a-b", "10-5", "-5-10", "5-5", "1-2,"} {
		s.Run("should refuse "+bad, func() {
			_, err := parseClips(bad)

			s.Require().Error(err)
		})
	}
}

func (s *RenderCLISuite) TestParseSize() {
	s.Run("should read WIDTHxHEIGHT", func() {
		w, h, err := parseSize("1920X1080")

		s.Require().NoError(err)
		s.Equal(1920, w)
		s.Equal(1080, h)
	})

	for _, bad := range []string{"", "1280", "1280x", "x720", "0x720", "axb"} {
		s.Run("should refuse "+bad, func() {
			_, _, err := parseSize(bad)

			s.Require().Error(err)
		})
	}
}

func (s *RenderCLISuite) TestJob() {
	opts := renderOptions{
		clips: "10-20,30-40,50-60", out: "/o.mp4", size: "1280x720", fps: 60,
		transition: "fade", transDur: 0.5,
	}

	s.Run("should put the transition between every pair of clips", func() {
		job, err := opts.job(context.Background(), "/d.dem")

		s.Require().NoError(err)
		s.Len(job.Clips, 3)
		s.Equal([]domain.Transition{
			{Kind: domain.TransitionFade, Duration: 500 * time.Millisecond},
			{Kind: domain.TransitionFade, Duration: 500 * time.Millisecond},
		}, job.Transitions)
		s.Equal(domain.Output{Path: "/o.mp4", Width: 1280, Height: 720, FPS: 60}, job.Output)
		s.Require().NoError(job.Validate())
	})

	s.Run("should name no transitions for hard cuts", func() {
		opts.transition = "none"

		job, err := opts.job(context.Background(), "/d.dem")

		s.Require().NoError(err)
		s.Empty(job.Transitions)
	})

	s.Run("should carry the game volume", func() {
		opts.gameVol = 0.8

		job, err := opts.job(context.Background(), "/d.dem")

		s.Require().NoError(err)
		s.InDelta(0.8, job.GameVolume, 0)
	})
}

func (s *RenderCLISuite) TestExitCodes() {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no demo", nil, exitUsage},
		{"two demos", []string{"a", "b", "-out", "o.mp4", "-clips", "1-2"}, exitUsage},
		{"no output", []string{"d", "-clips", "1-2"}, exitUsage},
		{"no clips", []string{"d", "-out", "o.mp4"}, exitUsage},
		{"clips and highlights", []string{"d", "-out", "o", "-clips", "1-2", "-highlights", "1"},
			exitUsage},
		{"bad gpu", []string{"d", "-out", "o", "-clips", "1-2", "-gpu", "cuda"}, exitUsage},
		{"bad size", []string{"d", "-out", "o", "-clips", "1-2", "-size", "big"}, exitUsage},
		{"bad transition", []string{"d", "-out", "o", "-clips", "1-2", "-transition", "spin"},
			exitUsage},
		{"game volume below zero", []string{"d", "-out", "o", "-clips", "1-2",
			"-game-volume", "-1"}, exitUsage},
		{"bad flag", []string{"-bogus"}, exitUsage},
		{"missing demo", []string{"-dir", "/x", "nope", "-out", "o.mp4", "-clips", "1-2"},
			exitRuntime},
		{
			"bad clips",
			[]string{"-dir", "/x", "nope", "-out", "o.mp4", "-clips", "9-1"},
			exitRuntime,
		},
	}
	for _, tt := range tests {
		s.Run("should exit with "+tt.name, func() {
			s.Equal(tt.want, s.run(tt.args...))
		})
	}
}

func (s *RenderCLISuite) TestProgressPrinter() {
	s.Run("should print the join once per bucket and at the end", func() {
		var out bytes.Buffer

		printer := &progressPrinter{w: &out}

		for _, frame := range []int{0, 17, 71, 95, 133, 150} {
			frames := 150
			if frame == 0 {
				frames = 0
			}

			printer.update(domain.Progress{
				Stage: domain.StageJoin, Clips: 2, Frame: frame, Frames: frames,
			})
		}

		s.Equal("join 2 clips\n"+
			"join 2 clips frame 71/150\n"+
			"join 2 clips frame 133/150\n"+
			"join 2 clips frame 150/150\n", out.String())
	})
}
