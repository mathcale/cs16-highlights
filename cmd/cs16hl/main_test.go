package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type CLISuite struct {
	suite.Suite
	stdout, stderr bytes.Buffer
}

func TestCLISuite(t *testing.T) { suite.Run(t, new(CLISuite)) }

func (s *CLISuite) SetupTest() {
	s.stdout.Reset()
	s.stderr.Reset()
}

func (s *CLISuite) run(args ...string) int {
	return run(context.Background(), args, &s.stdout, &s.stderr)
}

func (s *CLISuite) TestExitCodes() {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no command", nil, exitUsage},
		{"unknown command", []string{"nope"}, exitUsage},
		{"help", []string{"help"}, exitOK},
		{"analyze without demo", []string{"analyze"}, exitUsage},
		{"analyze missing demo", []string{"analyze", "-dir", "/x", "nope"}, exitRuntime},
		{"analyze flags after demo", []string{"analyze", "nope", "-dir", "/x"}, exitRuntime},
		{"analyze two demos", []string{"analyze", "a", "b"}, exitUsage},
		{"bad flag", []string{"scan", "-bogus"}, exitUsage},
		{"extra argument", []string{"scan", "-dir", "/x", "extra"}, exitUsage},
		{"missing directory", []string{"scan", "-dir", "/definitely/not/here"}, exitRuntime},
	}
	for _, tt := range tests {
		s.Run("should exit with "+tt.name, func() {
			s.stdout.Reset()
			s.stderr.Reset()

			s.Equal(tt.want, s.run(tt.args...))
		})
	}
}

func (s *CLISuite) TestResolveDemoPath() {
	s.Run("should resolve a bare name inside the demo directory", func() {
		s.Equal(filepath.Join("/demos", "match.dem"), resolveDemoPath("match", "/demos"))
	})

	s.Run("should keep a path as given", func() {
		s.Equal("./x/match.dem", resolveDemoPath("./x/match.dem", "/demos"))
	})
}

func (s *CLISuite) TestScanInvalidDemoPrintsHeaderAndError() {
	dir := s.T().TempDir()
	s.Require().NoError(os.WriteFile(filepath.Join(dir, "a.dem"), []byte("junk"), 0o600))

	code := s.run("scan", "-dir", dir)

	s.Equal(exitOK, code)
	s.Contains(s.stdout.String(), "NAME")
	s.Contains(s.stdout.String(), "a.dem")
	s.Contains(s.stdout.String(), "ERR")
}

func (s *CLISuite) TestScanJSON() {
	dir := s.T().TempDir()
	s.Require().NoError(os.WriteFile(filepath.Join(dir, "a.dem"), []byte("junk"), 0o600))

	code := s.run("scan", "-dir", dir, "-json")

	s.Equal(exitOK, code)

	var got []demoJSON
	s.Require().NoError(json.Unmarshal(s.stdout.Bytes(), &got))
	s.Require().Len(got, 1)
	s.Equal("a.dem", got[0].Name)
	s.NotEmpty(got[0].Error)
}

func (s *CLISuite) TestFlags() {
	tests := []struct {
		name string
		d    domain.DemoFile
		want string
	}{
		{"healthy", domain.DemoFile{HasDirectory: true}, ""},
		{"no directory", domain.DemoFile{}, "NODIR"},
		{"truncated no directory", domain.DemoFile{Truncated: true}, "NODIR TRUNC"},
		{"junk", domain.DemoFile{HasDirectory: true, Junk: true, JunkReason: "x"}, "JUNK(x)"},
		{"error", domain.DemoFile{Err: "boom"}, "ERR"},
	}
	for _, tt := range tests {
		s.Run("should flag "+tt.name, func() {
			s.Equal(tt.want, flags(tt.d))
		})
	}
}

func (s *CLISuite) TestFormatting() {
	s.Equal("1:05", formatDuration(65*time.Second))
	s.Equal("1:01:01", formatDuration(time.Hour+time.Minute+time.Second))
	s.Equal("12 KiB", formatSize(12*1024))
	s.Equal("1.5 MiB", formatSize(3<<19))
}
