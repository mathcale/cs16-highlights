package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mathcale/cs16-highlights/frontend"
	"github.com/mathcale/cs16-highlights/internal/modules/gamefiles"
	"github.com/mathcale/cs16-highlights/internal/modules/match"
	musecases "github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
	"github.com/mathcale/cs16-highlights/internal/modules/render"
	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

const engineDir = "dist/xash"

type renderOptions struct {
	dir        string
	out        string
	clips      string
	highlights int
	transition string
	transDur   float64
	size       string
	fps        int
	gpu        string
	hlRoot     string
	music      string
	musicVol   float64
	gameVol    float64
}

func runRender(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var opts renderOptions
	flags := flag.NewFlagSet("render", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&opts.dir, "dir", defaultDemoDir(), "directory used to resolve a bare demo name")
	flags.StringVar(&opts.out, "out", "", "output video path (mp4)")
	flags.StringVar(&opts.clips, "clips", "",
		"clips as start-end seconds, comma separated (for example 377.9-385.4,500-510)")
	flags.IntVar(&opts.highlights, "highlights", 0, "render the top N highlights of the recorder")
	flags.StringVar(&opts.transition, "transition", string(domain.TransitionNone),
		"between clips: none, fade, wipeleft, slideleft, zoomin or dissolve")
	flags.Float64Var(&opts.transDur, "transition-duration", 0.5, "transition length in seconds")
	flags.StringVar(&opts.size, "size", "1280x720", "video size, WIDTHxHEIGHT")
	flags.IntVar(&opts.fps, "fps", 60, "frames per second")
	flags.StringVar(&opts.gpu, "gpu", string(domain.GPUAuto), "auto, gles, vulkan or swiftshader")
	flags.StringVar(&opts.hlRoot, "hl-root", defaultGameDir(), "Half-Life install folder")
	flags.StringVar(&opts.music, "music", "",
		"background music file ("+strings.Join(domain.MusicExtensions, ", ")+")")
	flags.Float64Var(&opts.musicVol, "music-volume", domain.DefaultMusicVolume,
		"music volume, 0 to 1")
	flags.Float64Var(&opts.gameVol, "game-volume", domain.DefaultGameVolume,
		"game audio volume, 0 to 1")
	positional, err := parseInterspersed(flags, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(positional) != 1 {
		_, _ = fmt.Fprintln(stderr, "render: expected one demo path or name")
		return exitUsage
	}
	if err = opts.validate(); err != nil {
		_, _ = fmt.Fprintf(stderr, "render: %v\n", err)
		return exitUsage
	}

	demo, err := absDemoPath(positional[0], opts.dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "render: %v\n", err)
		return exitRuntime
	}
	job, err := opts.job(ctx, demo)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "render: %v\n", err)
		return exitRuntime
	}
	if err := renderJob(ctx, job, opts, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "render: %v\n", err)
		return exitRuntime
	}
	_, _ = fmt.Fprintln(stdout, job.Output.Path)
	return exitOK
}

func (o renderOptions) validate() error {
	switch {
	case o.out == "":
		return errors.New("-out is required")
	case o.clips == "" && o.highlights <= 0:
		return errors.New("name the clips with -clips or -highlights")
	case o.clips != "" && o.highlights > 0:
		return errors.New("-clips and -highlights cannot be used together")
	}
	if _, err := domain.ParseGPUMode(o.gpu); err != nil {
		return err
	}
	if _, _, err := parseSize(o.size); err != nil {
		return err
	}
	if !domain.TransitionKind(o.transition).Valid() {
		return fmt.Errorf("unknown transition %q", o.transition)
	}
	if o.gameVol < 0 || o.gameVol > 1 {
		return fmt.Errorf("-game-volume %g is outside 0-1", o.gameVol)
	}
	if o.music == "" {
		return nil
	}
	if o.musicVol <= 0 || o.musicVol > 1 {
		return fmt.Errorf("-music-volume %g is outside 0-1", o.musicVol)
	}
	return nil
}

func (o renderOptions) job(ctx context.Context, demo string) (domain.Job, error) {
	var clips []domain.Clip
	var err error
	if o.clips != "" {
		clips, err = parseClips(o.clips)
	} else {
		clips, err = topHighlights(ctx, demo, o.highlights)
	}
	if err != nil {
		return domain.Job{}, err
	}
	width, height, _ := parseSize(o.size)
	job := domain.Job{
		Demo:  demo,
		Clips: clips,
		Output: domain.Output{
			Path: o.out, Width: width, Height: height, FPS: o.fps,
		},
	}
	job.GameVolume = o.gameVol
	if o.music != "" {
		path, err := filepath.Abs(o.music)
		if err != nil {
			return domain.Job{}, err
		}
		job.Music = &domain.Music{Path: path, Volume: o.musicVol}
	}
	kind := domain.TransitionKind(o.transition)
	if kind != domain.TransitionNone {
		for range len(clips) - 1 {
			job.Transitions = append(job.Transitions, domain.Transition{
				Kind: kind, Duration: seconds(o.transDur),
			})
		}
	}
	return job, nil
}

// frontendEngine is the engine and library the frontend build embeds, which the render page
// loads. It fails when the frontend was not built before this binary.
func frontendEngine() (fs.FS, error) {
	engine, err := fs.Sub(frontend.Dist, engineDir)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(engine, "lib/index.js"); err != nil {
		return nil, fmt.Errorf(
			"the frontend build is not embedded (cd frontend && npm run build): %w", err)
	}
	return engine, nil
}

func renderJob(ctx context.Context, job domain.Job, opts renderOptions, stderr io.Writer) error {
	gpu, err := domain.ParseGPUMode(opts.gpu)
	if err != nil {
		return err
	}
	engine, err := frontendEngine()
	if err != nil {
		return err
	}
	files := gamefiles.New(gamefiles.Config{GameRoot: opts.hlRoot})
	mod := render.New(render.Config{
		Engine: engine,
		Files:  files.Handler,
		GPU:    gpu,
		Logf: func(format string, args ...any) {
			_, _ = fmt.Fprintf(stderr, format+"\n", args...)
		},
	})
	start := time.Now()
	progress := &progressPrinter{w: stderr}
	err = mod.Render.Execute(ctx, usecases.RenderInput{Job: job, OnProgress: progress.update})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stderr, "rendered %s of video in %s\n",
		job.Total().Round(time.Millisecond), time.Since(start).Round(time.Second))
	return nil
}

type progressPrinter struct {
	w    io.Writer
	last string
}

func (p *progressPrinter) update(pr domain.Progress) {
	line := ""
	switch pr.Stage {
	case domain.StageCapture:
		line = fmt.Sprintf("capture clip %d/%d", pr.Clip, pr.Clips)
		if pr.Frames > 0 {
			line += fmt.Sprintf(" frame %d/%d", pr.Frame, pr.Frames)
		}
	case domain.StageJoin:
		line = fmt.Sprintf("join %d clips", pr.Clips)
	case domain.StageDone:
		return
	}
	if pr.Frames > 0 && pr.Frame%60 != 0 && pr.Frame != pr.Frames {
		return
	}
	if line != p.last {
		p.last = line
		_, _ = fmt.Fprintln(p.w, line)
	}
}

func absDemoPath(arg, dir string) (string, error) {
	path := resolveDemoPath(arg, dir)
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil { //nolint:gosec // the user names a local demo
		return "", fmt.Errorf("demo: %w", err)
	}
	return abs, nil
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// parseClips reads "377.9-385.4,500-510" into clips.
func parseClips(spec string) ([]domain.Clip, error) {
	var clips []domain.Clip
	for _, part := range strings.Split(spec, ",") {
		from, to, ok := strings.Cut(strings.TrimSpace(part), "-")
		start, err1 := strconv.ParseFloat(from, 64)
		end, err2 := strconv.ParseFloat(to, 64)
		if !ok || err1 != nil || err2 != nil || start < 0 || end <= start {
			return nil, fmt.Errorf("bad clip %q (want start-end in seconds)", part)
		}
		clips = append(clips, domain.Clip{Start: seconds(start), End: seconds(end)})
	}
	return clips, nil
}

func parseSize(s string) (int, int, error) {
	w, h, ok := strings.Cut(strings.ToLower(s), "x")
	width, err1 := strconv.Atoi(w)
	height, err2 := strconv.Atoi(h)
	if !ok || err1 != nil || err2 != nil || width <= 0 || height <= 0 {
		return 0, 0, fmt.Errorf("bad size %q (want WIDTHxHEIGHT)", s)
	}
	return width, height, nil
}

// topHighlights returns the n best highlights of the demo recorder, in demo order.
func topHighlights(ctx context.Context, demo string, n int) ([]domain.Clip, error) {
	out, err := match.New(match.Deps{}).AnalyzeDemo.Execute(ctx, musecases.AnalyzeInput{Path: demo})
	if err != nil {
		return nil, err
	}
	results, err := detect(ctx, out.Matches, analyzeOptions{minScore: -1})
	if err != nil {
		return nil, err
	}
	type scored struct {
		clip  domain.Clip
		score float64
	}
	var all []scored
	for _, r := range results {
		for _, h := range r.raw {
			all = append(all, scored{domain.Clip{Start: h.Start, End: h.End}, h.Score})
		}
	}
	if len(all) == 0 {
		return nil, errors.New("the demo has no highlights")
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	all = all[:min(n, len(all))]
	sort.Slice(all, func(i, j int) bool { return all[i].clip.Start < all[j].clip.Start })
	clips := make([]domain.Clip, len(all))
	for i, a := range all {
		clips[i] = a.clip
	}
	return clips, nil
}
