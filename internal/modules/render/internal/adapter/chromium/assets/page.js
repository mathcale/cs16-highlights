// The capture page. The Go side drives it through window.capture: probe() checks WebGL2,
// boot() starts the engine on the demo, cue() seeks and switches to stepped time, record()
// steps frames and posts each JPEG (and at the end the audio) back to the local server.
import {
  ENGINE_ARGS, GAME_ROOT, PatchedXash, installDemoFile, installSharedFiles, releaseCorePack, writeFs,
} from "/xash/lib/index.js";
import { ENGINE_BASE_URL, fetchBootFiles } from "/capture/boot.js";

const q = new URLSearchParams(location.search);
const canvas = document.querySelector("#view");
const WIDTH = Number(q.get("w") ?? 1280);
const HEIGHT = Number(q.get("h") ?? 720);
canvas.width = WIDTH;
canvas.height = HEIGHT;

// Voice chat is not part of an export, so it is switched off in every way the engine offers.
// The overlay commands keep the console and the loading text off the picture.
const QUIET = "voice_enable 0; voice_modenable 0; voice_scale 0; con_notifytime 0; cl_showfps 0";
const PLAY_COMMAND = `${QUIET}; disconnect; demo_holdend 1; playdemo watch`;
const PLAY_TIMEOUT_MS = 120000;
const RETRY_PLAY_MS = 4000;
const AUDIO_RATE = 48000;
const IN_FLIGHT = 8;
const JPEG_QUALITY = 0.95;

const log = [];
let engine = null;
let menuUp = false;
let audio = [];
let audioSamples = 0;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const state = () => engine?.demoState() ?? null;
const run = (cmd) => engine.Cmd_ExecuteString(cmd);

function engineLine(text) {
  if (text.includes("execing mainui.cfg")) menuUp = true;
  log.push(text);
  if (log.length > 200) log.splice(0, log.length - 200);
}

function probe() {
  const gl = document.createElement("canvas").getContext("webgl2");
  if (!gl) throw new Error("WebGL2 is not available");
  const ext = gl.getExtension("WEBGL_debug_renderer_info");
  const name = ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : "unknown";
  gl.getExtension("WEBGL_lose_context")?.loseContext();
  return name;
}

// The library puts a map's wads in cstrike/wads/, but the engine only searches the game
// directory root, so each wad is mirrored there.
function mirrorWads(fs) {
  const dir = `${GAME_ROOT}/cstrike/wads`;
  let names = [];
  try { names = fs.readdir(dir); } catch { return; }
  for (const name of names) {
    if (name.startsWith(".")) continue;
    fs.writeFile(`${GAME_ROOT}/cstrike/${name}`, fs.readFile(`${dir}/${name}`));
  }
}

function installExtra(fs, files) {
  const known = new Set();
  for (const f of files.extra) writeFs(fs, `${GAME_ROOT}/${f.fsPath}`, f.bytes, known);
}

async function boot(demoPath) {
  const files = await fetchBootFiles(demoPath);
  engine = new PatchedXash({
    canvas,
    arguments: [...ENGINE_ARGS],
    engineBaseUrl: ENGINE_BASE_URL,
    blockMicrophone: true,
    suspendAudioWhileHidden: false,
    print: engineLine,
    printErr: (t) => engineLine(`ERR ${t}`),
  });
  await engine.init();
  engine.resize(WIDTH, HEIGHT, false);
  const fs = engine.em.FS;
  await installSharedFiles(fs, files.shared, files.bsp, [files.mapName]);
  releaseCorePack(files.shared);
  mirrorWads(fs);
  installExtra(fs, files);
  installDemoFile(fs, files.demo);
  fs.chdir?.(GAME_ROOT);
  engine.main();

  // +playdemo on the command line runs before the client is ready and is dropped, so the
  // command is sent once the main menu is up, and again if the demo has not started.
  const started = performance.now();
  let lastKick = 0;
  for (;;) {
    const s = state();
    if (s?.playing && s.length > 0) break;
    const now = performance.now();
    if (menuUp && now - lastKick > RETRY_PLAY_MS) {
      lastKick = now;
      run(PLAY_COMMAND);
    }
    if (engine.exited) throw new Error("the engine stopped");
    if (now - started > PLAY_TIMEOUT_MS) throw new Error("the engine did not start the demo");
    await sleep(100);
  }
  run("demo_pause 1");
  await resizeTo(WIDTH, HEIGHT);
  return { map: files.mapName, length: state().length };
}

// The engine starts at its own video mode (800x600) and takes a new render size from a resize
// event while time runs normally, so this happens before time is stepped by hand.
async function resizeTo(width, height) {
  engine.resize(width, height);
  const t0 = performance.now();
  while (canvas.width !== width || canvas.height !== height) {
    if (performance.now() - t0 > 10000) {
      throw new Error(`the engine renders ${canvas.width}x${canvas.height}, not ${width}x${height}`);
    }
    await sleep(50);
  }
}

// Seeks to seekTo (paused), then hands time over to __step: from here on one step is one
// frame of 1/fps seconds. warm frames are stepped and dropped so textures, the HUD and the
// sound mixer settle; the first recorded frame is then the demo time seekTo + warm / fps.
// It runs once per clip on the same engine: demo_seek goes backwards as well, and the audio
// the previous clip left in the fake mixer is dropped before and after the warm frames.
let stepping = false;
const MAX_SEEK_POLLS = 15000;
const SEEK_SETTLE_POLLS = 2;
const SEEK_TOLERANCE = 0.1;

async function cue({ seekTo, warm, fps }) {
  const dt = 1000 / fps;
  __audioFlush();
  // The HUD is off while the demo is replayed to the target: drawing it for every replayed
  // frame is most of the cost of a seek (a 600 s seek takes 8 s with it, 0.7 s without).
  run(`demo_pause 1; hud_draw 0; demo_seek ${seekTo.toFixed(3)}`);
  // demo_seek takes effect on a later engine frame, so a state read right after it still shows
  // the old position: wait for the seeking edge (or two steps) before trusting the time.
  let sawSeeking = false;
  for (let polls = 0; ; polls++) {
    const s = state();
    sawSeeking ||= s.seeking;
    if ((sawSeeking || polls >= SEEK_SETTLE_POLLS) && !s.seeking && Math.abs(s.time - seekTo) < SEEK_TOLERANCE) break;
    if (engine.exited) throw new Error("the engine stopped while seeking");
    if (polls > MAX_SEEK_POLLS) throw new Error("the seek did not finish");
    if (stepping) __step(dt);
    await sleep(20);
  }
  run("hud_draw 1");
  if (!stepping) {
    __setManual(true);
    while (__queued() === 0) await sleep(10);
    __setVirtual(true);
    stepping = true;
  }
  __step(dt);
  run("demo_pause 0");
  for (let i = 0; i < warm; i++) {
    __step(dt);
    __audioTake(Math.round((AUDIO_RATE * (i + 1)) / fps) - Math.round((AUDIO_RATE * i) / fps));
  }
  __audioFlush();
  audio = [];
  audioSamples = 0;
  return { time: state().time };
}

const toBlob = () =>
  new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("the canvas gave no image"))), "image/jpeg", JPEG_QUALITY));

const TOKEN = q.get("t") ?? "";

async function post(url, body) {
  const res = await fetch(url, { method: "POST", body, headers: { "X-Capture-Token": TOKEN } });
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
}

// Steps frames first..first+count-1 and posts each JPEG to /capture/frame?i=<index>. Encoding
// and upload overlap the next engine step; the server restores the order by index.
async function record({ first, count, fps }) {
  const dt = 1000 / fps;
  const flying = [];
  let last = 0;
  let firstTime = 0;
  for (let i = first; i < first + count; i++) {
    __step(dt);
    last = state().time;
    if (i === first) firstTime = last;
    const blob = await toBlob();
    flying.push(post(`/capture/frame?i=${i}`, blob));
    const n = Math.round((AUDIO_RATE * (i + 1)) / fps) - Math.round((AUDIO_RATE * i) / fps);
    audio.push(__audioTake(n));
    audioSamples += n;
    if (flying.length >= IN_FLIGHT) await flying.shift();
  }
  await Promise.all(flying);
  return { time: last, first: firstTime };
}

async function finish() {
  const out = new Float32Array(audioSamples * 2);
  let at = 0;
  for (const chunk of audio) {
    out.set(chunk, at);
    at += chunk.length;
  }
  audio = [];
  await post("/capture/audio", out);
}

window.capture = {
  probe, boot, cue, record, finish,
  tail: () => log.slice(-8).join(" / "),
};
