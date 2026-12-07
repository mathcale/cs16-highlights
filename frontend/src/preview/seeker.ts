import { previewEngine } from './engine';

import { setSeekProgress, setSeeking } from '../store';

const PAINT_FALLBACK_MS = 120;

let target: number | null = null;
let running = false;
let lease: (() => void) | null = null;
let settled: Array<() => void> = [];

export function seekPreview(seconds: number) {
  // A seek the user asks for wins over a capture that is using the engine.
  lease?.();
  request(seconds);
}

// Seeks for the holder of the lease; it does not preempt itself.
export function seekAsHolder(seconds: number): Promise<void> {
  request(seconds);

  return seekSettled();
}

export function seekPending(): boolean {
  return running || target !== null || lease !== null;
}

// Marks the engine as in use by a capture: seekPending stays true, so the preview does not move
// the cursor while the demo plays, and a seek from elsewhere calls preempt. Returns null when
// another holder has it.
export function holdSeeker(preempt: () => void): (() => void) | null {
  if (lease) {
    return null;
  }

  lease = preempt;

  return () => {
    if (lease === preempt) {
      lease = null;
    }
  };
}

export function seekSettled(): Promise<void> {
  if (!running && target === null) {
    return Promise.resolve();
  }

  return new Promise((resolve) => settled.push(resolve));
}

function request(seconds: number) {
  target = seconds;
  setSeeking(true);

  if (!running) {
    void pump();
  }
}

async function pump() {
  running = true;

  try {
    // Lets the "Seeking" overlay reach the screen before the first step blocks the thread.
    await paint();

    if (target === null || !previewEngine.beginSeek()) {
      target = null;

      return;
    }

    let goal = target;
    let origin = previewEngine.state()?.time ?? 0;

    try {
      for (;;) {
        if (target !== null && target !== goal) {
          goal = target;
          origin = previewEngine.state()?.time ?? 0;
        }

        const { at, done } = await previewEngine.seekStep(goal);
        setSeekProgress(progress(origin, at, goal));

        if (done && target === goal) {
          target = null;
          break;
        }

        await paint();
      }
    } finally {
      await previewEngine.endSeek();
    }
  } catch {
    target = null;
  } finally {
    running = false;

    // A request that came in while the seek was being wound up starts a new one.
    if (target !== null) {
      void pump();
    } else {
      setSeeking(false);
      const waiting = settled;
      settled = [];
      waiting.forEach((resolve) => resolve());
    }
  }
}

function progress(origin: number, at: number, goal: number): number {
  const from = goal < origin ? 0 : origin;
  const span = goal - from;

  return span <= 0 ? 1 : Math.min(1, Math.max(0, (at - from) / span));
}

function paint(): Promise<void> {
  return new Promise((resolve) => {
    const fallback = setTimeout(resolve, PAINT_FALLBACK_MS);
    requestAnimationFrame(() =>
      setTimeout(() => {
        clearTimeout(fallback);
        resolve();
      }, 0),
    );
  });
}
