import {
  classifyAssetUrl,
  fetchCorePack,
  fetchSharedBootFiles,
  planViewerAssets,
  readBspDependencies,
  type PackageAssetUrls,
  type SharedBootFiles,
} from "xash-cs-demo";
import { debugLog } from "./log";
import { collectResources } from "./resources";
import { tahomaFonts } from "./fonts";
import { PreviewError } from "./support";

// Where the Go asset handler serves engine content (the gamefiles module, internal/modules/gamefiles).
const GAME_BASE = "/files/cs/";
const DEMO_URL = "/files/demo?path=";
const XASH_BASE = "/xash/";

const HEADER_BYTES = 544;
const MAP_NAME_OFFSET = 16;
const MAP_NAME_BYTES = 260;
const DIRECTORY_OFFSET_AT = 540;
const ENTRY_BYTES = 92;
const FALLBACK_SCAN_BYTES = 8 << 20;

export const ENGINE_BASE_URL = new URL(`${XASH_BASE}engine/`, location.href).href;

const ASSET_URLS: PackageAssetUrls = {
  delta: `${XASH_BASE}assets/delta.lst`,
  fira: `${XASH_BASE}assets/fonts/FiraSans-Regular.ttf`,
  tahoma: `${XASH_BASE}assets/fonts/tahoma.ttf`,
  extras: `${XASH_BASE}assets/extras.pk3`,
  hlLang: `${XASH_BASE}assets/resource/halflife_english.txt`,
  csLang: `${XASH_BASE}assets/resource/cstrike_english.txt`,
};

// Files the engine reads from the game directory that the library does not install: the
// localization tables (UTF-16, as the engine reads them; the library writes short stand-ins)
// and titles.txt, which defines the radio and other #message texts. Without them #Game_radio
// and #Fire_in_the_hole stay untranslated.
const EXTRA_FILES = [
  { url: `${GAME_BASE}resource/valve_english.txt`, fsPath: "valve/resource/valve_english.txt" },
  { url: `${GAME_BASE}resource/gameui_english.txt`, fsPath: "valve/resource/gameui_english.txt" },
  { url: `${GAME_BASE}resource/cstrike_english.txt`, fsPath: "cstrike/resource/cstrike_english.txt" },
  { url: `${GAME_BASE}titles.txt`, fsPath: "cstrike/titles.txt" },
];

export type ExtraFile = { fsPath: string; bytes: Uint8Array };

export type BootFiles = {
  demo: Uint8Array;
  mapName: string;
  bsp: Uint8Array;
  shared: SharedBootFiles;
  extra: ExtraFile[];
};

export type Progress = (message: string) => void;

export type BootOptions = {
  path: string;
  onProgress: Progress;
  isCurrent: () => boolean;
};

// The library's own loader refuses demos over 128 MiB and keeps every fetched demo in the
// browser cache. Demos here reach ~470 MiB, so the same steps are done directly: fetch the
// demo, read the map from its header, then plan and fetch the files the demo and the map name.
export async function fetchBootFiles(opts: BootOptions): Promise<BootFiles> {
  const { path, onProgress, isCurrent } = opts;
  const demo = await fetchDemo(path, onProgress);
  const mapName = readMapName(demo);
  if (!mapName) throw new PreviewError("This file is not a GoldSrc demo.", "files");

  onProgress(`Loading ${mapName}`);
  const bsp = await fetchBytes(`${GAME_BASE}maps/${encodeURIComponent(mapName)}.bsp`);
  if (!bsp) {
    throw new PreviewError(
      `The map ${mapName} was not found in the Half-Life install. ` +
        "Set CS16_GAME_DIR to the Half-Life folder if it is somewhere else.",
      "files",
    );
  }
  if (!isCurrent()) throw new PreviewError("cancelled", "engine");

  const resources = collectResources(demo.subarray(0, loadingBytes(demo)));
  const planned = planViewerAssets(mapName, mapName, resources, readBspDependencies(bsp), GAME_BASE, GAME_BASE, {
    useCorePack: false,
  }).filter((a) => !a.fsPath.endsWith(".bsp"));

  // The pack holds the stock sprites, models and sounds the demo does not name. The plan
  // above still lists everything the demo names, so custom server content is fetched too.
  onProgress("Loading game content");
  const core = await fetchCorePack(GAME_BASE);
  const shared = await fetchSharedBootFiles(
    GAME_BASE,
    planned,
    onProgress,
    isCurrent,
    core.bytes,
    core.version,
    undefined,
    undefined,
    classifyAssetUrl,
    6,
    ASSET_URLS,
  );
  const got = new Set(shared.planned.map((a) => a.fsPath.replace(/^\/rodir/, "")));
  debugLog(
    `planned ${planned.length}, fetched ${got.size}, not found:`,
    planned.filter((a) => !got.has(a.fsPath)).map((a) => a.fsPath).join(" "),
  );
  if (!shared.gfxWad) {
    throw new PreviewError("gfx.wad was not found in the Half-Life install.", "files");
  }
  if (!shared.deltaLst) {
    throw new PreviewError("The preview engine files are missing from the app.", "engine");
  }
  const extra = await fetchExtraFiles();
  return { demo, mapName, bsp, shared, extra };
}

async function fetchExtraFiles(): Promise<ExtraFile[]> {
  const found = await Promise.all(
    EXTRA_FILES.map(async (f) => ({ fsPath: f.fsPath, bytes: await fetchBytes(f.url) })),
  );
  const files = found.filter((f): f is ExtraFile => f.bytes !== null);
  return [...files, ...(await tahomaFonts(ASSET_URLS.tahoma!))];
}

async function fetchBytes(url: string): Promise<Uint8Array | null> {
  const res = await fetch(url);
  if (res.status === 404) return null;
  if (!res.ok) throw new PreviewError(`Request failed (${res.status}) for ${url}`, "files");
  return new Uint8Array(await res.arrayBuffer());
}

async function fetchDemo(path: string, onProgress: Progress): Promise<Uint8Array> {
  const res = await fetch(DEMO_URL + encodeURIComponent(path));
  if (res.status === 404) throw new PreviewError("The demo file was not found.", "files");
  if (!res.ok || !res.body) throw new PreviewError(`The demo could not be read (${res.status}).`, "files");

  const total = Number(res.headers.get("Content-Length")) || 0;
  const reader = res.body.getReader();
  // With a known size the demo is read straight into one buffer, so a 470 MiB demo is held once.
  let buffer = total > 0 ? new Uint8Array(total) : null;
  const chunks: Uint8Array[] = [];
  let received = 0;
  let lastReport = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    if (buffer && received + value.length <= buffer.length) buffer.set(value, received);
    else {
      if (buffer) {
        chunks.push(buffer.subarray(0, received));
        buffer = null;
      }
      chunks.push(value);
    }
    received += value.length;
    const now = performance.now();
    if (now - lastReport > 250) {
      lastReport = now;
      onProgress(`Reading the demo ${mib(received)}${total ? ` of ${mib(total)}` : ""}`);
    }
  }
  if (buffer) return received === buffer.length ? buffer : buffer.subarray(0, received);
  const out = new Uint8Array(received);
  let at = 0;
  for (const c of chunks) {
    out.set(c, at);
    at += c.length;
  }
  return out;
}

const mib = (n: number) => `${Math.round(n / (1 << 20))} MiB`;

function readMapName(demo: Uint8Array): string {
  if (demo.length < HEADER_BYTES) return "";
  const magic = String.fromCharCode(...demo.subarray(0, 6));
  if (magic !== "HLDEMO") return "";
  const raw = demo.subarray(MAP_NAME_OFFSET, MAP_NAME_OFFSET + MAP_NAME_BYTES);
  const end = raw.indexOf(0);
  return String.fromCharCode(...(end < 0 ? raw : raw.subarray(0, end)));
}

// Resource names (models, sounds, wads) are sent while the game loads, so only the LOADING
// segment is scanned instead of every frame of a huge demo.
function loadingBytes(demo: Uint8Array): number {
  const view = new DataView(demo.buffer, demo.byteOffset, demo.byteLength);
  const fallback = Math.min(demo.length, FALLBACK_SCAN_BYTES);
  const dirAt = view.getInt32(DIRECTORY_OFFSET_AT, true);
  if (dirAt < HEADER_BYTES || dirAt + 4 + ENTRY_BYTES > demo.length) return fallback;
  if (view.getInt32(dirAt, true) < 1) return fallback;
  const offset = view.getInt32(dirAt + 4 + 84, true);
  const length = view.getInt32(dirAt + 4 + 88, true);
  if (offset < HEADER_BYTES || length <= 0 || offset + length > demo.length) return fallback;
  return offset + length;
}
