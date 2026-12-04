# Render spike (route B: xash-cs-demo in headless Chromium)

Throwaway. Question: can we export a clip of a POV demo frame by frame, without the game
running, deterministically? Answer: yes. Everything here is `npm install` + `node`.

## Layout

| File | What |
|---|---|
| `server.mjs` | Read-only static server. Maps the library's URL layout onto the Half-Life install (`cstrike`, `cstrike_downloads`, `valve`, case-insensitive), serves the demo as `/replays/1.dem`, the library from `node_modules` as `/pkg/`, logs every 404. |
| `index.html`, `page.js` | Boots the engine on a 1280x720 canvas with `loadDemoBootFiles`, `installSharedFiles`, `installDemoFile`, `PatchedXash`. Exposes `window.spike`. |
| `init.js` | Injected before the page: forces `preserveDrawingBuffer`, manual `requestAnimationFrame`, a virtual `performance.now()/Date.now()`, and a fake `ScriptProcessorNode` audio tap. |
| `lib.mjs` | Playwright launch with GPU flag presets. |
| `capture.mjs` | The exporter: seek, step N frames, JPEG/PNG per frame into ffmpeg, mux audio. |
| `Dockerfile`, `docker-run.sh`, `docker-entry.sh` | Same capture inside the official Playwright image. |
| `killtimes/` | Go helper that prints the recorder's kill times (to check alignment). |

## Run

```sh
npm install && npx playwright install chromium
# core pack: models/sprites/sound of valve+cstrike merged (symlink farm in a scratch dir), built with
# node node_modules/xash-cs-demo/scripts/pack-cstrike-core.mjs <merged-dir> <out.pk3>
./run-server.sh ~/.local/share/Steam/steamapps/common/Half-Life/cstrike/<demo>.dem <core.pk3> &
node capture.mjs --start 377.9 --dur 10 --mode gles --out clip.mp4
```

## Findings

### What the engine does and does not do

* The prebuilt engine boots in headless Chromium, plays protocol 5 POV demos (also a 38 MB demo
  with no directory) and renders the real game: world with lightmaps, HUD (health, armor, ammo,
  money, timer, radar, killfeed), viewmodel, player models, muzzle flashes, sprites, decals.
* `host_framerate` is a no-op in this build (cvar exists, value 0, setting it changes nothing
  during demo playback). The engine reads its time from `performance.now()`.
* So determinism comes from the page: replace `requestAnimationFrame` with a queue and
  `performance.now()`/`Date.now()` with a virtual clock that only moves inside `__step(dt)`.
  One `__step(1000/60)` = exactly one engine frame, and `demoState().time` advances 1/60 s
  on average (the reported time is quantised to the demo's ~82 fps frames, so single steps show
  0.0111/0.0167/0.0222). No drift: after 600 steps the demo time is 10.0000 s later.
* The same demo time lands on the same frame, but runs are not bit-identical: about 18% of
  pixels on a frame differ by >8/255 between two runs, only on some textured world surfaces
  (looks like texture mip/upload state after the seek). Geometry, entities, HUD and time are
  identical. Visually the same.
* `demo_seek t` works while paused and is the only way in: it re-simulates, so it costs time
  proportional to the position (see numbers).
* Audio: the engine mixes inside a 1024-frame `ScriptProcessorNode` callback on the real audio
  clock. Replacing the node with a fake and calling its `onaudioprocess` ourselves (800 samples
  per 1/60 s step at 48 kHz) gives deterministic PCM in lockstep with the frames. The output is
  non-silent and its loud bursts line up with the kills (see below). Not yet checked by ear
  (pitch: the engine says 44100 Hz, the context runs at 48000).

### Setup gotchas found

* `engineBaseUrl` must be absolute.
* Map wads are written to `cstrike/wads/` by the library, but the engine only finds them in the
  game dir root: without copying them (see `page.js`) every world texture is the pink/black
  checkerboard.
* Without `packs/cstrike-core.pk3` the library only fetches models/sounds/sprites listed in the
  demo's resource list, and weapons, gibs and smoke are missing. Build the pack from the install
  (script ships in the npm package). The file is 175 MB here (valve+cstrike merged), not shipped.
* Cosmetic: untranslated `#Game_radio` strings, a few missing checkerboard sprites in the HUD
  (spectator icons), "Downloading game files" text in the top-left on the first frames.

### Numbers (RX 5700 XT, 1280x720, 600 frames = 10 s clip, JPEG q95 into ffmpeg x264 crf18)

| Mode | capture s / clip s | frames/s | seek to 377 s |
|---|---|---|---|
| `--use-angle=gles` (radeonsi) | 1.26 | 47.6 | 4.1 to 5.1 s |
| `--use-angle=vulkan` (RADV) | 1.38 | 43.4 | 6.5 to 7.0 s |
| `--use-angle=swiftshader` | 2.9 | 20.6 | 7.9 s |
| default headless (= SwiftShader) | 3.1 | 19.6 | 18 s |
| vulkan 1920x1080 | 2.8 | 21.3 | 6.6 s |
| vulkan 1280x720, PNG instead of JPEG | 4.4 | 13.7 | |

Whole run for one 10 s clip including boot (2 s), seek and audio mux: about 24 s on GPU.
The bottleneck is `toDataURL` + CDP transfer, not the engine; WebCodecs encoding in the page
would be the next optimisation.

### Alignment with the analyzer

Engine kill log lines timed against `demoState().time`: recorder kills at 380.88 and 383.43 and
394.21 s; the analyzer says 380.882, 383.432, 394.220. Demo time of the engine and of
`Highlight.Start/End` are the same clock.

### Docker

Works. `./docker-run.sh <out> <demo-file> <core.pk3> --start .. --dur .. --mode swiftshader`
builds on `mcr.microsoft.com/playwright:v1.65.2-noble` (pull plus build about 35 s, ffmpeg added
with apt), mounts the Half-Life folder read-only and only `<out>` writable. Headless Chromium
boots the engine and captures exactly as on the host, but only on SwiftShader: 3.2 s per clip
second (18.9 fps), seek to 377 s took 8.4 s. Passing `/dev/dri` (`DOCKER_GPU=1`) does not help,
the image has no Mesa DRI driver, ANGLE still reports SwiftShader. A GPU in Docker would need a
different base image with Mesa (or the NVIDIA toolkit on NVIDIA hardware).

### Licensing note

The npm package ships GPL-3.0 engine binaries whose C source and patch set are not published
(BUILD.md says so). Using it as a dependency is fine for the spike; shipping it in the app is a
GPL compliance question to settle first.
