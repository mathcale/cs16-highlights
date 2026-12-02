package demo

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ReadHeaderSuite struct {
	suite.Suite
}

func TestReadHeaderSuite(t *testing.T) { suite.Run(t, new(ReadHeaderSuite)) }

func (s *ReadHeaderSuite) TestReadHeader() {
	s.Run("should read header and directory", func() {
		data, _ := demoFile(true)
		h, dir, err := ReadHeader(bytes.NewReader(data), int64(len(data)))
		s.Require().NoError(err)
		s.Equal(int32(5), h.DemoProtocol)
		s.Equal(int32(48), h.NetProtocol)
		s.Equal("de_dust2", h.MapName)
		s.Equal("cstrike", h.GameDir)
		s.Equal(uint32(0xdeadbeef), h.MapChecksum)
		s.Greater(h.DirectoryOffset, int32(HeaderSize))
		s.Require().Len(dir, 2)
		s.Equal("LOADING", dir[0].Description)
		s.Equal(int32(3), dir[1].FrameCount)
		s.Equal(int32(HeaderSize+100), dir[1].Offset)
	})

	s.Run("should return a nil directory when missing", func() {
		data, _ := demoFile(false)
		_, dir, err := ReadHeader(bytes.NewReader(data), int64(len(data)))
		s.Require().NoError(err)
		s.Nil(dir)
	})

	s.Run("should return a nil directory when it does not fit in the file", func() {
		data, _ := demoFile(true)
		data = data[:len(data)-50]
		h, dir, err := ReadHeader(bytes.NewReader(data), int64(len(data)))
		s.Require().NoError(err)
		s.Nil(dir)
		s.NotZero(h.DirectoryOffset)
	})

	s.Run("should reject bad magic, short files and other protocols", func() {
		data, _ := demoFile(false)

		bad := bytes.Clone(data)
		bad[0] = 'X'
		_, _, err := ReadHeader(bytes.NewReader(bad), int64(len(bad)))
		s.Require().ErrorIs(err, ErrBadMagic)

		_, _, err = ReadHeader(bytes.NewReader(data[:100]), 100)
		s.Require().ErrorIs(err, ErrShortHeader)

		old := bytes.Clone(data)
		old[8] = 4
		_, _, err = ReadHeader(bytes.NewReader(old), int64(len(old)))
		s.ErrorIs(err, ErrUnsupportedProtocol)
	})
}
