package chromium

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

const (
	errTailBytes = 2000
	codecFlag    = "-c:v"
)

// encoder is an ffmpeg process that turns a stream of JPEG frames into H.264.
type encoder struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *bytes.Buffer
}

func startEncoder(
	ctx context.Context, ffmpeg string, out domain.Output, dest string,
) (*encoder, error) {
	args := []string{
		"-y", "-nostdin", "-loglevel", "error",
		"-f", "image2pipe", "-framerate", strconv.Itoa(out.FPS),
		codecFlag, "mjpeg", "-i", "-",
		"-an", codecFlag, "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p",
		dest,
	}
	cmd := exec.CommandContext(ctx, ffmpeg, args...) //nolint:gosec // args are a slice, no shell
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg: %w", err)
	}
	return &encoder{cmd: cmd, stdin: stdin, stderr: &stderr}, nil
}

// finish closes the input and waits for ffmpeg to write the file.
func (e *encoder) finish() error {
	_ = e.stdin.Close()
	if err := e.cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg encode: %w: %s", err, tail(e.stderr.String()))
	}
	return nil
}

// mux puts the audio (f32le, 48 kHz, stereo) next to the encoded video and encodes it to AAC;
// the video is copied.
func mux(ctx context.Context, ffmpeg, video, audio, dest string) error {
	args := []string{
		"-y", "-nostdin", "-loglevel", "error",
		"-i", video,
		"-f", "f32le", "-ar", "48000", "-ac", "2", "-i", audio,
		"-map", "0:v", "-map", "1:a", codecFlag, "copy", "-c:a", "aac", "-b:a", "192k",
		"-shortest", "-movflags", "+faststart",
		dest,
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, ffmpeg, args...) //nolint:gosec // args are a slice, no shell
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("ffmpeg mux: %w: %s", err, tail(stderr.String()))
	}
	return nil
}

func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > errTailBytes {
		s = "..." + s[len(s)-errTailBytes:]
	}
	return s
}
