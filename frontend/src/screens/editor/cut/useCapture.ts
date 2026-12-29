import { useEffect, useRef, useState } from 'react';

import {
  CaptureError,
  cachedEdges,
  captureEdges,
  type CaptureProgress,
  type CaptureRun,
} from '../../../preview/capture';

import { setLoop } from '../viewer/playback';

import { TRANSITION_MAX } from '../../../store';
import type { Clip } from '../../../store';

type Status =
  | { name: 'idle' }
  | { name: 'capturing'; progress: CaptureProgress }
  | { name: 'error'; message: string };

/** Records a cut's two clips from the engine; leaving the cut cancels it and hides the loop. */
export function useCapture(path: string, key: string, clip: Clip, next: Clip) {
  const [status, setStatus] = useState<Status>({ name: 'idle' });
  const runRef = useRef<CaptureRun | null>(null);

  useEffect(() => {
    return () => {
      runRef.current?.cancel();
      runRef.current = null;
      setStatus({ name: 'idle' });
      setLoop(false);
    };
  }, [key]);

  const start = () => {
    setLoop(false);

    const run = captureEdges({
      path,
      maxOverlap: TRANSITION_MAX,
      clip,
      next,
      onProgress: (progress) => {
        if (runRef.current === run) {
          setStatus({ name: 'capturing', progress });
        }
      },
    });

    runRef.current = run;
    setStatus({ name: 'capturing', progress: { step: 1, fraction: 0 } });

    run.promise
      .then(() => {
        if (runRef.current === run) {
          setStatus({ name: 'idle' });
          setLoop(true);
        }
      })
      .catch((err: unknown) => {
        if (runRef.current !== run) {
          return;
        }

        const quiet =
          err instanceof CaptureError &&
          (err.kind === 'cancelled' || (err.kind === 'preempted' && cachedEdges(key) !== null));
        setStatus(
          quiet
            ? { name: 'idle' }
            : { name: 'error', message: err instanceof Error ? err.message : String(err) },
        );
      });
  };

  return { status, start, cancel: () => runRef.current?.cancel() };
}
