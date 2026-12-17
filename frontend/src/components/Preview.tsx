import { useCallback, useEffect, useRef, useState } from 'react';

import { previewEngine, type PlayState } from '../preview/engine';
import { debugLog } from '../preview/log';
import { seekPending, seekPreview } from '../preview/seeker';
import { PreviewError } from '../preview/support';

import { Icon } from './Icon';

import { clock, clockFine } from '../format';
import { getState, setCursor, setVolume, useStore } from '../store';

type Phase =
  | { name: 'loading'; message: string }
  | { name: 'ready' }
  | { name: 'error'; message: string; kind: PreviewError['kind'] };

const POLL_MS = 100;
const RESIZE_DEBOUNCE_MS = 150;
const KEY_SEEK_SECONDS = 5;

function fill(ratio: number): React.CSSProperties {
  return {
    '--fill': `${Math.round(Math.min(1, Math.max(0, ratio)) * 100)}%`,
  } as React.CSSProperties;
}

export function Preview({ duration }: { duration: number }) {
  const path = useStore((s) => s.selectedPath);
  const seek = useStore((s) => s.seek);
  const cursor = useStore((s) => s.cursor);
  const seeking = useStore((s) => s.seeking);
  const seekProgress = useStore((s) => s.seekProgress);
  const scrubbing = useStore((s) => s.scrubbing);
  const volume = useStore((s) => s.volume);

  const [phase, setPhase] = useState<Phase>({ name: 'loading', message: 'Starting' });
  const [play, setPlay] = useState<PlayState | null>(null);
  const [scrub, setScrub] = useState<number | null>(null);
  const [attempt, setAttempt] = useState(0);

  const hostRef = useRef<HTMLDivElement>(null);
  const pendingSeek = useRef<number | null>(getState().cursor > 0 ? getState().cursor : null);
  const handledSeek = useRef(seek.n);
  const dragging = useRef(false);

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
    setPlay(null);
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

    if (phase.name === 'ready') {
      seekPreview(seek.time);
    } else {
      pendingSeek.current = seek.time;
    }
  }, [seek, phase.name]);

  useEffect(() => {
    if (phase.name !== 'ready') {
      return;
    }

    const id = setInterval(() => {
      const s = previewEngine.state();
      if (!s) {
        return;
      }

      setPlay(s);

      if (!dragging.current && !getState().scrubbing && !s.paused && !seekPending()) {
        setCursor(s.time);
      }
    }, POLL_MS);

    return () => clearInterval(id);
  }, [phase.name]);

  const length = play && play.length > 0 ? play.length : duration;
  const shown =
    scrub ?? (play && play.paused === false && !seeking && !scrubbing ? play.time : cursor);
  const playing = play !== null && !play.paused && !play.ended;

  const commit = useCallback((t: number) => {
    seekPreview(t);
    setCursor(t);
    setScrub(null);
    dragging.current = false;
  }, []);

  const ready = phase.name === 'ready';

  const toggle = useCallback(() => {
    const s = previewEngine.state();
    if (s && !s.paused && !s.ended) {
      previewEngine.pause();
    } else {
      previewEngine.play();
    }
  }, []);

  useEffect(() => {
    if (!ready) {
      return;
    }

    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || getState().render.starting) {
        return;
      }

      const target = e.target;
      if (
        target instanceof HTMLTextAreaElement ||
        target instanceof HTMLSelectElement ||
        (target instanceof HTMLInputElement && !target.hasAttribute('data-transport')) ||
        (target instanceof HTMLElement && target.isContentEditable)
      ) {
        return;
      }

      if (e.key === ' ') {
        // A focused button already turns Space into a click.
        if (target instanceof HTMLButtonElement) {
          return;
        }

        e.preventDefault();
        toggle();
      } else if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
        e.preventDefault();
        const dir = e.key === 'ArrowLeft' ? -1 : 1;
        const s = previewEngine.state();
        const base = s && !s.paused ? s.time : getState().cursor;
        commit(Math.min(Math.max(0, base + dir * KEY_SEEK_SECONDS), length));
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, [ready, toggle, commit, length]);

  return (
    <section className="viewer" aria-label="Preview">
      <div className="viewer-stage">
        <div
          className="preview"
          ref={hostRef}
          onClick={(e) => {
            if (ready && e.target instanceof HTMLCanvasElement) {
              toggle();
            }
          }}
        >
          {phase.name === 'loading' && (
            <div className="preview-body" role="status">
              <p className="preview-title">Loading preview</p>
              <p className="preview-sub">{phase.message}</p>
            </div>
          )}

          {ready && seeking && (
            <div className="preview-seeking" role="status">
              {seekProgress > 0 && seekProgress < 1
                ? `Seeking ${Math.round(seekProgress * 100)}%`
                : 'Seeking...'}
            </div>
          )}

          {phase.name === 'error' && (
            <div className="preview-body" role="alert">
              <p className="preview-title">The preview could not start</p>
              <p className="preview-sub preview-error">{phase.message}</p>

              <button
                type="button"
                className="btn"
                onClick={() =>
                  phase.kind === 'engine' ? location.reload() : setAttempt((a) => a + 1)
                }
              >
                {phase.kind === 'engine' ? 'Reload app' : 'Try again'}
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="transport">
        <button
          type="button"
          className="btn btn-icon btn-play"
          aria-label={playing ? 'Pause' : 'Play'}
          data-tip={playing ? 'Pause (Space)' : 'Play (Space)'}
          disabled={!ready}
          onClick={toggle}
        >
          <Icon name={playing ? 'pause' : 'play'} />
        </button>

        <p className="readout" aria-live="off">
          <span>{clockFine(shown)}</span> / {clock(length)}
        </p>

        <input
          type="range"
          className="range seek"
          data-transport=""
          aria-label="Seek"
          disabled={!ready}
          style={fill(Math.min(shown, length) / Math.max(length, 0.1))}
          min={0}
          max={Math.max(length, 0.1)}
          step={0.1}
          value={Math.min(shown, length)}
          aria-valuetext={clock(shown)}
          onPointerDown={() => (dragging.current = true)}
          onPointerUp={(e) => commit(Number(e.currentTarget.value))}
          onChange={(e) => {
            const t = Number(e.currentTarget.value);

            if (dragging.current) {
              setScrub(t);
            } else {
              commit(t);
            }
          }}
        />

        <label className="volume" data-tip={`Volume ${Math.round(volume * 100)}%`}>
          <Icon name="volume" />

          <input
            type="range"
            className="range"
            aria-label="Volume"
            style={fill(volume)}
            min={0}
            max={1}
            step={0.01}
            value={volume}
            aria-valuetext={`${Math.round(volume * 100)}%`}
            onChange={(e) => setVolume(Number(e.currentTarget.value))}
          />

          <span className="volume-value">{Math.round(volume * 100)}%</span>
        </label>
      </div>
    </section>
  );
}
