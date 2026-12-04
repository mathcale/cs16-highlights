import {
  ENGINE_ARGS, GAME_ROOT, PLAYBACK_LAUNCH_ARGS, PatchedXash,
  installDemoFile, installSharedFiles, loadDemoBootFiles, releaseCorePack,
} from "/pkg/dist/index.js";

const q = new URLSearchParams(location.search);
const MAP = q.get("map") ?? "de_dust2";
const W = Number(q.get("w") ?? 1280), H = Number(q.get("h") ?? 720);
const canvas = document.querySelector("#view");
canvas.width = W; canvas.height = H;
const logs = (window.__logs = []);
const status = (m) => { document.querySelector("#status").textContent = m; };

window.spike = { ready: false, error: null, engine: null };

async function boot() {
  const files = await loadDemoBootFiles(MAP, [1], {
    replays: "/replays", maps: "/maps", mapBase: "/shared/", sharedBase: "/shared/",
  }, status);
  const engine = new PatchedXash({
    canvas,
    arguments: [...ENGINE_ARGS, ...PLAYBACK_LAUNCH_ARGS],
    engineBaseUrl: location.origin + "/pkg/engine/",
    blockMicrophone: true,
    suspendAudioWhileHidden: false,
    print: (t) => { logs.push(t); try { (window.__logt ??= []).push([window.spike.engine.demoState()?.time, t]); } catch {} },
    printErr: (t) => logs.push("ERR " + t),
  });
  window.spike.engine = engine;
  await engine.init();
  const fs = engine.em.FS;
  await installSharedFiles(fs, files.shared, files.bspBytes, files.bspNames);
  releaseCorePack(files.shared);
  // The library puts map wads in cstrike/wads/, but the engine only finds them in the game dir root.
  for (const n of fs.readdir(GAME_ROOT + "/cstrike/wads")) {
    if (n.startsWith(".")) continue;
    fs.writeFile(GAME_ROOT + "/cstrike/" + n, fs.readFile(GAME_ROOT + "/cstrike/wads/" + n));
  }
  installDemoFile(fs, files.demos[0]);
  fs.chdir?.(GAME_ROOT);
  window.spike.track = { duration: files.tracks[0].duration, map: files.tracks[0].mapName };
  engine.main();
  window.spike.ready = true;
}
boot().catch((e) => { window.spike.error = String(e && e.stack || e); status(window.spike.error); });

window.spike.cmd = (c) => window.spike.engine.Cmd_ExecuteString(c);
window.spike.state = () => window.spike.engine.demoState();
