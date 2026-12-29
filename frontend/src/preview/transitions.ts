// Software versions of the ffmpeg xfade transitions the render uses (vf_xfade.c), so a preview
// looks like the exported video. Everything here works on RGBA byte buffers and is pure.
//
// ffmpeg's progress goes from 1 (only the outgoing clip A) to 0 (only the incoming clip B).
// Float32 arithmetic is mimicked with Math.fround where a rounding difference would show.

export const FRAME_W = 960;
export const FRAME_H = 540;
export const FPS = 20;
export const LEAD_SECONDS = 1;

const f = Math.fround;

export type Step = {
  part: 'a' | 'x' | 'b';
  // Seconds relative to the end of clip A (zero or less).
  a: number;
  // Seconds relative to the start of clip B (zero or more).
  b: number;
  progress: number;
};

export type LoopInput = {
  kind: string;
  duration: number;
  // Seconds of each clip that exist in the capture, counted from the cut.
  spanA: number;
  spanB: number;
  lead?: number;
  fps?: number;
};

export type Loop = { steps: Step[]; overlap: number };

const smoothstep = (edge0: number, edge1: number, x: number): number => {
  const t = Math.min(1, Math.max(0, f(f(x - edge0) / f(edge1 - edge0))));

  return f(f(t * t) * f(3 - f(2 * t)));
};

const mix = (a: number, b: number, m: number): number => f(f(a * m) + f(b * f(1 - m)));

const noiseTables = new Map<string, Float32Array>();

function frand(x: number, y: number): number {
  const r = f(f(Math.sin(f(f(x * f(12.9898)) + f(y * f(78.233))))) * f(43758.545));

  return f(r - Math.floor(r));
}

function noise(w: number, h: number): Float32Array {
  const key = `${w}x${h}`;
  let table = noiseTables.get(key);

  if (!table) {
    table = new Float32Array(w * h);

    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        table[y * w + x] = frand(x, y);
      }
    }

    noiseTables.set(key, table);
  }

  return table;
}

function copy(src: Uint8ClampedArray, out: Uint8ClampedArray) {
  out.set(src.length === out.length ? src : src.subarray(0, out.length));
}

function pick(out: Uint8ClampedArray, o: number, src: Uint8ClampedArray, s: number) {
  out[o] = src[s];
  out[o + 1] = src[s + 1];
  out[o + 2] = src[s + 2];
  out[o + 3] = 255;
}

function fade(a: Uint8ClampedArray, b: Uint8ClampedArray, out: Uint8ClampedArray, p: number) {
  for (let i = 0; i < out.length; i += 4) {
    out[i] = Math.floor(mix(a[i], b[i], p));
    out[i + 1] = Math.floor(mix(a[i + 1], b[i + 1], p));
    out[i + 2] = Math.floor(mix(a[i + 2], b[i + 2], p));
    out[i + 3] = 255;
  }
}

function wipeleft(
  a: Uint8ClampedArray,
  b: Uint8ClampedArray,
  out: Uint8ClampedArray,
  size: { w: number; h: number },
  p: number,
) {
  const { w, h } = size;
  const z = Math.trunc(f(w * p));

  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const i = (y * w + x) * 4;
      pick(out, i, x > z ? b : a, i);
    }
  }
}

function slideleft(
  a: Uint8ClampedArray,
  b: Uint8ClampedArray,
  out: Uint8ClampedArray,
  size: { w: number; h: number },
  p: number,
) {
  const { w, h } = size;
  const z = Math.trunc(f(-p * w));

  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const zx = z + x;
      const rem = zx % w;
      const zz = rem + (rem < 0 ? w : 0);
      pick(out, (y * w + x) * 4, zx >= 0 && zx < w ? b : a, (y * w + zz) * 4);
    }
  }
}

function zoomin(
  a: Uint8ClampedArray,
  b: Uint8ClampedArray,
  out: Uint8ClampedArray,
  size: { w: number; h: number },
  p: number,
) {
  const { w, h } = size;
  const zf = smoothstep(0.5, 1, p);
  const s = smoothstep(0, 0.5, p);

  for (let y = 0; y < h; y++) {
    const v = f(0.5 + f(f(f(y / h) - 0.5) * zf));
    const iv = Math.ceil(f(v * (h - 1)));

    for (let x = 0; x < w; x++) {
      const u = f(0.5 + f(f(f(x / w) - 0.5) * zf));
      const iu = Math.ceil(f(u * (w - 1)));
      const from = (iv * w + iu) * 4;
      const i = (y * w + x) * 4;

      out[i] = Math.floor(mix(a[from], b[i], s));
      out[i + 1] = Math.floor(mix(a[from + 1], b[i + 1], s));
      out[i + 2] = Math.floor(mix(a[from + 2], b[i + 2], s));
      out[i + 3] = 255;
    }
  }
}

function dissolve(
  a: Uint8ClampedArray,
  b: Uint8ClampedArray,
  out: Uint8ClampedArray,
  size: { w: number; h: number },
  p: number,
) {
  const { w, h } = size;
  const table = noise(w, h);
  const shift = f(f(p * 2) - 1.5);

  for (let n = 0; n < w * h; n++) {
    const smooth = f(f(table[n] * 2) + shift);
    pick(out, n * 4, smooth >= 0.5 ? a : b, n * 4);
  }
}

// Writes the frame of a transition at ffmpeg progress p into out. a and b are w*h RGBA frames.
export function blendFrame(
  kind: string,
  a: Uint8ClampedArray,
  b: Uint8ClampedArray,
  out: Uint8ClampedArray,
  size: { w: number; h: number },
  progress: number,
) {
  const p = f(Math.min(1, Math.max(0, progress)));

  if (kind === 'none' || p >= 1) {
    copy(a, out);

    return;
  }

  if (p <= 0) {
    copy(b, out);

    return;
  }

  switch (kind) {
    case 'fade':
      fade(a, b, out, p);
      break;
    case 'wipeleft':
      wipeleft(a, b, out, size, p);
      break;
    case 'slideleft':
      slideleft(a, b, out, size, p);
      break;
    case 'zoomin':
      zoomin(a, b, out, size, p);
      break;
    case 'dissolve':
      dissolve(a, b, out, size, p);
      break;
    default:
      fade(a, b, out, p);
  }
}

// The progress at which a still of the transition says the most about it.
export function posterProgress(kind: string): number {
  return kind === 'zoomin' ? 0.75 : 0.5;
}

// One cycle of the gallery animation: hold A, run the transition, hold B. Returns the ffmpeg
// progress for a time in milliseconds.
const HOLD_A_MS = 400;
const RUN_MS = 900;
const HOLD_B_MS = 500;
export const CYCLE_MS = HOLD_A_MS + RUN_MS + HOLD_B_MS;

export function cycleProgress(kind: string, ms: number): number {
  const t = ms % CYCLE_MS;

  if (kind === 'none') {
    return t < CYCLE_MS / 2 ? 1 : 0;
  }

  if (t < HOLD_A_MS) {
    return 1;
  }

  if (t >= HOLD_A_MS + RUN_MS) {
    return 0;
  }

  return 1 - (t - HOLD_A_MS) / RUN_MS;
}

// The frames of the composed result at a fixed rate: a lead-in from A, the overlap (the last
// `overlap` seconds of A under the first `overlap` seconds of B, as xfade does it) and a
// lead-out into B. The overlap cannot be longer than what was captured of either clip.
export function planLoop(input: LoopInput): Loop {
  const fps = input.fps ?? FPS;
  const lead = input.lead ?? LEAD_SECONDS;
  const overlap =
    input.kind === 'none' ? 0 : Math.max(0, Math.min(input.duration, input.spanA, input.spanB));
  const leadA = Math.max(0, Math.min(lead, input.spanA - overlap));
  const leadB = Math.max(0, Math.min(lead, input.spanB - overlap));
  const steps: Step[] = [];

  for (let i = 0, n = Math.round(leadA * fps); i < n; i++) {
    steps.push({ part: 'a', a: -(overlap + leadA) + i / fps, b: 0, progress: 1 });
  }

  const run = overlap > 0 ? Math.max(1, Math.round(overlap * fps)) : 0;

  for (let i = 0; i < run; i++) {
    steps.push({ part: 'x', a: -overlap + i / fps, b: i / fps, progress: 1 - i / run });
  }

  for (let i = 0, n = Math.round(leadB * fps); i < n; i++) {
    steps.push({ part: 'b', a: 0, b: overlap + i / fps, progress: 0 });
  }

  return { steps, overlap };
}
