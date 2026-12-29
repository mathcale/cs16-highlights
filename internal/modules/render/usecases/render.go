package usecases

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

const WorkDirPrefix = "cs16hl-render-"

type RenderInput struct {
	Job        domain.Job
	OnProgress func(domain.Progress)
}

type RenderUseCase struct {
	capturer port.ClipCapturer
	composer port.Composer
}

func NewRenderUseCase(capturer port.ClipCapturer, composer port.Composer) *RenderUseCase {
	return &RenderUseCase{capturer: capturer, composer: composer}
}

func (uc *RenderUseCase) Execute(ctx context.Context, in RenderInput) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	job := in.Job
	if err := job.Validate(); err != nil {
		return apperror.New(err, apperror.KindInvalid, "render")
	}

	report := in.OnProgress
	if report == nil {
		report = func(domain.Progress) {}
	}

	outDir := filepath.Dir(job.Output.Path)
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return apperror.New(err, apperror.KindInternal, "create the output folder "+outDir)
	}

	if err := checkWritable(outDir); err != nil {
		return apperror.New(err, apperror.KindInvalid, "the output folder is not writable: "+outDir)
	}

	work, err := os.MkdirTemp("", WorkDirPrefix)
	if err != nil {
		return apperror.New(err, apperror.KindInternal, "render")
	}

	defer func() { _ = os.RemoveAll(work) }()

	segments, err := uc.captureAll(ctx, job, work, report)
	if err != nil {
		return err
	}

	joining := domain.Progress{Stage: domain.StageJoin, Clip: len(job.Clips), Clips: len(job.Clips)}
	report(joining)

	joined := filepath.Join(work, "joined.mp4")

	err = uc.composer.Compose(ctx, port.ComposeRequest{
		Segments:    segments,
		Transitions: job.Transitions,
		Output:      job.Output,
		GameVolume:  job.GameGain(),
		Dest:        joined,
		OnFrame: func(frame, frames int) {
			p := joining
			p.Frame, p.Frames = frame, frames
			report(p)
		},
	})
	if err != nil {
		return failure(ctx, err, "join clips")
	}

	if err := moveFile(joined, job.Output.Path); err != nil {
		return apperror.New(err, apperror.KindInternal, "render")
	}

	report(domain.Progress{Stage: domain.StageDone, Clip: len(job.Clips), Clips: len(job.Clips)})

	return nil
}

func (uc *RenderUseCase) captureAll(
	ctx context.Context,
	job domain.Job,
	work string,
	report func(domain.Progress),
) ([]port.Segment, error) {
	report(domain.Progress{Stage: domain.StageCapture, Clip: 1, Clips: len(job.Clips)})

	session, err := uc.capturer.Open(ctx, port.SessionRequest{Demo: job.Demo, Output: job.Output})
	if err != nil {
		return nil, failure(ctx, err, "open capture session")
	}
	defer session.Close()

	segments := make([]port.Segment, 0, len(job.Clips))
	for i, clip := range job.Clips {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		n := i + 1
		if n > 1 {
			report(domain.Progress{Stage: domain.StageCapture, Clip: n, Clips: len(job.Clips)})
		}

		dest := filepath.Join(work, fmt.Sprintf("clip-%03d.mp4", n))

		err := session.Capture(ctx, port.CaptureRequest{
			Clip: clip,
			Dest: dest,
			OnFrame: func(frame, frames int) {
				report(domain.Progress{
					Stage: domain.StageCapture, Clip: n, Clips: len(job.Clips),
					Frame: frame, Frames: frames,
				})
			},
		})
		if err != nil {
			return nil, failure(ctx, err, fmt.Sprintf("capture clip %d", n))
		}

		frames := job.Output.Frames(clip.Duration())
		segments = append(segments, port.Segment{
			Path: dest, Duration: job.Output.FramesDuration(frames),
		})
	}

	return segments, nil
}

// checkWritable fails fast, before the capture, when the video could not be written. The probe
// has a unique name and is removed at once, so no existing file is touched or left behind.
func checkWritable(dir string) error {
	probe, err := os.CreateTemp(dir, ".cs16hl-probe-")
	if err != nil {
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			return pathErr.Err
		}

		return err
	}

	name := probe.Name()
	err = probe.Close()

	if rmErr := os.Remove(name); err == nil {
		err = rmErr
	}

	return err
}

func moveFile(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil || !errors.Is(err, syscall.EXDEV) {
		return err
	}

	part, err := os.CreateTemp(filepath.Dir(dst), ".cs16hl-part-")
	if err != nil {
		return err
	}

	partPath := part.Name()
	if err = copyInto(part, src); err == nil {
		err = os.Rename(partPath, dst)
	}

	if err != nil {
		_ = os.Remove(partPath)
	}

	return err
}

func copyInto(dst *os.File, src string) error {
	in, err := os.Open(src) //nolint:gosec // the joined video of this job
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	_, copyErr := io.Copy(dst, in)

	return errors.Join(copyErr, dst.Close())
}

func failure(ctx context.Context, err error, msg string) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}

	return apperror.New(err, apperror.KindInternal, msg)
}
