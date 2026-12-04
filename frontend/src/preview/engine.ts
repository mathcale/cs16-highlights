import {
  ENGINE_ARGS,
  GAME_ROOT,
  PatchedXash,
  type PatchedEngineFs,
  engineBufferSize,
  installDemoFile,
  installSharedFiles,
  releaseCorePack,
  writeFs,
} from "xash-cs-demo";
import { ENGINE_BASE_URL, fetchBootFiles, type BootFiles } from "./boot";
import { debugLog } from "./log";
import { PreviewError, checkSupport } from "./support";

export type PlayState = {
  time: number;
  length: number;
  paused: boolean;
  ended: boolean;
  playing: boolean;
};

export type LoadOptions = {
  path: string;
  onProgress: (message: string) => void;
};

type EngineFs = PatchedEngineFs & {
  readdir: (path: string) => string[];
  readFile: (path: string) => Uint8Array;
};

// Player voice chat plays back glitchy in the preview, so it is switched off in every way the
// engine offers; game sounds are not touched.
const VOICE_OFF = "voice_enable 0; voice_modenable 0; voice_scale 0";
const PLAY_COMMAND = `${VOICE_OFF}; disconnect; demo_holdend 1; playdemo watch`;
const PLAY_TIMEOUT_MS = 90_000;
const RETRY_PLAY_MS = 4_000;
const POLL_MS = 50;
const REDRAW_MS = 80;
const ENGINE_LOG_LINES = 200;

// One engine instance lives for the whole app. The canvas is created here, not by React, so it
// survives the preview panel unmounting while another demo is analysed.
class PreviewEngine {
  readonly canvas = document.createElement("canvas");
  readonly log: string[] = [];
  private xash: PatchedXash | null = null;
  private generation = 0;
  private loadedPath = "";
  private lastMap = "";
  private menuUp = false;

  constructor() {
    this.canvas.width = 1280;
    this.canvas.height = 720;
    this.canvas.className = "preview-canvas";
    this.canvas.tabIndex = -1;
  }

  get path(): string {
    return this.loadedPath;
  }

  state(): PlayState | null {
    const s = this.xash?.demoState();
    if (!s) return null;
    return { time: s.time, length: s.length, paused: s.paused, ended: s.ended, playing: s.playing };
  }

  // Loads a demo into the engine. The first call boots the engine; later calls swap the demo
  // and map inside the running engine. A newer load() makes an older one stop and throw.
  async load(opts: LoadOptions): Promise<void> {
    const support = checkSupport();
    if (!support.ok) throw new PreviewError(support.reason, "unsupported");

    const gen = ++this.generation;
    const isCurrent = () => gen === this.generation;
    this.loadedPath = "";
    const files = await fetchBootFiles({ path: opts.path, onProgress: opts.onProgress, isCurrent });
    if (!isCurrent()) throw new PreviewError("cancelled", "engine");

    opts.onProgress("Starting the engine");
    const t0 = performance.now();
    if (!this.xash || this.xash.exited) await this.boot(files);
    else this.swap(files);
    await this.waitUntilPlaying(isCurrent);
    this.loadedPath = opts.path;
    this.lastMap = files.mapName;
    debugLog("engine ready", opts.path, `${Math.round(performance.now() - t0)}ms`);
  }

  private async boot(files: BootFiles) {
    const xash = new PatchedXash({
      canvas: this.canvas,
      arguments: [...ENGINE_ARGS],
      engineBaseUrl: ENGINE_BASE_URL,
      blockMicrophone: true,
      suspendAudioWhileHidden: false,
      print: (t) => this.engineLine(t),
      printErr: (t) => this.engineLine(`ERR ${t}`),
    });
    try {
      await xash.init();
    } catch (err) {
      throw new PreviewError(`The engine failed to start: ${errText(err)}`, "engine");
    }
    const fs = xash.em!.FS as EngineFs;
    await installSharedFiles(fs, files.shared, files.bsp, [files.mapName]);
    releaseCorePack(files.shared);
    mirrorWads(fs);
    installExtra(fs, files);
    installDemoFile(fs, files.demo);
    fs.chdir?.(GAME_ROOT);
    this.xash = xash;
    this.menuUp = false;
    xash.main();
  }

  private swap(files: BootFiles) {
    const xash = this.xash!;
    const fs = xash.em!.FS as EngineFs;
    const known = new Set<string>();
    writeFs(fs, `${GAME_ROOT}/cstrike/maps/${files.mapName}.bsp`, files.bsp, known);
    for (const asset of files.shared.planned) writeFs(fs, asset.fsPath, asset.bytes, known);
    releaseCorePack(files.shared);
    mirrorWads(fs);
    installDemoFile(fs, files.demo);
    xash.Cmd_ExecuteString(PLAY_COMMAND);
  }

  private async waitUntilPlaying(isCurrent: () => boolean) {
    const started = performance.now();
    let lastKick = 0;
    while (isCurrent()) {
      const s = this.xash?.demoState();
      if (s?.playing && s.length > 0) {
        this.xash!.Cmd_ExecuteString("demo_pause 1");
        return;
      }
      // +playdemo on the command line runs before the client is ready and is dropped, so the
      // command is sent once the main menu is up, and again if the demo has not started.
      const now = performance.now();
      if (this.menuUp && now - lastKick > RETRY_PLAY_MS) {
        lastKick = now;
        this.xash?.Cmd_ExecuteString(PLAY_COMMAND);
      }
      if (this.xash?.exited) throw new PreviewError("The engine stopped.", "engine");
      if (performance.now() - started > PLAY_TIMEOUT_MS) {
        throw new PreviewError(
          `The engine did not start the demo. ${this.log.slice(-3).join(" / ")}`,
          "engine",
        );
      }
      await sleep(100);
    }
    throw new PreviewError("cancelled", "engine");
  }

  play() {
    const s = this.state();
    if (!s) return;
    if (s.ended || (s.length > 0 && s.time >= s.length - 0.05)) {
      this.xash?.Cmd_ExecuteString("demo_seek 0");
    }
    this.xash?.Cmd_ExecuteString("demo_pause 0");
  }

  pause() {
    this.xash?.Cmd_ExecuteString("demo_pause 1");
  }

  // Seeks and keeps the paused or playing state it had. A paused engine does not draw the new
  // position, so it runs at a crawl for a couple of frames to render one, then pauses again.
  async seek(seconds: number) {
    const s = this.state();
    if (!s) return;
    const t = Math.min(Math.max(0, seconds), Math.max(0, s.length - 0.05));
    if (!s.paused) {
      this.xash?.Cmd_ExecuteString(`demo_seek ${t.toFixed(3)}; demo_pause 0`);
      return;
    }
    this.xash?.Cmd_ExecuteString(`demo_seek ${t.toFixed(3)}; sys_timescale 0.01; demo_pause 0`);
    try {
      await sleep(REDRAW_MS);
    } finally {
      this.xash?.Cmd_ExecuteString("demo_pause 1; sys_timescale 1");
    }
  }

  // Sizes the render buffer to the panel. The canvas itself is scaled with CSS.
  resize(cssWidth: number, cssHeight: number) {
    if (!this.xash || cssWidth < 2 || cssHeight < 2) return;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const { width, height } = engineBufferSize(Math.round(cssWidth * dpr), Math.round(cssHeight * dpr));
    this.xash.resize(width, height);
  }

  command(cmd: string) {
    this.xash?.Cmd_ExecuteString(cmd);
  }

  get map(): string {
    return this.lastMap;
  }

  private engineLine(text: string) {
    if (text.includes("execing mainui.cfg")) this.menuUp = true;
    this.log.push(text);
    if (this.log.length > ENGINE_LOG_LINES) this.log.splice(0, this.log.length - ENGINE_LOG_LINES);
    debugLog("engine:", text);
  }
}

function installExtra(fs: EngineFs, files: BootFiles) {
  const known = new Set<string>();
  for (const f of files.extra) writeFs(fs, `${GAME_ROOT}/${f.fsPath}`, f.bytes, known);
}

// The library puts a map's wads in cstrike/wads/, but the engine only searches the game
// directory root, so each wad is mirrored there.
function mirrorWads(fs: EngineFs) {
  const dir = `${GAME_ROOT}/cstrike/wads`;
  let names: string[] = [];
  try {
    names = fs.readdir(dir);
  } catch {
    return;
  }
  for (const name of names) {
    if (name.startsWith(".")) continue;
    fs.writeFile(`${GAME_ROOT}/cstrike/${name}`, fs.readFile(`${dir}/${name}`));
  }
}

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
const errText = (e: unknown) => (e instanceof Error ? e.message : String(e));

export const previewEngine = new PreviewEngine();
export const POLL_INTERVAL_MS = POLL_MS;
