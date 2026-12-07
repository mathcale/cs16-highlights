import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';

import type {
  KillDTO,
  MatchResult,
} from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Icon } from './Icon';
import { LABEL_W, VideoTrack } from './VideoTrack';

import { clock, clockFine, kindLabel, weaponName } from '../format';
import {
  addManualClip,
  highlightClipId,
  requestSeek,
  selectClip,
  selectHighlight,
  setClipRange,
  setCursor,
  setScrubbing,
  toggleHighlight,
  useStore,
} from '../store';

const ROW_H = 24;
const TRACK_PAD = 6;
const RULER_H = 22;
const MAX_PPS = 40;
const WHEEL_ZOOM = 1.25;
const BUTTON_ZOOM = 1.5;
const TICK_STEPS = [1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600];
const MIN_TICK_PX = 84;
const KEY_STEP = 0.5;
const KEY_STEP_BIG = 5;
const CHIP_BASE_PX = 14;
const CHIP_CHAR_PX = 7;
const CHIP_CHECK_PX = 14;
const EDGE_PX = 48;
const OVERSCAN_PX = 300;

function killTip(kill: KillDTO): string {
  const weapon = weaponName(kill.weapon) + (kill.headshot ? ', headshot' : '');

  return `${clockFine(kill.time)}  ${kill.victim || 'unknown'}\n${weapon}`;
}

function chipMinPx(label: string, added: boolean): number {
  return Math.ceil(CHIP_BASE_PX + (added ? CHIP_CHECK_PX : 0) + label.length * CHIP_CHAR_PX);
}

type Placed<T> = T & { lane: number };

function packLanes<T extends { start: number; end: number }>(
  items: T[],
  minSpan: (item: T) => number = () => 0,
): Placed<T>[] {
  const ends: number[] = [];

  return [...items]
    .sort((a, b) => a.start - b.start)
    .map((item) => {
      let lane = ends.findIndex((end) => end <= item.start);
      if (lane < 0) {
        lane = ends.length;
      }

      ends[lane] = Math.max(item.end, item.start + minSpan(item));

      return { ...item, lane };
    });
}

function team(winner: string): 'T' | 'CT' | '' {
  const w = winner.toUpperCase();
  if (w === 'CT' || w.startsWith('COUNTER')) {
    return 'CT';
  }

  return w.startsWith('T') ? 'T' : '';
}

function trackHeight(rows: number): number {
  return rows * ROW_H + TRACK_PAD;
}

function drag(
  e: React.PointerEvent<HTMLElement>,
  move: (ev: PointerEvent) => void,
  end?: () => void,
) {
  const target = e.currentTarget;
  target.setPointerCapture(e.pointerId);

  const up = () => {
    target.removeEventListener('pointermove', move);
    target.removeEventListener('pointerup', up);
    target.removeEventListener('pointercancel', up);
    end?.();
  };

  target.addEventListener('pointermove', move);
  target.addEventListener('pointerup', up);
  target.addEventListener('pointercancel', up);
}

export function Timeline({ match }: { match: MatchResult }) {
  const duration = Math.max(match.durationSeconds, 1);
  const cursor = useStore((s) => s.cursor);
  const clips = useStore((s) => s.clips);
  const selectedClipId = useStore((s) => s.selectedClipId);
  const selectedHighlightId = useStore((s) => s.selectedHighlightId);

  const scrollRef = useRef<HTMLDivElement>(null);
  const innerRef = useRef<HTMLDivElement>(null);
  const anchor = useRef<{ time: number; x: number } | null>(null);
  const scrubbing = useRef(false);
  const [view, setView] = useState({ left: 0, width: 900 });
  const [pps, setPps] = useState(0);
  const [fitted, setFitted] = useState(true);

  const fit = Math.max(0.02, (view.width - LABEL_W - 8) / duration);
  const scale = fitted || pps === 0 ? fit : Math.min(MAX_PPS, Math.max(fit, pps));
  const width = Math.ceil(duration * scale);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el) {
      return;
    }

    const sync = () => setView({ left: el.scrollLeft, width: el.clientWidth });
    sync();
    el.addEventListener('scroll', sync, { passive: true });
    const ro = new ResizeObserver(sync);
    ro.observe(el);

    return () => {
      el.removeEventListener('scroll', sync);
      ro.disconnect();
    };
  }, []);

  const zoomBy = (factor: number, x = (view.width + LABEL_W) / 2) => {
    const next = Math.min(MAX_PPS, Math.max(fit, scale * factor));
    anchor.current = { time: (view.left + x - LABEL_W) / scale, x };
    setFitted(next <= fit);
    setPps(next);
  };

  const zoomRef = useRef(zoomBy);
  zoomRef.current = zoomBy;

  useLayoutEffect(() => {
    const el = scrollRef.current;
    const a = anchor.current;
    if (el && a) {
      el.scrollLeft = Math.max(0, a.time * scale + LABEL_W - a.x);
      anchor.current = null;
    }
  }, [scale]);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el) {
      return;
    }

    const onWheel = (e: WheelEvent) => {
      if (!e.ctrlKey && !e.metaKey) {
        return;
      }

      e.preventDefault();
      const box = el.getBoundingClientRect();
      zoomRef.current(e.deltaY < 0 ? WHEEL_ZOOM : 1 / WHEEL_ZOOM, e.clientX - box.left);
    };

    el.addEventListener('wheel', onWheel, { passive: false });

    return () => el.removeEventListener('wheel', onWheel);
  }, []);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el || scrubbing.current) {
      return;
    }

    const x = cursor * scale;
    const visible = el.clientWidth - LABEL_W;

    if (x < el.scrollLeft || x > el.scrollLeft + visible - EDGE_PX) {
      el.scrollLeft = Math.max(0, x - visible * 0.2);
    }
    // Only follow the playhead, not every zoom change.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cursor]);

  const from = Math.max(0, view.left - OVERSCAN_PX) / scale;
  const to = (view.left + view.width + OVERSCAN_PX) / scale;
  const rounds = (match.rounds ?? []).filter((r) => r.end >= from && r.start <= to);
  const kills = (match.kills ?? []).filter((k) => k.time >= from && k.time <= to);

  const highlights = useMemo(
    () =>
      packLanes(match.highlights ?? [], (h) => (chipMinPx(kindLabel(h.kind), true) + 4) / scale),
    [match.highlights, scale],
  );

  const hlRows = Math.max(1, ...highlights.map((h) => h.lane + 1));
  const clipLanes = useMemo(() => packLanes(clips.map((c) => ({ ...c }))), [clips]);
  const clipRows = Math.max(1, ...clipLanes.map((c) => c.lane + 1));
  const added = new Set(clips.map((c) => c.id));

  const step =
    TICK_STEPS.find((s) => s * scale >= MIN_TICK_PX) ?? TICK_STEPS[TICK_STEPS.length - 1];
  const minor = step * scale >= 140 ? step / 5 : step * scale >= 60 ? step / 2 : 0;
  const ticks: { t: number; major: boolean }[] = [];
  const stride = minor || step;

  for (let t = Math.floor(from / stride) * stride; t <= Math.min(to, duration); t += stride) {
    ticks.push({ t, major: Math.abs(t / step - Math.round(t / step)) < 1e-6 });
  }

  const timeAt = (clientX: number) => {
    const rect = innerRef.current?.getBoundingClientRect();
    if (!rect) {
      return 0;
    }

    return Math.min(duration, Math.max(0, (clientX - rect.left - LABEL_W) / scale));
  };

  const scrub = (e: React.PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) {
      return;
    }

    scrubbing.current = true;
    setScrubbing(true);
    const at = (ev: { clientX: number }) => Math.round(timeAt(ev.clientX) * 10) / 10;
    let last = at(e);
    setCursor(last);

    drag(
      e,
      (ev) => {
        last = at(ev);
        setCursor(last);
      },
      () => {
        scrubbing.current = false;
        setScrubbing(false);
        requestSeek(last);
      },
    );
  };

  const onDragEdge =
    (id: string, edge: 'start' | 'end') => (e: React.PointerEvent<HTMLElement>) => {
      e.stopPropagation();
      drag(e, (ev) => {
        setClipRange(id, { [edge]: Math.round(timeAt(ev.clientX) * 10) / 10 }, duration);
      });
    };

  const onEdgeKey =
    (id: string, edge: 'start' | 'end', current: number) => (e: React.KeyboardEvent) => {
      const dir = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;
      if (dir === 0) {
        return;
      }

      e.preventDefault();
      const stepBy = e.shiftKey ? KEY_STEP_BIG : KEY_STEP;
      setClipRange(id, { [edge]: current + dir * stepBy }, duration);
    };

  const rows = [
    { key: 'rounds', label: 'Rounds', height: trackHeight(1) },
    { key: 'kills', label: 'Kills', height: trackHeight(1) },
    { key: 'highlights', label: 'Highlights', height: trackHeight(hlRows) },
    { key: 'clips', label: 'Clips', height: trackHeight(clipRows) },
  ];

  const itemTop = (lane: number) => TRACK_PAD / 2 + lane * ROW_H;
  const zoomLabel = `${(scale / fit).toFixed(scale / fit < 10 ? 1 : 0)}x`;

  return (
    <section className="timeline" aria-label="Timeline">
      <header className="panel-head tl-head">
        <button
          type="button"
          className="btn"
          data-tip="Add a clip of 10 seconds at the playhead"
          onClick={() => addManualClip(duration)}
        >
          <Icon name="plus" />
          Add clip
        </button>

        <p className="tl-time" aria-label="Playhead">
          {clockFine(cursor)}
        </p>

        <span className="spacer" />

        <p className="tl-hint">Ctrl + wheel to zoom, drag to scrub</p>

        <div className="tl-zoom" role="group" aria-label="Zoom">
          <button
            type="button"
            className="btn btn-icon"
            aria-label="Zoom out"
            disabled={scale <= fit}
            onClick={() => zoomBy(1 / BUTTON_ZOOM)}
          >
            <Icon name="minus" />
          </button>

          <span className="tl-zoom-level">{zoomLabel}</span>

          <button
            type="button"
            className="btn btn-icon"
            aria-label="Zoom in"
            disabled={scale >= MAX_PPS}
            onClick={() => zoomBy(BUTTON_ZOOM)}
          >
            <Icon name="plus" />
          </button>

          <button
            type="button"
            className="btn"
            disabled={fitted}
            data-tip="Fit the whole match in the window"
            onClick={() => zoomBy(fit / scale)}
          >
            Fit
          </button>
        </div>
      </header>

      <div className="tl-scroll" ref={scrollRef}>
        <div
          className="tl-inner"
          ref={innerRef}
          style={{ width: LABEL_W + width }}
          onPointerDown={scrub}
        >
          <div className="tl-row tl-ruler-row" style={{ height: RULER_H }}>
            <div className="tl-label tl-corner" onPointerDown={(e) => e.stopPropagation()} />

            <div className="tl-lane tl-ruler" style={{ width }}>
              {ticks.map(({ t, major }) => (
                <span key={t} className="tick" data-major={major} style={{ left: t * scale }}>
                  {major && clock(t)}
                </span>
              ))}

              <i className="playhead-head" style={{ left: cursor * scale }} />
            </div>
          </div>

          {rows.map((r) => (
            <div
              key={r.key}
              className={r.key === 'clips' ? 'tl-row tl-row-grow' : 'tl-row'}
              style={r.key === 'clips' ? { minHeight: r.height } : { height: r.height }}
            >
              <div className="tl-label" onPointerDown={(e) => e.stopPropagation()}>
                {r.label}
              </div>

              <div className="tl-lane" style={{ width }}>
                {r.key === 'rounds' &&
                  rounds.map((rd) => {
                    const w = (rd.end - rd.start) * scale - 1;

                    return (
                      <div
                        key={rd.number}
                        className="round"
                        data-team={team(rd.winner)}
                        style={{ left: rd.start * scale, width: Math.max(1, w) }}
                        data-tip={`Round ${rd.number}${rd.winner ? `, ${rd.winner} win` : ''}`}
                      >
                        {w > 24 && <span>{rd.number}</span>}
                        {w > 64 && rd.winner && <span className="round-w">{rd.winner}</span>}
                      </div>
                    );
                  })}

                {r.key === 'kills' &&
                  kills.map((k, i) => (
                    <span
                      key={i}
                      className="kill"
                      data-hs={k.headshot}
                      style={{ left: k.time * scale }}
                      data-tip={killTip(k)}
                    />
                  ))}

                {r.key === 'highlights' &&
                  highlights.map((h) => {
                    const on = added.has(highlightClipId(h));
                    const label = kindLabel(h.kind);
                    const minPx = chipMinPx(label, on);
                    const chipW = Math.max((h.end - h.start) * scale, minPx);

                    return (
                      <button
                        key={h.id}
                        type="button"
                        className="hl"
                        aria-pressed={on}
                        data-selected={selectedHighlightId === h.id}
                        aria-label={`${h.title}, ${clock(h.start)} to ${clock(h.end)}${
                          on ? ', added as a clip' : ''
                        }`}
                        data-tip={`${h.title}${on ? ' (added)' : ''}\n${clock(h.start)} to ${clock(
                          h.end,
                        )}\nScore ${h.score.toFixed(1)}\nDouble click or Enter to ${
                          on ? 'remove' : 'add'
                        }`}
                        style={{
                          left: Math.min(h.start * scale, Math.max(0, width - chipW)),
                          width: chipW,
                          top: itemTop(h.lane),
                        }}
                        onPointerDown={(e) => e.stopPropagation()}
                        onClick={() => {
                          selectHighlight(h.id);
                          requestSeek(h.start);
                        }}
                        onDoubleClick={(e) => toggleHighlight(h, e.timeStamp)}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            e.preventDefault();
                            toggleHighlight(h, e.timeStamp);
                          }
                        }}
                      >
                        {on && <Icon name="check" />}
                        <span>{label}</span>
                      </button>
                    );
                  })}

                {r.key === 'clips' &&
                  clipLanes.map((c) => {
                    const w = Math.max(6, (c.end - c.start) * scale);

                    return (
                      <div
                        key={c.id}
                        className="clipbar"
                        data-selected={c.id === selectedClipId}
                        data-fill={clipRows === 1}
                        data-tip={`${c.label} (${clock(c.start)} to ${clock(c.end)})`}
                        style={{
                          left: c.start * scale,
                          width: w,
                          top: itemTop(c.lane),
                          bottom: clipRows === 1 ? itemTop(0) : undefined,
                        }}
                        onPointerDown={(e) => e.stopPropagation()}
                        onClick={(e) => {
                          if (!(e.target as HTMLElement).classList.contains('handle')) {
                            selectClip(c.id);
                            requestSeek(c.start);
                          }
                        }}
                      >
                        {w > 56 && <span className="clipbar-label">{c.label}</span>}

                        <span
                          className="handle handle-start"
                          role="slider"
                          tabIndex={0}
                          aria-label={`${c.label} in point`}
                          aria-valuemin={0}
                          aria-valuemax={c.end}
                          aria-valuenow={c.start}
                          aria-valuetext={clock(c.start)}
                          onPointerDown={onDragEdge(c.id, 'start')}
                          onKeyDown={onEdgeKey(c.id, 'start', c.start)}
                        />

                        <span
                          className="handle handle-end"
                          role="slider"
                          tabIndex={0}
                          aria-label={`${c.label} out point`}
                          aria-valuemin={c.start}
                          aria-valuemax={duration}
                          aria-valuenow={c.end}
                          aria-valuetext={clock(c.end)}
                          onPointerDown={onDragEdge(c.id, 'end')}
                          onKeyDown={onEdgeKey(c.id, 'end', c.end)}
                        />
                      </div>
                    );
                  })}
              </div>
            </div>
          ))}

          <i className="playhead" style={{ left: LABEL_W + cursor * scale }} />
        </div>
      </div>

      <VideoTrack />
    </section>
  );
}
