// Deterministic clip capture. Usage:
//   node capture.mjs --start 377.9 --dur 10 --mode vulkan --fmt jpeg --out /path/clip.mp4 [--frames-dir dir] [--fps 60]
import { spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { open } from "./lib.mjs";

const arg = (k, d) => { const i = process.argv.indexOf("--" + k); return i < 0 ? d : process.argv[i + 1]; };
const start = Number(arg("start", 377.9)), dur = Number(arg("dur", 10)), fps = Number(arg("fps", 60));
const mode = arg("mode", "vulkan"), fmt = arg("fmt", "jpeg"), out = arg("out", "clip.mp4");
const W = Number(arg("w", 1280)), H = Number(arg("h", 720)), batch = Number(arg("batch", 6));
const framesDir = arg("frames-dir", ""), preroll = Number(arg("preroll", 1.0));
const wrongClock = arg("clock", "virtual"); // virtual | real (real = fallback c, slowed with sys_timescale)

const log = (...a) => console.log(`[${((performance.now() - T0) / 1000).toFixed(1)}s]`, ...a);
const T0 = performance.now();
const { browser, page, gl } = await open({ mode, w: W, h: H });
log("booted, gl =", gl);
await page.waitForTimeout(1500);

// Start the demo, pause it, seek, wait for the seek to finish.
await page.evaluate(() => spike.cmd("demo_holdend 1; playdemo watch"));
await page.waitForFunction(() => spike.state()?.playing, null, { polling: 50 });
const seekTo = Math.max(0, start - preroll);
await page.evaluate(() => spike.cmd("demo_pause 1"));
const tSeek = performance.now();
await page.evaluate((t) => spike.cmd(`demo_seek ${t}`), seekTo);
await page.waitForFunction((t) => { const s = spike.state(); return !s.seeking && Math.abs(s.time - t) < 1; }, seekTo, { polling: 20, timeout: 120000 });
const seekMs = performance.now() - tSeek;
log(`seek to ${seekTo}s took ${seekMs.toFixed(0)} ms, state`, JSON.stringify(await page.evaluate(() => spike.state())));

// Switch the page to manual frame stepping on a virtual clock.
await page.evaluate(() => { __manual = true; });
await page.waitForFunction(() => __queued() > 0, null, { polling: 20 });
await page.evaluate(() => { __setVirtual(true); __step(1000 / 60); });
await page.evaluate(() => spike.cmd("demo_pause 0"));

const stepMs = 1000 / fps;
const shot = (fmt === "png") ? "image/png" : "image/jpeg";
const withAudio = arg("audio", "1") === "1";
const grab = `(async (n, stepMs, mime) => {
  const c = document.querySelector('#view'); const res = []; const times = []; const aud = [];
  for (let i = 0; i < n; i++) {
    __step(stepMs);
    times.push(spike.state().time);
    res.push(c.toDataURL(mime, 0.95).split(',')[1]);
    ${withAudio ? "aud.push(__audioTake(Math.round(48000 * stepMs / 1000)));" : ""}
  }
  return { res, times, aud };
})`;
const audioRaw = out.replace(/\.mp4$/, "") + ".audio.raw";
const audioFd = withAudio ? fs.openSync(audioRaw, "w") : -1;

const ff = spawn("ffmpeg", ["-y", "-loglevel", "error", "-f", "image2pipe", "-framerate", String(fps),
  "-c:v", fmt === "png" ? "png" : "mjpeg", "-i", "-", "-c:v", "libx264", "-preset", "medium", "-crf", "18", "-pix_fmt", "yuv420p", withAudio ? out + ".silent.mp4" : out], { stdio: ["pipe", "inherit", "inherit"] });
const ffDone = new Promise((r) => ff.on("close", r));

const total = Math.round(dur * fps), pre = Math.round(preroll * fps);
const times = [];
const hashes = [];
let t0 = performance.now(), n = 0, tFirst = 0;
if (framesDir) fs.mkdirSync(framesDir, { recursive: true });
// pre-roll steps (not recorded)
await page.evaluate(`(${grab})`.replace(/^/, "") + `(${pre}, ${stepMs}, "image/jpeg")`).catch(() => {});
await page.evaluate(() => __audioFlush());
log("pre-roll done, demo time", (await page.evaluate(() => spike.state().time)).toFixed(3));
t0 = performance.now();
while (n < total) {
  const k = Math.min(batch, total - n);
  const { res, times: ts, aud } = await page.evaluate(`(${grab})(${k}, ${stepMs}, "${shot}")`);
  for (let i = 0; i < k; i++) {
    const buf = Buffer.from(res[i], "base64");
    if (framesDir && (n % 30 === 0)) fs.writeFileSync(path.join(framesDir, `f${String(n).padStart(5, "0")}.${fmt === "png" ? "png" : "jpg"}`), buf);
    hashes.push(crypto.createHash("md5").update(buf).digest("hex").slice(0, 8));
    ff.stdin.write(buf);
    times.push(ts[i]);
    if (withAudio) fs.writeSync(audioFd, Buffer.from(aud[i], "base64"));
  }
  n += k;
  if (n % 120 === 0) log(`frame ${n}/${total}, demo t=${ts[k - 1].toFixed(3)}`);
}
ff.stdin.end(); await ffDone;
if (withAudio) {
  fs.closeSync(audioFd);
  await new Promise((r) => spawn("ffmpeg", ["-y", "-loglevel", "error", "-i", out + ".silent.mp4", "-f", "s16le", "-ar", "48000", "-ac", "2", "-i", audioRaw,
    "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-shortest", out], { stdio: "inherit" }).on("close", r));
  fs.unlinkSync(out + ".silent.mp4");
}
if (arg("hashes", "")) fs.writeFileSync(arg("hashes", ""), hashes.join("\n") + "\n");
const wall = (performance.now() - t0) / 1000;
const d = times.slice(1).map((v, i) => v - times[i]);
const sum = d.reduce((a, b) => a + b, 0);
log(JSON.stringify({ mode, fmt, frames: total, captureWall: +wall.toFixed(1), wallPerClipSecond: +(wall / dur).toFixed(2), fpsCapture: +(total / wall).toFixed(1),
  seekMs: Math.round(seekMs), firstDemoTime: times[0], lastDemoTime: times.at(-1), avgDt: +(sum / d.length).toFixed(6), maxDt: Math.max(...d), minDt: Math.min(...d) }));
await browser.close();
