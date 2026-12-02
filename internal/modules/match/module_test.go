package match

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/adapter/goldsrc"
	"github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

type nopFile struct{ *bytes.Reader }

func (nopFile) Close() error { return nil }

type ModuleSuite struct {
	suite.Suite
}

func TestModuleSuite(t *testing.T) { suite.Run(t, new(ModuleSuite)) }

func (s *ModuleSuite) TestNew() {
	s.Run("should read from the filesystem by default", func() {
		_, err := New(Deps{}).AnalyzeDemo.Execute(
			context.Background(), usecases.AnalyzeInput{Path: s.T().TempDir() + "/none.dem"})

		s.Require().ErrorIs(err, domain.ErrDemoNotFound)
		s.Equal(apperror.KindNotFound, apperror.KindOf(err))
	})

	s.Run("should use the opener it is given", func() {
		open := func(string) (goldsrc.File, int64, error) {
			return nopFile{bytes.NewReader([]byte("not a demo at all"))}, 17, nil
		}

		_, err := New(Deps{Open: open}).AnalyzeDemo.Execute(
			context.Background(), usecases.AnalyzeInput{Path: "x.dem"})

		s.Require().ErrorIs(err, domain.ErrNotADemo)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	})
}
