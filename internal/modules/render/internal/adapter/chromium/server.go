package chromium

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const (
	maxFrameBytes = 64 << 20
	maxAudioBytes = 1 << 30

	tokenParam  = "t"
	tokenHeader = "X-Capture-Token"
)

// server is the local HTTP server the capture page talks to: it serves the capture page, the
// engine, the game files, and takes the frames and the audio the page posts back. It listens on
// loopback only and serves the one demo of the job. The page URL and the uploads need the
// random token of the job, so another process on this machine cannot feed it frames.
type server struct {
	http     *http.Server
	listener net.Listener
	demo     string
	token    string

	mu    sync.Mutex
	sink  *frameSink
	audio string
}

type serverDeps struct {
	Page   fs.FS
	Engine fs.FS
	Files  http.Handler
	Demo   string
	// OnMiss is told about every request that did not succeed; it may be nil.
	OnMiss func(path string, status int)
}

func newServer(deps serverDeps) (*server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	token, err := newToken()
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	s := &server{listener: ln, demo: filepath.Clean(deps.Demo), token: token}
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", s.requireToken(fileHandler(deps.Page, "index.html")))
	mux.Handle("GET /capture/", http.StripPrefix("/capture/", http.FileServerFS(deps.Page)))
	mux.Handle("POST /capture/frame", s.requireToken(http.HandlerFunc(s.postFrame)))
	mux.Handle("POST /capture/audio", s.requireToken(http.HandlerFunc(s.postAudio)))
	mux.Handle("/xash/", http.StripPrefix("/xash/", http.FileServerFS(deps.Engine)))
	mux.Handle("/files/", s.onlyJobDemo(deps.Files))
	s.http = &http.Server{
		Handler:           noStore(reportMisses(mux, deps.OnMiss)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = s.http.Serve(ln) }()
	return s, nil
}

func (s *server) URL() string { return "http://" + s.listener.Addr().String() }

// PageURL is the capture page address, carrying the job token the page sends back with every
// upload.
func (s *server) PageURL(query url.Values) string {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	q.Set(tokenParam, s.token)
	return s.URL() + "/?" + q.Encode()
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(tokenHeader)
		if got == "" {
			got = r.URL.Query().Get(tokenParam)
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.http.Shutdown(ctx); err != nil {
		_ = s.http.Close()
	}
}

// Expect points the posted frames at sink and the posted audio at the file path.
func (s *server) Expect(sink *frameSink, audioPath string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sink, s.audio = sink, audioPath
}

func (s *server) postFrame(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	sink := s.sink
	s.mu.Unlock()
	i, err := strconv.Atoi(r.URL.Query().Get("i"))
	if sink == nil || err != nil || i < 0 {
		http.Error(w, "unexpected frame", http.StatusBadRequest)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFrameBytes))
	if err != nil {
		http.Error(w, "bad frame", http.StatusBadRequest)
		return
	}
	if err := sink.Put(i, data); err != nil {
		http.Error(w, "frame sink closed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) postAudio(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	path := s.audio
	s.mu.Unlock()
	if path == "" {
		http.Error(w, "unexpected audio", http.StatusBadRequest)
		return
	}
	f, err := os.Create(path) //nolint:gosec // a temp file the capturer chose
	if err != nil {
		http.Error(w, "audio sink closed", http.StatusInternalServerError)
		return
	}
	_, copyErr := io.Copy(f, http.MaxBytesReader(w, r.Body, maxAudioBytes))
	closeErr := f.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		http.Error(w, "bad audio", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// onlyJobDemo lets /files/demo name no demo but the job's, so another process on this machine
// cannot use the capture server to read other .dem files.
func (s *server) onlyJobDemo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/files/demo" {
			p := r.URL.Query().Get("path")
			if p == "" || filepath.Clean(p) != s.demo {
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func fileHandler(fsys fs.FS, name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, fsys, name)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func reportMisses(next http.Handler, onMiss func(path string, status int)) http.Handler {
	if onMiss == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if sw.status >= http.StatusBadRequest {
			onMiss(r.URL.Path, sw.status)
		}
	})
}
