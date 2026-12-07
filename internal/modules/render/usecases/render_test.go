package usecases

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/mocks"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

type RenderSuite struct {
	suite.Suite
	capturer *mocks.ClipCapturer
	session  *mocks.CaptureSession
	composer *mocks.Composer
	uc       *RenderUseCase
	dir      string
	tmp      string
	job      domain.Job
}

func TestRenderSuite(t *testing.T) { suite.Run(t, new(RenderSuite)) }

func (s *RenderSuite) SetupTest() {
	s.capturer = new(mocks.ClipCapturer)
	s.session = new(mocks.CaptureSession)
	s.session.On("Close").Return().Maybe()
	s.capturer.On("Open", mock.Anything, mock.Anything).Return(s.session, nil).Maybe()
	s.composer = new(mocks.Composer)
	s.uc = NewRenderUseCase(s.capturer, s.composer)
	s.dir = s.T().TempDir()
	s.tmp = s.T().TempDir()
	s.T().Setenv("TMPDIR", s.tmp)
	s.job = domain.Job{
		Demo: "/d.dem",
		Clips: []domain.Clip{
			{Start: 10 * time.Second, End: 20 * time.Second},
			{Start: 50 * time.Second, End: 58 * time.Second},
		},
		Transitions: []domain.Transition{{Kind: domain.TransitionFade, Duration: time.Second}},
		Output: domain.Output{
			Path:   filepath.Join(s.dir, "out", "v.mp4"),
			Width:  1280,
			Height: 720,
			FPS:    60,
		},
	}
}

func (s *RenderSuite) writeDest(args mock.Arguments) {
	s.T().Helper()

	req, _ := args.Get(1).(port.CaptureRequest)
	s.Require().NoError(os.WriteFile(req.Dest, []byte("clip"), 0o600))
}

func (s *RenderSuite) leftovers() []string {
	s.T().Helper()
	names, err := filepath.Glob(filepath.Join(s.dir, "out", "*"))
	s.Require().NoError(err)
	temp, err := filepath.Glob(filepath.Join(s.tmp, "*"))
	s.Require().NoError(err)

	return append(names, temp...)
}

func (s *RenderSuite) TestRendersClipsInOrderAndJoinsThem() {
	s.Run("should capture each clip in order, join them and write the output", func() {
		var dests []string

		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				req, _ := args.Get(1).(port.CaptureRequest)
				dests = append(dests, req.Dest)
			}).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("joined"), 0o600))
			}).Return(nil).Once()

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().NoError(err)
		s.Require().Len(dests, 2)
		s.session.AssertCalled(s.T(), "Capture", mock.Anything, mock.MatchedBy(
			func(r port.CaptureRequest) bool {
				return r.Clip == s.job.Clips[0] && r.Dest == dests[0]
			}))
		s.session.AssertCalled(s.T(), "Capture", mock.Anything, mock.MatchedBy(
			func(r port.CaptureRequest) bool {
				return r.Clip == s.job.Clips[1] && r.Dest == dests[1]
			}))
		s.composer.AssertCalled(s.T(), "Compose", mock.Anything, mock.MatchedBy(
			func(r port.ComposeRequest) bool {
				return len(r.Segments) == 2 &&
					r.Segments[0] == port.Segment{Path: dests[0], Duration: 10 * time.Second} &&
					r.Segments[1] == port.Segment{Path: dests[1], Duration: 8 * time.Second} &&
					len(r.Transitions) == 1 && r.Output == s.job.Output
			}))
		data, err := os.ReadFile(s.job.Output.Path)
		s.Require().NoError(err)
		s.Equal("joined", string(data))
	})
}

func (s *RenderSuite) TestReportsProgress() {
	s.Run("should report capture frames per clip, then join and done", func() {
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				req, _ := args.Get(1).(port.CaptureRequest)
				req.OnFrame(1, 2)
				req.OnFrame(2, 2)
			}).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("j"), 0o600))
			}).Return(nil).Once()

		var got []domain.Progress

		err := s.uc.Execute(context.Background(), RenderInput{
			Job: s.job, OnProgress: func(p domain.Progress) { got = append(got, p) },
		})

		s.Require().NoError(err)
		s.Equal([]domain.Progress{
			{Stage: domain.StageCapture, Clip: 1, Clips: 2},
			{Stage: domain.StageCapture, Clip: 1, Clips: 2, Frame: 1, Frames: 2},
			{Stage: domain.StageCapture, Clip: 1, Clips: 2, Frame: 2, Frames: 2},
			{Stage: domain.StageCapture, Clip: 2, Clips: 2},
			{Stage: domain.StageCapture, Clip: 2, Clips: 2, Frame: 1, Frames: 2},
			{Stage: domain.StageCapture, Clip: 2, Clips: 2, Frame: 2, Frames: 2},
			{Stage: domain.StageJoin, Clip: 2, Clips: 2},
			{Stage: domain.StageDone, Clip: 2, Clips: 2},
		}, got)
	})
}

func (s *RenderSuite) TestRemovesTemporaryFiles() {
	s.Run("should leave only the output after a successful render", func() {
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(s.writeDest).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("j"), 0o600))
			}).Return(nil).Once()

		s.Require().NoError(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.Equal([]string{s.job.Output.Path}, s.leftovers())
	})

	s.Run("should remove the clips when joining fails", func() {
		s.SetupTest()
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(s.writeDest).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).Return(errors.New("boom")).Once()

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().Error(err)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
		s.Empty(s.leftovers())
	})
}

func (s *RenderSuite) TestWorkDir() {
	s.Run("should keep every intermediate in one temp dir away from the output", func() {
		var dests []string

		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				req, _ := args.Get(1).(port.CaptureRequest)
				dests = append(dests, req.Dest)
			}).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				dests = append(dests, req.Dest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("j"), 0o600))
			}).Return(nil).Once()

		s.Require().NoError(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.Require().Len(dests, 3)
		work := filepath.Dir(dests[0])
		s.Equal(s.tmp, filepath.Dir(work))
		s.True(strings.HasPrefix(filepath.Base(work), WorkDirPrefix))

		for _, d := range dests {
			s.Equal(work, filepath.Dir(d))
		}

		s.Empty(s.leftovers()[1:])
	})
}

func (s *RenderSuite) TestMoveFile() {
	s.Run("should move a file within a file system", func() {
		src := filepath.Join(s.dir, "src")
		dst := filepath.Join(s.dir, "dst")
		s.Require().NoError(os.WriteFile(src, []byte("v"), 0o600))

		s.Require().NoError(moveFile(src, dst))

		s.NoFileExists(src)
		s.FileExists(dst)
	})

	s.Run("should copy through a sibling file across file systems", func() {
		src := filepath.Join(s.dir, "src2")
		dst := filepath.Join(s.dir, "dst2")
		s.Require().NoError(os.WriteFile(src, []byte("v"), 0o600))
		part, err := os.CreateTemp(s.dir, ".cs16hl-part-")
		s.Require().NoError(err)

		s.Require().NoError(copyInto(part, src))
		s.Require().NoError(os.Rename(part.Name(), dst))

		data, err := os.ReadFile(dst) //nolint:gosec // a temp file of this test
		s.Require().NoError(err)
		s.Equal("v", string(data))
	})
}

func (s *RenderSuite) TestCaptureFailure() {
	s.Run("should stop at the failing clip and clean up", func() {
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(s.writeDest).Return(nil).Once()
		s.session.On("Capture", mock.Anything, mock.Anything).
			Return(errors.New("chromium died")).Once()

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().ErrorContains(err, "capture clip 2")
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
		s.composer.AssertNotCalled(s.T(), "Compose", mock.Anything, mock.Anything)
		s.Empty(s.leftovers())
	})
}

func (s *RenderSuite) TestSession() {
	s.Run("should open one session for the job and close it once", func() {
		s.SetupTest()
		s.session.On("Capture", mock.Anything, mock.Anything).Run(s.writeDest).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("j"), 0o600))
			}).Return(nil).Once()

		s.Require().NoError(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.capturer.AssertNumberOfCalls(s.T(), "Open", 1)
		s.capturer.AssertCalled(s.T(), "Open", mock.Anything,
			port.SessionRequest{Demo: s.job.Demo, Output: s.job.Output})
		s.session.AssertNumberOfCalls(s.T(), "Close", 1)
	})

	s.Run("should capture the clips in the job's order even when one goes back in time", func() {
		s.SetupTest()
		s.job.Clips = []domain.Clip{
			{Start: 50 * time.Second, End: 53 * time.Second},
			{Start: 10 * time.Second, End: 13 * time.Second},
		}

		var starts []time.Duration

		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				req, _ := args.Get(1).(port.CaptureRequest)
				starts = append(starts, req.Clip.Start)
			}).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("j"), 0o600))
			}).Return(nil).Once()

		s.Require().NoError(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.Equal([]time.Duration{50 * time.Second, 10 * time.Second}, starts)
	})

	s.Run("should map an open failure to an internal error and not join", func() {
		s.SetupTest()
		s.capturer = new(mocks.ClipCapturer)
		s.uc = NewRenderUseCase(s.capturer, s.composer)
		s.capturer.On("Open", mock.Anything, mock.Anything).
			Return(nil, errors.New("no chromium")).
			Once()

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().ErrorContains(err, "open capture session")
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
		s.composer.AssertNotCalled(s.T(), "Compose", mock.Anything, mock.Anything)
		s.session.AssertNotCalled(s.T(), "Close")
		s.Empty(s.leftovers())
	})

	s.Run("should close the session when a capture fails", func() {
		s.SetupTest()
		s.session.On("Capture", mock.Anything, mock.Anything).Return(errors.New("boom")).Once()

		s.Require().Error(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.session.AssertNumberOfCalls(s.T(), "Close", 1)
	})
}

func (s *RenderSuite) TestCancellation() {
	s.Run("should not start when the context is already cancelled", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := s.uc.Execute(ctx, RenderInput{Job: s.job})

		s.Require().ErrorIs(err, context.Canceled)
		s.capturer.AssertNotCalled(s.T(), "Open", mock.Anything, mock.Anything)
	})

	s.Run("should stop after a cancelled capture, skip joining and clean up", func() {
		ctx, cancel := context.WithCancel(context.Background())

		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				cancel()
			}).Return(context.Canceled).Once()

		err := s.uc.Execute(ctx, RenderInput{Job: s.job})

		s.Require().ErrorIs(err, context.Canceled)
		s.session.AssertNumberOfCalls(s.T(), "Capture", 1)
		s.composer.AssertNotCalled(s.T(), "Compose", mock.Anything, mock.Anything)
		s.Empty(s.leftovers())
	})

	s.Run("should not capture the next clip once cancelled between clips", func() {
		s.SetupTest()

		ctx, cancel := context.WithCancel(context.Background())

		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				s.writeDest(args)
				cancel()
			}).Return(nil).Once()

		err := s.uc.Execute(ctx, RenderInput{Job: s.job})

		s.Require().ErrorIs(err, context.Canceled)
		s.session.AssertNumberOfCalls(s.T(), "Capture", 1)
		s.Empty(s.leftovers())
	})
}

func (s *RenderSuite) TestValidation() {
	bad := map[string]func(*domain.Job){
		"no clips":       func(j *domain.Job) { j.Clips = nil },
		"empty demo":     func(j *domain.Job) { j.Demo = "" },
		"backwards clip": func(j *domain.Job) { j.Clips[0].End = j.Clips[0].Start },
		"wrong transitions": func(j *domain.Job) {
			j.Transitions = append(j.Transitions, j.Transitions[0])
		},
		"odd size": func(j *domain.Job) { j.Output.Width = 1281 },
	}
	for name, mutate := range bad {
		s.Run("should refuse a job with "+name, func() {
			s.SetupTest()
			mutate(&s.job)

			err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

			s.Require().Error(err)
			s.Equal(apperror.KindInvalid, apperror.KindOf(err))
			s.capturer.AssertNotCalled(s.T(), "Open", mock.Anything, mock.Anything)
			s.NoDirExists(filepath.Join(s.dir, "out"))
		})
	}
}

func (s *RenderSuite) TestMusic() {
	s.Run("should hand the music and the game volume to the composer", func() {
		s.SetupTest()
		track := filepath.Join(s.dir, "song.mp3")
		s.Require().NoError(os.WriteFile(track, []byte("x"), 0o600))
		s.job.GameVolume = 0.8
		s.job.Music = &domain.Music{Path: track, Volume: 0.5, StartOffset: 2 * time.Second}
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(s.writeDest).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("joined"), 0o600))
			}).Return(nil).Once()

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().NoError(err)
		s.composer.AssertCalled(s.T(), "Compose", mock.Anything, mock.MatchedBy(
			func(r port.ComposeRequest) bool {
				return r.GameVolume == 0.8 && r.Music == s.job.Music
			}))
	})

	s.Run("should default the game volume to one", func() {
		s.SetupTest()
		s.session.On("Capture", mock.Anything, mock.Anything).
			Run(s.writeDest).Return(nil).Twice()
		s.composer.On("Compose", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				req, _ := args.Get(1).(port.ComposeRequest)
				s.Require().NoError(os.WriteFile(req.Dest, []byte("joined"), 0o600))
			}).Return(nil).Once()

		s.Require().NoError(s.uc.Execute(context.Background(), RenderInput{Job: s.job}))

		s.composer.AssertCalled(s.T(), "Compose", mock.Anything, mock.MatchedBy(
			func(r port.ComposeRequest) bool { return r.GameVolume == 1 && r.Music == nil }))
	})

	s.Run("should refuse music that is not on disk before any work", func() {
		s.SetupTest()
		s.job.Music = &domain.Music{Path: filepath.Join(s.dir, "missing.mp3")}

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().ErrorIs(err, domain.ErrInvalidMusic)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
		s.session.AssertNotCalled(s.T(), "Capture", mock.Anything, mock.Anything)
		s.NoDirExists(filepath.Join(s.dir, "out"))
	})

	s.Run("should refuse a folder named like a track", func() {
		s.SetupTest()
		folder := filepath.Join(s.dir, "dir.mp3")
		s.Require().NoError(os.Mkdir(folder, 0o750))
		s.job.Music = &domain.Music{Path: folder}

		err := s.uc.Execute(context.Background(), RenderInput{Job: s.job})

		s.Require().ErrorIs(err, domain.ErrInvalidMusic)
	})
}
