package chromium

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type FinderSuite struct {
	suite.Suite
	home string
}

func TestFinderSuite(t *testing.T) { suite.Run(t, new(FinderSuite)) }

func (s *FinderSuite) SetupTest() {
	s.home = s.T().TempDir()
	s.T().Setenv(ChromiumEnv, "")
	s.T().Setenv("PATH", s.T().TempDir())
}

func (s *FinderSuite) playwright(build, dir string) string {
	s.T().Helper()
	p := filepath.Join(s.home, ".cache", "ms-playwright", build, dir, "chrome")
	s.Require().NoError(os.MkdirAll(filepath.Dir(p), 0o750))
	s.Require().NoError(os.WriteFile(p, nil, 0o600))

	return p
}

func (s *FinderSuite) TestOrder() {
	s.Run("should prefer the explicit path over everything", func() {
		s.T().Setenv(ChromiumEnv, "/env/chrome")

		got, err := FindChromium("/opt/chrome", s.home)

		s.Require().NoError(err)
		s.Equal("/opt/chrome", got)
	})

	s.Run("should use the environment variable next", func() {
		s.T().Setenv(ChromiumEnv, "/env/chrome")

		got, err := FindChromium("", s.home)

		s.Require().NoError(err)
		s.Equal("/env/chrome", got)
	})

	s.Run("should find chromium on PATH before Playwright", func() {
		bin := s.T().TempDir()
		exe := filepath.Join(bin, "chromium")
		err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0o700) //nolint:gosec // test stub
		s.Require().NoError(err)
		s.T().Setenv("PATH", bin)
		s.playwright("chromium-1200", "chrome-linux64")

		got, err := FindChromium("", s.home)

		s.Require().NoError(err)
		s.Equal(exe, got)
	})
}

func (s *FinderSuite) TestPlaywrightFallback() {
	s.Run("should pick the newest build by revision number", func() {
		s.playwright("chromium-999", "chrome-linux")
		want := s.playwright("chromium-1255", "chrome-linux64")
		s.playwright("chromium-1200", "chrome-linux64")
		s.playwright("chromium_headless_shell-1300", "chrome-linux")

		got, err := FindChromium("", s.home)

		s.Require().NoError(err)
		s.Equal(want, got)
	})

	s.Run("should report that none was found", func() {
		s.SetupTest()

		_, err := FindChromium("", s.home)

		s.Require().ErrorIs(err, ErrChromiumNotFound)
	})
}
