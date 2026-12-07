package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

type fakeRenderer struct{ mock.Mock }

func (f *fakeRenderer) Execute(ctx context.Context, in usecases.RenderInput) error {
	return f.Called(ctx, in).Error(0)
}

type recordedEvent struct {
	name string
	data any
}

type eventLog struct {
	mu     sync.Mutex
	events []recordedEvent
}

func (l *eventLog) emit(name string, data any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.events = append(l.events, recordedEvent{name, data})
}

func (l *eventLog) named(name string) []any {
	l.mu.Lock()
	defer l.mu.Unlock()

	var out []any

	for _, e := range l.events {
		if e.name == name {
			out = append(out, e.data)
		}
	}

	return out
}

type RenderServiceSuite struct {
	suite.Suite
	renderer *fakeRenderer
	log      *eventLog
	svc      *RenderService
	dir      string
	chromium error
	opened   []string
	picked   PickInput
	now      time.Time
}

func TestRenderServiceSuite(t *testing.T) { suite.Run(t, new(RenderServiceSuite)) }

func (s *RenderServiceSuite) SetupTest() {
	s.renderer = &fakeRenderer{}
	s.log = &eventLog{}
	s.dir = s.T().TempDir()
	s.chromium = nil
	s.opened = nil
	s.now = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	s.svc = NewRenderService(RenderDeps{
		Renderer:     s.renderer,
		FindChromium: func() (string, error) { return "/usr/bin/chromium", s.chromium },
		Emit:         s.log.emit,
		Output: OutputPaths{
			Dir: filepath.Join(s.dir, "videos"),
			Pick: func(in PickInput) (string, error) {
				s.picked = in

				return filepath.Join(in.Dir, "picked.mp4"), nil
			},
		},
		OpenDir: func(dir string) error {
			s.opened = append(s.opened, dir)

			return nil
		},
		Now: func() time.Time { return s.now },
	})
}

func (s *RenderServiceSuite) request() RenderRequest {
	return RenderRequest{
		Demo: "/demos/a.dem", Map: "de_dust2", Preset: "720p60",
		Output: filepath.Join(s.dir, "out.mp4"),
		Clips: []ClipDTO{
			{ID: "a", Start: 10, End: 13, Transition: "fade", TransitionDuration: 0.5},
			{ID: "b", Start: 20.25, End: 23, Transition: "wipeleft", TransitionDuration: 1},
			{ID: "c", Start: 30, End: 33, Transition: "none", TransitionDuration: 0.5},
		},
	}
}

func (s *RenderServiceSuite) TestRequestMapping() {
	s.Run("should map the request to a job", func() {
		s.SetupTest()

		var got domain.Job

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { got = args.Get(1).(usecases.RenderInput).Job }).
			Return(nil).Once()

		_, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Equal("/demos/a.dem", got.Demo)
		s.Equal(
			domain.Output{Path: filepath.Join(s.dir, "out.mp4"), Width: 1280, Height: 720, FPS: 60},
			got.Output,
		)
		s.Equal([]domain.Clip{
			{Start: 10 * time.Second, End: 13 * time.Second},
			{Start: 20250 * time.Millisecond, End: 23 * time.Second},
			{Start: 30 * time.Second, End: 33 * time.Second},
		}, got.Clips)
		s.Equal([]domain.Transition{
			{Kind: domain.TransitionFade, Duration: 500 * time.Millisecond},
			{Kind: domain.TransitionWipeLeft, Duration: time.Second},
		}, got.Transitions)
	})

	s.Run("should use the 1080p preset", func() {
		s.SetupTest()

		var got domain.Job

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { got = args.Get(1).(usecases.RenderInput).Job }).
			Return(nil).Once()
		req := s.request()
		req.Preset = "1080p60"

		_, err := s.svc.Start(req)
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Equal(1920, got.Output.Width)
		s.Equal(1080, got.Output.Height)
	})

	s.Run("should default the output and add the extension", func() {
		s.SetupTest()

		var got domain.Job

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { got = args.Get(1).(usecases.RenderInput).Job }).
			Return(nil).Twice()
		req := s.request()
		req.Output = ""

		_, err := s.svc.Start(req)
		s.Require().NoError(err)
		s.svc.wg.Wait()
		s.Equal(filepath.Join(s.dir, "videos", "de_dust2-2026-12-04.mp4"), got.Output.Path)

		req.Output = filepath.Join(s.dir, "noext")
		_, err = s.svc.Start(req)
		s.Require().NoError(err)
		s.svc.wg.Wait()
		s.Equal(filepath.Join(s.dir, "noext.mp4"), got.Output.Path)
	})

	s.Run("should map the music and the game volume", func() {
		s.SetupTest()
		track := filepath.Join(s.dir, "song.mp3")
		s.Require().NoError(os.WriteFile(track, []byte("x"), 0o600))

		var got domain.Job

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { got = args.Get(1).(usecases.RenderInput).Job }).
			Return(nil).Once()
		req := s.request()
		req.MusicPath, req.MusicVolume, req.GameVolume = track, 0.5, 0.8

		_, err := s.svc.Start(req)
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Equal(&domain.Music{Path: track, Volume: 0.5}, got.Music)
		s.InDelta(0.8, got.GameVolume, 0)
	})

	s.Run("should send no music when none is named", func() {
		s.SetupTest()

		var got domain.Job

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) { got = args.Get(1).(usecases.RenderInput).Job }).
			Return(nil).Once()

		_, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Nil(got.Music)
	})

	s.Run("should refuse a bad request before queueing it", func() {
		s.SetupTest()

		tests := []struct {
			name   string
			mutate func(*RenderRequest)
		}{
			{"unknown preset", func(r *RenderRequest) { r.Preset = "4k" }},
			{"relative demo", func(r *RenderRequest) { r.Demo = "a.dem" }},
			{"relative output", func(r *RenderRequest) { r.Output = "out.mp4" }},
			{"no clips", func(r *RenderRequest) { r.Clips = nil }},
			{"empty clip", func(r *RenderRequest) { r.Clips[0].End = r.Clips[0].Start }},
			{"unknown transition", func(r *RenderRequest) { r.Clips[0].Transition = "spin" }},
			{"missing music", func(r *RenderRequest) { r.MusicPath = "/no/such/song.mp3" }},
			{"unsupported music", func(r *RenderRequest) {
				r.MusicPath = filepath.Join(s.dir, "notes.txt")
				_ = os.WriteFile(r.MusicPath, []byte("x"), 0o600)
			}},
			{"loud music", func(r *RenderRequest) {
				r.MusicPath = filepath.Join(s.dir, "song.mp3")
				_ = os.WriteFile(r.MusicPath, []byte("x"), 0o600)
				r.MusicVolume = 3
			}},
			{"loud game", func(r *RenderRequest) { r.GameVolume = 2 }},
		}
		for _, tt := range tests {
			req := s.request()
			tt.mutate(&req)

			id, err := s.svc.Start(req)

			s.Require().Error(err, tt.name)
			s.Empty(id)
		}

		s.renderer.AssertNotCalled(s.T(), "Execute", mock.Anything, mock.Anything)
	})

	s.Run("should tell the user to install chromium", func() {
		s.SetupTest()
		s.chromium = errors.New("not found")

		_, err := s.svc.Start(s.request())

		s.Require().EqualError(err, errNoChromium)
		s.Contains(err.Error(), "CS16HL_CHROMIUM")
	})
}

func (s *RenderServiceSuite) TestEvents() {
	s.Run("should push done with the output path", func() {
		s.SetupTest()
		s.renderer.On("Execute", mock.Anything, mock.Anything).Return(nil).Once()

		id, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Equal([]any{RenderDone{JobID: id, Path: filepath.Join(s.dir, "out.mp4")}},
			s.log.named(eventRenderDone))
		s.Empty(s.log.named(eventRenderError))
	})

	s.Run("should push the failure as an error event", func() {
		s.SetupTest()
		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Return(errors.New("ffmpeg exploded")).Once()

		id, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Equal([]any{RenderError{JobID: id, Message: "ffmpeg exploded"}},
			s.log.named(eventRenderError))
	})
}

func (s *RenderServiceSuite) TestQueue() {
	s.Run("should run one job at a time and keep the order", func() {
		s.SetupTest()

		release := make(chan struct{})
		started := make(chan string, 2)

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				started <- args.Get(1).(usecases.RenderInput).Job.Output.Path

				<-release
			}).Return(nil).Twice()
		first := s.request()
		first.Output = filepath.Join(s.dir, "first.mp4")
		second := s.request()
		second.Output = filepath.Join(s.dir, "second.mp4")

		id1, err := s.svc.Start(first)
		s.Require().NoError(err)
		s.Equal(first.Output, <-started)
		id2, err := s.svc.Start(second)
		s.Require().NoError(err)

		s.Require().Empty(started)
		queued := s.log.named(eventRenderProgress)
		s.Require().Len(queued, 1)
		s.Equal(RenderProgress{JobID: id2, Stage: "queued", Clips: 3, EtaSeconds: etaUnknown},
			queued[0])

		release <- struct{}{}

		s.Equal(second.Output, <-started)

		release <- struct{}{}

		s.svc.wg.Wait()

		done := s.log.named(eventRenderDone)
		s.Equal([]any{
			RenderDone{JobID: id1, Path: first.Output},
			RenderDone{JobID: id2, Path: second.Output},
		}, done)
	})

	s.Run("should emit queued before the lock is released", func() {
		s.SetupTest()

		release := make(chan struct{})
		started := make(chan struct{}, 2)

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(mock.Arguments) {
				started <- struct{}{}

				<-release
			}).Return(nil).Twice()

		lockedAtQueued := false
		s.svc.deps.Emit = func(name string, data any) {
			if p, ok := data.(RenderProgress); ok && p.Stage == stageQueued {
				locked := !s.svc.mu.TryLock()
				if !locked {
					s.svc.mu.Unlock()
				}

				lockedAtQueued = locked
			}

			s.log.emit(name, data)
		}

		_, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		<-started

		_, err = s.svc.Start(s.request())
		s.Require().NoError(err)
		close(release)
		s.svc.wg.Wait()

		s.True(lockedAtQueued)
	})

	s.Run("should cancel the running job", func() {
		s.SetupTest()

		started := make(chan struct{})

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				close(started)
				<-args.Get(0).(context.Context).Done()
			}).Return(context.Canceled).Once()

		id, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		<-started
		s.svc.Cancel(id)
		s.svc.wg.Wait()

		s.Equal([]any{RenderCancelled{JobID: id}}, s.log.named(eventRenderCancelled))
		s.Empty(s.log.named(eventRenderError))
		s.Empty(s.log.named(eventRenderDone))
	})

	s.Run("should drop a queued job without running it", func() {
		s.SetupTest()

		release := make(chan struct{})
		started := make(chan struct{})

		s.renderer.On("Execute", mock.Anything, mock.Anything).
			Run(func(mock.Arguments) {
				close(started)
				<-release
			}).Return(nil).Once()

		_, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		<-started

		queued, err := s.svc.Start(s.request())
		s.Require().NoError(err)
		s.svc.Cancel(queued)
		s.svc.Cancel("nope")
		close(release)
		s.svc.wg.Wait()

		s.Equal([]any{RenderCancelled{JobID: queued}}, s.log.named(eventRenderCancelled))
		s.renderer.AssertNumberOfCalls(s.T(), "Execute", 1)
	})
}

func (s *RenderServiceSuite) TestOpenFolder() {
	s.Run("should open the folder of a rendered video only", func() {
		s.SetupTest()
		s.renderer.On("Execute", mock.Anything, mock.Anything).Return(nil).Once()
		req := s.request()
		_, err := s.svc.Start(req)
		s.Require().NoError(err)
		s.svc.wg.Wait()

		s.Require().NoError(s.svc.OpenFolder(req.Output))
		s.Equal([]string{s.dir}, s.opened)
		s.Require().Error(s.svc.OpenFolder("/etc/passwd"))
		s.Len(s.opened, 1)
	})
}

func (s *RenderServiceSuite) TestDoneIsBounded() {
	s.Run("should forget the oldest videos beyond the cap", func() {
		s.SetupTest()

		for i := range maxDoneKept + 10 {
			s.svc.markDone(fmt.Sprintf("/v/%d.mp4", i))
		}

		s.svc.markDone("/v/60.mp4")

		s.Len(s.svc.done, maxDoneKept)
		s.Len(s.svc.doneLog, maxDoneKept)
		s.NotContains(s.svc.done, "/v/10.mp4")
		s.Contains(s.svc.done, "/v/11.mp4")
		s.Contains(s.svc.done, fmt.Sprintf("/v/%d.mp4", maxDoneKept+9))
	})
}

type ProgressTrackerSuite struct {
	suite.Suite
	events []RenderProgress
	clock  time.Time
	track  *progressTracker
}

func TestProgressTrackerSuite(t *testing.T) { suite.Run(t, new(ProgressTrackerSuite)) }

func (s *ProgressTrackerSuite) SetupTest() {
	s.events = nil
	s.clock = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	job := domain.Job{
		Clips: []domain.Clip{
			{Start: 0, End: 10 * time.Second},
			{Start: 20 * time.Second, End: 30 * time.Second},
		},
		Output: domain.Output{Width: 1280, Height: 720, FPS: 10},
	}
	s.track = newProgressTracker(&renderJob{id: "j", job: job},
		func() time.Time { return s.clock },
		func(_ string, data any) { s.events = append(s.events, data.(RenderProgress)) })
}

func (s *ProgressTrackerSuite) capture(clip, frame int) {
	s.track.update(domain.Progress{
		Stage: domain.StageCapture, Clip: clip, Clips: 2, Frame: frame, Frames: 100,
	})
}

func (s *ProgressTrackerSuite) TestPercentAndEta() {
	s.Run("should count the frames of the finished clips", func() {
		s.SetupTest()
		s.capture(1, 0)
		s.clock = s.clock.Add(10 * time.Second)
		s.capture(1, 50)
		s.clock = s.clock.Add(10 * time.Second)
		s.capture(2, 0)

		s.Require().Len(s.events, 3)
		s.InDelta(0, s.events[0].Percent, 0.001)
		s.InDelta(captureShare*0.25, s.events[1].Percent, 0.001)
		s.InDelta(captureShare*0.5, s.events[2].Percent, 0.001)
		s.InDelta(32.1, s.events[1].EtaSeconds, 0.1)
		s.InDelta(0, s.events[0].EtaSeconds-etaUnknown, 0.001)
	})

	s.Run("should report the join stage near the end", func() {
		s.SetupTest()
		s.track.update(domain.Progress{Stage: domain.StageJoin, Clip: 2, Clips: 2})

		s.Equal("join", s.events[len(s.events)-1].Stage)
		s.InDelta(joinShare, s.events[len(s.events)-1].Percent, 0.001)
	})
}

func (s *ProgressTrackerSuite) TestThrottle() {
	s.Run("should pass at most one frame event per interval", func() {
		s.SetupTest()

		for frame := range 50 {
			s.capture(1, frame)
			s.clock = s.clock.Add(time.Millisecond)
		}

		s.Less(len(s.events), 5)
		s.NotEmpty(s.events)
	})

	s.Run("should always pass a new clip and the last frame", func() {
		s.SetupTest()
		s.events = nil
		s.capture(1, 99)
		s.capture(1, 100)
		s.capture(2, 1)

		s.Len(s.events, 3)
	})
}

type OutputPathsSuite struct {
	suite.Suite
	dir string
	now time.Time
}

func TestOutputPathsSuite(t *testing.T) { suite.Run(t, new(OutputPathsSuite)) }

func (s *OutputPathsSuite) SetupTest() {
	s.dir = filepath.Join(s.T().TempDir(), "videos")
	s.now = time.Date(2026, 12, 4, 23, 0, 0, 0, time.UTC)
}

func (s *OutputPathsSuite) TestDefault() {
	paths := OutputPaths{Dir: s.dir}
	s.Run("should name the file after the map and the date", func() {
		s.Equal(filepath.Join(s.dir, "de_dust2-2026-12-04.mp4"), paths.Default("de_dust2", s.now))
	})

	s.Run("should keep the name safe", func() {
		s.Equal(filepath.Join(s.dir, "x_y-2026-12-04.mp4"), paths.Default("../x/y", s.now))
		s.Equal(filepath.Join(s.dir, "highlights-2026-12-04.mp4"), paths.Default("", s.now))
	})

	s.Run("should not reuse an existing file", func() {
		s.Require().NoError(os.MkdirAll(s.dir, 0o750))
		first := paths.Default("de_dust2", s.now)
		s.Require().NoError(os.WriteFile(first, nil, 0o600))

		s.Equal(filepath.Join(s.dir, "de_dust2-2026-12-04-2.mp4"), paths.Default("de_dust2", s.now))
	})
}

func (s *OutputPathsSuite) TestChoose() {
	s.Run("should create the folder and offer the default name", func() {
		var got PickInput

		paths := OutputPaths{Dir: s.dir, Pick: func(in PickInput) (string, error) {
			got = in

			return "", nil
		}}

		path, err := paths.Choose("de_inferno", s.now)

		s.Require().NoError(err)
		s.Empty(path)
		s.Equal(PickInput{Dir: s.dir, Filename: "de_inferno-2026-12-04.mp4"}, got)
		s.DirExists(s.dir)
	})
}

type SettingsSuite struct {
	suite.Suite
	store settingsStore
}

func TestSettingsSuite(t *testing.T) { suite.Run(t, new(SettingsSuite)) }

func (s *SettingsSuite) SetupTest() {
	s.store = settingsStore{path: filepath.Join(s.T().TempDir(), "cfg", "render.json")}
}

func (s *SettingsSuite) TestLoad() {
	defaults := RenderSettings{MusicVolume: domain.DefaultMusicVolume}

	s.Run("should return the defaults before anything was saved", func() {
		s.Equal(defaults, s.store.load())
	})

	s.Run("should return the defaults without a location", func() {
		s.Equal(defaults, settingsStore{}.load())
	})

	s.Run("should return the defaults for a damaged file", func() {
		s.Require().NoError(os.MkdirAll(filepath.Dir(s.store.path), 0o750))
		s.Require().NoError(os.WriteFile(s.store.path, []byte("{nope"), 0o600))

		s.Equal(defaults, s.store.load())
	})

	s.Run("should return the defaults for a volume out of range", func() {
		s.Require().NoError(s.store.save(RenderSettings{MusicPath: "/m/a.mp3", MusicVolume: 7}))

		s.Equal(defaults, s.store.load())
	})
}

func (s *SettingsSuite) TestSave() {
	s.Run("should write the settings back, creating the folder", func() {
		want := RenderSettings{MusicPath: "/m/a.mp3", MusicVolume: 0.6}

		s.Require().NoError(s.store.save(want))

		s.Equal(want, s.store.load())
		s.NoFileExists(s.store.path + ".part")
	})

	s.Run("should refuse to save without a location", func() {
		s.Require().Error(settingsStore{}.save(RenderSettings{}))
	})
}

func (s *RenderServiceSuite) TestMusicDialog() {
	var dir string

	s.Run("should open the dialog where the last track was", func() {
		s.SetupTest()
		s.svc.deps.Settings = settingsStore{path: filepath.Join(s.dir, "render.json")}
		s.svc.deps.PickMusic = func(d string) (string, error) {
			dir = d

			return "/m/b.mp3", nil
		}
		err := s.svc.SaveSettings(RenderSettings{MusicPath: "/m/a.mp3", MusicVolume: 0.5})
		s.Require().NoError(err)

		path, err := s.svc.ChooseMusic()

		s.Require().NoError(err)
		s.Equal("/m/b.mp3", path)
		s.Equal("/m", dir)
		s.Equal(RenderSettings{MusicPath: "/m/a.mp3", MusicVolume: 0.5}, s.svc.LoadSettings())
	})

	s.Run("should open the dialog anywhere when nothing was saved", func() {
		s.SetupTest()
		s.svc.deps.PickMusic = func(d string) (string, error) {
			dir = d

			return "", nil
		}

		_, err := s.svc.ChooseMusic()

		s.Require().NoError(err)
		s.Empty(dir)
	})
}
