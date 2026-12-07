package chromium

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/suite"
)

type ServerSuite struct {
	suite.Suite
	srv  *server
	demo string
}

func TestServerSuite(t *testing.T) { suite.Run(t, new(ServerSuite)) }

func (s *ServerSuite) SetupTest() {
	s.demo = filepath.Join(s.T().TempDir(), "a.dem")
	files := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//nolint:gosec // a test double echoing the request
		_, _ = io.WriteString(w, "files:"+r.URL.Path+":"+r.URL.Query().Get("path"))
	})
	srv, err := newServer(serverDeps{
		Page: fstest.MapFS{
			"index.html": {Data: []byte("<page>")},
			"page.js":    {Data: []byte("js")},
		},
		Engine: fstest.MapFS{"engine/xash.js": {Data: []byte("engine")}},
		Files:  files,
		Demo:   s.demo,
	})
	s.Require().NoError(err)
	s.srv = srv
	s.T().Cleanup(srv.Close)
}

func (s *ServerSuite) do(method, path string, body []byte) (int, string) {
	s.T().Helper()

	return s.doWith(method, path, body, s.srv.token)
}

func (s *ServerSuite) doWith(method, path string, body []byte, token string) (int, string) {
	s.T().Helper()
	req, err := http.NewRequest(method, s.srv.URL()+path, bytes.NewReader(body))
	s.Require().NoError(err)

	if token != "" {
		req.Header.Set(tokenHeader, token)
	}

	res, err := http.DefaultClient.Do(req)
	s.Require().NoError(err)

	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	s.Require().NoError(err)

	return res.StatusCode, string(data)
}

func (s *ServerSuite) TestServesThePageEngineAndFiles() {
	tests := []struct {
		name, path, want string
	}{
		{"the capture page", "/?t=" + s.srv.token, "<page>"},
		{"a capture script", "/capture/page.js", "js"},
		{"an engine file", "/xash/engine/xash.js", "engine"},
		{"a game file", "/files/cs/maps/x.bsp", "files:/files/cs/maps/x.bsp:"},
	}
	for _, tt := range tests {
		s.Run("should serve "+tt.name, func() {
			code, body := s.do(http.MethodGet, tt.path, nil)

			s.Equal(http.StatusOK, code)
			s.Equal(tt.want, body)
		})
	}

	s.Run("should answer not found for anything else", func() {
		code, _ := s.do(http.MethodGet, "/etc/passwd", nil)

		s.Equal(http.StatusNotFound, code)
	})
}

func (s *ServerSuite) TestToken() {
	s.Run("should give every job its own random token", func() {
		other, err := newServer(serverDeps{Demo: s.demo})
		s.Require().NoError(err)
		s.T().Cleanup(other.Close)

		s.Len(s.srv.token, 32)
		s.NotEqual(s.srv.token, other.token)
	})

	s.Run("should refuse the page without the token", func() {
		code, _ := s.doWith(http.MethodGet, "/", nil, "")
		s.Equal(http.StatusForbidden, code)
		code, _ = s.doWith(http.MethodGet, "/?t=wrong", nil, "")
		s.Equal(http.StatusForbidden, code)
	})

	s.Run("should refuse uploads without the token or with a wrong one", func() {
		s.srv.Expect(newFrameSink(io.Discard, nil), filepath.Join(s.T().TempDir(), "a.f32"))

		for _, token := range []string{"", "wrong"} {
			code, _ := s.doWith(http.MethodPost, "/capture/frame?i=0", []byte("f"), token)
			s.Equal(http.StatusForbidden, code)
			code, _ = s.doWith(http.MethodPost, "/capture/audio", []byte("a"), token)
			s.Equal(http.StatusForbidden, code)
		}
	})

	s.Run("should build a page URL that carries the token and the query", func() {
		u, err := url.Parse(s.srv.PageURL(url.Values{"w": {"1280"}}))
		s.Require().NoError(err)

		s.Equal(s.srv.token, u.Query().Get("t"))
		s.Equal("1280", u.Query().Get("w"))
	})
}

func (s *ServerSuite) TestDemoRoute() {
	s.Run("should serve only the demo of the job", func() {
		code, body := s.do(http.MethodGet, "/files/demo?path="+s.demo, nil)
		s.Equal(http.StatusOK, code)
		s.Equal("files:/files/demo:"+s.demo, body)

		code, _ = s.do(http.MethodGet, "/files/demo?path=/home/x/other.dem", nil)
		s.Equal(http.StatusNotFound, code)
		code, _ = s.do(http.MethodGet, "/files/demo", nil)
		s.Equal(http.StatusNotFound, code)
	})
}

func (s *ServerSuite) TestReceivesFramesAndAudio() {
	s.Run("should refuse uploads before a capture expects them", func() {
		code, _ := s.do(http.MethodPost, "/capture/frame?i=0", []byte("f"))
		s.Equal(http.StatusBadRequest, code)
		code, _ = s.do(http.MethodPost, "/capture/audio", []byte("a"))
		s.Equal(http.StatusBadRequest, code)
	})

	s.Run("should hand frames to the sink and write the audio file", func() {
		var buf bytes.Buffer

		audio := filepath.Join(s.T().TempDir(), "a.f32")
		s.srv.Expect(newFrameSink(&buf, nil), audio)

		code, _ := s.do(http.MethodPost, "/capture/frame?i="+strconv.Itoa(1), []byte("B"))
		s.Equal(http.StatusNoContent, code)
		code, _ = s.do(http.MethodPost, "/capture/frame?i=0", []byte("A"))
		s.Equal(http.StatusNoContent, code)
		code, _ = s.do(http.MethodPost, "/capture/audio", []byte("pcm"))
		s.Equal(http.StatusNoContent, code)
		code, _ = s.do(http.MethodPost, "/capture/frame?i=x", []byte("A"))
		s.Equal(http.StatusBadRequest, code)

		s.Equal("AB", buf.String())

		data, err := os.ReadFile(audio) //nolint:gosec // a temp file of this test
		s.Require().NoError(err)
		s.Equal("pcm", string(data))
	})
}
