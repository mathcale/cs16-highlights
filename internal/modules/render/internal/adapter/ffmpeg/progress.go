package ffmpeg

import (
	"bytes"
	"strconv"
	"strings"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

const (
	statsPeriod = "0.1"
	// maxLine bounds the kept part of a line. The keys read here are far shorter.
	maxLine = 256
)

func progressArgs() []string {
	return []string{"-progress", "pipe:1", "-nostats", "-stats_period", statsPeriod}
}

// joinedDuration is the length of the joined video: the segments minus the overlaps.
func joinedDuration(req port.ComposeRequest) time.Duration {
	var total time.Duration
	for i, seg := range req.Segments {
		total += seg.Duration

		if i < len(req.Segments)-1 {
			if t := transitionAt(req.Transitions, i); t.Overlaps() {
				total -= t.Duration
			}
		}
	}

	return total
}

// progressWriter turns the key=value lines of ffmpeg -progress into frame counts, which only
// go up and never pass the total.
type progressWriter struct {
	output  domain.Output
	total   int
	last    int
	line    []byte
	tooLong bool
	onFrame func(frame, frames int)
}

func newProgressWriter(
	output domain.Output,
	length time.Duration,
	onFrame func(frame, frames int),
) *progressWriter {
	return &progressWriter{output: output, total: output.Frames(length), onFrame: onFrame}
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n := len(p)

	for len(p) > 0 {
		head, rest, found := bytes.Cut(p, []byte{'\n'})
		if !w.tooLong && len(w.line)+len(head) <= maxLine {
			w.line = append(w.line, head...)
		} else {
			w.tooLong = true
		}

		if found {
			if !w.tooLong {
				w.parse(string(bytes.TrimSpace(w.line)))
			}

			w.line, w.tooLong = w.line[:0], false
		}

		p = rest
	}

	return n, nil
}

func (w *progressWriter) parse(line string) {
	key, value, _ := strings.Cut(line, "=")

	switch key {
	case "out_time_us":
		// "N/A" and negative values show up before the first frame is out.
		us, err := strconv.ParseInt(value, 10, 64)
		if err != nil || us <= 0 {
			return
		}

		w.report(w.output.Frames(time.Duration(us) * time.Microsecond))
	case "progress":
		if value == "end" {
			w.report(w.total)
		}
	}
}

func (w *progressWriter) report(frame int) {
	frame = min(frame, w.total)
	if frame <= w.last {
		return
	}

	w.last = frame
	w.onFrame(frame, w.total)
}
