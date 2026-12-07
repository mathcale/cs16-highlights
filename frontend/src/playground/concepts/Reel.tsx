import { useEffect, useMemo, useState } from 'react';

import {
  DemoChip,
  DemoStats,
  FakePreview,
  Icon,
  IconButton,
  KillPips,
  KindBadge,
  RenderBox,
  TrimBar,
  Transport,
  kindText,
  kindTitle,
} from '../parts';

import { clock, length, weaponName } from '../../format';
import type { Highlight } from '../mock';
import { usePg, useTime } from '../state';

type Sort = 'time' | 'score';

export function Reel() {
  const { highlights, select, selId } = usePg();
  const [focus, setFocus] = useState<string | null>(null);
  const [sort, setSort] = useState<Sort>('score');
  const [kind, setKind] = useState('all');

  const kinds = useMemo(() => [...new Set(highlights.map((h) => h.kind))], [highlights]);
  const shown = useMemo(() => {
    const list = highlights.filter((h) => kind === 'all' || h.kind === kind);

    return list.sort((a, b) => (sort === 'score' ? b.score - a.score : a.start - b.start));
  }, [highlights, sort, kind]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && focus) {
        setFocus(null);
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, [focus]);

  const open = (id: string) => {
    select(id);
    setFocus(id);
  };

  const h = focus ? highlights.find((x) => x.id === focus) : null;

  return (
    <div className="pg-reel">
      <div className="pg-reel-main">
        {h ? (
          <Focused h={h} list={shown} onBack={() => setFocus(null)} onGo={(id) => open(id)} />
        ) : (
          <>
            <div className="pg-reel-head">
              <DemoChip />
              <DemoStats />
              <span className="pg-spacer" />

              <div className="pg-seg" role="group" aria-label="Sort">
                <button
                  type="button"
                  aria-pressed={sort === 'score'}
                  onClick={() => setSort('score')}
                >
                  Best first
                </button>

                <button
                  type="button"
                  aria-pressed={sort === 'time'}
                  onClick={() => setSort('time')}
                >
                  In order
                </button>
              </div>
            </div>

            <div className="pg-chips" role="group" aria-label="Kind filter">
              <button type="button" aria-pressed={kind === 'all'} onClick={() => setKind('all')}>
                All {highlights.length}
              </button>

              {kinds.map((k) => (
                <button key={k} type="button" aria-pressed={kind === k} onClick={() => setKind(k)}>
                  {kindText(k)}
                </button>
              ))}
            </div>

            <ul className="pg-cards">
              {shown.map((x) => (
                <Card key={x.id} h={x} current={selId === x.id} onOpen={() => open(x.id)} />
              ))}
            </ul>
          </>
        )}
      </div>

      <Tray onOpen={open} focus={focus} />
    </div>
  );
}

function Card({ h, current, onOpen }: { h: Highlight; current: boolean; onOpen: () => void }) {
  const { isOn, toggle, clipOf } = usePg();
  const on = isOn(h.id);
  const c = clipOf(h);

  return (
    <li className="pg-card" data-on={on} data-current={current}>
      <button type="button" className="pg-card-open" onClick={onOpen}>
        <span className="pg-thumb" data-kind={h.kind}>
          <KindBadge kind={h.kind} />
          {h.score > 0 && <span className="pg-score">{h.score}</span>}
          <span className="pg-thumb-big">{kindText(h.kind)}</span>
          <span className="pg-thumb-dur">{length(c.b - c.a)}</span>
        </span>

        <span className="pg-card-body">
          <span className="pg-card-title">{kindTitle(h)}</span>

          <span className="pg-card-sub">
            Round {h.round} &middot; {clock(h.start)} &middot; {h.note}
          </span>

          <KillPips kills={h.kills} />
        </span>
      </button>

      <button
        type="button"
        className={`btn pg-card-add ${on ? '' : 'btn-primary'}`}
        aria-pressed={on}
        onClick={() => toggle(h.id)}
      >
        {on ? (
          <>
            <Icon name="check" /> In reel
          </>
        ) : (
          <>
            <Icon name="plus" /> Add to reel
          </>
        )}
      </button>
    </li>
  );
}

function Focused({
  h,
  list,
  onBack,
  onGo,
}: {
  h: Highlight;
  list: Highlight[];
  onBack: () => void;
  onGo: (id: string) => void;
}) {
  const { isOn, toggle, clipOf } = usePg();
  const { t, seek } = useTime();
  const i = list.findIndex((x) => x.id === h.id);
  const c = clipOf(h);
  const on = isOn(h.id);

  return (
    <div className="pg-focus-view">
      <div className="pg-reel-head">
        <button type="button" className="btn" onClick={onBack}>
          <Icon name="back" /> All highlights
        </button>

        <KindBadge kind={h.kind} />
        <h2 className="pg-h2">{kindTitle(h)}</h2>

        <span className="pg-muted">
          Round {h.round} &middot; {length(c.b - c.a)}
        </span>

        <span className="pg-spacer" />

        <IconButton
          name="prev"
          label="Previous highlight"
          disabled={i <= 0}
          onClick={() => onGo(list[i - 1].id)}
        />

        <IconButton
          name="next"
          label="Next highlight"
          disabled={i < 0 || i >= list.length - 1}
          onClick={() => onGo(list[i + 1].id)}
        />

        <button
          type="button"
          className={`btn ${on ? '' : 'btn-primary'}`}
          onClick={() => toggle(h.id)}
        >
          {on ? 'Remove from reel' : 'Add to reel'}
        </button>
      </div>

      <div className="pg-focus-body">
        <div className="pg-focus-prev">
          <div className="pg-fit">
            <FakePreview t={t} />
          </div>

          <Transport />
        </div>

        <aside className="pg-focus-kills">
          <h3 className="pg-h3">Kills</h3>

          <ol>
            {h.kills.map((k, n) => (
              <li key={k.id} data-now={t >= k.t - 0.2 && t < k.t + 1.5}>
                <button type="button" onClick={() => seek(k.t - 1.5)}>
                  <span className="pg-kn">{n + 1}</span>
                  <span className="pg-kv">{k.victim}</span>
                  <span className="pg-kw">{weaponName(k.weapon)}</span>
                  {k.hs && <u className="pg-hs">HS</u>}
                  <span className="pg-kt">{clock(k.t)}</span>
                </button>
              </li>
            ))}
          </ol>
        </aside>
      </div>

      <TrimBar h={h} />
    </div>
  );
}

function Tray({ onOpen, focus }: { onOpen: (id: string) => void; focus: string | null }) {
  const { enabled, highlights, move, toggle, clipOf } = usePg();
  const [drag, setDrag] = useState<number | null>(null);
  const [over, setOver] = useState<number | null>(null);
  const items = enabled
    .map((id) => highlights.find((h) => h.id === id))
    .filter((h): h is Highlight => !!h);

  return (
    <section className="pg-tray" aria-label="Reel">
      <div className="pg-tray-head">
        <b>Reel</b>
        <span className="pg-muted">drag to reorder</span>
      </div>

      {items.length === 0 ? (
        <p className="pg-tray-empty">Add highlights to build your reel.</p>
      ) : (
        <ol className="pg-tray-list">
          {items.map((h, i) => {
            const c = clipOf(h);

            return (
              <li
                key={h.id}
                className="pg-tray-item"
                draggable
                data-drag={drag === i}
                data-over={over === i && drag !== null && drag !== i}
                data-focus={focus === h.id}
                onDragStart={() => setDrag(i)}
                onDragOver={(e) => {
                  e.preventDefault();
                  setOver(i);
                }}
                onDrop={() => {
                  if (drag !== null) {
                    move(drag, i);
                  }

                  setDrag(null);
                  setOver(null);
                }}
                onDragEnd={() => {
                  setDrag(null);
                  setOver(null);
                }}
              >
                <span className="pg-tray-grip">
                  <Icon name="grip" />
                </span>

                <span className="pg-tray-n">{i + 1}</span>

                <button
                  type="button"
                  className="pg-tray-main"
                  onClick={() => onOpen(h.id)}
                  onKeyDown={(e) => {
                    if (e.altKey && e.key === 'ArrowLeft') {
                      move(i, i - 1);
                    }

                    if (e.altKey && e.key === 'ArrowRight') {
                      move(i, i + 1);
                    }
                  }}
                  title="Click to open, Alt+Arrow to reorder"
                >
                  <KindBadge kind={h.kind} />
                  <span>R{h.round}</span>
                  <span className="pg-muted">{length(c.b - c.a)}</span>
                </button>

                <button
                  type="button"
                  className="pg-tray-x"
                  aria-label={`Remove ${kindTitle(h)}`}
                  onClick={() => toggle(h.id)}
                >
                  <Icon name="close" />
                </button>
              </li>
            );
          })}
        </ol>
      )}

      <RenderBox compact />
    </section>
  );
}
