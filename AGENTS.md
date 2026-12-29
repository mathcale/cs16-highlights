# CS 1.6 Highlights - AI Agent Instructions

A desktop app (Wails v3: Go backend, React/TypeScript frontend) that reads Counter-Strike 1.6
GoldSrc demos (`.dem`), finds a player's highlights, lets the user edit a clip list and renders
a shareable video. The spikes are done (parser, preview, render). The app is being built:
Wails v3 with a live preview (the xash-cs-demo WASM engine in the webview) and a render (headless
Chromium plays the same engine, ffmpeg joins the clips; also runs in Docker).

Every agent reads **all files** in `.rules/` before starting any task.

| File | Contents |
|------|----------|
| `.rules/code-style.md` | Architecture, layout, import rules, Go conventions, performance rules |
| `.rules/testing.md` | Testing strategy, suites, mocks, fixtures, real-demo tests |
| `.rules/goldsrc.md` | The demo format, message list, references and license rules for porting |

## Commands

```bash
make test        # unit tests (go test ./...)
make test-demos  # tests against the real demos in CS16_DEMO_DIR (skipped when unset)
make coverage    # unit tests with a coverage report, fails below 75% (CI runs this)
make lint        # golangci-lint
make bench       # parser benchmarks against CS16_DEMO_DIR
make app-dev     # run the desktop app with live reload (wails3 dev)
make app-build   # build the desktop app to bin/cs16hl-app
make docker-render-image  # build the Docker image that runs cs16hl render
bin/cs16hl render ...     # render clips of a demo to an mp4 (see cs16hl render -h)
```

## Working rules

- Never write outside the package you were assigned. If you need a change in a package someone
  else owns, stop and report what you need instead of editing it.
- Never commit, push or create branches.
- Never modify or delete files in the user's Steam folder. Demos are read only.
- Never use sudo or change system state (caches, settings, services). Report what you would
  need instead.
- Never use the em dash character in code, comments or docs.
