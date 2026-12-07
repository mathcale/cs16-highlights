# CS 1.6 Highlights

Finds a player's best moments in Counter-Strike 1.6 demos (`.dem`) and renders them to a video.

Pick a demo, preview it in the app, choose clips from the detected highlights (aces, clutches,
multi-kills and more), then export an mp4 with optional transitions and music.

## Requirements

Linux, with:

- Counter-Strike 1.6 installed through Steam, for maps, models and sounds
- Go 1.27, Node 24 and the [Wails v3](https://v3.wails.io) CLI (`wails3`)
- GTK 4 and WebKitGTK 6.0 development packages
- Chromium and ffmpeg, to render videos

## Run

```bash
make app-build
./bin/cs16hl-app
```

Use `make app-dev` for live reload.

## Command line

Run `make app-build` first: rendering uses the frontend files it builds.

```bash
make build

bin/cs16hl scan
bin/cs16hl analyze match.dem
bin/cs16hl render match.dem -out reel.mp4 -highlights 5 -transition fade
```

Add `-h` to a command to see its flags. To render in Docker, see the top of the
[Dockerfile](Dockerfile).

## Configuration

| Variable | Purpose | Default |
|---|---|---|
| `CS16_GAME_DIR` | Half-Life install | Steam's `Half-Life` folder |
| `CS16_DEMO_DIR` | Demo folder | `cstrike` inside that Steam folder |
| `CS16HL_CHROMIUM` | Chromium used to render | Found automatically |

## Development

```bash
make test        # unit tests
make test-demos  # tests against the demos in CS16_DEMO_DIR
make lint
make fmt
```

Architecture and conventions are in [.rules](.rules).
