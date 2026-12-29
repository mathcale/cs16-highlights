// Package ffmpeg joins captured clips with the ffmpeg command line tool.
package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

const (
	defaultBinary = "ffmpeg"
	audioRate     = "48000"
	errTailBytes  = 2000

	mixedLabel = "[amix]"
)

type Composer struct {
	binary string
}

func NewComposer(binary string) *Composer {
	if binary == "" {
		binary = defaultBinary
	}

	return &Composer{binary: binary}
}

func (c *Composer) Compose(ctx context.Context, req port.ComposeRequest) error {
	if len(req.Segments) == 0 {
		return domain.ErrNoClips
	}

	args := buildArgs(req)
	if req.OnFrame != nil {
		args = append(progressArgs(), args...)
	}

	var stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, c.binary, args...) //nolint:gosec // args are a slice, no shell

	cmd.Stderr = &stderr
	if req.OnFrame != nil {
		// A writer, not a pipe: Run drains it before returning, so ffmpeg never blocks.
		cmd.Stdout = newProgressWriter(req.Output, joinedDuration(req), req.OnFrame)
	}

	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}

		return fmt.Errorf("ffmpeg join: %w: %s", err, tail(stderr.String()))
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

func buildArgs(req port.ComposeRequest) []string {
	args := []string{"-y", "-nostdin", "-loglevel", "error"}
	for _, seg := range req.Segments {
		args = append(args, "-i", seg.Path)
	}

	mixing := gameGain(req) != 1

	switch {
	case len(req.Segments) == 1 && !mixing:
		return append(args, "-c", "copy", "-movflags", "+faststart", req.Dest)
	case len(req.Segments) == 1:
		return append(args,
			"-filter_complex", audioGraph(req, "[0:a]"),
			"-map", "0:v", "-map", mixedLabel,
			"-c:v", "copy", "-c:a", "aac", "-b:a", "192k",
			"-movflags", "+faststart",
			req.Dest,
		)
	}

	graph, audio := filterGraph(req), "[aout]"
	if mixing {
		graph += ";" + audioGraph(req, "[aout]")
		audio = mixedLabel
	}

	return append(args,
		"-filter_complex", graph,
		"-map", "[vout]", "-map", audio,
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "18", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		req.Dest,
	)
}

func gameGain(req port.ComposeRequest) float64 {
	if req.GameVolume == 0 {
		return 1
	}

	return req.GameVolume
}

func audioGraph(req port.ComposeRequest, game string) string {
	return fmt.Sprintf("%svolume=%s%s", game, ratio(gameGain(req)), mixedLabel)
}

func ratio(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}

func filterGraph(req port.ComposeRequest) string {
	n := len(req.Segments)

	var parts []string
	for i := 0; i < n; i++ {
		parts = append(parts, fmt.Sprintf(
			"[%d:v]settb=AVTB,fps=%d,setsar=1,format=yuv420p[v%d]", i, req.Output.FPS, i))
		parts = append(parts, fmt.Sprintf(
			"[%d:a]aresample=%s,aformat=sample_fmts=fltp:channel_layouts=stereo[a%d]",
			i, audioRate, i))
	}

	if allHardCuts(req.Transitions) {
		var in strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&in, "[v%d][a%d]", i, i)
		}

		parts = append(parts, fmt.Sprintf("%sconcat=n=%d:v=1:a=1[vout][aout]", in.String(), n))

		return strings.Join(parts, ";")
	}

	curV, curA := "v0", "a0"

	length := req.Segments[0].Duration
	for i := 1; i < n; i++ {
		t := transitionAt(req.Transitions, i-1)

		outV, outA := fmt.Sprintf("vx%d", i), fmt.Sprintf("ax%d", i)
		if i == n-1 {
			outV, outA = "vout", "aout"
		}

		if t.Overlaps() {
			parts = append(parts,
				fmt.Sprintf("[%s][v%d]xfade=transition=%s:duration=%s:offset=%s[%s]",
					curV, i, t.Kind.XFade(), seconds(t.Duration), seconds(length-t.Duration), outV),
				fmt.Sprintf("[%s][a%d]acrossfade=d=%s[%s]", curA, i, seconds(t.Duration), outA))
			length += req.Segments[i].Duration - t.Duration
		} else {
			parts = append(parts,
				fmt.Sprintf("[%s][v%d]concat=n=2:v=1:a=0[%s]", curV, i, outV),
				fmt.Sprintf("[%s][a%d]concat=n=2:v=0:a=1[%s]", curA, i, outA))
			length += req.Segments[i].Duration
		}

		curV, curA = outV, outA
	}

	return strings.Join(parts, ";")
}

func allHardCuts(ts []domain.Transition) bool {
	for _, t := range ts {
		if t.Overlaps() {
			return false
		}
	}

	return true
}

func transitionAt(ts []domain.Transition, i int) domain.Transition {
	if i < len(ts) {
		return ts[i]
	}

	return domain.Transition{Kind: domain.TransitionNone}
}

func seconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 3, 64)
}
