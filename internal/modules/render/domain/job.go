// Package domain describes a render job: the clips of one demo, how they are joined and the
// video that comes out.
package domain

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type TransitionKind string

const (
	TransitionNone     TransitionKind = "none"
	TransitionFade     TransitionKind = "fade"
	TransitionWipeLeft TransitionKind = "wipeleft"
	TransitionSlide    TransitionKind = "slideleft"
	TransitionZoomIn   TransitionKind = "zoomin"
	TransitionDissolve TransitionKind = "dissolve"
)

var xfadeNames = map[TransitionKind]string{
	TransitionFade:     "fade",
	TransitionWipeLeft: "wipeleft",
	TransitionSlide:    "slideleft",
	TransitionZoomIn:   "zoomin",
	TransitionDissolve: "dissolve",
}

func (k TransitionKind) Valid() bool {
	_, ok := xfadeNames[k]

	return ok || k == TransitionNone
}

func (k TransitionKind) XFade() string { return xfadeNames[k] }

const (
	MinTransition = 100 * time.Millisecond
	MaxTransition = 5 * time.Second
	MaxFPS        = 120
	MaxDimension  = 4096
)

type Clip struct {
	Start time.Duration
	End   time.Duration
}

func (c Clip) Duration() time.Duration { return c.End - c.Start }

type Transition struct {
	Kind     TransitionKind
	Duration time.Duration
}

func (t Transition) Overlaps() bool { return t.Kind != TransitionNone }

type Output struct {
	Path   string
	Width  int
	Height int
	FPS    int
}

const (
	DefaultMusicVolume = 0.35
	DefaultGameVolume  = 1.0
)

var MusicExtensions = []string{".mp3", ".ogg", ".flac", ".wav", ".m4a", ".opus"}

type Music struct {
	Path        string
	Volume      float64
	StartOffset time.Duration
}

func (m Music) Gain() float64 {
	if m.Volume == 0 {
		return DefaultMusicVolume
	}

	return m.Volume
}

func (m Music) validate() error {
	switch {
	case m.Path == "":
		return fmt.Errorf("%w: empty path", ErrInvalidMusic)
	case !slices.Contains(MusicExtensions, strings.ToLower(filepath.Ext(m.Path))):
		return fmt.Errorf("%w: %q is not one of %s", ErrInvalidMusic, filepath.Ext(m.Path),
			strings.Join(MusicExtensions, ", "))
	case m.Volume < 0 || m.Volume > 1:
		return fmt.Errorf("%w: volume %g outside 0-1", ErrInvalidMusic, m.Volume)
	case m.StartOffset < 0:
		return fmt.Errorf("%w: negative start offset %s", ErrInvalidMusic, m.StartOffset)
	}

	return nil
}

type Job struct {
	Demo        string
	Clips       []Clip
	Transitions []Transition
	Output      Output
	GameVolume  float64
	Music       *Music
}

func (j Job) GameGain() float64 {
	if j.GameVolume == 0 {
		return DefaultGameVolume
	}

	return j.GameVolume
}

func (j Job) Between(i int) Transition {
	if i < 0 || i >= len(j.Transitions) {
		return Transition{Kind: TransitionNone}
	}

	return j.Transitions[i]
}

func (j Job) Total() time.Duration {
	var total time.Duration
	for i, c := range j.Clips {
		total += c.Duration()

		if i < len(j.Clips)-1 {
			if t := j.Between(i); t.Overlaps() {
				total -= t.Duration
			}
		}
	}

	return total
}

func (j Job) Validate() error {
	if j.Demo == "" {
		return fmt.Errorf("%w: empty demo path", ErrInvalidJob)
	}

	if len(j.Clips) == 0 {
		return ErrNoClips
	}

	for i, c := range j.Clips {
		if c.Start < 0 || c.End <= c.Start {
			return fmt.Errorf("%w: clip %d range %s-%s", ErrInvalidClip, i, c.Start, c.End)
		}
	}

	if err := j.validateTransitions(); err != nil {
		return err
	}

	if j.GameVolume < 0 || j.GameVolume > 1 {
		return fmt.Errorf("%w: game volume %g outside 0-1", ErrInvalidJob, j.GameVolume)
	}

	if j.Music != nil {
		if err := j.Music.validate(); err != nil {
			return err
		}
	}

	return j.Output.validate()
}

func (j Job) validateTransitions() error {
	if len(j.Transitions) != 0 && len(j.Transitions) != len(j.Clips)-1 {
		return fmt.Errorf("%w: %d transitions for %d clips",
			ErrInvalidTransition, len(j.Transitions), len(j.Clips))
	}

	for i, t := range j.Transitions {
		if !t.Kind.Valid() {
			return fmt.Errorf("%w: unknown kind %q", ErrInvalidTransition, t.Kind)
		}

		if t.Overlaps() && (t.Duration < MinTransition || t.Duration > MaxTransition) {
			return fmt.Errorf("%w: transition %d duration %s outside %s-%s",
				ErrInvalidTransition, i, t.Duration, MinTransition, MaxTransition)
		}
	}
	// A clip must be long enough to hold the overlap into it and out of it.
	for i, c := range j.Clips {
		var overlap time.Duration
		if i > 0 && j.Between(i-1).Overlaps() {
			overlap += j.Between(i - 1).Duration
		}

		if i < len(j.Clips)-1 && j.Between(i).Overlaps() {
			overlap += j.Between(i).Duration
		}

		if overlap > c.Duration() {
			return fmt.Errorf("%w: clip %d (%s) is shorter than its transitions (%s)",
				ErrInvalidTransition, i, c.Duration(), overlap)
		}
	}

	return nil
}

func (o Output) Frames(d time.Duration) int {
	return max(1, int(math.Round(d.Seconds()*float64(o.FPS))))
}

func (o Output) FramesDuration(n int) time.Duration {
	return time.Duration(math.Round(float64(n) * float64(time.Second) / float64(o.FPS)))
}

func (o Output) validate() error {
	switch {
	case o.Path == "":
		return fmt.Errorf("%w: empty path", ErrInvalidOutput)
	case o.Width < 2 || o.Height < 2 || o.Width > MaxDimension || o.Height > MaxDimension:
		return fmt.Errorf("%w: size %dx%d", ErrInvalidOutput, o.Width, o.Height)
	case o.Width%2 != 0 || o.Height%2 != 0:
		return fmt.Errorf("%w: size %dx%d is not even", ErrInvalidOutput, o.Width, o.Height)
	case o.FPS < 1 || o.FPS > MaxFPS:
		return fmt.Errorf("%w: fps %d", ErrInvalidOutput, o.FPS)
	}

	return nil
}
