package chromium

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"
)

type SinkSuite struct {
	suite.Suite
}

func TestSinkSuite(t *testing.T) { suite.Run(t, new(SinkSuite)) }

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("pipe closed") }

func (s *SinkSuite) TestOrdering() {
	s.Run("should write frames in index order whatever the arrival order", func() {
		var (
			buf  bytes.Buffer
			done []int
		)

		sink := newFrameSink(&buf, func(n int) { done = append(done, n) })

		s.Require().NoError(sink.Put(2, []byte("c")))
		s.Require().NoError(sink.Put(1, []byte("b")))
		s.Empty(buf.String())
		s.Require().NoError(sink.Put(0, []byte("a")))
		s.Require().NoError(sink.Put(3, []byte("d")))

		s.Equal("abcd", buf.String())
		s.Equal(4, sink.Written())
		s.Equal([]int{1, 2, 3, 4}, done)
	})

	s.Run("should ignore a frame it already wrote", func() {
		var buf bytes.Buffer

		sink := newFrameSink(&buf, nil)
		s.Require().NoError(sink.Put(0, []byte("a")))

		s.Require().NoError(sink.Put(0, []byte("x")))

		s.Equal("a", buf.String())
	})
}

func (s *SinkSuite) TestWriteError() {
	s.Run("should return the write error and keep returning it", func() {
		sink := newFrameSink(failWriter{}, nil)

		s.Require().Error(sink.Put(0, []byte("a")))
		s.Require().Error(sink.Put(1, []byte("b")))
		s.Equal(0, sink.Written())
	})
}
