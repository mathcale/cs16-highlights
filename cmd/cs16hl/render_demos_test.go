//go:build demos

package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render"
)

const renderDemo = "STG_20261026_234315_319.dem"

type RenderDemoSuite struct {
	suite.Suite
}

func TestRenderDemoSuite(t *testing.T) { suite.Run(t, new(RenderDemoSuite)) }

func (s *RenderDemoSuite) TestRendersAThreeSecondClip() {
	dir := os.Getenv(demoDirEnv)
	if dir == "" {
		s.T().Skip(demoDirEnv + " is not set")
	}

	demo := filepath.Join(dir, renderDemo)
	if _, err := os.Stat(demo); err != nil { //nolint:gosec // a demo of the user
		s.T().Skipf("demo %s not found", demo)
	}

	if _, err := render.FindChromium(""); err != nil {
		s.T().Skip("no Chromium: " + err.Error())
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		s.T().Skip("no ffmpeg on PATH")
	}

	if _, err := os.Stat(filepath.Join(defaultGameDir(), "cstrike")); err != nil {
		s.T().Skip("no Half-Life install: set " + gameDirEnv)
	}

	if _, err := frontendEngine(); err != nil {
		s.T().Skip("frontend is not built: " + err.Error())
	}

	out := filepath.Join(s.T().TempDir(), "clip.mp4")

	var stdout, stderr bytes.Buffer

	code := run(context.Background(), []string{
		"render", demo, "-out", out, "-clips", "377.9-380.9", "-size", "640x360", "-fps", "30",
	}, &stdout, &stderr)

	s.Require().Equal(exitOK, code, stderr.String())
	//nolint:gosec // fixed arguments and a temp file
	probe, err := exec.Command("ffprobe", "-v", "error", "-count_frames",
		"-select_streams", "v:0", "-show_entries", "stream=width,height,nb_read_frames",
		"-of", "csv=p=0", out).Output()
	if err != nil {
		s.T().Skip("no ffprobe to check the output: " + err.Error())
	}

	s.Equal("640,360,90", strings.TrimSpace(string(probe)))
}
