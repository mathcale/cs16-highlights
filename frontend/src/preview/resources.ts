const EXTENSIONS = ['.mdl', '.wav', '.spr', '.wad'];
const MIN_LENGTH = 5;
const MAX_LENGTH = 120;

const isPathChar = (v: number) =>
  (v >= 48 && v <= 57) ||
  (v >= 65 && v <= 90) ||
  (v >= 97 && v <= 122) ||
  v === 95 ||
  v === 45 ||
  v === 46 ||
  v === 47 ||
  v === 92;

// Lists the model, sprite, sound and wad names found in a demo's loading segment. The engine
// asks for these names with their original case and its file system is case sensitive, so the
// case is kept (xash-cs-demo's own collectResourcePaths lowercases them, which loses custom
// server content such as models/player/TBS_CT/TBS_CT.mdl).
export function collectResources(bytes: Uint8Array): string[] {
  const seen = new Map<string, string>();
  // The resource list is a bit stream and its strings can start at any bit, so every one of
  // the eight alignments is scanned (bits are consumed from the low end of each byte).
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

function scan(bytes: Uint8Array, seen: Map<string, string>) {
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
