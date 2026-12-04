// Package port holds the interfaces the render use case depends on.
package port

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

type CaptureRequest struct {
	Demo   string
	Clip   domain.Clip
	Output domain.Output
	// Dest is the mp4 (H.264 video and AAC audio) the capturer writes.
	Dest string
	// OnFrame is called after each captured frame; it may be nil.
	OnFrame func(frame, frames int)
}

// ClipCapturer plays one clip of a demo and records it.
type ClipCapturer interface {
	Capture(ctx context.Context, req CaptureRequest) error
}

// Segment is a captured clip file and its length.
type Segment struct {
	Path     string
	Duration time.Duration
}

type ComposeRequest struct {
	Segments []Segment
	// Transitions has one entry between each pair of segments, or none for hard cuts.
	Transitions []domain.Transition
	Output      domain.Output
	Dest        string
}

// Composer joins captured clips into the final video.
type Composer interface {
	Compose(ctx context.Context, req ComposeRequest) error
}
