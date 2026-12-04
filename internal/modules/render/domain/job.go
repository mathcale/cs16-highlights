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

// Transition kinds. Every kind except none is an ffmpeg xfade transition.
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

// XFade is the ffmpeg xfade transition name, empty for none.
func (k TransitionKind) XFade() string { return xfadeNames[k] }

const (
	MinTransition = 100 * time.Millisecond
	MaxTransition = 5 * time.Second
	MaxFPS        = 120
	MaxDimension  = 4096
)

// Clip is a span of demo playback time.
type Clip struct {
	Start time.Duration
	End   time.Duration
}

func (c Clip) Duration() time.Duration { return c.End - c.Start }

// Transition joins a clip to the next one. Duration is ignored when Kind is none.
type Transition struct {
	Kind     TransitionKind
	Duration time.Duration
}

// Overlaps reports whether the transition makes two clips share screen time.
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

// MusicExtensions are the audio files ffmpeg can read that a job accepts as music.
var MusicExtensions = []string{".mp3", ".ogg", ".flac", ".wav", ".m4a", ".opus"}

// Music is a background track mixed under the game audio. It loops when shorter than the
// video and is cut when longer. Volume is 0 to 1, zero meaning DefaultMusicVolume; StartOffset
// skips that much of the track first.
type Music struct {
	Path        string
	Volume      float64
	StartOffset time.Duration
}

// Gain is the volume to apply, with the default filled in.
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

// Job renders Clips of Demo into one video. Transitions has one entry between each pair of
// neighbouring clips; empty means hard cuts. GameVolume is 0 to 1, zero meaning
// DefaultGameVolume (a muted game is not expressible, ask for a tiny volume instead). Music is
// optional.
type Job struct {
	Demo        string
	Clips       []Clip
	Transitions []Transition
	Output      Output
	GameVolume  float64
	Music       *Music
}

// GameGain is the volume of the game audio, with the default filled in.
func (j Job) GameGain() float64 {
	if j.GameVolume == 0 {
		return DefaultGameVolume
	}
	return j.GameVolume
}

// Between returns the transition after clip i (none when the job names no transitions).
func (j Job) Between(i int) Transition {
	if i < 0 || i >= len(j.Transitions) {
		return Transition{Kind: TransitionNone}
	}
	return j.Transitions[i]
}

// Total is the length of the video: the clips minus the overlap of each transition.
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

// Validate checks everything the pipeline relies on before any work starts.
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

// Frames is how many frames of the output cover d, never fewer than one.
func (o Output) Frames(d time.Duration) int {
	return max(1, int(math.Round(d.Seconds()*float64(o.FPS))))
}

// FramesDuration is the length of n frames of the output.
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
