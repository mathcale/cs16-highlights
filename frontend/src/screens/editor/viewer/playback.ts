import { useSyncExternalStore } from 'react';

import { previewEngine } from '../../../preview/engine';

// What the transport, far from the engine host, needs to know. Published only when it changes,
// so polling the engine renders nothing.
type Playback = { ready: boolean; playing: boolean; loop: boolean };

let state: Playback = { ready: false, playing: false, loop: false };
const listeners = new Set<() => void>();

export function publish(patch: Partial<Playback>) {
  const changed = Object.entries(patch).some(([k, v]) => state[k as keyof Playback] !== v);

  if (changed) {
    state = { ...state, ...patch };
    listeners.forEach((l) => l());
  }
}

function subscribe(listener: () => void) {
  listeners.add(listener);

  return () => listeners.delete(listener);
}

export function usePlayback<T>(select: (s: Playback) => T): T {
  return useSyncExternalStore(subscribe, () => select(state));
}

/** Shows or hides the transition loop that covers the picture. The game waits underneath. */
export function setLoop(loop: boolean) {
  if (loop) {
    previewEngine.pause();
  }

  publish({ loop });
}

export function togglePlay() {
  // With the loop over the picture, the first press only takes it away.
  if (state.loop) {
    setLoop(false);

    return;
  }

  const s = previewEngine.state();

  if (s && !s.paused && !s.ended) {
    previewEngine.pause();
  } else {
    previewEngine.play();
  }
}
