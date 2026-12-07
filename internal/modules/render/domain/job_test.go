package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type JobSuite struct {
	suite.Suite
	job Job
}

func TestJobSuite(t *testing.T) { suite.Run(t, new(JobSuite)) }

func (s *JobSuite) SetupTest() {
	s.job = Job{
		Demo: "/d.dem",
		Clips: []Clip{
			{Start: 10 * time.Second, End: 20 * time.Second},
			{Start: 30 * time.Second, End: 38 * time.Second},
			{Start: 50 * time.Second, End: 60 * time.Second},
		},
		Transitions: []Transition{
			{Kind: TransitionFade, Duration: time.Second},
			{Kind: TransitionNone},
		},
		Output: Output{Path: "/o.mp4", Width: 1280, Height: 720, FPS: 60},
	}
}

func (s *JobSuite) TestValidate() {
	s.Run("should accept a valid job", func() {
		s.Require().NoError(s.job.Validate())
	})

	s.Run("should accept a job without transitions", func() {
		s.job.Transitions = nil

		s.Require().NoError(s.job.Validate())
	})

	tests := []struct {
		name   string
		mutate func(*Job)
		want   error
	}{
		{"empty demo", func(j *Job) { j.Demo = "" }, ErrInvalidJob},
		{"no clips", func(j *Job) { j.Clips = nil }, ErrNoClips},
		{"negative start", func(j *Job) { j.Clips[0].Start = -1 }, ErrInvalidClip},
		{"empty clip", func(j *Job) { j.Clips[1].End = j.Clips[1].Start }, ErrInvalidClip},
		{
			"too few transitions",
			func(j *Job) { j.Transitions = j.Transitions[:1] },
			ErrInvalidTransition,
		},
		{
			"unknown transition",
			func(j *Job) { j.Transitions[0].Kind = "spin" },
			ErrInvalidTransition,
		},
		{"transition too short", func(j *Job) { j.Transitions[0].Duration = time.Millisecond },
			ErrInvalidTransition},
		{"transition too long", func(j *Job) { j.Transitions[0].Duration = time.Minute },
			ErrInvalidTransition},
		{"clip shorter than its transitions", func(j *Job) {
			j.Clips[1].End = j.Clips[1].Start + 500*time.Millisecond
		}, ErrInvalidTransition},
		{"empty output", func(j *Job) { j.Output.Path = "" }, ErrInvalidOutput},
		{"odd width", func(j *Job) { j.Output.Width = 1281 }, ErrInvalidOutput},
		{"huge height", func(j *Job) { j.Output.Height = 9000 }, ErrInvalidOutput},
		{"zero fps", func(j *Job) { j.Output.FPS = 0 }, ErrInvalidOutput},
		{"game volume above one", func(j *Job) { j.GameVolume = 1.5 }, ErrInvalidJob},
		{"negative game volume", func(j *Job) { j.GameVolume = -0.1 }, ErrInvalidJob},
		{"music without path", func(j *Job) { j.Music = &Music{} }, ErrInvalidMusic},
		{"music with an unsupported extension", func(j *Job) {
			j.Music = &Music{Path: "/m/song.txt"}
		}, ErrInvalidMusic},
		{"music volume above one", func(j *Job) {
			j.Music = &Music{Path: "/m/song.mp3", Volume: 2}
		}, ErrInvalidMusic},
		{"music with a negative offset", func(j *Job) {
			j.Music = &Music{Path: "/m/song.mp3", StartOffset: -time.Second}
		}, ErrInvalidMusic},
	}
	for _, tt := range tests {
		s.Run("should refuse "+tt.name, func() {
			s.SetupTest()
			tt.mutate(&s.job)

			s.Require().ErrorIs(s.job.Validate(), tt.want)
		})
	}
}

func (s *JobSuite) TestMusic() {
	for _, ext := range MusicExtensions {
		s.Run("should accept "+ext, func() {
			s.job.Music = &Music{Path: "/m/Song" + strings.ToUpper(ext), Volume: 0.5}

			s.Require().NoError(s.job.Validate())
		})
	}

	s.Run("should default the volumes", func() {
		s.InDelta(DefaultGameVolume, s.job.GameGain(), 0)
		s.InDelta(DefaultMusicVolume, Music{}.Gain(), 0)
	})

	s.Run("should keep an explicit volume", func() {
		s.job.GameVolume = 0.8

		s.InDelta(0.8, s.job.GameGain(), 0)
		s.InDelta(0.5, Music{Volume: 0.5}.Gain(), 0)
	})
}

func (s *JobSuite) TestTotal() {
	s.Run("should subtract the overlap of each transition", func() {
		s.Equal(27*time.Second, s.job.Total())
	})

	s.Run("should add the clips when there are no transitions", func() {
		s.job.Transitions = nil

		s.Equal(28*time.Second, s.job.Total())
	})
}

func (s *JobSuite) TestTransitionKinds() {
	s.Run("should map every kind to its xfade name", func() {
		for _, k := range []TransitionKind{
			TransitionFade,
			TransitionWipeLeft,
			TransitionSlide,
			TransitionZoomIn,
			TransitionDissolve,
		} {
			s.Equal(string(k), k.XFade())
			s.True(k.Valid())
		}

		s.Empty(TransitionNone.XFade())
		s.True(TransitionNone.Valid())
		s.False(TransitionKind("spin").Valid())
	})
}

func (s *JobSuite) TestParseGPUMode() {
	s.Run("should default to auto and accept the known modes", func() {
		for in, want := range map[string]GPUMode{
			"": GPUAuto, "auto": GPUAuto, "gles": GPUGLES, "vulkan": GPUVulkan,
			"swiftshader": GPUSwiftShader,
		} {
			got, err := ParseGPUMode(in)

			s.Require().NoError(err)
			s.Equal(want, got)
		}
	})

	s.Run("should refuse an unknown mode", func() {
		_, err := ParseGPUMode("cuda")

		s.Require().ErrorIs(err, ErrInvalidGPUMode)
	})
}

func (s *JobSuite) TestFrames() {
	s.Run("should round a span to whole frames and never return zero", func() {
		o := Output{FPS: 60}

		s.Equal(600, o.Frames(10*time.Second))
		s.Equal(446, o.Frames(7433*time.Millisecond))
		s.Equal(1, o.Frames(time.Millisecond))
		s.Equal(time.Second, o.FramesDuration(60))
	})
}
