// Package domain holds the clip list a user builds for one demo: ordered clips and the
// transitions between them.
package domain

import (
	"fmt"
	"time"
)

const ManualSource = "manual"

const (
	MinTransition = 200 * time.Millisecond
	MaxTransition = 1500 * time.Millisecond
	MaxLabelLen   = 200
)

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

type Transition struct {
	Name     string
	Duration time.Duration
}

type Clip struct {
	ID         string
	Start      time.Duration
	End        time.Duration
	Label      string
	Source     string
	Transition Transition
}

func (c Clip) Duration() time.Duration { return c.End - c.Start }

type ListKey struct {
	DemoPath string
	Match    int
}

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

type Project struct {
	DemoPath string
	Clips    int
	Total    time.Duration
	SavedAt  time.Time
}
