package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

const (
	eventRenderProgress  = "render:progress"
	eventRenderDone      = "render:done"
	eventRenderError     = "render:error"
	eventRenderCancelled = "render:cancelled"

	stageQueued = "queued"

	progressEvery  = 100 * time.Millisecond
	captureShare   = 95.0
	joinShare      = 99.0
	etaMinFraction = 0.01
	etaUnknown     = -1.0
	maxDoneKept    = 50
	errNoChromium  = "no Chromium found: install chromium or set CS16HL_CHROMIUM to its path"
)

func init() {
	application.RegisterEvent[RenderProgress](eventRenderProgress)
	application.RegisterEvent[RenderDone](eventRenderDone)
	application.RegisterEvent[RenderError](eventRenderError)
	application.RegisterEvent[RenderCancelled](eventRenderCancelled)
}

type RenderRequest struct {
	Demo        string    `json:"demo"`
	Map         string    `json:"map"`
	Clips       []ClipDTO `json:"clips"`
	Preset      string    `json:"preset"`
	Output      string    `json:"output"`
	MusicPath   string    `json:"musicPath"`
	MusicVolume float64   `json:"musicVolume"`
	GameVolume  float64   `json:"gameVolume"`
}

type RenderProgress struct {
	JobID      string  `json:"jobID"`
	Stage      string  `json:"stage"`
	Clip       int     `json:"clip"`
	Clips      int     `json:"clips"`
	Frame      int     `json:"frame"`
	Frames     int     `json:"frames"`
	Percent    float64 `json:"percent"`
	EtaSeconds float64 `json:"etaSeconds"`
}

type RenderDone struct {
	JobID string `json:"jobID"`
	Path  string `json:"path"`
}

type RenderError struct {
	JobID   string `json:"jobID"`
	Message string `json:"message"`
}

type RenderCancelled struct {
	JobID string `json:"jobID"`
}

type renderer interface {
	Execute(ctx context.Context, in usecases.RenderInput) error
}

type RenderDeps struct {
	Renderer     renderer
	FindChromium func() (string, error)
	Emit         func(name string, data any)
	Output       OutputPaths
	OpenDir      func(dir string) error
	Now          func() time.Time
	PickMusic    func(dir string) (string, error)
	Settings     settingsStore
}

type RenderService struct {
	deps RenderDeps

	mu      sync.Mutex
	queue   []*renderJob
	working bool
	seq     int
	done    map[string]struct{}
	doneLog []string
	wg      sync.WaitGroup
}

type renderJob struct {
	id     string
	job    domain.Job
	ctx    context.Context
	cancel context.CancelFunc
}

func NewRenderService(deps RenderDeps) *RenderService {
	if deps.Now == nil {
		deps.Now = time.Now
	}

	return &RenderService{deps: deps, done: map[string]struct{}{}}
}

func (s *RenderService) ChooseOutput(mapName string) (string, error) {
	return s.deps.Output.Choose(mapName, s.deps.Now())
}

func (s *RenderService) ChooseMusic() (string, error) {
	dir := ""
	if last := s.deps.Settings.load().MusicPath; last != "" {
		dir = filepath.Dir(last)
	}

	return s.deps.PickMusic(dir)
}

func (s *RenderService) LoadSettings() RenderSettings {
	return s.deps.Settings.load()
}

func (s *RenderService) SaveSettings(settings RenderSettings) error {
	return s.deps.Settings.save(settings)
}

func (s *RenderService) OpenFolder(path string) error {
	s.mu.Lock()
	_, ok := s.done[path]
	s.mu.Unlock()

	if !ok {
		return errors.New("not a video rendered in this session")
	}

	return s.deps.OpenDir(filepath.Dir(path))
}

func (s *RenderService) Start(req RenderRequest) (string, error) {
	if _, err := s.deps.FindChromium(); err != nil {
		return "", errors.New(errNoChromium)
	}

	job, err := s.deps.Output.job(req, s.deps.Now())
	if err != nil {
		return "", err
	}

	if err := job.Validate(); err != nil {
		return "", err
	}

	ctx, cancel := context.WithCancel(context.Background())

	s.mu.Lock()
	s.seq++
	rj := &renderJob{id: fmt.Sprintf("render-%d", s.seq), job: job, ctx: ctx, cancel: cancel}
	s.queue = append(s.queue, rj)

	waiting := s.working
	if !waiting {
		s.working = true

		s.wg.Add(1)
		go s.work()
	} else {
		// Emitted under the lock: the job cannot start, nor Cancel emit, before it.
		s.deps.Emit(eventRenderProgress, RenderProgress{
			JobID: rj.id, Stage: stageQueued, Clips: len(job.Clips), EtaSeconds: etaUnknown,
		})
	}
	s.mu.Unlock()

	return rj.id, nil
}

func (s *RenderService) Cancel(jobID string) {
	s.mu.Lock()
	for i, rj := range s.queue {
		if rj.id != jobID {
			continue
		}

		rj.cancel()

		if i > 0 || !s.working {
			s.queue = append(s.queue[:i], s.queue[i+1:]...)
			s.mu.Unlock()
			s.deps.Emit(eventRenderCancelled, RenderCancelled{JobID: jobID})

			return
		}

		break
	}
	s.mu.Unlock()
}

func (s *RenderService) work() {
	defer s.wg.Done()

	for {
		s.mu.Lock()
		if len(s.queue) == 0 {
			s.working = false
			s.mu.Unlock()

			return
		}

		rj := s.queue[0]
		s.mu.Unlock()

		s.run(rj)

		s.mu.Lock()
		s.queue = s.queue[1:]
		s.mu.Unlock()
	}
}

func (s *RenderService) run(rj *renderJob) {
	defer rj.cancel()

	tracker := newProgressTracker(rj, s.deps.Now, s.deps.Emit)

	err := s.deps.Renderer.Execute(rj.ctx, usecases.RenderInput{
		Job: rj.job, OnProgress: tracker.update,
	})
	switch {
	case errors.Is(rj.ctx.Err(), context.Canceled):
		s.deps.Emit(eventRenderCancelled, RenderCancelled{JobID: rj.id})
	case err != nil:
		s.deps.Emit(eventRenderError, RenderError{JobID: rj.id, Message: err.Error()})
	default:
		s.markDone(rj.job.Output.Path)
		s.deps.Emit(eventRenderDone, RenderDone{JobID: rj.id, Path: rj.job.Output.Path})
	}
}

func (s *RenderService) markDone(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.done[path]; ok {
		return
	}

	s.done[path] = struct{}{}

	s.doneLog = append(s.doneLog, path)
	for len(s.doneLog) > maxDoneKept {
		delete(s.done, s.doneLog[0])
		s.doneLog = s.doneLog[1:]
	}
}

type progressTracker struct {
	id      string
	job     domain.Job
	total   int
	now     func() time.Time
	emit    func(string, any)
	started time.Time
	last    time.Time
	lastKey [2]int
}

func newProgressTracker(
	rj *renderJob,
	now func() time.Time,
	emit func(string, any),
) *progressTracker {
	t := &progressTracker{id: rj.id, job: rj.job, now: now, emit: emit}
	for _, c := range rj.job.Clips {
		t.total += rj.job.Output.Frames(c.Duration())
	}

	return t
}

func (t *progressTracker) update(p domain.Progress) {
	if p.Stage == domain.StageDone {
		return
	}

	at := t.now()
	if t.started.IsZero() {
		t.started = at
	}

	key := [2]int{int(p.Stage[0]), p.Clip}
	if key == t.lastKey && at.Sub(t.last) < progressEvery && p.Frame != p.Frames {
		return
	}

	t.lastKey, t.last = key, at

	percent := t.percent(p)

	eta := etaUnknown
	if fraction := percent / 100; fraction >= etaMinFraction {
		eta = at.Sub(t.started).Seconds() * (1 - fraction) / fraction
	}

	t.emit(eventRenderProgress, RenderProgress{
		JobID: t.id, Stage: string(p.Stage), Clip: p.Clip, Clips: p.Clips,
		Frame: p.Frame, Frames: p.Frames, Percent: percent, EtaSeconds: eta,
	})
}

func (t *progressTracker) percent(p domain.Progress) float64 {
	if p.Stage == domain.StageJoin {
		return joinShare
	}

	before := 0
	for i := 0; i < p.Clip-1 && i < len(t.job.Clips); i++ {
		before += t.job.Output.Frames(t.job.Clips[i].Duration())
	}

	within := 0.0

	if p.Frames > 0 && p.Clip >= 1 && p.Clip <= len(t.job.Clips) {
		clipFrames := t.job.Output.Frames(t.job.Clips[p.Clip-1].Duration())
		within = float64(clipFrames) * min(1, float64(p.Frame)/float64(p.Frames))
	}

	return captureShare * (float64(before) + within) / float64(max(t.total, 1))
}
