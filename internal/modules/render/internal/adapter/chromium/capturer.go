// Package chromium records clips of a demo by playing it in headless Chromium. The page runs
// the XashJS engine (a WebAssembly build of the game) on a virtual clock, so every engine
// frame is stepped by hand and read back from the canvas: the capture does not depend on how
// fast the machine is, and it needs neither the game nor a display.
package chromium

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

//go:embed assets
var assets embed.FS

const (
	batchFrames   = 120
	prerollSecond = 1.0
	minWarmFrames = 5
)

// DebugEnv switches on logging of the requests the capture server could not answer.
const DebugEnv = "CS16HL_DEBUG"

var errNoWebGL = errors.New("chromium: WebGL2 is not available")

type Config struct {
	// ChromiumPath overrides the lookup (see FindChromium).
	ChromiumPath string
	// FFmpegPath defaults to ffmpeg on PATH.
	FFmpegPath string
	GPU        domain.GPUMode
	// Engine holds the engine and its library: engine/, assets/ and lib/ (the xash directory
	// of the frontend build).
	Engine fs.FS
	// Files serves /files/cs/, /files/game/ and /files/demo (the gamefiles module).
	Files http.Handler
	// Logf receives one line per notable event (renderer, fallback); it may be nil.
	Logf func(format string, args ...any)
}

type Capturer struct {
	cfg Config
}

func NewCapturer(cfg Config) *Capturer {
	if cfg.FFmpegPath == "" {
		cfg.FFmpegPath = "ffmpeg"
	}
	return &Capturer{cfg: cfg}
}

func (c *Capturer) logf(format string, args ...any) {
	if c.cfg.Logf != nil {
		c.cfg.Logf(format, args...)
	}
}

// Open starts the capture server and Chromium once and boots the engine on the demo, so each
// clip of the job only pays for a seek. The returned session is closed by the caller.
func (c *Capturer) Open(ctx context.Context, req port.SessionRequest) (port.CaptureSession, error) {
	chromePath, err := FindChromium(c.cfg.ChromiumPath, userHome())
	if err != nil {
		return nil, err
	}
	if err = c.checkEngine(); err != nil {
		return nil, err
	}
	page, err := fs.Sub(assets, "assets")
	if err != nil {
		return nil, err
	}
	srv, err := newServer(serverDeps{
		Page: page, Engine: c.cfg.Engine, Files: c.cfg.Files, Demo: req.Demo,
		OnMiss: c.missLogger(),
	})
	if err != nil {
		return nil, fmt.Errorf("capture server: %w", err)
	}

	sess, err := c.openFirst(func(mode domain.GPUMode) (*session, error) {
		return c.start(ctx, chromePath, mode, srv, req)
	})
	if err != nil {
		srv.Close()
		return nil, err
	}
	return sess, nil
}

// openFirst tries each GPU mode until one gets WebGL. A failed attempt only stops its own
// browser (start does that), so the one server stays up for the next mode.
func (c *Capturer) openFirst(start func(domain.GPUMode) (*session, error)) (*session, error) {
	var lastErr error
	for _, mode := range attempts(c.cfg.GPU) {
		sess, err := start(mode)
		if err == nil {
			return sess, nil
		}
		if !errors.Is(err, errNoWebGL) {
			return nil, err
		}
		c.logf("no WebGL with gpu mode %s, trying the next one", mode)
		lastErr = err
	}
	return nil, lastErr
}

// missLogger reports the files the engine asked for and did not get, which is the first thing
// to look at when a render shows missing textures. It is off unless CS16HL_DEBUG is set.
func (c *Capturer) missLogger() func(string, int) {
	if os.Getenv(DebugEnv) == "" {
		return nil
	}
	return func(path string, status int) { c.logf("http %d %s", status, path) }
}

func (c *Capturer) checkEngine() error {
	if c.cfg.Engine == nil || c.cfg.Files == nil {
		return errors.New("chromium: engine files and game files are required")
	}
	for _, name := range []string{"engine/xash.js", "lib/index.js"} {
		if _, err := fs.Stat(c.cfg.Engine, name); err != nil {
			return fmt.Errorf("chromium: engine file %s is missing "+
				"(build the frontend: cd frontend && npm run build): %w", name, err)
		}
	}
	return nil
}

func (c *Capturer) start(
	ctx context.Context, chromePath string, mode domain.GPUMode, srv *server, req port.SessionRequest,
) (*session, error) {
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx,
		allocatorOptions(chromePath, mode, req.Output, skipSandbox())...)
	browser, cancelBrowser := chromedp.NewContext(allocCtx)
	sess := &session{
		ffmpeg: c.cfg.FFmpegPath, out: req.Output, srv: srv, browser: browser,
		cancelBrowser: cancelBrowser, cancelAlloc: cancelAlloc,
	}
	if os.Getenv(DebugEnv) != "" {
		sess.logf = c.logf
	}
	if err := c.launch(ctx, sess, mode, req); err != nil {
		sess.shutdownBrowser()
		return nil, err
	}
	return sess, nil
}

func (c *Capturer) launch(
	ctx context.Context, sess *session, mode domain.GPUMode, req port.SessionRequest,
) error {
	pageURL := sess.srv.PageURL(url.Values{
		"w": {strconv.Itoa(req.Output.Width)}, "h": {strconv.Itoa(req.Output.Height)},
	})
	err := chromedp.Run(sess.browser,
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, err := page.AddScriptToEvaluateOnNewDocument(mustAsset("init.js")).Do(ctx)
			return err
		}),
		chromedp.Navigate(pageURL),
		chromedp.WaitReady("#view"),
	)
	if err != nil {
		return pageError(ctx, err)
	}

	var renderer string
	if err = await(sess.browser, "capture.probe()", &renderer); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %w", errNoWebGL, err)
	}
	c.logf("renderer: %s (gpu mode %s)", renderer, mode)

	boot, err := bootExpr(req.Demo)
	if err != nil {
		return err
	}
	if err = await(sess.browser, boot, nil); err != nil {
		return pageError(ctx, sess.withTail(ctx, fmt.Errorf("start the engine: %w", err)))
	}
	return nil
}

func pageError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return err
}

// bootExpr builds the capture.boot call with the demo path as a JSON string, which is also a
// valid JavaScript string literal (Go quoting is not: it differs for non-printable runes).
func bootExpr(demo string) (string, error) {
	arg, err := json.Marshal(filepath.Clean(demo))
	if err != nil {
		return "", err
	}
	return "capture.boot(" + string(arg) + ")", nil
}

// await evaluates expr in the page and waits for the promise it returns.
func await(ctx context.Context, expr string, res any) error {
	return chromedp.Run(ctx, chromedp.Evaluate(expr, res,
		func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }))
}

func mustAsset(name string) string {
	data, err := assets.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	return string(data)
}
