//go:build demos

package library

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

type DemoFilesSuite struct {
	suite.Suite
	dir string
	mod *Module
}

func TestDemoFilesSuite(t *testing.T) { suite.Run(t, new(DemoFilesSuite)) }

func (s *DemoFilesSuite) SetupSuite() {
	s.dir = os.Getenv("CS16_DEMO_DIR")
	if s.dir == "" {
		s.T().Skip("CS16_DEMO_DIR is not set")
	}

	s.mod = New(Config{Policy: domain.DefaultJunkPolicy()})
}

func (s *DemoFilesSuite) scan() ([]domain.DemoFile, time.Duration) {
	s.T().Helper()

	start := time.Now()
	got, err := s.mod.ScanLibrary.Execute(context.Background(),
		usecases.ScanInput{Dir: s.dir, IncludeJunk: true})
	s.Require().NoError(err)

	return got, time.Since(start)
}

func (s *DemoFilesSuite) TestEveryDemoGetsMetadata() {
	got, cold := s.scan()
	s.Require().NotEmpty(got)

	var junk, withServer int

	for _, d := range got {
		s.Empty(d.Err, d.Name)
		s.NotEmpty(d.Map, d.Name)
		s.Equal("cstrike", d.GameDir, d.Name)
		s.NotContains(d.Server, "\x00", d.Name)

		if d.Server != "" {
			withServer++
		}

		if d.Junk {
			junk++

			continue
		}

		s.Positive(d.Duration, d.Name)
		s.Positive(d.PlaybackFrames, d.Name)
	}

	_, warm := s.scan()
	s.T().Logf(
		"demos=%d junk=%d withServer=%d cold=%s warm=%s",
		len(got), junk, withServer, cold, warm,
	)
}
