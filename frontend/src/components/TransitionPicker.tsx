import { useEffect, useId, useMemo, useRef, useState, useSyncExternalStore } from 'react';

import {
  CaptureError,
  cacheVersion,
  cachedEdges,
  captureEdges,
  captureKey,
  subscribeCache,
  type CaptureProgress,
  type CaptureRun,
  type EdgeFrames,
} from '../preview/capture';
import {
  FPS,
  FRAME_H,
  FRAME_W,
  blendFrame,
  cycleProgress,
  planLoop,
  posterProgress,
  type Step,
} from '../preview/transitions';

import { TRANSITIONS, TRANSITION_MAX, TRANSITION_MIN, setTransition, useStore } from '../store';
import type { Clip } from '../store';

import './transition-picker.css';

const THUMB_W = 160;
const THUMB_H = 90;

type Frames = { a: Uint8ClampedArray; b: Uint8ClampedArray; w: number; h: number };

type Status =
  | { name: 'idle' }
  | { name: 'capturing'; progress: CaptureProgress }
  | { name: 'error'; message: string };

const reducedMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

function drawPlaceholder(letter: string, fill: string, w: number, h: number): Uint8ClampedArray {
  const canvas = document.createElement('canvas');
  canvas.width = w;
  canvas.height = h;
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!;

  ctx.fillStyle = fill;
  ctx.fillRect(0, 0, w, h);
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.35)';
  ctx.lineWidth = Math.max(1, w / 80);
  ctx.strokeRect(w * 0.08, h * 0.12, w * 0.84, h * 0.76);
  ctx.fillStyle = 'rgba(255, 255, 255, 0.85)';
  ctx.font = `600 ${Math.round(h * 0.55)}px system-ui, sans-serif`;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(letter, w / 2, h / 2 + h * 0.03);

  return ctx.getImageData(0, 0, w, h).data;
}

let placeholder: Frames | null = null;

function placeholderFrames(): Frames {
  placeholder ??= {
    a: drawPlaceholder('A', '#38506a', THUMB_W, THUMB_H),
    b: drawPlaceholder('B', '#8a6430', THUMB_W, THUMB_H),
    w: THUMB_W,
    h: THUMB_H,
  };

  return placeholder;
}

function nearest(frames: EdgeFrames['a'], at: number) {
  let best = frames[0];

  for (const frame of frames) {
    if (Math.abs(frame.at - at) < Math.abs(best.at - at)) {
      best = frame;
    }
  }

  return best;
}

function shrink(data: Uint8ClampedArray): Uint8ClampedArray {
  const full = document.createElement('canvas');
  full.width = FRAME_W;
  full.height = FRAME_H;
  full
    .getContext('2d')!
    .putImageData(new ImageData(data as Uint8ClampedArray<ArrayBuffer>, FRAME_W, FRAME_H), 0, 0);

  const small = document.createElement('canvas');
  small.width = THUMB_W;
  small.height = THUMB_H;
  const ctx = small.getContext('2d', { willReadFrequently: true })!;
  ctx.drawImage(full, 0, 0, THUMB_W, THUMB_H);

  return ctx.getImageData(0, 0, THUMB_W, THUMB_H).data;
}

function thumbFrames(edges: EdgeFrames | null): Frames {
  if (!edges) {
    return placeholderFrames();
  }

  return {
    a: shrink(nearest(edges.a, 0).data),
    b: shrink(nearest(edges.b, 0).data),
    w: THUMB_W,
    h: THUMB_H,
  };
}

function Thumb({ kind, frames, animate }: { kind: string; frames: Frames; animate: boolean }) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const ctx = ref.current?.getContext('2d');
    if (!ctx) {
      return;
    }

    const image = ctx.createImageData(frames.w, frames.h);
    const size = { w: frames.w, h: frames.h };
    const draw = (progress: number) => {
      blendFrame(kind, frames.a, frames.b, image.data, size, progress);
      ctx.putImageData(image, 0, 0);
    };

    if (!animate || reducedMotion()) {
      draw(posterProgress(kind));

      return;
    }

    const start = performance.now();
    let raf = requestAnimationFrame(function tick(now) {
      draw(cycleProgress(kind, Math.max(0, now - start)));
      raf = requestAnimationFrame(tick);
    });

    return () => cancelAnimationFrame(raf);
  }, [kind, frames, animate]);

  return <canvas ref={ref} className="tp-thumb" width={frames.w} height={frames.h} />;
}

function Gallery({ clip, frames }: { clip: Clip; frames: Frames }) {
  const [hovered, setHovered] = useState<string | null>(null);
  const [focused, setFocused] = useState<string | null>(null);
  const refs = useRef<Record<string, HTMLButtonElement | null>>({});
  const active = hovered ?? focused;

  const choose = (id: string, focus: boolean) => {
    setTransition(clip.id, { name: id });

    if (focus) {
      refs.current[id]?.focus();
    }
  };

  const onKeyDown = (e: React.KeyboardEvent, index: number) => {
    const last = TRANSITIONS.length - 1;
    const step: Record<string, number> = {
      ArrowRight: 1,
      ArrowDown: 1,
      ArrowLeft: -1,
      ArrowUp: -1,
    };
    let to: number | null = null;

    if (e.key in step) {
      to = (index + step[e.key] + TRANSITIONS.length) % TRANSITIONS.length;
    } else if (e.key === 'Home') {
      to = 0;
    } else if (e.key === 'End') {
      to = last;
    }

    if (to !== null) {
      e.preventDefault();
      choose(TRANSITIONS[to].id, true);
    }
  };

  return (
    <div className="tp-gallery" role="radiogroup" aria-label="Transition">
      {TRANSITIONS.map((t, i) => {
        const selected = clip.transition === t.id;

        return (
          <button
            key={t.id}
            ref={(el) => {
              refs.current[t.id] = el;
            }}
            type="button"
            role="radio"
            aria-checked={selected}
            tabIndex={selected ? 0 : -1}
            className="tp-option"
            onClick={() => choose(t.id, false)}
            onKeyDown={(e) => onKeyDown(e, i)}
            onPointerEnter={() => setHovered(t.id)}
            onPointerLeave={() => setHovered(null)}
            onFocus={() => setFocused(t.id)}
            onBlur={() => setFocused((f) => (f === t.id ? null : f))}
          >
            <Thumb kind={t.id} frames={frames} animate={active === t.id} />
            <span className="tp-label">{t.label}</span>
          </button>
        );
      })}
    </div>
  );
}

function Duration({ clip }: { clip: Clip }) {
  const id = useId();
  const value = Math.min(TRANSITION_MAX, Math.max(TRANSITION_MIN, clip.transitionDuration));

  return (
    <div className="tp-duration">
      <label htmlFor={id}>Duration</label>

      <input
        id={id}
        type="range"
        min={TRANSITION_MIN}
        max={TRANSITION_MAX}
        step={0.1}
        value={value}
        aria-valuetext={`${value.toFixed(1)} seconds`}
        onChange={(e) =>
          setTransition(clip.id, { duration: Math.round(Number(e.currentTarget.value) * 10) / 10 })
        }
      />

      <output htmlFor={id}>{value.toFixed(1)} s</output>
    </div>
  );
}

function posterStep(steps: Step[]): Step | undefined {
  const run = steps.filter((s) => s.part === 'x');

  if (run.length > 0) {
    return run[Math.floor(run.length / 2)];
  }

  return steps.filter((s) => s.part === 'a').pop() ?? steps[0];
}

function ClipLoop(props: {
  edges: EdgeFrames;
  kind: string;
  duration: number;
  autoplay: boolean;
  onRecapture: () => void;
}) {
  const { edges, kind, duration } = props;
  const [playing, setPlaying] = useState(props.autoplay && !reducedMotion());
  const ref = useRef<HTMLCanvasElement>(null);
  const loop = useMemo(
    () => planLoop({ kind, duration, spanA: edges.spanA, spanB: edges.spanB }),
    [kind, duration, edges],
  );

  useEffect(() => {
    const ctx = ref.current?.getContext('2d');
    if (!ctx || loop.steps.length === 0) {
      return;
    }

    const image = ctx.createImageData(FRAME_W, FRAME_H);
    const size = { w: FRAME_W, h: FRAME_H };
    const draw = (step: Step) => {
      if (step.part === 'a') {
        image.data.set(nearest(edges.a, step.a).data);
      } else if (step.part === 'b') {
        image.data.set(nearest(edges.b, step.b).data);
      } else {
        blendFrame(
          kind,
          nearest(edges.a, step.a).data,
          nearest(edges.b, step.b).data,
          image.data,
          size,
          step.progress,
        );
      }

      ctx.putImageData(image, 0, 0);
    };

    if (!playing) {
      const still = posterStep(loop.steps);

      if (still) {
        draw(still);
      }

      return;
    }

    const start = performance.now();
    let raf = requestAnimationFrame(function tick(now) {
      const index = Math.floor((Math.max(0, now - start) / 1000) * FPS) % loop.steps.length;
      draw(loop.steps[index]);
      raf = requestAnimationFrame(tick);
    });

    return () => cancelAnimationFrame(raf);
  }, [edges, kind, loop, playing]);

  return (
    <div className="tp-loop">
      <canvas
        ref={ref}
        className="tp-stage"
        width={FRAME_W}
        height={FRAME_H}
        role="img"
        aria-label="Preview of the cut between your clips"
      />

      <div className="tp-row">
        <button type="button" className="btn" onClick={() => setPlaying((p) => !p)}>
          {playing ? 'Stop' : 'Play'}
        </button>

        <button type="button" className="btn" onClick={props.onRecapture}>
          Recapture
        </button>
      </div>
    </div>
  );
}

export function TransitionPicker({ clip, next }: { clip: Clip; next: Clip }) {
  const path = useStore((s) => s.selectedPath) ?? '';
  const key = captureKey(path, clip, next, TRANSITION_MAX);

  useSyncExternalStore(subscribeCache, cacheVersion);
  const edges = cachedEdges(key);

  const [status, setStatus] = useState<Status>({ name: 'idle' });
  const [autoplay, setAutoplay] = useState(false);
  const runRef = useRef<CaptureRun | null>(null);
  const frames = useMemo(() => thumbFrames(edges), [edges]);

  useEffect(() => {
    return () => {
      runRef.current?.cancel();
      runRef.current = null;
      setStatus({ name: 'idle' });
    };
  }, [key]);

  const start = () => {
    if (!path) {
      setStatus({ name: 'error', message: 'Open a demo to preview its clips.' });

      return;
    }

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
          setAutoplay(true);
          setStatus({ name: 'idle' });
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

  const capturing = status.name === 'capturing';
  const fraction = capturing ? status.progress.fraction : 0;

  return (
    <div className="tp">
      <Gallery clip={clip} frames={frames} />

      {clip.transition !== 'none' && <Duration clip={clip} />}

      <div className="tp-preview">
        {edges && !capturing && (
          <ClipLoop
            edges={edges}
            kind={clip.transition}
            duration={clip.transitionDuration}
            autoplay={autoplay}
            onRecapture={start}
          />
        )}

        {!edges && !capturing && (
          <button type="button" className="btn" onClick={start}>
            Preview with my clips
          </button>
        )}

        {capturing && (
          <div className="tp-capture" role="status">
            <div className="tp-row">
              <span>Capturing {status.progress.step} of 2</span>

              <button type="button" className="btn" onClick={() => runRef.current?.cancel()}>
                Cancel
              </button>
            </div>

            <div
              className="tp-bar"
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={Math.round(fraction * 100)}
            >
              <div style={{ width: `${fraction * 100}%` }} />
            </div>

            <p className="tp-hint">The demo plays silently while its frames are recorded.</p>
          </div>
        )}

        {status.name === 'error' && (
          <p className="tp-error" role="alert">
            {status.message}
          </p>
        )}
      </div>
    </div>
  );
}
