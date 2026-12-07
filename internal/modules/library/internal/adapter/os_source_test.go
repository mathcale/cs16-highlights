package adapter

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type OSSourceSuite struct {
	suite.Suite
	dir    string
	source *OSSource
}

func TestOSSourceSuite(t *testing.T) { suite.Run(t, new(OSSourceSuite)) }

func (s *OSSourceSuite) SetupTest() {
	s.dir = s.T().TempDir()
	s.source = NewOSSource()
	s.write("a.dem", "12345")
	s.write("B.DEM", "12")
	s.write("notes.txt", "x")
	s.Require().NoError(os.Mkdir(filepath.Join(s.dir, "sub.dem"), 0o750))
}

func (s *OSSourceSuite) write(name, content string) {
	s.T().Helper()
	s.Require().NoError(os.WriteFile(filepath.Join(s.dir, name), []byte(content), 0o600))
}

func (s *OSSourceSuite) TestListKeepsOnlyDemoFiles() {
	files, err := s.source.List(s.dir)

	s.Require().NoError(err)

	names := map[string]int64{}
	for _, f := range files {
		names[f.Name] = f.Size
		s.Equal(filepath.Join(s.dir, f.Name), f.Path)
		s.False(f.ModTime.IsZero())
	}

	s.Equal(map[string]int64{"a.dem": 5, "B.DEM": 2}, names)
}

func (s *OSSourceSuite) TestListMissingDir() {
	_, err := s.source.List(filepath.Join(s.dir, "nope"))

	s.Require().ErrorIs(err, fs.ErrNotExist)
}

func (s *OSSourceSuite) TestOpenAndStat() {
	path := filepath.Join(s.dir, "a.dem")

	info, err := s.source.Stat(path)
	s.Require().NoError(err)
	s.Equal(int64(5), info.Size)

	f, size, err := s.source.Open(path)
	s.Require().NoError(err)

	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(f)
	s.Require().NoError(err)
	s.Equal(int64(5), size)
	s.Equal("12345", string(data))
}

func (s *OSSourceSuite) TestMissingFile() {
	path := filepath.Join(s.dir, "nope.dem")

	_, err := s.source.Stat(path)
	s.Require().ErrorIs(err, fs.ErrNotExist)
	_, _, err = s.source.Open(path)
	s.Require().ErrorIs(err, fs.ErrNotExist)
}
