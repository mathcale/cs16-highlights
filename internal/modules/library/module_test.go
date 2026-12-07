package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/library/internal/fixtures"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

type ModuleSuite struct {
	suite.Suite
	dir string
	mod *Module
}

func TestModuleSuite(t *testing.T) { suite.Run(t, new(ModuleSuite)) }

func (s *ModuleSuite) SetupTest() {
	s.dir = s.T().TempDir()
	s.mod = New(Config{Policy: domain.DefaultJunkPolicy()})
}

func (s *ModuleSuite) write(name string, raw []byte, age time.Duration) {
	s.T().Helper()
	path := filepath.Join(s.dir, name)
	s.Require().NoError(os.WriteFile(path, raw, 0o600))

	mt := time.Now().Add(-age)
	s.Require().NoError(os.Chtimes(path, mt, mt))
}

func (s *ModuleSuite) TestScansRealFilesEndToEnd() {
	s.write("long.dem", fx.New().Map("de_nuke").
		Segment(fx.NetStart(0)).Segment(fx.Frames(3, 0, 60)...).WithDirectory().Bytes(), time.Hour)
	s.write("short.dem", fx.New().Segment(fx.NetStart(0)).Segment(fx.Frames(3, 0, 1)...).Bytes(),
		2*time.Hour)
	s.write("broken.dem", []byte("not a demo"), 3*time.Hour)

	got, err := s.mod.ScanLibrary.Execute(context.Background(),
		usecases.ScanInput{Dir: s.dir, IncludeJunk: true})

	s.Require().NoError(err)
	s.Require().Len(got, 3)
	s.Equal("long.dem", got[0].Name)
	s.Equal("de_nuke", got[0].Map)
	s.False(got[0].Junk)
	s.True(got[1].Junk)
	s.NotEmpty(got[2].Err)
}

func (s *ModuleSuite) TestGetDemo() {
	s.write("a.dem", fx.New().Segment(fx.NetStart(0)).Segment(fx.Frames(2, 0, 20)...).Bytes(),
		time.Minute)

	got, err := s.mod.GetDemo.Execute(context.Background(),
		usecases.GetDemoInput{Path: filepath.Join(s.dir, "a.dem")})

	s.Require().NoError(err)
	s.Equal(20*time.Second, got.Duration)
}
