import { setSeekProgress, setSeeking } from "../store";
import { previewEngine } from "./engine";

const PAINT_FALLBACK_MS = 120;

let target: number | null = null;
let running = false;

// Seeks the preview. The engine seeks in steps, and between steps the window repaints and
// handles input, so a newer request simply replaces the target and the next step heads there.
export function seekPreview(seconds: number) {
  target = seconds;
  setSeeking(true);
  if (!running) void pump();
}

export function seekPending(): boolean {
  return running || target !== null;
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
    if (target !== null) void pump();
    else setSeeking(false);
  }
}

// How far a seek has come, 0 to 1. A backward seek replays from the start, so it is measured
// from 0.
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
