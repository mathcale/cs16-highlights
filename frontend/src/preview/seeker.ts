import { setSeeking } from "../store";
import { previewEngine } from "./engine";

const PAINT_FALLBACK_MS = 120;

let target: number | null = null;
let running = false;

// demo_seek re-simulates the demo on the main thread for seconds, so nothing repaints and no
// click is handled while it runs. Requests are therefore coalesced: only the latest target is
// kept, a seek is never started while another one is running, and each one is deferred by a
// frame so the "Seeking" overlay is on screen before the thread blocks.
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
    await paint();
    while (target !== null) {
      const t = target;
      target = null;
      await previewEngine.seek(t);
      // Clicks that queued up behind the seek are handled here and replace the target.
      await paint();
    }
  } finally {
    running = false;
    setSeeking(false);
  }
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
