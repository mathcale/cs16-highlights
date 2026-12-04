// Tiny read-only static server. Maps the URL layout xash-cs-demo expects onto the
// Half-Life install and logs every 404 so we can see which files the engine wants.
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const HL = process.env.HL_DIR ?? path.join(process.env.HOME, ".local/share/Steam/steamapps/common/Half-Life");
const DEMO = process.env.DEMO; // absolute path of the demo served as /replays/1.dem
const PORT = Number(process.env.PORT ?? 8123);
const PKG = path.join(here, "node_modules/xash-cs-demo");
const roots = ["cstrike", "cstrike_downloads", "valve"].map((d) => path.join(HL, d));
const types = { ".js": "text/javascript", ".html": "text/html", ".wasm": "application/wasm", ".json": "application/json" };
const missing = new Set();

// Case-insensitive lookup below a root (Linux fs, GoldSrc names are not case exact).
function ci(root, rel) {
  let cur = root;
  for (const part of rel.split("/").filter(Boolean)) {
    if (part === "..") return null;
    const exact = path.join(cur, part);
    if (fs.existsSync(exact)) { cur = exact; continue; }
    let names;
    try { names = fs.readdirSync(cur); } catch { return null; }
    const hit = names.find((n) => n.toLowerCase() === part.toLowerCase());
    if (!hit) return null;
    cur = path.join(cur, hit);
  }
  return fs.statSync(cur).isFile() ? cur : null;
}

function resolveGame(rel) {
  const cands = [rel];
  if (rel.startsWith("wads/")) cands.push(rel.slice(5));
  if (rel === "gfx.wad") cands.push("gfx.wad");
  for (const c of cands) for (const r of roots) { const f = ci(r, c); if (f) return f; }
  return null;
}

http.createServer((req, res) => {
  const url = decodeURIComponent(new URL(req.url, "http://x").pathname);
  let file = null;
  if (url === "/" || url === "/index.html") file = path.join(here, "index.html");
  else if (url === "/page.js") file = path.join(here, "page.js");
  else if (url.startsWith("/pkg/")) file = path.join(PKG, url.slice(5));
  else if (url === "/replays/1.dem") file = DEMO;
  else if (url.startsWith("/maps/")) file = resolveGame("maps/" + url.slice(6));
  else if (url === "/shared/packs/cstrike-core.pk3" && process.env.CORE_PACK) file = process.env.CORE_PACK;
  else if (url === "/shared/packs/cstrike-core.version" && process.env.CORE_PACK) { res.writeHead(200); return res.end("1"); }
  else if (url.startsWith("/shared/")) file = resolveGame(url.slice(8));
  if (file && url.startsWith("/pkg/") && !path.resolve(file).startsWith(PKG)) file = null;
  if (!file || !fs.existsSync(file)) {
    if (!missing.has(url)) { missing.add(url); console.log("404", url); }
    res.writeHead(404); return res.end();
  }
  const st = fs.statSync(file);
  res.writeHead(200, { "content-type": types[path.extname(file)] ?? "application/octet-stream", "content-length": st.size, "cache-control": "no-store" });
  fs.createReadStream(file).pipe(res); // read-only
}).listen(PORT, () => console.log(`serving on :${PORT} HL=${HL} demo=${DEMO}`));
