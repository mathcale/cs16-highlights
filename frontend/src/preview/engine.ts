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
} from 'xash-cs-demo';

import { ENGINE_BASE_URL, fetchBootFiles, type BootFiles } from './boot';
import { debugLog } from './log';
import { PreviewError, checkSupport } from './support';

export type PlayState = {
  time: number;
  length: number;
  paused: boolean;
  ended: boolean;
  playing: boolean;
};

export type SeekSession = { paused: boolean; length: number };

export type CaptureSession = { paused: boolean; time: number };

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
const VOICE_OFF = 'voice_enable 0; voice_modenable 0; voice_scale 0';
const PLAY_COMMAND = `${VOICE_OFF}; disconnect; demo_holdend 1; playdemo watch`;
const PLAY_TIMEOUT_MS = 90_000;
const RETRY_PLAY_MS = 4_000;
const POLL_MS = 50;
const REDRAW_MS = 80;
const SEEK_STEP = 120;
const SEEK_POLL_MS = 16;
const SEEK_STEP_TIMEOUT_MS = 10_000;
// A target this little behind the current time is treated as reached instead of replaying
// the whole demo from the start.
const SEEK_BACK_SLACK = 0.05;
const ENGINE_LOG_LINES = 200;

// One engine instance lives for the whole app. The canvas is created here, not by React, so it
// survives the preview panel unmounting while another demo is analysed.
class PreviewEngine {
  readonly canvas = document.createElement('canvas');
  readonly log: string[] = [];
  private xash: PatchedXash | null = null;
  private generation = 0;
  private loadedPath = '';
  private lastMap = '';
  private menuUp = false;
  private volume = 1;
  private seekSession: SeekSession | null = null;
  private captureSession: CaptureSession | null = null;

  constructor() {
    this.keepDrawingBuffer();
    this.canvas.width = 1280;
    this.canvas.height = 720;
    this.canvas.className = 'preview-canvas';
    this.canvas.tabIndex = -1;
  }

  get path(): string {
    return this.loadedPath;
  }

  // The engine asks for a WebGL context without preserveDrawingBuffer, so the canvas reads back
  // black once the frame has been presented. Forcing it on lets a frame be copied at any time.
  // The engine wraps canvas.getContext when it creates its context, so this has to be in place
  // before boot.
  private keepDrawingBuffer() {
    const original = this.canvas.getContext.bind(this.canvas) as (
      type: string,
      attrs?: WebGLContextAttributes,
    ) => RenderingContext | null;

    this.canvas.getContext = ((type: string, attrs?: WebGLContextAttributes) =>
      original(
        type,
        type === 'webgl2' || type === 'webgl' ? { ...attrs, preserveDrawingBuffer: true } : attrs,
      )) as HTMLCanvasElement['getContext'];
  }

  state(): PlayState | null {
    const s = this.xash?.demoState();
    if (!s) {
      return null;
    }

    return { time: s.time, length: s.length, paused: s.paused, ended: s.ended, playing: s.playing };
  }

  async load(opts: LoadOptions): Promise<void> {
    const support = checkSupport();
    if (!support.ok) {
      throw new PreviewError(support.reason, 'unsupported');
    }

    const gen = ++this.generation;
    const isCurrent = () => gen === this.generation;
    this.loadedPath = '';
    const files = await fetchBootFiles({ path: opts.path, onProgress: opts.onProgress, isCurrent });

    if (!isCurrent()) {
      throw new PreviewError('cancelled', 'engine');
    }

    opts.onProgress('Starting the engine');
    const t0 = performance.now();

    if (!this.xash || this.xash.exited) {
      await this.boot(files);
    } else {
      this.swap(files);
    }

    await this.waitUntilPlaying(isCurrent);
    this.loadedPath = opts.path;
    this.lastMap = files.mapName;
    debugLog('engine ready', opts.path, `${Math.round(performance.now() - t0)}ms`);
  }

  private async boot(files: BootFiles) {
    blockEngineInput(this.canvas);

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
      throw new PreviewError(`The engine failed to start: ${errText(err)}`, 'engine');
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

    for (const asset of files.shared.planned) {
      writeFs(fs, asset.fsPath, asset.bytes, known);
    }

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
        this.xash!.Cmd_ExecuteString(`demo_pause 1; volume ${this.volume.toFixed(2)}`);

        return;
      }

      // +playdemo on the command line runs before the client is ready and is dropped, so the
      // command is sent once the main menu is up, and again if the demo has not started.
      const now = performance.now();
      if (this.menuUp && now - lastKick > RETRY_PLAY_MS) {
        lastKick = now;
        this.xash?.Cmd_ExecuteString(PLAY_COMMAND);
      }

      if (this.xash?.exited) {
        throw new PreviewError('The engine stopped.', 'engine');
      }

      if (performance.now() - started > PLAY_TIMEOUT_MS) {
        throw new PreviewError(
          `The engine did not start the demo. ${this.log.slice(-3).join(' / ')}`,
          'engine',
        );
      }

      await sleep(100);
    }

    throw new PreviewError('cancelled', 'engine');
  }

  play() {
    const s = this.state();
    if (!s) {
      return;
    }

    if (s.ended || (s.length > 0 && s.time >= s.length - 0.05)) {
      this.xash?.Cmd_ExecuteString('demo_seek 0');
    }

    this.xash?.Cmd_ExecuteString('demo_pause 0');
  }

  pause() {
    this.xash?.Cmd_ExecuteString('demo_pause 1');
  }

  // A seek is done in steps (beginSeek, seekStep..., endSeek) because demo_seek re-simulates
  // the demo on the main thread at about 10 ms per demo second, and a backward seek replays
  // from the start. One big demo_seek froze the window for up to a minute on long demos; steps
  // of SEEK_STEP seconds keep it responsive, let a newer target take over, and show progress.
  // Sound is muted for the whole seek, otherwise the stalled audio buffer loops and buzzes, and
  // the HUD is not drawn: drawing it for every replayed frame is most of the cost (a 600 s
  // seek takes 8 s with it and 0.7 s without).
  beginSeek(): SeekSession | null {
    const s = this.state();
    if (!s) {
      return null;
    }

    this.seekSession = { paused: s.paused, length: s.length };
    this.xash?.Cmd_ExecuteString('volume 0; hud_draw 0; sys_timescale 0.01; demo_pause 0');

    return this.seekSession;
  }

  async seekStep(target: number): Promise<{ at: number; done: boolean }> {
    const s = this.state();
    const session = this.seekSession;
    if (!s || !session) {
      return { at: target, done: true };
    }

    const goal = clampTime(target, session.length);
    let from = s.time;
    if (goal < from - SEEK_BACK_SLACK) {
      await this.runSeek(0);
      from = 0;
    }

    const to = goal - from > SEEK_STEP ? from + SEEK_STEP : goal;
    await this.runSeek(to);

    return { at: to, done: to === goal };
  }

  // Restores what the seek changed. A paused engine does not draw the new position, so it runs
  // at a crawl for a moment to render one frame before pausing again.
  async endSeek() {
    const session = this.seekSession;
    this.seekSession = null;

    if (!session) {
      return;
    }

    this.xash?.Cmd_ExecuteString('hud_draw 1');

    try {
      if (session.paused) {
        await sleep(REDRAW_MS);
      }
    } finally {
      const pause = session.paused ? 'demo_pause 1; ' : '';
      this.xash?.Cmd_ExecuteString(`${pause}sys_timescale 1; volume ${this.seekVolume()}`);
    }
  }

  // A capture records the demo playing in real time, silently. It keeps the sound muted across
  // the seeks it makes and hands back the state the user had when it began.
  beginCapture(): CaptureSession | null {
    const s = this.state();
    if (!s || this.captureSession) {
      return null;
    }

    this.captureSession = { paused: s.paused, time: s.time };
    this.xash?.Cmd_ExecuteString('volume 0');

    return this.captureSession;
  }

  endCapture() {
    if (!this.captureSession) {
      return;
    }

    this.captureSession = null;

    if (!this.seekSession) {
      this.xash?.Cmd_ExecuteString(`volume ${this.volume.toFixed(2)}`);
    }
  }

  private seekVolume(): string {
    return this.captureSession ? '0' : this.volume.toFixed(2);
  }

  setVolume(volume: number) {
    this.volume = volume;

    if (!this.seekSession && !this.captureSession) {
      this.xash?.Cmd_ExecuteString(`volume ${volume.toFixed(2)}`);
    }
  }

  private async runSeek(to: number) {
    this.xash?.Cmd_ExecuteString(`demo_seek ${to.toFixed(3)}`);
    const started = performance.now();
    await sleep(0);

    while (performance.now() - started < SEEK_STEP_TIMEOUT_MS) {
      const s = this.xash?.demoState();
      if (!s || this.xash?.exited) {
        return;
      }

      if (!s.seeking && Math.abs(s.time - to) < 1) {
        return;
      }

      await sleep(SEEK_POLL_MS);
    }
  }

  resize(cssWidth: number, cssHeight: number) {
    if (!this.xash || cssWidth < 2 || cssHeight < 2) {
      return;
    }

    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const { width, height } = engineBufferSize(
      Math.round(cssWidth * dpr),
      Math.round(cssHeight * dpr),
    );

    this.xash.resize(width, height);
  }

  command(cmd: string) {
    this.xash?.Cmd_ExecuteString(cmd);
  }

  get map(): string {
    return this.lastMap;
  }

  private engineLine(text: string) {
    if (text.includes('execing mainui.cfg')) {
      this.menuUp = true;
    }

    this.log.push(text);

    if (this.log.length > ENGINE_LOG_LINES) {
      this.log.splice(0, this.log.length - ENGINE_LOG_LINES);
    }

    debugLog('engine:', text);
  }
}

const INPUT_EVENT = /^(key|mouse|wheel|touch|pointer)/;
let inputBlocked = false;

// SDL registers its input listeners on window, document and the canvas through emscripten, and
// their handlers call preventDefault on events the engine reports as handled, before the app
// sees the default action. Key listeners on window left Space, Tab, Escape and the arrows dead.
// The mouseup listener on document cancelled releases inside an engine-resolution box at the
// page origin (1280x720), so a range input there kept following the pointer. The engine is
// driven only through Cmd_ExecuteString, so none of its input listeners are registered. Only
// listeners made by the emscripten runtime are dropped (they run through JSEvents); the app's
// own and React's are passed on untouched.
function blockEngineInput(canvas: HTMLCanvasElement) {
  if (inputBlocked) {
    return;
  }

  inputBlocked = true;

  for (const target of [window, document, canvas]) {
    const original = target.addEventListener.bind(target);

    target.addEventListener = (
      type: string,
      listener: EventListenerOrEventListenerObject,
      options?: boolean | AddEventListenerOptions,
    ) => {
      if (INPUT_EVENT.test(type) && typeof listener === 'function' && isEmscripten(listener)) {
        debugLog('engine input listener blocked', type);

        return;
      }

      original(type, listener, options);
    };
  }
}

const isEmscripten = (listener: (...args: never[]) => unknown) =>
  Function.prototype.toString.call(listener).includes('JSEvents');

function installExtra(fs: EngineFs, files: BootFiles) {
  const known = new Set<string>();

  for (const f of files.extra) {
    writeFs(fs, `${GAME_ROOT}/${f.fsPath}`, f.bytes, known);
  }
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
    if (name.startsWith('.')) {
      continue;
    }

    fs.writeFile(`${GAME_ROOT}/cstrike/${name}`, fs.readFile(`${dir}/${name}`));
  }
}

const clampTime = (t: number, length: number) =>
  Math.min(Math.max(0, t), Math.max(0, length - 0.05));
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
const errText = (e: unknown) => (e instanceof Error ? e.message : String(e));

export const previewEngine = new PreviewEngine();
export const POLL_INTERVAL_MS = POLL_MS;
