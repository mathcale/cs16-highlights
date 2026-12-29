import { useSyncExternalStore } from 'react';

import { cacheVersion, cachedEdges, captureKey, subscribeCache } from '../../../preview/capture';

import { TRANSITION_MAX, useStore } from '../../../store';
import type { Clip } from '../../../store';

/** The captured frames of a cut, if they are the ones in the cache. */
export function useEdges(clip: Clip, next: Clip) {
  const path = useStore((s) => s.selectedPath) ?? '';
  const key = captureKey(path, clip, next, TRANSITION_MAX);

  useSyncExternalStore(subscribeCache, cacheVersion);

  return { path, key, edges: cachedEdges(key) };
}
