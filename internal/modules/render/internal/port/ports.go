// Package port holds the interfaces the render use case depends on.
package port

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

type SessionRequest struct {
	Demo   string
	Output domain.Output
}

type CaptureRequest struct {
	Clip    domain.Clip
	Dest    string
	OnFrame func(frame, frames int)
}

type ClipCapturer interface {
	Open(ctx context.Context, req SessionRequest) (CaptureSession, error)
}

type CaptureSession interface {
	Capture(ctx context.Context, req CaptureRequest) error
	Close()
}

type Segment struct {
	Path     string
	Duration time.Duration
}

type ComposeRequest struct {
	Segments    []Segment
	Transitions []domain.Transition
	Output      domain.Output
	GameVolume  float64
	Dest        string
	// OnFrame, when set, receives the output frames joined so far out of the joined length.
	OnFrame func(frame, frames int)
}

type Composer interface {
	Compose(ctx context.Context, req ComposeRequest) error
}
