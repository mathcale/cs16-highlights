# <img src="build/appicon.svg" width="36" alt=""> CS 1.6 Highlights

[![CI](https://github.com/mathcale/cs16-highlights/actions/workflows/ci.yml/badge.svg)](https://github.com/mathcale/cs16-highlights/actions/workflows/ci.yml)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue)](LICENSE)

A Linux desktop app that turns Counter-Strike 1.6 demos (`.dem`) into highlight videos. It reads a
demo, finds the best moments of a player, lets you trim and arrange them over a live preview of the
real match, and exports one mp4.

![The editor: match timeline, highlights, live preview and clip trimming](docs/screenshots/editor.png)

- Finds aces, clutches, multi-kills, headshot streaks, and knife, grenade and AWP kills.
- Previews the demo itself, played by a game engine inside the app. The game does not have to run.
- Trims each clip on its own strip, with every kill marked.
- Joins clips with a cut or a transition: fade, wipe, slide, zoom or dissolve.
- Exports 1080p or 720p at 60 fps, H.264 with the game's sound.
- Also works from the command line and in Docker.

## Using the app

**1. Pick a demo.** The app lists the demos in your `cstrike` folder. Clips are saved as you work, so
every demo you edit becomes a project you can come back to.

![The home screen: projects on the left, demos in the middle](docs/screenshots/home.png)

**2. Choose the clips.** Highlights are listed by time or by score. Click one to jump to it,
and the `+` on its left to put it in the video. **Add clip** adds any other moment. Drag the ends of
the clip to trim it, or type exact times.

**3. Arrange the video.** Drag clips in the bottom row to reorder them. Click between two clips to
choose the transition and see how it looks, with your own clips if you like.

![Choosing the transition between two clips](docs/screenshots/transitions.png)

**4. Export.** Choose the resolution, then where to save the video.

![An export in progress](docs/screenshots/export.png)

### Keyboard

| Key | Action |
|---|---|
| `Space` | Play or pause |
| `Left` / `Right` | Move 5 seconds |
| `Left` / `Right` on a clip's end | Move it 0.1 s, or 1 s with `Shift` |
| `Up` / `Down` in a time field | Change it by 0.1 s |
| `Alt` + `Left` / `Right` on a clip | Move the clip in the video |
| `Delete` | Remove the selected clip |

### Your files

- Demos and the game folder are only read, never changed.
- Projects are saved in `~/.config/cs16-highlights`.
- Game files packed for faster loading are kept in `~/.cache/cs16-highlights`.
- Videos go to `~/Videos/cs16-highlights` unless you choose another folder.

## Install

Download the package for your system from the
[latest release](https://github.com/mathcale/cs16-highlights/releases/latest), for 64-bit Intel and
AMD computers:

| System | File | Install with |
|---|---|---|
| Debian 13, Ubuntu 24.04 or newer | `.deb` | `sudo apt install ./cs16hl-app-*.deb` |
| Fedora | `.rpm` | `sudo dnf install ./cs16hl-app-*.rpm` |
| Arch | `.pkg.tar.zst` | `sudo pacman -U cs16hl-app-*.pkg.tar.zst` |
| Other | `.tar.gz` | Unpack it and run `./install.sh` |

You also need Counter-Strike 1.6 installed through Steam, and Chromium or Google Chrome to export
videos. The command line tool, `cs16hl`, is only in the `.tar.gz`.

## Build from source

### Dependencies

| What | Used for |
|---|---|
| Counter-Strike 1.6, installed through Steam | Maps, models and sounds |
| Go 1.27, Node 24, a C compiler and `pkg-config` | Building |
| [Wails](https://v3.wails.io) CLI 3.1 (`wails3`) | Building the desktop app |
| GTK 4 and WebKitGTK 6.0, with development files | The app window |
| Chromium or Google Chrome | Recording clips |
| ffmpeg | Encoding and joining clips |

System packages on Arch:

```bash
sudo pacman -S --needed base-devel gtk4 webkitgtk-6.0 ffmpeg chromium
```

On Debian (Ubuntu's `chromium` package is a snap; Google Chrome works too):

```bash
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev ffmpeg chromium
```

The Wails CLI:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

### Build and run

```bash
make app-build
./bin/cs16hl-app
```

To add it to your applications menu, run `make app-install`. It copies the app to `~/.local`, and
`make app-uninstall` removes it.

### Configuration

These environment variables are only needed when something is not in the usual place.

| Variable | Purpose | Default |
|---|---|---|
| `CS16_GAME_DIR` | Half-Life folder | `~/.local/share/Steam/steamapps/common/Half-Life` |
| `CS16_DEMO_DIR` | Demo folder | `cstrike` inside Steam's Half-Life folder |
| `CS16HL_CHROMIUM` | Browser that records clips | Found automatically |

## Command line

To build it, run `make app-build` first: `cs16hl` embeds the frontend files it produces and needs them to render.

```bash
make build

bin/cs16hl scan                  # list your demos
bin/cs16hl analyze match.dem     # list the highlights of a demo
bin/cs16hl render match.dem -out reel.mp4 -highlights 5 -transition fade
bin/cs16hl render match.dem -out reel.mp4 -clips 377.9-385.4,500-510 -size 1920x1080
```

Add `-h` to a command to see all its options.

### Docker

The image has Chromium and ffmpeg inside, and does not need a GPU. It only renders.

```bash
make docker-render-image

HL=~/.local/share/Steam/steamapps/common/Half-Life
mkdir -p out
docker run --rm --user "$(id -u):$(id -g)" -e CS16HL_NO_SANDBOX=1 \
  -v "$HL:/hl:ro" -v "$HL/cstrike:/demos:ro" -v "$PWD/out:/out" \
  cs16hl-render /demos/match.dem -out /out/reel.mp4 -highlights 5
```

`CS16HL_NO_SANDBOX=1` turns off Chromium's own sandbox, which cannot start inside the container.

## How it works

```mermaid
flowchart LR
  demo[.dem file] --> decoder[Decoder] --> match[Match: rounds, kills, players]
  match --> rules[Highlight rules] --> editor[Editor and clip list]
  demo --> engine[Game engine in WebAssembly]
  game[Game files] --> engine
  engine --> editor
  editor --> record[Headless Chromium records each clip]
  engine --> record
  record --> join[ffmpeg joins them] --> video[mp4]
```

1. **Decode.** A decoder written in Go reads the demo file and its network messages, and rebuilds the
   match: rounds, teams, players and kills.
2. **Find highlights.** Each rule looks for one kind of moment and gives it a score. Highlights that
   overlap are merged. A clip starts 3 seconds before the first kill, ends 2 seconds after the last,
   and is at most 30 seconds long. Aces, 5Ks and clutches can be longer in matches with rounds.
3. **Preview.** [xash-cs-demo](https://github.com/kreedzcom/xash-cs-demo), a WebAssembly build of the
   Xash3D engine, plays the demo in the app window with the maps, models and sounds you have
   installed.
4. **Record.** For an export, headless Chromium runs the same engine one frame at a time. A slow
   computer takes longer but does not drop frames.
5. **Join.** ffmpeg joins the clips, adds the transitions and writes the mp4.

The app is Go and [Wails](https://v3.wails.io), with an interface in React, TypeScript and MUI.

## Development

```bash
make app-dev     # run the app with live reload
make test        # unit tests
make coverage    # unit tests with a coverage report, fails below 75%
make test-demos  # tests against your own demos, slower
make bench       # decoder benchmarks against your own demos
make lint        # needs golangci-lint 2
make fmt
make app-package # deb, rpm and Arch packages in bin/
```

| Folder | Contents |
|---|---|
| `cmd/cs16hl-app`, `cmd/cs16hl` | The desktop app and the command line tool |
| `frontend` | The interface |
| `pkg/goldsrc` | The demo decoder, which does not depend on the rest |
| `internal/modules` | Matches, highlights, demo library, clip lists, game files and rendering |
| `scripts` | Installer, and the coverage, license and release scripts CI uses |
| `.rules` | Architecture, code style, testing and notes on the demo format |
| `docs/floorplan.html` | An interactive map of the code: download it and open it in a browser |

Read [.rules](.rules) before changing code. Two variables help when something goes wrong:
`CS16_DEBUG_LOG=1` prints the app window's console to the terminal, and `CS16HL_DEBUG=1` adds
details about recording, such as game files that could not be found.

### CI and releases

Every pull request, and every push to `main`, is built, tested and linted. The check fails if a test
fails or if coverage drops below 75%. The coverage report is on the summary page of the run.

To build a release, push a version tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

This runs the same checks, builds the deb, rpm and Arch packages and a tar.gz with both programs, and
puts them in a **draft** release for you to review and publish.

The packages contain the game engine. Its license, GPL-3.0, asks whoever distributes it to offer the
matching source, and its authors have [not published that yet](https://github.com/kreedzcom/xash-cs-demo/blob/main/engine/BUILD.md).

## Limitations

- **Linux only.** It is used on one Arch-based computer. CI also builds and tests it on Ubuntu.
- **The video shows what the demo recorded.** In a demo recorded by a player, you can list another
  player's highlights, but the picture stays with whoever recorded it.
- **Counter-Strike 1.6 demos only** (network protocol 48). Demos under 30 seconds are left out of the
  list.
- **Some highlights need rounds.** On servers without them, such as deathmatch, there are no aces or
  clutches.
- **Voice chat is always muted**, in the preview and in the video.
- **Missing game files stay missing.** Custom maps, models or sounds must be in your game folder.
- **One export at a time**, and you cannot edit while it runs.
- **Exports take longer than the video.** A 27 second video took about 40 seconds on the author's
  computer.

## Next steps

- **Windows version.** This is the next thing we will try. The code already compiles for
  Windows, but it has never been run there, and finding the game and the browser, and packaging the
  app, are only written for Linux.

Other ideas, not promised:

- More export formats, such as vertical video for phones.
- Automated tests for the interface, which today only has its types and build checked.
- Testing on other Linux distributions.

## Credits and license

CS 1.6 Highlights is free software under the [GNU General Public License, version 3](LICENSE), the
same license as the game engine it includes.

The preview and the recording depend on [xash-cs-demo](https://github.com/kreedzcom/xash-cs-demo).
Parts of the decoder were ported from [hlviewer.js](https://github.com/skyrim/hlviewer.js), and it
was checked against
[goldsrc-demo-parser](https://github.com/andreisonfire/goldsrc-demo-parser). See the
[third-party notices](THIRD_PARTY_NOTICES.md).

No game files are included. Counter-Strike and Half-Life are trademarks of Valve Corporation, and
this project is not affiliated with Valve.
