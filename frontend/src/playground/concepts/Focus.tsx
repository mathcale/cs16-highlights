import { useEffect, useRef, useState } from 'react';

import {
  DemoChip,
  FakePreview,
  Icon,
  IconButton,
  KindBadge,
  RenderBox,
  Transport,
  kindTitle,
  startDrag,
} from '../parts';

import { clock, length } from '../../format';
import type { Highlight } from '../mock';
import { usePg, useShell, useTime } from '../state';

export function Focus() {
  const { playing, setPlaying, enabled, select, selId, highlights } = usePg();
  const { t, seek } = useTime();
  const { setPalette } = useShell();
  const [sheet, setSheet] = useState(false);
  const [idle, setIdle] = useState(false);
  const timer = useRef<number>(0);

  const wake = () => {
    setIdle(false);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setIdle(true), 2600);
  };

  useEffect(() => {
    wake();

    return () => window.clearTimeout(timer.current);
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.target as HTMLElement).closest('input, select, textarea')) {
        return;
      }

      if (e.key === ' ') {
        e.preventDefault();
        setPlaying(!playing);
      } else if (e.key === 'ArrowLeft') {
        seek(t - 5);
      } else if (e.key === 'ArrowRight') {
        seek(t + 5);
      } else if (e.key === 'c') {
        setSheet((s) => !s);
      } else if (e.key === 'Escape') {
        setSheet(false);
      } else if (e.key === '[' || e.key === ']') {
        const i = highlights.findIndex((h) => h.id === selId);
        const next = highlights[i + (e.key === ']' ? 1 : -1)];
        if (next) {
          select(next.id);
        }
      }

      wake();
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  });

  return (
    <div
      className="pg-fx"
      data-idle={idle && playing && !sheet}
      onPointerMove={wake}
      onPointerDown={wake}
    >
      <div className="pg-fx-video pg-fit">
        <FakePreview t={t} />
      </div>

      <div className="pg-fx-top">
        <DemoChip />

        <button type="button" className="btn pg-fx-k" onClick={() => setPalette(true)}>
          <Icon name="search" /> Library <kbd>Ctrl K</kbd>
        </button>

        <span className="pg-spacer" />

        <button
          type="button"
          className="btn"
          aria-pressed={sheet}
          aria-expanded={sheet}
          onClick={() => setSheet((s) => !s)}
        >
          <Icon name="sheet" /> Clips <span className="pg-count">{enabled.length}</span>
        </button>
      </div>

      <div className="pg-fx-bottom">
        <ChipStrip />
        <MiniTimeline />

        <div className="pg-fx-controls">
          <Transport />
          <span className="pg-spacer" />

          <span className="pg-fx-keys">
            Space play &middot; arrows seek &middot; [ ] clip &middot; C clips
          </span>
        </div>
      </div>

      <aside className="pg-sheet" data-open={sheet} aria-hidden={!sheet} aria-label="Clips">
        <div className="pg-panel-head">
          <h2>Clips</h2>
          <IconButton name="close" label="Close clips" onClick={() => setSheet(false)} />
        </div>

        <Sheet />
        <RenderBox />
      </aside>
    </div>
  );
}

function ChipStrip() {
  const { highlights, selId, select, isOn } = usePg();

  return (
    <div className="pg-strip" role="group" aria-label="Highlights">
      {highlights.map((h) => (
        <button
          key={h.id}
          type="button"
          className="pg-strip-chip"
          data-sel={h.id === selId}
          data-on={isOn(h.id)}
          onClick={() => select(h.id)}
        >
          <KindBadge kind={h.kind} />
          <span>R{h.round}</span>
        </button>
      ))}
    </div>
  );
}

function MiniTimeline() {
  const { detail, demo, highlights, selId, isOn, clipOf } = usePg();
  const { t, seek } = useTime();
  const ref = useRef<HTMLDivElement>(null);
  const [hover, setHover] = useState<number | null>(null);
  const pct = (x: number) => `${(x / demo.duration) * 100}%`;
  const at = (clientX: number) => {
    const box = ref.current?.getBoundingClientRect();
    if (!box) {
      return 0;
    }

    return Math.min(1, Math.max(0, (clientX - box.left) / box.width)) * demo.duration;
  };

  return (
    <div
      className="pg-mini"
      ref={ref}
      onPointerMove={(e) => setHover(at(e.clientX))}
      onPointerLeave={() => setHover(null)}
      onPointerDown={(e) => {
        seek(at(e.clientX));
        startDrag(e, (dx) => seek(at(e.clientX + dx)));
      }}
    >
      <div className="pg-mini-rounds">
        {detail.rounds.map((r) => (
          <i
            key={r.n}
            data-won={r.won}
            style={{ left: pct(r.start), width: pct(r.end - r.start) }}
          />
        ))}
      </div>

      {highlights.map((h) => {
        const c = clipOf(h);

        return (
          <b
            key={h.id}
            className="pg-mini-clip"
            data-on={isOn(h.id)}
            data-sel={h.id === selId}
            style={{ left: pct(c.a), width: `max(4px, ${pct(c.b - c.a)})` }}
          />
        );
      })}

      {detail.kills.map((k) => (
        <em key={k.id} className="pg-mini-kill" data-hs={k.hs} style={{ left: pct(k.t) }} />
      ))}

      <u className="pg-mini-head" style={{ left: pct(t) }} />

      {hover !== null && (
        <span className="pg-mini-tip" style={{ left: pct(hover) }}>
          {clock(hover)}
        </span>
      )}
    </div>
  );
}

function Sheet() {
  const { enabled, highlights, move, toggle, select, selId, clipOf } = usePg();
  const inReel = enabled
    .map((id) => highlights.find((h) => h.id === id))
    .filter((h): h is Highlight => !!h);
  const rest = highlights.filter((h) => !enabled.includes(h.id));

  return (
    <div className="pg-sheet-body">
      <h3 className="pg-h3">In the render</h3>
      {inReel.length === 0 && <p className="pg-muted">Nothing yet. Add a clip below.</p>}

      <ol className="pg-sheet-list">
        {inReel.map((h, i) => {
          const c = clipOf(h);

          return (
            <li key={h.id} data-sel={h.id === selId}>
              <span className="pg-tray-n">{i + 1}</span>

              <button type="button" className="pg-sheet-main" onClick={() => select(h.id)}>
                <KindBadge kind={h.kind} />
                <span>{kindTitle(h)}</span>

                <span className="pg-muted">
                  R{h.round} &middot; {length(c.b - c.a)}
                </span>
              </button>

              <IconButton
                name="up"
                label="Move up"
                disabled={i === 0}
                onClick={() => move(i, i - 1)}
              />

              <IconButton
                name="down"
                label="Move down"
                disabled={i === inReel.length - 1}
                onClick={() => move(i, i + 1)}
              />

              <IconButton name="close" label="Remove" onClick={() => toggle(h.id)} />
            </li>
          );
        })}
      </ol>

      {rest.length > 0 && <h3 className="pg-h3">Available</h3>}

      <ul className="pg-sheet-list">
        {rest.map((h) => (
          <li key={h.id} data-sel={h.id === selId}>
            <button type="button" className="pg-sheet-main" onClick={() => select(h.id)}>
              <KindBadge kind={h.kind} />
              <span>{kindTitle(h)}</span>
              <span className="pg-muted">R{h.round}</span>
            </button>

            <button
              type="button"
              className="btn btn-icon"
              aria-label={`Add ${kindTitle(h)}`}
              onClick={() => toggle(h.id)}
            >
              <Icon name="plus" />
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
