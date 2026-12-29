import { previewEngine } from './engine';
import { holdSeeker, seekAsHolder, seekSettled } from './seeker';
import { FPS, FRAME_H, FRAME_W, LEAD_SECONDS } from './transitions';

import { setCursor } from '../store';

export type Frame = {
  // Seconds from the cut: zero or less for the end of clip A, zero or more for the start of B.
  at: number;
  data: Uint8ClampedArray;
};

export type EdgeFrames = {
  key: string;
  a: Frame[];
  b: Frame[];
  spanA: number;
  spanB: number;
};

export type Range = { start: number; end: number };

export type CaptureProgress = { step: 1 | 2; fraction: number };

export type CaptureErrorKind = 'not-ready' | 'cancelled' | 'preempted' | 'engine';

export class CaptureError extends Error {
  constructor(
    message: string,
    readonly kind: CaptureErrorKind,
  ) {
    super(message);
  }
}

export type CaptureRequest = {
  path: string;
  maxOverlap: number;
  clip: Range;
  next: Range;
  onProgress: (progress: CaptureProgress) => void;
};

export type CaptureRun = { promise: Promise<EdgeFrames>; cancel: () => void };

const FRAME_GAP = 1 / FPS;
const STALL_MS = 2500;
const FRAME_WAIT_MS = 60;
const SLACK_S = 0.004;
const SEEK_ATTEMPTS = 3;
const SEEK_BEHIND_S = 1;
const SEEK_AHEAD_S = 2;
const SEEK_EXACT_S = 0.5;

// Two clips of 2.5 s at 960x540 and 20 fps are about 207 MB of pixels, and only one pair is kept.
export function captureKey(path: string, clip: Range, next: Range, maxOverlap: number): string {
  const { from } = windowA(clip, maxOverlap);
  const { to } = windowB(next, maxOverlap);

  return `${path}|${from}|${clip.end}|${next.start}|${to}`;
}

function windowA(clip: Range, maxOverlap: number) {
  return { from: Math.max(clip.start, clip.end - LEAD_SECONDS - maxOverlap), to: clip.end };
}

function windowB(next: Range, maxOverlap: number) {
  return { from: next.start, to: Math.min(next.end, next.start + LEAD_SECONDS + maxOverlap) };
}

let cached: EdgeFrames | null = null;
let version = 0;
const listeners = new Set<() => void>();

export const cacheVersion = () => version;

export function subscribeCache(listener: () => void): () => void {
  listeners.add(listener);

  return () => listeners.delete(listener);
}

export function cachedEdges(key: string): EdgeFrames | null {
  return cached?.key === key ? cached : null;
}

function storeEdges(edges: EdgeFrames) {
  cached = edges;
  version++;
  listeners.forEach((l) => l());
}

let active: CaptureRun | null = null;

// Records the end of one clip and the start of the next from the live preview engine, in real
// time and silently, and puts the user's playhead, pause state and volume back afterwards. Only
// the latest pair is kept.
export function captureEdges(req: CaptureRequest): CaptureRun {
  active?.cancel();

  const abort = { reason: null as CaptureErrorKind | null };
  const run: CaptureRun = {
    promise: Promise.resolve().then(() => record(req, abort)),
    cancel: () => {
      abort.reason ??= 'cancelled';
    },
  };

  active = run;
  void run.promise
    .catch(() => undefined)
    .finally(() => {
      if (active === run) {
        active = null;
      }
    });

  return run;
}

type Abort = { reason: CaptureErrorKind | null };

async function record(req: CaptureRequest, abort: Abort): Promise<EdgeFrames> {
  const state = previewEngine.state();
  if (!state || previewEngine.path !== req.path) {
    throw new CaptureError('The preview is not ready. Wait for the demo to load.', 'not-ready');
  }

  await seekSettled();

  const release = holdSeeker(() => {
    abort.reason ??= 'preempted';
  });

  if (!release) {
    throw new CaptureError('The preview is busy with another capture.', 'engine');
  }

  const session = previewEngine.beginCapture();
  if (!session) {
    release();
    throw new CaptureError('The preview is not ready. Wait for the demo to load.', 'not-ready');
  }

  try {
    const a = windowA(req.clip, req.maxOverlap);
    const b = windowB(req.next, req.maxOverlap);

    const framesA = await recordSpan({ req, abort, step: 1, from: a.from, to: a.to, anchor: a.to });
    const framesB = await recordSpan({
      req,
      abort,
      step: 2,
      from: b.from,
      to: b.to,
      anchor: b.from,
    });

    if (isBlack(framesA) && isBlack(framesB)) {
      throw new CaptureError('The preview picture could not be read.', 'engine');
    }

    const edges: EdgeFrames = {
      key: captureKey(req.path, req.clip, req.next, req.maxOverlap),
      a: framesA,
      b: framesB,
      spanA: a.to - a.from,
      spanB: b.to - b.from,
    };

    storeEdges(edges);

    return edges;
  } finally {
    await restore(session, abort);
    previewEngine.endCapture();
    release();
  }
}

type Span = {
  req: CaptureRequest;
  abort: Abort;
  step: 1 | 2;
  from: number;
  to: number;
  anchor: number;
};

async function recordSpan(span: Span): Promise<Frame[]> {
  const { req, abort, step, from, to, anchor } = span;

  req.onProgress({ step, fraction: 0 });
  check(req, abort);
  await seekNear(req, abort, from, SEEK_AHEAD_S);
  previewEngine.play();

  const frames: Frame[] = [];
  const length = Math.max(0.001, to - from);
  let last = -Infinity;
  let lastTime = -1;
  let lastMove = performance.now();

  for (;;) {
    await nextFrame();
    check(req, abort);

    const s = previewEngine.state();
    if (!s) {
      throw new CaptureError('The preview stopped.', 'engine');
    }

    if (s.paused) {
      previewEngine.play();
    }

    const now = performance.now();
    if (s.time !== lastTime) {
      lastTime = s.time;
      lastMove = now;
    } else if (now - lastMove > STALL_MS) {
      break;
    }

    if (s.time >= from - 0.5 && s.time - last >= FRAME_GAP - SLACK_S) {
      const data = grab();

      if (data) {
        frames.push({ at: s.time - anchor, data });
        last = s.time;
      }
    }

    req.onProgress({ step, fraction: Math.min(1, Math.max(0, (s.time - from) / length)) });

    if (s.time >= to - SLACK_S || s.ended) {
      break;
    }
  }

  if (frames.length === 0) {
    throw new CaptureError('No frames could be captured from the preview.', 'engine');
  }

  return frames;
}

// A seek that times out or is cut short leaves the demo somewhere else, so the position is
// checked and the seek repeated. `ahead` is how far past the target the demo may already have
// played by the time it is checked.
async function seekNear(req: CaptureRequest | null, abort: Abort, target: number, ahead: number) {
  for (let attempt = 0; attempt < SEEK_ATTEMPTS; attempt++) {
    await seekAsHolder(target);

    if (req) {
      check(req, abort);
    }

    const at = previewEngine.state()?.time ?? -1;
    if (at >= target - SEEK_BEHIND_S && at <= target + ahead) {
      return;
    }
  }

  throw new CaptureError('The preview could not seek to the clip.', 'engine');
}

function check(req: CaptureRequest, abort: Abort) {
  if (abort.reason === 'cancelled') {
    throw new CaptureError('Capture cancelled.', 'cancelled');
  }

  if (abort.reason === 'preempted') {
    throw new CaptureError('Capture stopped because the playhead moved.', 'preempted');
  }

  if (previewEngine.path !== req.path || !previewEngine.state()) {
    throw new CaptureError('The demo changed during the capture.', 'engine');
  }
}

// Puts back the pause state and playhead. The seek goes through the normal seeker, which hides
// the HUD and mutes while it steps. If the user moved the playhead themselves, only the pause
// state is restored and the playhead stays where they put it.
async function restore(session: { paused: boolean; time: number }, abort: Abort) {
  try {
    if (abort.reason === 'preempted') {
      await seekSettled();
    } else {
      previewEngine.pause();
      await seekNear(null, abort, session.time, SEEK_EXACT_S);
      setCursor(session.time);
    }

    if (session.paused) {
      previewEngine.pause();
    } else if (abort.reason !== 'preempted') {
      previewEngine.play();
    }
  } catch {
    previewEngine.pause();
  }
}

const scratch = document.createElement('canvas');
scratch.width = FRAME_W;
scratch.height = FRAME_H;
const scratchCtx = scratch.getContext('2d', { willReadFrequently: true });

// The engine canvas follows the panel, so its shape varies; the frame is fitted into 16:9 with
// bars, the way the render letterboxes.
function grab(): Uint8ClampedArray | null {
  const src = previewEngine.canvas;
  if (!scratchCtx || src.width < 2 || src.height < 2) {
    return null;
  }

  const scale = Math.min(FRAME_W / src.width, FRAME_H / src.height);
  const w = src.width * scale;
  const h = src.height * scale;

  scratchCtx.fillStyle = '#000';
  scratchCtx.fillRect(0, 0, FRAME_W, FRAME_H);
  scratchCtx.drawImage(src, (FRAME_W - w) / 2, (FRAME_H - h) / 2, w, h);

  return scratchCtx.getImageData(0, 0, FRAME_W, FRAME_H).data;
}

function isBlack(frames: Frame[]): boolean {
  return frames.every((frame) => {
    for (let i = 0; i < frame.data.length; i += 4 * 211) {
      if (frame.data[i] + frame.data[i + 1] + frame.data[i + 2] > 0) {
        return false;
      }
    }

    return true;
  });
}

function nextFrame(): Promise<void> {
  return new Promise((resolve) => {
    const fallback = setTimeout(resolve, FRAME_WAIT_MS);
    requestAnimationFrame(() => {
      clearTimeout(fallback);
      resolve();
    });
  });
}
