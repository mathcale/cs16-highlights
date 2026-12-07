// Fetches what the engine needs to play one demo. It follows the desktop app's preview loader
// (frontend/src/preview/boot.ts), which exists because the library's own loader refuses demos
// over 128 MiB: read the map from the demo header, plan the files the demo and the map name,
// then fetch them from the Go gateway.
import {
  classifyAssetUrl,
  fetchCorePack,
  fetchSharedBootFiles,
  planViewerAssets,
  readBspDependencies,
} from '/xash/lib/index.js';

import { tahomaFonts } from '/capture/fonts.js';

const GAME_BASE = '/files/cs/';
const DEMO_URL = '/files/demo?path=';
const XASH_BASE = '/xash/';

const HEADER_BYTES = 544;
const MAP_NAME_OFFSET = 16;
const MAP_NAME_BYTES = 260;
const DIRECTORY_OFFSET_AT = 540;
const ENTRY_BYTES = 92;
const FALLBACK_SCAN_BYTES = 8 << 20;

export const ENGINE_BASE_URL = new URL(`${XASH_BASE}engine/`, location.href).href;

const ASSET_URLS = {
  delta: `${XASH_BASE}assets/delta.lst`,
  fira: `${XASH_BASE}assets/fonts/FiraSans-Regular.ttf`,
  tahoma: `${XASH_BASE}assets/fonts/tahoma.ttf`,
  extras: `${XASH_BASE}assets/extras.pk3`,
  hlLang: `${XASH_BASE}assets/resource/halflife_english.txt`,
  csLang: `${XASH_BASE}assets/resource/cstrike_english.txt`,
};

const EXTRA_FILES = [
  { url: `${GAME_BASE}resource/valve_english.txt`, fsPath: 'valve/resource/valve_english.txt' },
  { url: `${GAME_BASE}resource/gameui_english.txt`, fsPath: 'valve/resource/gameui_english.txt' },
  {
    url: `${GAME_BASE}resource/cstrike_english.txt`,
    fsPath: 'cstrike/resource/cstrike_english.txt',
  },
  { url: `${GAME_BASE}titles.txt`, fsPath: 'cstrike/titles.txt' },
];

async function fetchExtraFiles() {
  const found = await Promise.all(
    EXTRA_FILES.map(async (f) => ({ fsPath: f.fsPath, bytes: await fetchBytes(f.url) })),
  );

  const files = found.filter((f) => f.bytes !== null);

  return [...files, ...(await tahomaFonts(ASSET_URLS.tahoma))];
}

export async function fetchBootFiles(demoPath) {
  const demo = await fetchBytes(DEMO_URL + encodeURIComponent(demoPath));
  if (!demo) {
    throw new Error(`the demo ${demoPath} was not found`);
  }

  const mapName = readMapName(demo);
  if (!mapName) {
    throw new Error('this file is not a GoldSrc demo');
  }

  const bsp = await fetchBytes(`${GAME_BASE}maps/${encodeURIComponent(mapName)}.bsp`);
  if (!bsp) {
    throw new Error(`the map ${mapName} was not found in the Half-Life install`);
  }

  const resources = collectResources(demo.subarray(0, loadingBytes(demo)));
  const planned = planViewerAssets(
    mapName,
    mapName,
    resources,
    readBspDependencies(bsp),
    GAME_BASE,
    GAME_BASE,
    {
      useCorePack: false,
    },
  ).filter((a) => !a.fsPath.endsWith('.bsp'));

  const core = await fetchCorePack(GAME_BASE);
  const shared = await fetchSharedBootFiles(
    GAME_BASE,
    planned,
    () => {},
    () => true,
    core.bytes,
    core.version,
    undefined,
    undefined,
    classifyAssetUrl,
    6,
    ASSET_URLS,
  );

  if (!shared.gfxWad) {
    throw new Error('gfx.wad was not found in the Half-Life install');
  }

  if (!shared.deltaLst) {
    throw new Error('the engine files are missing from the capture server');
  }

  const extra = await fetchExtraFiles();

  return { demo, mapName, bsp, shared, extra };
}

async function fetchBytes(url) {
  const res = await fetch(url);
  if (res.status === 404) {
    return null;
  }

  if (!res.ok) {
    throw new Error(`request failed (${res.status}) for ${url}`);
  }

  return new Uint8Array(await res.arrayBuffer());
}

function readMapName(demo) {
  if (demo.length < HEADER_BYTES) {
    return '';
  }

  if (String.fromCharCode(...demo.subarray(0, 6)) !== 'HLDEMO') {
    return '';
  }

  const raw = demo.subarray(MAP_NAME_OFFSET, MAP_NAME_OFFSET + MAP_NAME_BYTES);
  const end = raw.indexOf(0);

  return String.fromCharCode(...(end < 0 ? raw : raw.subarray(0, end)));
}

// Resource names (models, sounds, wads) are sent while the game loads, so only the LOADING
// segment is scanned instead of every frame of a huge demo.
function loadingBytes(demo) {
  const view = new DataView(demo.buffer, demo.byteOffset, demo.byteLength);
  const fallback = Math.min(demo.length, FALLBACK_SCAN_BYTES);
  const dirAt = view.getInt32(DIRECTORY_OFFSET_AT, true);
  if (dirAt < HEADER_BYTES || dirAt + 4 + ENTRY_BYTES > demo.length) {
    return fallback;
  }

  if (view.getInt32(dirAt, true) < 1) {
    return fallback;
  }

  const offset = view.getInt32(dirAt + 4 + 84, true);
  const length = view.getInt32(dirAt + 4 + 88, true);
  if (offset < HEADER_BYTES || length <= 0 || offset + length > demo.length) {
    return fallback;
  }

  return offset + length;
}

const EXTENSIONS = ['.mdl', '.wav', '.spr', '.wad'];
const MIN_LENGTH = 5;
const MAX_LENGTH = 120;

const isPathChar = (v) =>
  (v >= 48 && v <= 57) ||
  (v >= 65 && v <= 90) ||
  (v >= 97 && v <= 122) ||
  v === 95 ||
  v === 45 ||
  v === 46 ||
  v === 47 ||
  v === 92;

// Lists the model, sprite, sound and wad names found in a demo's loading segment, keeping their
// case (the engine's file system is case sensitive). The resource list is a bit stream whose
// strings can start at any bit, so every one of the eight alignments is scanned.
function collectResources(bytes) {
  const seen = new Map();
  scan(bytes, seen);

  for (let shift = 1; shift < 8; shift++) {
    const shifted = new Uint8Array(bytes.length - 1);
    for (let i = 0; i < shifted.length; i++) {
      shifted[i] = ((bytes[i] >> shift) | (bytes[i + 1] << (8 - shift))) & 0xff;
    }

    scan(shifted, seen);
  }

  return [...seen.values()];
}

function scan(bytes, seen) {
  const latin1 = new TextDecoder('latin1');
  let start = -1;

  for (let i = 0; i <= bytes.length; i++) {
    if (i < bytes.length && isPathChar(bytes[i])) {
      if (start < 0) {
        start = i;
      }

      continue;
    }

    if (start >= 0) {
      const len = i - start;
      if (len >= MIN_LENGTH && len <= MAX_LENGTH) {
        const text = latin1
          .decode(bytes.subarray(start, i))
          .replace(/\\/g, '/')
          .replace(/^\/+/, '');
        const lower = text.toLowerCase();
        if (EXTENSIONS.some((e) => lower.endsWith(e)) && !seen.has(lower)) {
          seen.set(lower, text.slice(0, text.length - 4) + lower.slice(-4));
        }
      }

      start = -1;
    }
  }
}
