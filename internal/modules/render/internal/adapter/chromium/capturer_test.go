package chromium

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

type CapturerSuite struct{ suite.Suite }

func TestCapturerSuite(t *testing.T) { suite.Run(t, new(CapturerSuite)) }

func (s *CapturerSuite) TestBootExpr() {
	tests := []struct{ name, demo string }{
		{"a plain path", "/home/u/demos/a.dem"},
		{"unicode", "/home/u/demos/partida é中文\U0001F3AF.dem"},
		{"quotes", `/home/u/"quoted" 'single'/a.dem`},
		{"a backslash and a newline", "/home/u/a\\b\nc.dem"},
		{"a line separator", "/home/u/a b.dem"},
	}
	for _, tt := range tests {
		s.Run("should encode "+tt.name+" as a JSON string argument", func() {
			expr, err := bootExpr(tt.demo)

			s.Require().NoError(err)
			s.Require().True(strings.HasPrefix(expr, "capture.boot("))
			s.Require().True(strings.HasSuffix(expr, ")"))

			var got string
			s.Require().NoError(json.Unmarshal(
				[]byte(strings.TrimSuffix(strings.TrimPrefix(expr, "capture.boot("), ")")), &got))
			s.Equal(tt.demo, got)
			s.NotContains(expr, "\n")
		})
	}
}

func (s *CapturerSuite) TestOpenFirst() {
	newSrv := func() *server {
		srv, err := newServer(serverDeps{
			Page:   fstest.MapFS{"index.html": {Data: []byte("<page>")}},
			Engine: fstest.MapFS{},
			Files:  http.NotFoundHandler(),
			Demo:   filepath.Join(s.T().TempDir(), "a.dem"),
		})
		s.Require().NoError(err)
		s.T().Cleanup(srv.Close)

		return srv
	}

	s.Run("should retry the next mode on the same live server after a WebGL failure", func() {
		srv := newSrv()
		c := NewCapturer(Config{})

		var modes []domain.GPUMode

		sess, err := c.openFirst(func(mode domain.GPUMode) (*session, error) {
			modes = append(modes, mode)
			if len(modes) == 1 {
				return nil, fmt.Errorf("%w: boom", errNoWebGL)
			}

			res, err := http.Get(srv.URL() + "/")
			s.Require().NoError(err)

			_ = res.Body.Close()

			return &session{srv: srv}, nil
		})

		s.Require().NoError(err)
		s.Equal([]domain.GPUMode{domain.GPUGLES, domain.GPUSwiftShader}, modes)
		s.Same(srv, sess.srv)
	})

	s.Run("should stop at the first error that is not a WebGL failure", func() {
		c := NewCapturer(Config{})
		boom := errors.New("boom")
		calls := 0

		_, err := c.openFirst(func(domain.GPUMode) (*session, error) {
			calls++

			return nil, boom
		})

		s.Require().ErrorIs(err, boom)
		s.Equal(1, calls)
	})

	s.Run("should return the last WebGL error when every mode fails", func() {
		c := NewCapturer(Config{})
		calls := 0

		_, err := c.openFirst(func(domain.GPUMode) (*session, error) {
			calls++

			return nil, errNoWebGL
		})

		s.Require().ErrorIs(err, errNoWebGL)
		s.Equal(2, calls)
	})
}
