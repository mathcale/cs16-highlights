import { Fragment, useEffect, useRef, useState } from 'react';

import { clock, length } from '../format';
import {
  TRANSITIONS,
  reorderClip,
  requestSeek,
  selectClip,
  totalSeconds,
  useStore,
} from '../store';

export const LABEL_W = 92;
const PAD = 8;
const MAX_PPS = 48;
const MIN_PPS = 3;
const DRAG_PX = 4;
const LABEL_MIN_PX = 72;

type Drag = { id: string; dx: number; target: number };

function transitionName(id: string): string {
  return TRANSITIONS.find((t) => t.id === id)?.label ?? id;
}

export function VideoTrack() {
  const clips = useStore((s) => s.clips);
  const selectedId = useStore((s) => s.selectedClipId);
  const cutSelected = useStore((s) => s.cutSelected);
  const laneRef = useRef<HTMLDivElement>(null);
  const [laneW, setLaneW] = useState(600);
  const [drag, setDrag] = useState<Drag | null>(null);

  useEffect(() => {
    const el = laneRef.current;
    if (!el) {
      return;
    }

    const ro = new ResizeObserver(() => setLaneW(el.clientWidth));
    ro.observe(el);
    setLaneW(el.clientWidth);

    return () => ro.disconnect();
  }, []);

  const lengths = clips.map((c) => c.end - c.start);
  const sum = lengths.reduce((a, b) => a + b, 0);
  const pps = sum > 0 ? Math.min(MAX_PPS, Math.max(MIN_PPS, (laneW - 2 * PAD) / sum)) : MAX_PPS;
  const widths = lengths.map((l) => l * pps);
  const starts = widths.map((_, i) => PAD + widths.slice(0, i).reduce((a, b) => a + b, 0));
  const total = totalSeconds(clips);

  const startDrag = (e: React.PointerEvent<HTMLButtonElement>, index: number) => {
    if (e.button !== 0) {
      return;
    }

    const target = e.currentTarget;
    const id = clips[index].id;
    const x0 = e.clientX;
    let moved = false;
    let to = index;
    target.setPointerCapture(e.pointerId);

    const move = (ev: PointerEvent) => {
      const dx = ev.clientX - x0;
      if (!moved && Math.abs(dx) < DRAG_PX) {
        return;
      }

      moved = true;
      const centre = starts[index] + widths[index] / 2 + dx;
      to = widths.reduce((n, w, i) => (i !== index && starts[i] + w / 2 < centre ? n + 1 : n), 0);

      setDrag({ id, dx, target: to });
    };

    const up = () => {
      target.removeEventListener('pointermove', move);
      target.removeEventListener('pointerup', up);
      target.removeEventListener('pointercancel', up);
      setDrag(null);

      if (moved) {
        reorderClip(id, to);
      } else {
        selectClip(id);
        requestSeek(clips[index].start);
      }
    };

    target.addEventListener('pointermove', move);
    target.addEventListener('pointerup', up);
    target.addEventListener('pointercancel', up);
  };

  const dropAt = drag
    ? (() => {
        const from = clips.findIndex((c) => c.id === drag.id);
        const k = drag.target;

        return k <= from ? starts[k] : starts[k] + widths[k];
      })()
    : null;

  return (
    <div className="vt-row">
      <div className="tl-label vt-label" style={{ width: LABEL_W }}>
        <span>Video</span>
        <span className="vt-total">{clips.length > 0 ? clock(total) : ''}</span>
      </div>

      <div className="vt-lane" ref={laneRef}>
        {clips.length === 0 ? (
          <p className="vt-empty">No clips yet. Add a highlight to start the video.</p>
        ) : (
          <div
            className="vt-track"
            style={{ width: starts[starts.length - 1] + widths[widths.length - 1] + PAD }}
          >
            {clips.map((c, i) => {
              const dragging = drag?.id === c.id;
              const next = clips[i + 1];

              return (
                <Fragment key={c.id}>
                  <button
                    type="button"
                    className="vt-clip"
                    data-selected={c.id === selectedId && !cutSelected}
                    data-dragging={dragging}
                    data-tip={`${c.label}\n${length(c.end - c.start)}, from ${clock(c.start)}\nDrag to reorder`}
                    style={{
                      left: starts[i],
                      width: widths[i],
                      transform: dragging ? `translateX(${drag.dx}px)` : undefined,
                    }}
                    onPointerDown={(e) => startDrag(e, i)}
                  >
                    {widths[i] > LABEL_MIN_PX && <span className="vt-name">{c.label}</span>}
                    {widths[i] > LABEL_MIN_PX * 1.6 && (
                      <span className="vt-len">{length(c.end - c.start)}</span>
                    )}
                  </button>

                  {next && (
                    <button
                      type="button"
                      className="vt-cut"
                      data-on={c.transition !== 'none'}
                      data-selected={c.id === selectedId && cutSelected}
                      aria-label={`Transition after ${c.label}: ${transitionName(c.transition)}`}
                      data-tip={`Cut after ${c.label}\n${transitionName(c.transition)}${
                        c.transition !== 'none' ? `, ${c.transitionDuration.toFixed(1)}s` : ''
                      }`}
                      style={{ left: starts[i] + widths[i] }}
                      onClick={() => selectClip(c.id, true)}
                    >
                      <svg viewBox="0 0 12 12" aria-hidden="true">
                        {c.transition === 'none' ? (
                          <path d="M6 1.5v9" />
                        ) : (
                          <path d="M1.5 2.5v7l4-3.5zM10.5 2.5v7l-4-3.5z" />
                        )}
                      </svg>
                    </button>
                  )}
                </Fragment>
              );
            })}

            {dropAt !== null && <i className="vt-drop" style={{ left: dropAt }} />}
          </div>
        )}
      </div>
    </div>
  );
}
