package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type DebugLogSuite struct {
	suite.Suite
}

func TestDebugLogSuite(t *testing.T) { suite.Run(t, new(DebugLogSuite)) }

func (s *DebugLogSuite) TestWritesThePostedLine() {
	var out bytes.Buffer

	rec := httptest.NewRecorder()

	debugLogHandler{out: &out}.ServeHTTP(rec,
		httptest.NewRequest(http.MethodGet, debugLogRoute+"?m=hello", nil))

	s.Equal(http.StatusNoContent, rec.Code)
	s.Equal("[webview] hello\n", out.String())
}

func (s *DebugLogSuite) TestCapsTheLineLength() {
	var out bytes.Buffer

	rec := httptest.NewRecorder()
	target := debugLogRoute + "?m=" + strings.Repeat("x", maxDebugLine*2)

	debugLogHandler{out: &out}.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

	s.Equal(len("[webview] \n")+maxDebugLine, out.Len())
}

func (s *DebugLogSuite) TestRefusesOtherMethods() {
	var out bytes.Buffer

	rec := httptest.NewRecorder()

	debugLogHandler{out: &out}.ServeHTTP(rec,
		httptest.NewRequest(http.MethodPost, debugLogRoute, nil))

	s.Equal(http.StatusMethodNotAllowed, rec.Code)
	s.Zero(out.Len())
}

func (s *DebugLogSuite) TestEvalServesTheScriptOnce() {
	path := filepath.Join(s.T().TempDir(), "script.js")
	s.Require().NoError(os.WriteFile(path, []byte("1+1"), 0o600))
	h := debugEvalHandler{path: path}

	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, debugEvalRoute, nil))

	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodGet, debugEvalRoute, nil))

	s.Equal(http.StatusOK, first.Code)
	s.Equal("1+1", first.Body.String())
	s.Equal(http.StatusNoContent, second.Code)
}

func (s *DebugLogSuite) TestEvalWithoutAScript() {
	h := debugEvalHandler{path: filepath.Join(s.T().TempDir(), "missing.js")}
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, debugEvalRoute, nil))

	s.Equal(http.StatusNoContent, rec.Code)
}

func (s *DebugLogSuite) TestEvalRefusesOtherMethods() {
	h := debugEvalHandler{path: filepath.Join(s.T().TempDir(), "script.js")}
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, debugEvalRoute, nil))

	s.Equal(http.StatusMethodNotAllowed, rec.Code)
}
