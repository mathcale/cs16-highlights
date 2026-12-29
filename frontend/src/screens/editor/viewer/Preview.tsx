import { memo, useCallback, useEffect, useRef, useState } from 'react';

import Box from '@mui/material/Box';

import { previewEngine } from '../../../preview/engine';
import { debugLog } from '../../../preview/log';
import { seekPending, seekPreview } from '../../../preview/seeker';
import { PreviewError } from '../../../preview/support';

import { getState, setCursor, useStore } from '../../../store';
import { ownsKeys } from '../shortcuts';
import { publish, setLoop, togglePlay } from './playback';
import { PreviewError as ErrorCover, PreviewLoading, PreviewSeeking } from './PreviewOverlays';

type Phase =
  | { name: 'loading'; message: string }
  | { name: 'ready' }
  | { name: 'error'; message: string; kind: PreviewError['kind'] };

const POLL_MS = 100;
const RESIZE_DEBOUNCE_MS = 150;
const KEY_SEEK_SECONDS = 5;

/** The engine's picture. It stays mounted for as long as the editor shows a match. */
export const Preview = memo(function Preview({ duration }: { duration: number }) {
  const path = useStore((s) => s.selectedPath);
  const seek = useStore((s) => s.seek);
  const volume = useStore((s) => s.volume);

  const [phase, setPhase] = useState<Phase>({ name: 'loading', message: 'Starting' });
  const [attempt, setAttempt] = useState(0);

  const hostRef = useRef<HTMLDivElement>(null);
  const pendingSeek = useRef<number | null>(getState().cursor > 0 ? getState().cursor : null);
  const handledSeek = useRef(seek.n);
  const engineLength = useRef(0);

  useEffect(() => previewEngine.setVolume(volume), [volume]);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) {
      return;
    }

    const canvas = previewEngine.canvas;
    host.prepend(canvas);

    return () => {
      previewEngine.pause();
      canvas.remove();
      publish({ ready: false, playing: false, loop: false });
    };
  }, []);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) {
      return;
    }

    let timer: ReturnType<typeof setTimeout> | undefined;
    const apply = () => {
      const r = host.getBoundingClientRect();
      previewEngine.resize(r.width, r.height);
    };

    const ro = new ResizeObserver(() => {
      clearTimeout(timer);
      timer = setTimeout(apply, RESIZE_DEBOUNCE_MS);
    });

    ro.observe(host);

    return () => {
      clearTimeout(timer);
      ro.disconnect();
    };
  }, [phase.name]);

  useEffect(() => {
    if (!path) {
      return;
    }

    if (previewEngine.path === path && previewEngine.state()?.playing) {
      setPhase({ name: 'ready' });

      return;
    }

    let alive = true;
    setPhase({ name: 'loading', message: 'Starting' });
    publish({ playing: false });
    previewEngine
      .load({
        path,
        onProgress: (message) => alive && setPhase({ name: 'loading', message }),
      })
      .then(() => {
        if (!alive) {
          return;
        }

        setPhase({ name: 'ready' });
        const target = pendingSeek.current;
        pendingSeek.current = null;

        if (target !== null) {
          seekPreview(target);
        }
      })
      .catch((err: unknown) => {
        if (!alive || (err instanceof PreviewError && err.message === 'cancelled')) {
          return;
        }

        debugLog('preview load failed', err);
        setPhase({
          name: 'error',
          message: err instanceof Error ? err.message : String(err),
          kind: err instanceof PreviewError ? err.kind : 'engine',
        });
      });

    return () => {
      alive = false;
    };
  }, [path, attempt]);

  useEffect(() => {
    if (seek.n === handledSeek.current) {
      return;
    }

    handledSeek.current = seek.n;
    setLoop(false);

    if (phase.name === 'ready') {
      seekPreview(seek.time);
    } else {
      pendingSeek.current = seek.time;
    }
  }, [seek, phase.name]);

  useEffect(() => {
    publish({ ready: phase.name === 'ready' });

    if (phase.name !== 'ready') {
      return;
    }

    const id = setInterval(() => {
      const s = previewEngine.state();
      if (!s) {
        return;
      }

      engineLength.current = s.length;
      publish({ playing: !s.paused && !s.ended });

      if (!getState().scrubbing && !s.paused && !seekPending()) {
        setCursor(s.time);
      }
    }, POLL_MS);

    return () => clearInterval(id);
  }, [phase.name]);

  const commit = useCallback((t: number) => {
    seekPreview(t);
    setCursor(t);
  }, []);

  const ready = phase.name === 'ready';

  useEffect(() => {
    if (!ready) {
      return;
    }

    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || getState().render.starting) {
        return;
      }

      const target = e.target;
      if (ownsKeys(target)) {
        return;
      }

      if (e.key === ' ') {
        // A focused button already turns Space into a click.
        if (target instanceof HTMLButtonElement) {
          return;
        }

        e.preventDefault();
        togglePlay();
      } else if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
        e.preventDefault();
        const dir = e.key === 'ArrowLeft' ? -1 : 1;
        const s = previewEngine.state();
        const base = s && !s.paused ? s.time : getState().cursor;
        const length = engineLength.current > 0 ? engineLength.current : duration;
        setLoop(false);
        commit(Math.min(Math.max(0, base + dir * KEY_SEEK_SECONDS), length));
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, [ready, commit, duration]);

  return (
    <Box
      ref={hostRef}
      data-testid="preview-host"
      onClick={(e: React.MouseEvent) => {
        if (ready && e.target instanceof HTMLCanvasElement) {
          togglePlay();
        }
      }}
      sx={{
        position: 'relative',
        width: '100%',
        height: '100%',
        overflow: 'hidden',
        bgcolor: 'common.black',
        '& .preview-canvas': {
          position: 'absolute',
          inset: 0,
          display: 'block',
          width: '100%',
          height: '100%',
        },
      }}
    >
      {phase.name === 'loading' && <PreviewLoading message={phase.message} />}
      {ready && <PreviewSeeking />}

      {phase.name === 'error' && (
        <ErrorCover
          message={phase.message}
          kind={phase.kind}
          onRetry={() => setAttempt((a) => a + 1)}
        />
      )}
    </Box>
  );
});
