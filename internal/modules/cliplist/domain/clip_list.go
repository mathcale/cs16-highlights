// Package domain holds the clip list a user builds for one demo: ordered clips and the
// transitions between them.
package domain

import (
	"fmt"
	"time"
)

// ManualSource marks a clip the user added by hand instead of from a highlight.
const ManualSource = "manual"

const (
	MinTransition = 200 * time.Millisecond
	MaxTransition = 1500 * time.Millisecond
	MaxLabelLen   = 200
)

// Transition names are the ffmpeg xfade names the renderer will use, plus none for a hard cut.
const (
	TransitionNone     = "none"
	TransitionFade     = "fade"
	TransitionWipeLeft = "wipeleft"
	TransitionSlide    = "slideleft"
	TransitionZoomIn   = "zoomin"
	TransitionDissolve = "dissolve"
)

var transitionNames = map[string]bool{
	TransitionNone:     true,
	TransitionFade:     true,
	TransitionWipeLeft: true,
	TransitionSlide:    true,
	TransitionZoomIn:   true,
	TransitionDissolve: true,
}

// Transition joins a clip to the next one. Duration is meaningless when Name is none.
type Transition struct {
	Name     string
	Duration time.Duration
}

// Clip is a span of demo playback time. Source is the id of the highlight it came from or
// ManualSource. Transition leads out of this clip into the next one and is ignored on the last.
type Clip struct {
	ID         string
	Start      time.Duration
	End        time.Duration
	Label      string
	Source     string
	Transition Transition
}

func (c Clip) Duration() time.Duration { return c.End - c.Start }

// ListKey identifies one clip list: a demo can hold several matches (one per map) and clip
// times are relative to the match, so each match keeps its own list. Match is the index in the
// demo's match list, 0 for the first.
type ListKey struct {
	DemoPath string
	Match    int
}

// Validate rejects a key that cannot name a list.
func (k ListKey) Validate() error {
	if k.DemoPath == "" {
		return ErrEmptyDemoPath
	}
	if k.Match < 0 {
		return ErrInvalidMatch
	}
	return nil
}

type ClipList struct {
	Clips []Clip
}

// Total is the length of the rendered video: the clips minus the overlap of each transition.
func (l ClipList) Total() time.Duration {
	var total time.Duration
	for i, c := range l.Clips {
		total += c.Duration()
		if i < len(l.Clips)-1 && c.Transition.Name != TransitionNone {
			total -= c.Transition.Duration
		}
	}
	return total
}

// Validate checks the invariants the renderer relies on.
func (l ClipList) Validate() error {
	seen := make(map[string]bool, len(l.Clips))
	for i, c := range l.Clips {
		if err := c.validate(); err != nil {
			return fmt.Errorf("clip %d: %w", i, err)
		}
		if seen[c.ID] {
			return fmt.Errorf("clip %d: %w: %q", i, ErrDuplicateClip, c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}

func (c Clip) validate() error {
	switch {
	case c.ID == "":
		return fmt.Errorf("%w: empty id", ErrInvalidClip)
	case c.Start < 0 || c.End <= c.Start:
		return fmt.Errorf("%w: range %s-%s", ErrInvalidClip, c.Start, c.End)
	case len(c.Label) > MaxLabelLen:
		return fmt.Errorf("%w: label longer than %d", ErrInvalidClip, MaxLabelLen)
	case c.Source == "":
		return fmt.Errorf("%w: empty source", ErrInvalidClip)
	}
	return c.Transition.validate()
}

func (t Transition) validate() error {
	if !transitionNames[t.Name] {
		return fmt.Errorf("%w: unknown name %q", ErrInvalidTransition, t.Name)
	}
	if t.Name != TransitionNone && (t.Duration < MinTransition || t.Duration > MaxTransition) {
		return fmt.Errorf("%w: duration %s outside %s-%s",
			ErrInvalidTransition, t.Duration, MinTransition, MaxTransition)
	}
	return nil
}
