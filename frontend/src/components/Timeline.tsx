import { useEffect, useMemo, useRef, useState } from 'react';

import type {
  KillDTO,
  MatchResult,
} from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { clock, clockFine, kindLabel, weaponName } from '../format';
import {
  addManualClip,
  highlightClipId,
  setClipRange,
  requestSeek,
  setZoom,
  toggleHighlight,
  useStore,
} from '../store';

const TICK_STEPS = [5, 10, 15, 30, 60, 120, 300, 600, 1200];
const MIN_TICK_PX = 72;
const KEY_STEP = 0.5;
const KEY_STEP_BIG = 5;
const CHIP_BASE_PX = 20;
const CHIP_CHAR_PX = 7.5;
const CHIP_CHECK_PX = 14;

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

function useWidth(ref: React.RefObject<HTMLElement>) {
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const el = ref.current;
    if (!el) {
      return;
    }

    const ro = new ResizeObserver(() => setWidth(el.clientWidth));
    ro.observe(el);
    setWidth(el.clientWidth);

    return () => ro.disconnect();
  }, [ref]);

  return width;
}

export function Timeline({ match }: { match: MatchResult }) {
  const duration = Math.max(match.durationSeconds, 1);
  const zoom = useStore((s) => s.zoom);
  const cursor = useStore((s) => s.cursor);
  const clips = useStore((s) => s.clips);

  const scrollRef = useRef<HTMLDivElement>(null);
  const innerRef = useRef<HTMLDivElement>(null);
  const viewWidth = useWidth(scrollRef);

  const rounds = match.rounds ?? [];
  const kills = match.kills ?? [];
  const pxPerSecond = (viewWidth * zoom) / duration;
  const highlights = useMemo(
    () =>
      packLanes(match.highlights ?? [], (h) =>
        pxPerSecond > 0 ? (chipMinPx(kindLabel(h.kind), true) + 4) / pxPerSecond : 0,
      ),
    [match.highlights, pxPerSecond],
  );

  const hlLanes = Math.max(1, ...highlights.map((h) => h.lane + 1));
  const clipLanes = useMemo(() => packLanes(clips.map((c) => ({ ...c }))), [clips]);
  const clipRows = Math.max(1, ...clipLanes.map((c) => c.lane + 1));
  const selected = new Set(clips.map((c) => c.id));

  const pct = (t: number) => `${(t / duration) * 100}%`;
  const tickStep = TICK_STEPS.find((s) => s * pxPerSecond >= MIN_TICK_PX) ?? TICK_STEPS.at(-1)!;
  const ticks: number[] = [];

  for (let t = 0; t <= duration; t += tickStep) {
    ticks.push(t);
  }

  const timeAt = (clientX: number) => {
    const rect = innerRef.current?.getBoundingClientRect();
    if (!rect || rect.width === 0) {
      return 0;
    }

    return Math.min(duration, Math.max(0, ((clientX - rect.left) / rect.width) * duration));
  };

  const onDragEdge =
    (id: string, edge: 'start' | 'end') => (e: React.PointerEvent<HTMLElement>) => {
      e.stopPropagation();
      const target = e.currentTarget;
      target.setPointerCapture(e.pointerId);
      const move = (ev: PointerEvent) => {
        const t = Math.round(timeAt(ev.clientX) * 10) / 10;
        setClipRange(id, { [edge]: t }, duration);
      };

      const up = () => {
        target.removeEventListener('pointermove', move);
        target.removeEventListener('pointerup', up);
        target.removeEventListener('pointercancel', up);
      };

      target.addEventListener('pointermove', move);
      target.addEventListener('pointerup', up);
      target.addEventListener('pointercancel', up);
    };

  const onEdgeKey =
    (id: string, edge: 'start' | 'end', current: number) => (e: React.KeyboardEvent) => {
      const dir = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;
      if (dir === 0) {
        return;
      }

      e.preventDefault();
      const step = e.shiftKey ? KEY_STEP_BIG : KEY_STEP;
      setClipRange(id, { [edge]: current + dir * step }, duration);
    };

  const lanes = [
    { key: 'rounds', label: 'Rounds', rows: 1 },
    { key: 'highlights', label: 'Highlights', rows: hlLanes },
    { key: 'kills', label: 'Kills', rows: 1 },
    { key: 'clips', label: 'Clips', rows: clipRows },
  ];
  const rowHeight = (rows: number) => `calc(${rows} * var(--lane-row) + var(--lane-pad))`;

  return (
    <section className="timeline" aria-label="Timeline">
      <div className="tl-bar">
        <p className="tl-cursor">
          Cursor <strong>{clock(cursor)}</strong>
        </p>

        <div className="tl-actions">
          <div className="zoom" role="group" aria-label="Zoom">
            <button
              type="button"
              className="btn btn-icon"
              aria-label="Zoom out"
              disabled={zoom <= 1}
              onClick={() => setZoom(zoom / 2)}
            >
              <svg viewBox="0 0 16 16" aria-hidden="true">
                <path d="M3 8h10" />
              </svg>
            </button>

            <span className="zoom-level">{zoom}x</span>

            <button
              type="button"
              className="btn btn-icon"
              aria-label="Zoom in"
              disabled={zoom >= 16}
              onClick={() => setZoom(zoom * 2)}
            >
              <svg viewBox="0 0 16 16" aria-hidden="true">
                <path d="M3 8h10M8 3v10" />
              </svg>
            </button>
          </div>

          <button type="button" className="btn btn-primary" onClick={() => addManualClip(duration)}>
            Add clip here
          </button>
        </div>
      </div>

      <div className="tl-grid">
        <div className="tl-labels" aria-hidden="true">
          <div className="tl-ruler-label" />

          {lanes.map((l) => (
            <div key={l.key} className="tl-label" style={{ height: rowHeight(l.rows) }}>
              {l.label}
            </div>
          ))}
        </div>

        <div className="tl-scroll" ref={scrollRef}>
          <div
            className="tl-inner"
            ref={innerRef}
            style={{ width: `${zoom * 100}%` }}
            onPointerDown={(e) => requestSeek(Math.round(timeAt(e.clientX) * 10) / 10)}
          >
            <div className="tl-ruler">
              {ticks.map((t) => (
                <span key={t} className="tick" style={{ left: pct(t) }}>
                  {clock(t)}
                </span>
              ))}
            </div>

            <div className="lane" style={{ height: rowHeight(1) }}>
              {rounds.map((r) => (
                <div
                  key={r.number}
                  className="round"
                  style={{ left: pct(r.start), width: `calc(${pct(r.end - r.start)} - 2px)` }}
                  data-tip={`Round ${r.number}${r.winner ? `, ${r.winner} win` : ''}`}
                >
                  <span className="round-n">{r.number}</span>
                  {r.winner && <span className="round-w">{r.winner}</span>}
                </div>
              ))}
            </div>

            <div className="lane" style={{ height: rowHeight(hlLanes) }}>
              {highlights.map((h) => {
                const on = selected.has(highlightClipId(h));
                const label = kindLabel(h.kind);
                const minPx = chipMinPx(label, on);

                return (
                  <button
                    key={h.id}
                    type="button"
                    className="hl"
                    aria-pressed={on}
                    aria-label={`${h.title}, ${clock(h.start)} to ${clock(h.end)}${
                      on ? ', added as a clip' : ''
                    }`}
                    data-tip={`${h.title}${on ? ' (added)' : ''}\n${clock(h.start)} to ${clock(
                      h.end,
                    )}\nScore ${h.score.toFixed(1)}`}
                    style={{
                      left: `min(${pct(h.start)}, calc(100% - ${minPx}px))`,
                      width: pct(h.end - h.start),
                      minWidth: `${minPx}px`,
                      top: `calc(${h.lane} * var(--lane-row) + var(--lane-pad) / 2)`,
                    }}
                    onPointerDown={(e) => e.stopPropagation()}
                    onClick={() => {
                      toggleHighlight(h);
                      requestSeek(h.start);
                    }}
                  >
                    {on && (
                      <svg className="hl-check" viewBox="0 0 16 16" aria-hidden="true">
                        <path d="M3 8.5l3.2 3.2L13 5" />
                      </svg>
                    )}

                    <span>{label}</span>
                  </button>
                );
              })}
            </div>

            <div className="lane" style={{ height: rowHeight(1) }}>
              {kills.map((k, i) => (
                <span
                  key={i}
                  className="kill"
                  data-hs={k.headshot}
                  style={{ left: pct(k.time) }}
                  data-tip={killTip(k)}
                />
              ))}
            </div>

            <div className="lane" style={{ height: rowHeight(clipRows) }}>
              {clipLanes.map((c) => (
                <div
                  key={c.id}
                  className="clipbar"
                  data-tip={`${c.label} (${clock(c.start)} to ${clock(c.end)})`}
                  style={{
                    left: pct(c.start),
                    width: pct(c.end - c.start),
                    top: `calc(${c.lane} * var(--lane-row) + var(--lane-pad) / 2)`,
                  }}
                  onPointerDown={(e) => e.stopPropagation()}
                  onClick={(e) => {
                    if (!(e.target as HTMLElement).classList.contains('handle')) {
                      requestSeek(c.start);
                    }
                  }}
                >
                  <span className="clipbar-label">{c.label}</span>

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
              ))}
            </div>

            <span className="playhead" style={{ left: pct(cursor) }} />
          </div>
        </div>
      </div>

      <div className="legend">
        <ul className="key" aria-label="Legend">
          <li>
            <i className="key-kill" />
            Kill
          </li>

          <li>
            <i className="key-kill key-hs" />
            Headshot
          </li>

          <li>
            <i className="key-chip" />
            Highlight
          </li>

          <li>
            <i className="key-chip key-on" />
            Added as clip
          </li>
        </ul>

        <p>Click a highlight to add or remove it. Drag a clip edge to trim.</p>
      </div>
    </section>
  );
}
