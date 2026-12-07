package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

type scanOptions struct {
	dir  string
	all  bool
	json bool
}

func runScan(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var opts scanOptions

	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.dir, "dir", defaultDemoDir(), "directory with the .dem files")
	fs.BoolVar(&opts.all, "all", false, "include junk demos")
	fs.BoolVar(&opts.json, "json", false, "print JSON instead of a table")

	positional, err := parseInterspersed(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}

		return exitUsage
	}

	if len(positional) > 0 || opts.dir == "" {
		_, _ = fmt.Fprintln(stderr, "scan: expected no arguments and a demo directory (-dir)")

		return exitUsage
	}

	mod := library.New(library.Config{Policy: domain.DefaultJunkPolicy()})

	demos, err := mod.ScanLibrary.Execute(ctx, usecases.ScanInput{
		Dir:         opts.dir,
		IncludeJunk: opts.all,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "scan: %v\n", err)

		return exitRuntime
	}

	if opts.json {
		err = writeJSON(stdout, demos)
	} else {
		err = writeTable(stdout, demos)
	}

	if err != nil {
		_, _ = fmt.Fprintf(stderr, "scan: %v\n", err)

		return exitRuntime
	}

	return exitOK
}

func writeTable(w io.Writer, demos []domain.DemoFile) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	_, _ = fmt.Fprintln(tw, "NAME\tMAP\tDURATION\tSIZE\tFLAGS")
	for _, d := range demos {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			d.Name, d.Map, formatDuration(d.Duration), formatSize(d.Size), flags(d))
	}

	return tw.Flush()
}

func flags(d domain.DemoFile) string {
	var f []string
	if d.Err != "" {
		f = append(f, "ERR")
	}

	if !d.HasDirectory && d.Err == "" {
		f = append(f, "NODIR")
	}

	if d.Truncated {
		f = append(f, "TRUNC")
	}

	if d.Junk {
		f = append(f, "JUNK("+d.JunkReason+")")
	}

	return strings.Join(f, " ")
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)

	h, m, s := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}

	return fmt.Sprintf("%d:%02d", m, s)
}

func formatSize(n int64) string {
	const mib = 1 << 20
	if n < mib {
		return fmt.Sprintf("%.0f KiB", float64(n)/1024)
	}

	return fmt.Sprintf("%.1f MiB", float64(n)/mib)
}

type demoJSON struct {
	Path            string    `json:"path"`
	Name            string    `json:"name"`
	Size            int64     `json:"size"`
	ModTime         time.Time `json:"modTime"`
	Map             string    `json:"map"`
	GameDir         string    `json:"gameDir"`
	DemoProtocol    int32     `json:"demoProtocol"`
	NetProtocol     int32     `json:"netProtocol"`
	DurationSeconds float64   `json:"durationSeconds"`
	HasDirectory    bool      `json:"hasDirectory"`
	Truncated       bool      `json:"truncated"`
	PlaybackFrames  int       `json:"playbackFrames"`
	Junk            bool      `json:"junk"`
	JunkReason      string    `json:"junkReason,omitempty"`
	Error           string    `json:"error,omitempty"`
}

func writeJSON(w io.Writer, demos []domain.DemoFile) error {
	out := make([]demoJSON, len(demos))
	for i, d := range demos {
		out[i] = demoJSON{
			Path: d.Path, Name: d.Name, Size: d.Size, ModTime: d.ModTime, Map: d.Map,
			GameDir: d.GameDir, DemoProtocol: d.DemoProtocol, NetProtocol: d.NetProtocol,
			DurationSeconds: d.Duration.Seconds(), HasDirectory: d.HasDirectory,
			Truncated: d.Truncated, PlaybackFrames: d.PlaybackFrames, Junk: d.Junk,
			JunkReason: d.JunkReason, Error: d.Err,
		}
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(out)
}
