package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

const (
	videosDirName = "cs16-highlights"
	outputExt     = ".mp4"
	outputDirMode = 0o750
)

type preset struct{ width, height, fps int }

var presets = map[string]preset{
	"1080p60": {1920, 1080, 60},
	"720p60":  {1280, 720, 60},
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// PickInput is what the save dialog starts with.
type PickInput struct {
	Dir      string
	Filename string
}

// OutputPaths decides where videos go: the default folder and file name, the save dialog and
// how a request becomes a job.
type OutputPaths struct {
	// Dir is the default folder, ~/Videos/cs16-highlights.
	Dir string
	// Pick shows the save dialog and returns the chosen path, empty when cancelled.
	Pick func(PickInput) (string, error)
}

func defaultVideosDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), videosDirName)
	}
	return filepath.Join(home, "Videos", videosDirName)
}

// Default is <Dir>/<map>-<date>.mp4, with a counter when that file already exists.
func (o OutputPaths) Default(mapName string, now time.Time) string {
	name := strings.Trim(unsafeName.ReplaceAllString(mapName, "_"), "_")
	if name == "" {
		name = "highlights"
	}
	base := fmt.Sprintf("%s-%s", name, now.Format("2006-01-02"))
	path := filepath.Join(o.Dir, base+outputExt)
	for n := 2; exists(path); n++ {
		path = filepath.Join(o.Dir, fmt.Sprintf("%s-%d%s", base, n, outputExt))
	}
	return path
}

// Choose creates the default folder and asks the user for a path.
func (o OutputPaths) Choose(mapName string, now time.Time) (string, error) {
	if err := os.MkdirAll(o.Dir, outputDirMode); err != nil {
		return "", err
	}
	def := o.Default(mapName, now)
	return o.Pick(PickInput{Dir: o.Dir, Filename: filepath.Base(def)})
}

func (o OutputPaths) job(req RenderRequest, now time.Time) (domain.Job, error) {
	p, ok := presets[req.Preset]
	if !ok {
		return domain.Job{}, fmt.Errorf("unknown output preset %q", req.Preset)
	}
	if !filepath.IsAbs(req.Demo) {
		return domain.Job{}, errors.New("the demo path must be absolute")
	}
	out := req.Output
	if out == "" {
		out = o.Default(req.Map, now)
	}
	if !filepath.IsAbs(out) {
		return domain.Job{}, errors.New("the output path must be absolute")
	}
	if !strings.EqualFold(filepath.Ext(out), outputExt) {
		out += outputExt
	}

	job := domain.Job{
		Demo: req.Demo,
		Output: domain.Output{
			Path: filepath.Clean(out), Width: p.width, Height: p.height, FPS: p.fps,
		},
		GameVolume: req.GameVolume,
	}
	if req.MusicPath != "" {
		if !exists(req.MusicPath) {
			return domain.Job{}, fmt.Errorf("the music file %q does not exist", req.MusicPath)
		}
		job.Music = &domain.Music{Path: req.MusicPath, Volume: req.MusicVolume}
	}
	for i, c := range req.Clips {
		job.Clips = append(job.Clips, domain.Clip{Start: duration(c.Start), End: duration(c.End)})
		if i == len(req.Clips)-1 {
			break
		}
		kind := domain.TransitionKind(c.Transition)
		if kind == "" {
			kind = domain.TransitionNone
		}
		job.Transitions = append(job.Transitions, domain.Transition{
			Kind: kind, Duration: duration(c.TransitionDuration),
		})
	}
	return job, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
