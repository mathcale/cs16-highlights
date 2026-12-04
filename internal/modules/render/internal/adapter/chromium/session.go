package chromium

import (
	"context"
	"fmt"
	"os"

	"github.com/chromedp/chromedp"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

// session is one job's capture: the local server, Chromium and the engine, booted once. Every
// clip seeks the same page, in any order (demo_seek also goes backwards).
type session struct {
	ffmpeg        string
	out           domain.Output
	srv           *server
	browser       context.Context
	cancelBrowser context.CancelFunc
	cancelAlloc   context.CancelFunc
	logf          func(format string, args ...any)
}

// Close stops Chromium and the capture server.
func (s *session) Close() { s.shutdown() }

func (s *session) shutdown() {
	s.shutdownBrowser()
	s.srv.Close()
}

// shutdownBrowser leaves the server alone: Open owns it and reuses it across GPU attempts.
func (s *session) shutdownBrowser() {
	s.cancelBrowser()
	_ = chromedp.Cancel(s.browser)
	s.cancelAlloc()
}

// Capture seeks to the clip and writes it to req.Dest as H.264 and AAC. A cancelled ctx also
// ends the session: the page is stopped mid frame.
func (s *session) Capture(ctx context.Context, req port.CaptureRequest) error {
	stop := context.AfterFunc(ctx, s.cancelBrowser)
	defer stop()
	err := s.record(ctx, req)
	if err != nil {
		err = s.withTail(ctx, err)
	}
	return pageError(ctx, err)
}

// withTail adds the last lines the engine printed, which usually name the failure.
func (s *session) withTail(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	var tail string
	_ = await(s.browser, "capture.tail()", &tail)
	if tail == "" {
		return err
	}
	return fmt.Errorf("%w (engine: %s)", err, tail)
}

func (s *session) record(ctx context.Context, req port.CaptureRequest) error {
	out := s.out
	frames := out.Frames(req.Clip.Duration())
	seekTo := max(0, req.Clip.Start.Seconds()-prerollSecond)
	warm := max(minWarmFrames, int(float64(out.FPS)*(req.Clip.Start.Seconds()-seekTo)+0.5))

	cue := fmt.Sprintf("capture.cue({seekTo: %.3f, warm: %d, fps: %d})", seekTo, warm, out.FPS)
	if err := await(s.browser, cue, nil); err != nil {
		return fmt.Errorf("seek to %.1fs: %w", seekTo, err)
	}

	silent := req.Dest + ".video.mp4"
	audio := req.Dest + ".audio.f32"
	defer func() { _ = os.Remove(silent); _ = os.Remove(audio) }()

	enc, err := startEncoder(ctx, s.ffmpeg, out, silent)
	if err != nil {
		return err
	}
	sink := newFrameSink(enc.stdin, func(done int) {
		if req.OnFrame != nil {
			req.OnFrame(done, frames)
		}
	})
	s.srv.Expect(sink, audio)

	pageErr := s.stepFrames(frames)
	if err := enc.finish(); pageErr == nil && err != nil {
		pageErr = err
	}
	if pageErr != nil {
		return pageErr
	}
	if written := sink.Written(); written != frames {
		return fmt.Errorf("captured %d of %d frames", written, frames)
	}
	if err := await(s.browser, "capture.finish()", nil); err != nil {
		return fmt.Errorf("collect audio: %w", err)
	}
	return mux(ctx, s.ffmpeg, silent, audio, req.Dest)
}

func (s *session) stepFrames(frames int) error {
	for first := 0; first < frames; first += batchFrames {
		count := min(batchFrames, frames-first)
		expr := fmt.Sprintf("capture.record({first: %d, count: %d, fps: %d})", first, count, s.out.FPS)
		var res struct{ First float64 }
		if err := await(s.browser, expr, &res); err != nil {
			return fmt.Errorf("capture frames %d-%d: %w", first, first+count-1, err)
		}
		if first == 0 && s.logf != nil {
			s.logf("first captured frame at demo time %.3f", res.First)
		}
	}
	return nil
}
