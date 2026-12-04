// Package port holds the interfaces the render use case depends on.
package port

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

// SessionRequest opens the capture of one job: the demo is loaded once for all its clips.
type SessionRequest struct {
	Demo   string
	Output domain.Output
}

type CaptureRequest struct {
	Clip domain.Clip
	// Dest is the mp4 (H.264 video and AAC audio) the session writes.
	Dest string
	// OnFrame is called after each captured frame; it may be nil.
	OnFrame func(frame, frames int)
}

// ClipCapturer starts a capture session. Starting is the expensive part (browser and engine
// boot), so a job opens one session and records all its clips in it.
type ClipCapturer interface {
	Open(ctx context.Context, req SessionRequest) (CaptureSession, error)
}

// CaptureSession plays clips of one demo, in any order, and records each to a file.
type CaptureSession interface {
	Capture(ctx context.Context, req CaptureRequest) error
	Close()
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
	// GameVolume is the gain of the game audio, 1 leaves it alone.
	GameVolume float64
	// Music, when set, is mixed under the game audio for the whole video.
	Music *domain.Music
	Dest  string
}

// Composer joins captured clips into the final video.
type Composer interface {
	Compose(ctx context.Context, req ComposeRequest) error
}
