package render

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/usecases"
)

type ModuleSuite struct {
	suite.Suite
}

func TestModuleSuite(t *testing.T) { suite.Run(t, new(ModuleSuite)) }

func (s *ModuleSuite) TestNewWiresTheUseCase() {
	s.Run("should build a use case that validates before doing any work", func() {
		m := New(Config{GPU: domain.GPUAuto})

		err := m.Render.Execute(context.Background(), usecases.RenderInput{
			Job: domain.Job{Demo: "/d.dem", Clips: []domain.Clip{{End: time.Second}}},
		})

		s.Require().ErrorIs(err, domain.ErrInvalidOutput)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	})
}

func (s *ModuleSuite) TestNewSweepsStaleWorkDirs() {
	s.Run("should remove render dirs older than a day at startup", func() {
		tmp := s.T().TempDir()
		s.T().Setenv("TMPDIR", tmp)
		stale := filepath.Join(tmp, usecases.WorkDirPrefix+"old")
		s.Require().NoError(os.Mkdir(stale, 0o750))

		old := time.Now().Add(-48 * time.Hour)
		s.Require().NoError(os.Chtimes(stale, old, old))

		fresh := filepath.Join(tmp, usecases.WorkDirPrefix+"new")
		s.Require().NoError(os.Mkdir(fresh, 0o750))

		New(Config{})

		s.NoDirExists(stale)
		s.DirExists(fresh)
	})
}

func (s *ModuleSuite) TestFindChromium() {
	s.Run("should return the explicit path", func() {
		got, err := FindChromium("/opt/chromium")

		s.Require().NoError(err)
		s.Equal("/opt/chromium", got)
	})
}
