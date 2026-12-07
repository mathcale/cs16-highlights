package usecases

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type SweepSuite struct{ suite.Suite }

func TestSweepSuite(t *testing.T) { suite.Run(t, new(SweepSuite)) }

func (s *SweepSuite) TestSweepStaleWorkDirs() {
	s.Run("should remove only old render dirs", func() {
		root := s.T().TempDir()
		now := time.Now()
		old := now.Add(-48 * time.Hour)
		mk := func(name string, mod time.Time, dir bool) string {
			p := filepath.Join(root, name)
			if dir {
				s.Require().NoError(os.Mkdir(p, 0o750))
				s.Require().NoError(os.WriteFile(filepath.Join(p, "f"), []byte("x"), 0o600))
			} else {
				s.Require().NoError(os.WriteFile(p, []byte("x"), 0o600))
			}

			s.Require().NoError(os.Chtimes(p, mod, mod))

			return p
		}
		stale := mk(WorkDirPrefix+"old", old, true)
		fresh := mk(WorkDirPrefix+"new", now.Add(-time.Hour), true)
		other := mk("other-dir", old, true)
		file := mk(WorkDirPrefix+"file", old, false)

		removed := SweepStaleWorkDirs(root, 24*time.Hour, now)

		s.Equal(1, removed)
		s.NoDirExists(stale)
		s.DirExists(fresh)
		s.DirExists(other)
		s.FileExists(file)
	})

	s.Run("should ignore a missing root", func() {
		s.Zero(SweepStaleWorkDirs(filepath.Join(s.T().TempDir(), "none"), time.Hour, time.Now()))
	})
}
