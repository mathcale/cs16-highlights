package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

const (
	debugLogEnv   = "CS16_DEBUG_LOG"
	debugLogRoute = "/debug/log"
	maxDebugLine  = 8 << 10
)

// debugLogHandler lets the webview forward its console to the process stderr, so the preview
// can be diagnosed in the real window without opening the inspector. A line is sent as the
// "m" query parameter of a GET because the webview does not pass request bodies to the asset
// handler. It is only mounted when CS16_DEBUG_LOG is set.
type debugLogHandler struct {
	out io.Writer
}

func (h debugLogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	line := r.URL.Query().Get("m")
	if len(line) > maxDebugLine {
		line = line[:maxDebugLine]
	}
	_, _ = fmt.Fprintf(h.out, "[webview] %s\n", line)
	w.WriteHeader(http.StatusNoContent)
}

const (
	debugEvalEnv   = "CS16_DEBUG_EVAL"
	debugEvalRoute = "/debug/eval"
)

// debugEvalHandler hands the webview a script to run: the content of the file named by
// CS16_DEBUG_EVAL, which is emptied once it has been served. It exists to drive the real window
// during development (open a demo, seek, read the engine state) without synthesising input. It
// is only mounted when CS16_DEBUG_EVAL is set.
type debugEvalHandler struct {
	path string
}

func (h debugEvalHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	script, err := os.ReadFile(h.path)
	if err != nil || len(script) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := os.WriteFile(h.path, nil, 0o600); err != nil {
		http.Error(w, "cannot clear the script", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(script)
}
