import { useEffect, useLayoutEffect, useRef, useState } from 'react';

import {
  DemoChip,
  DemoStats,
  FakePreview,
  HighlightRow,
  IconButton,
  LibraryList,
  PlayerSelect,
  RenderBox,
  Transport,
  kindText,
  startDrag,
} from '../parts';

import { clock } from '../../format';
import { usePg, useShell, useTime } from '../state';

const LABEL_W = 88;
const STEPS = [1, 5, 10, 30, 60, 300, 600, 1800, 3600];

export function Editor() {
  const { highlights, demo } = usePg();
  const { t } = useTime();
  const { setDemoId } = useShell();
  const [query, setQuery] = useState('');

  return (
    <div className="pg-ed">
      <aside className="pg-ed-lib" aria-label="Library">
        <input
          className="field"
          placeholder="Filter demos"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />

        <LibraryList query={query} active={-1} onPick={setDemoId} />
      </aside>

      <section className="pg-ed-stage" aria-label="Preview">
        <div className="pg-ed-head">
          <DemoChip />
          <DemoStats />
          <PlayerSelect />
        </div>

        <div className="pg-fit">
          <FakePreview t={t} />
        </div>

        <Transport />
      </section>

      <aside className="pg-ed-side" aria-label="Highlights">
        <div className="pg-panel-head">
          <h2>Highlights</h2>

          <span className="pg-muted">
            {highlights.length} in {demo.map}
          </span>
        </div>

        <ul className="pg-hlist">
          {highlights.map((h) => (
            <HighlightRow key={h.id} h={h} />
          ))}
        </ul>

        <RenderBox />
      </aside>

      <Timeline />
    </div>
  );
}

function Timeline() {
  const { detail, demo, highlights, selId, select, isOn, toggle, clipOf, setTrim, playing } =
    usePg();
  const { t, seek } = useTime();
  const scroller = useRef<HTMLDivElement>(null);
  const [view, setView] = useState({ left: 0, width: 800 });
  const [pps, setPps] = useState(3);
  const anchor = useRef<{ time: number; x: number } | null>(null);
  const fit = Math.max(0.05, (view.width - 8) / demo.duration);
  const clamp = (v: number) => Math.min(40, Math.max(fit, v));

  useEffect(() => {
    const el = scroller.current;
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

  const zoom = (factor: number, x = view.width / 2) => {
    const next = clamp(pps * factor);
    anchor.current = { time: (view.left + x) / pps, x };
    setPps(next);
  };

  const zoomRef = useRef(zoom);
  zoomRef.current = zoom;

  useLayoutEffect(() => {
    const el = scroller.current;
    const a = anchor.current;
    if (el && a) {
      el.scrollLeft = a.time * pps - a.x;
      anchor.current = null;
    }
  }, [pps]);

  useEffect(() => {
    const el = scroller.current;
    if (!el) {
      return;
    }

    const onWheel = (e: WheelEvent) => {
      if (!e.ctrlKey && !e.metaKey) {
        return;
      }

      e.preventDefault();
      const box = el.getBoundingClientRect();
      zoomRef.current(e.deltaY < 0 ? 1.25 : 0.8, e.clientX - box.left);
    };

    el.addEventListener('wheel', onWheel, { passive: false });

    return () => el.removeEventListener('wheel', onWheel);
  }, []);

  useEffect(() => {
    const el = scroller.current;
    const h = highlights.find((x) => x.id === selId);
    if (!el || !h) {
      return;
    }

    const c = clipOf(h);
    const mid = ((c.a + c.b) / 2) * pps;
    el.scrollLeft = Math.max(0, mid - el.clientWidth / 2);
    // Only recentre when the selection changes, not on every zoom or trim.
  }, [selId]);

  useEffect(() => {
    const el = scroller.current;
    if (!el || !playing) {
      return;
    }

    const x = t * pps;
    if (x < el.scrollLeft || x > el.scrollLeft + el.clientWidth - 40) {
      el.scrollLeft = Math.max(0, x - el.clientWidth * 0.2);
    }
  }, [t, playing, pps]);

  const width = demo.duration * pps;
  const step = STEPS.find((s) => s * pps >= 80) ?? STEPS[STEPS.length - 1];
  const from = Math.max(0, view.left - 300) / pps;
  const to = (view.left + view.width + 300) / pps;
  const ticks: number[] = [];

  for (let s = Math.floor(from / step) * step; s <= Math.min(to, demo.duration); s += step) {
    ticks.push(s);
  }

  const scrub = (e: React.PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    const at = (x: number) => seek((x - box.left) / pps);
    at(e.clientX);
    startDrag(e, (dx) => at(e.clientX + dx));
  };

  const trim = (side: 'a' | 'b', id: string, a: number, b: number) => (e: React.PointerEvent) =>
    startDrag(e, (dx) =>
      side === 'a' ? setTrim(id, a + dx / pps, b) : setTrim(id, a, b + dx / pps),
    );

  const visibleRounds = detail.rounds.filter((r) => r.end >= from && r.start <= to);
  const visibleKills = detail.kills.filter((k) => k.t >= from && k.t <= to);

  return (
    <section className="pg-tl" aria-label="Timeline">
      <div className="pg-tl-bar">
        <span className="pg-muted">Timeline</span>
        <span className="pg-tl-hint">Ctrl + wheel to zoom, drag to scrub</span>
        <span className="pg-spacer" />
        <IconButton name="down" label="Zoom out" onClick={() => zoom(0.7)} />
        <span className="pg-zoom">{pps < 1 ? pps.toFixed(2) : pps.toFixed(1)} px/s</span>
        <IconButton name="up" label="Zoom in" onClick={() => zoom(1.4)} />

        <button type="button" className="btn" onClick={() => zoom(fit / pps)}>
          Fit
        </button>
      </div>

      <div className="pg-tl-body">
        <div className="pg-tl-labels" style={{ width: LABEL_W }}>
          <span className="pg-tl-ruler-label" />
          <span>Rounds</span>
          <span>Kills</span>
          <span>Clips</span>
        </div>

        <div className="pg-tl-scroll" ref={scroller}>
          <div className="pg-tl-inner" style={{ width }} onPointerDown={scrub}>
            <div className="pg-tl-ruler">
              {ticks.map((s) => (
                <span key={s} className="pg-tick" style={{ left: s * pps }}>
                  {clock(s)}
                </span>
              ))}
            </div>

            <div className="pg-tl-track">
              {visibleRounds.map((r) => (
                <span
                  key={r.n}
                  className="pg-tl-round"
                  data-won={r.won}
                  style={{ left: r.start * pps, width: Math.max(1, (r.end - r.start) * pps - 1) }}
                >
                  {(r.end - r.start) * pps > 22 ? r.n : ''}
                </span>
              ))}
            </div>

            <div className="pg-tl-track">
              {visibleKills.map((k) => (
                <i
                  key={k.id}
                  className="pg-tl-kill"
                  data-hs={k.hs}
                  style={{ left: k.t * pps }}
                  title={`R${k.round} ${k.victim}`}
                />
              ))}
            </div>

            <div className="pg-tl-track">
              {highlights.map((h) => {
                const c = clipOf(h);
                const w = (c.b - c.a) * pps;
                const sel = h.id === selId;

                return (
                  <div
                    key={h.id}
                    className="pg-tl-clip"
                    data-on={isOn(h.id)}
                    data-sel={sel}
                    style={{ left: c.a * pps, width: Math.max(6, w) }}
                    onPointerDown={(e) => {
                      e.stopPropagation();
                      select(h.id);
                    }}
                    onDoubleClick={() => toggle(h.id)}
                    title={`${kindText(h.kind)} R${h.round} (double click to toggle)`}
                  >
                    {w > 40 && <b>{kindText(h.kind)}</b>}

                    {sel && (
                      <>
                        <span
                          className="pg-handle pg-handle-a"
                          onPointerDown={trim('a', h.id, c.a, c.b)}
                        />

                        <span
                          className="pg-handle pg-handle-b"
                          onPointerDown={trim('b', h.id, c.a, c.b)}
                        />
                      </>
                    )}
                  </div>
                );
              })}
            </div>

            <i className="pg-playhead pg-tl-playhead" style={{ left: t * pps }} />
          </div>
        </div>
      </div>
    </section>
  );
}
