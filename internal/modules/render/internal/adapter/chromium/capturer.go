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

// Capture plays req.Clip of the demo and writes it to req.Dest as H.264 and AAC.
func (c *Capturer) Capture(ctx context.Context, req port.CaptureRequest) error {
	chromePath, err := FindChromium(c.cfg.ChromiumPath, userHome())
	if err != nil {
		return err
	}
	if err = c.checkEngine(); err != nil {
		return err
	}
	page, err := fs.Sub(assets, "assets")
	if err != nil {
		return err
	}
	srv, err := newServer(serverDeps{
		Page: page, Engine: c.cfg.Engine, Files: c.cfg.Files, Demo: req.Demo,
		OnMiss: c.missLogger(),
	})
	if err != nil {
		return fmt.Errorf("capture server: %w", err)
	}
	defer srv.Close()

	var lastErr error
	for _, mode := range attempts(c.cfg.GPU) {
		err := c.attempt(ctx, chromePath, mode, srv, req)
		if !errors.Is(err, errNoWebGL) {
			return err
		}
		c.logf("no WebGL with gpu mode %s, trying the next one", mode)
		lastErr = err
	}
	return lastErr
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

func (c *Capturer) attempt(
	ctx context.Context, chromePath string, mode domain.GPUMode, srv *server, req port.CaptureRequest,
) error {
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx,
		allocatorOptions(chromePath, mode, req.Output, skipSandbox())...)
	defer cancelAlloc()
	browser, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	pageURL := srv.PageURL(url.Values{
		"w": {strconv.Itoa(req.Output.Width)}, "h": {strconv.Itoa(req.Output.Height)},
	})
	err := chromedp.Run(browser,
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
	if err = await(browser, "capture.probe()", &renderer); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %w", errNoWebGL, err)
	}
	c.logf("renderer: %s (gpu mode %s)", renderer, mode)

	err = c.record(ctx, browser, srv, req)
	if err != nil && ctx.Err() == nil {
		var tail string
		_ = await(browser, "capture.tail()", &tail)
		if tail != "" {
			err = fmt.Errorf("%w (engine: %s)", err, tail)
		}
	}
	return pageError(ctx, err)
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

func (c *Capturer) record(
	ctx context.Context, browser context.Context, srv *server, req port.CaptureRequest,
) error {
	out := req.Output
	frames := out.Frames(req.Clip.Duration())
	seekTo := max(0, req.Clip.Start.Seconds()-prerollSecond)
	warm := max(minWarmFrames, int(float64(out.FPS)*(req.Clip.Start.Seconds()-seekTo)+0.5))

	boot, err := bootExpr(req.Demo)
	if err != nil {
		return err
	}
	if err = await(browser, boot, nil); err != nil {
		return fmt.Errorf("start the engine: %w", err)
	}
	cue := fmt.Sprintf("capture.cue({seekTo: %.3f, warm: %d, fps: %d})", seekTo, warm, out.FPS)
	if err = await(browser, cue, nil); err != nil {
		return fmt.Errorf("seek to %.1fs: %w", seekTo, err)
	}

	silent := req.Dest + ".video.mp4"
	audio := req.Dest + ".audio.f32"
	defer func() { _ = os.Remove(silent); _ = os.Remove(audio) }()

	enc, err := startEncoder(ctx, c.cfg.FFmpegPath, out, silent)
	if err != nil {
		return err
	}
	sink := newFrameSink(enc.stdin, func(done int) {
		if req.OnFrame != nil {
			req.OnFrame(done, frames)
		}
	})
	srv.Expect(sink, audio)

	pageErr := c.stepFrames(browser, out, frames)
	if err := enc.finish(); pageErr == nil && err != nil {
		pageErr = err
	}
	if pageErr != nil {
		return pageErr
	}
	if written := sink.Written(); written != frames {
		return fmt.Errorf("captured %d of %d frames", written, frames)
	}
	if err := await(browser, "capture.finish()", nil); err != nil {
		return fmt.Errorf("collect audio: %w", err)
	}
	return mux(ctx, c.cfg.FFmpegPath, silent, audio, req.Dest)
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

func (c *Capturer) stepFrames(browser context.Context, out domain.Output, frames int) error {
	for first := 0; first < frames; first += batchFrames {
		count := min(batchFrames, frames-first)
		expr := fmt.Sprintf("capture.record({first: %d, count: %d, fps: %d})", first, count, out.FPS)
		if err := await(browser, expr, nil); err != nil {
			return fmt.Errorf("capture frames %d-%d: %w", first, first+count-1, err)
		}
	}
	return nil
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
