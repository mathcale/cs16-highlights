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

	musicFadeIn  = time.Second
	musicFadeOut = 2 * time.Second
	// mixedLabel is the audio stream the mix graph produces.
	mixedLabel = "[amix]"
	// peakLimit keeps the sum of game and music below full scale: amix does not normalize.
	peakLimit = "0.95"
)

type Composer struct {
	binary string
}

// NewComposer uses the ffmpeg found on PATH when binary is empty.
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
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.binary, args...) //nolint:gosec // args are a slice, no shell
	cmd.Stderr = &stderr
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
	mixing := req.Music != nil || gameGain(req) != 1
	if req.Music != nil {
		args = append(args, "-stream_loop", "-1", "-i", req.Music.Path)
	}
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

// length is the video length: the segments minus the overlap of each transition.
func length(req port.ComposeRequest) time.Duration {
	var total time.Duration
	for i, seg := range req.Segments {
		total += seg.Duration
		if i > 0 {
			if t := transitionAt(req.Transitions, i-1); t.Overlaps() {
				total -= t.Duration
			}
		}
	}
	return total
}

// audioGraph applies the game volume to the audio stream game and, when there is music, mixes
// the music under it. The music is the input after the segments. It is looped by
// -stream_loop, then cut to the video length from its start offset, so the loop is seamless
// across the offset. The game audio sets the length of the mix; the music fades in at the start
// and out over the end, and the game is never ducked.
func audioGraph(req port.ComposeRequest, game string) string {
	var parts []string
	if gain := gameGain(req); gain != 1 {
		out := "[gv]"
		if req.Music == nil {
			out = mixedLabel
		}
		parts = append(parts, fmt.Sprintf("%svolume=%s%s", game, ratio(gain), out))
		game = out
	}
	if req.Music == nil {
		return strings.Join(parts, ";")
	}

	total, start := length(req), req.Music.StartOffset
	fadeIn, fadeOut := min(musicFadeIn, total/2), min(musicFadeOut, total/2)
	parts = append(parts,
		fmt.Sprintf("[%d:a]aresample=%s,aformat=sample_fmts=fltp:channel_layouts=stereo,"+
			"atrim=start=%s:end=%s,asetpts=PTS-STARTPTS,volume=%s,"+
			"afade=t=in:st=0:d=%s,afade=t=out:st=%s:d=%s[am]",
			len(req.Segments), audioRate, seconds(start), seconds(start+total),
			ratio(req.Music.Gain()), seconds(fadeIn), seconds(total-fadeOut), seconds(fadeOut)),
		fmt.Sprintf("%s[am]amix=inputs=2:duration=first:normalize=0:dropout_transition=0,"+
			"alimiter=limit=%s%s", game, peakLimit, mixedLabel))
	return strings.Join(parts, ";")
}

func ratio(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}

// filterGraph joins the inputs left to right. A transition becomes an xfade on the video and
// an acrossfade on the audio of the same length; a hard cut becomes a concat. After each step
// the running length is known, which is what xfade needs for its offset: the transition starts
// when the clip so far has only the overlap left.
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
