import { useEffect, useMemo, useRef, useState } from 'react';

import {
  DemoChip,
  FakePreview,
  Icon,
  IconButton,
  KillPips,
  KindBadge,
  RenderBox,
  Transport,
  kindTitle,
} from '../parts';

import { clock, weaponName } from '../../format';
import type { Round } from '../mock';
import { usePg, useTime } from '../state';

type Filter = 'all' | 'kills' | 'hl' | 'won' | 'lost';

export function Rounds() {
  const { detail, highlights, sel, select, seekRound } = useRoundsApi();
  const [filter, setFilter] = useState<Filter>('all');
  const [mode, setMode] = useState<'list' | 'heat'>('list');
  const [n, setN] = useState(() => sel?.round ?? 1);
  const listRef = useRef<HTMLUListElement>(null);
  const { t } = useTime();

  const rows = useMemo(
    () =>
      detail.rounds.filter((r) => {
        switch (filter) {
          case 'kills':
            return r.kills.length > 0;
          case 'hl':
            return !!r.hl || highlights.some((h) => h.round === r.n);
          case 'won':
            return r.won;
          case 'lost':
            return !r.won;
          default:
            return true;
        }
      }),
    [detail, filter, highlights],
  );

  const round = detail.rounds[n - 1];
  const hl = highlights.find((h) => h.round === n);

  const pick = (r: Round) => {
    setN(r.n);
    const h = highlights.find((x) => x.round === r.n);
    if (h) {
      select(h.id);
    } else {
      select(null);
      seekRound(r);
    }
  };

  useEffect(() => {
    listRef.current?.querySelector('[data-sel="true"]')?.scrollIntoView({ block: 'center' });
    // Scroll when the selection or the filter changes, not on every row render.
  }, [n, filter, mode]);

  const step = (d: number) => {
    const i = rows.findIndex((r) => r.n === n);
    const next = rows[Math.min(rows.length - 1, Math.max(0, i + d))];
    if (next) {
      pick(next);
    }
  };

  const kills = detail.kills.length;
  const withKills = detail.rounds.filter((r) => r.kills.length > 0).length;
  const counts: Record<Filter, number> = {
    all: detail.rounds.length,
    kills: withKills,
    hl: highlights.length,
    won: detail.rounds.filter((r) => r.won).length,
    lost: detail.rounds.filter((r) => !r.won).length,
  };

  const labels: [Filter, string][] = [
    ['all', 'All'],
    ['kills', 'With kills'],
    ['hl', 'Highlights'],
    ['won', 'Won'],
    ['lost', 'Lost'],
  ];

  return (
    <div className="pg-rounds">
      <section className="pg-rounds-list" aria-label="Rounds">
        <div className="pg-rounds-head">
          <DemoChip />

          <div className="pg-seg" role="group" aria-label="View">
            <button type="button" aria-pressed={mode === 'list'} onClick={() => setMode('list')}>
              List
            </button>

            <button type="button" aria-pressed={mode === 'heat'} onClick={() => setMode('heat')}>
              Heatmap
            </button>
          </div>
        </div>

        <div className="pg-chips" role="group" aria-label="Round filter">
          {labels.map(([f, label]) => (
            <button key={f} type="button" aria-pressed={filter === f} onClick={() => setFilter(f)}>
              {label} <span>{counts[f]}</span>
            </button>
          ))}
        </div>

        {mode === 'list' ? (
          <ul
            className="pg-rlist"
            ref={listRef}
            tabIndex={0}
            onKeyDown={(e) => {
              if (e.key === 'ArrowDown') {
                e.preventDefault();
                step(1);
              } else if (e.key === 'ArrowUp') {
                e.preventDefault();
                step(-1);
              }
            }}
          >
            {rows.map((r) => {
              const h = highlights.find((x) => x.round === r.n);

              return (
                <li key={r.n}>
                  <button
                    type="button"
                    className="pg-rrow"
                    data-sel={r.n === n}
                    data-won={r.won}
                    data-empty={r.kills.length === 0}
                    onClick={() => pick(r)}
                  >
                    <span className="pg-rrow-n">{r.n}</span>
                    <span className="pg-rrow-time">{clock(r.start)}</span>

                    <span className="pg-side" data-side={r.side}>
                      {r.side}
                    </span>

                    <span className="pg-result" data-won={r.won} title={r.won ? 'Won' : 'Lost'} />
                    <KillPips kills={r.kills} />
                    <span className="pg-spacer" />
                    {h && <KindBadge kind={h.kind} />}
                  </button>
                </li>
              );
            })}
          </ul>
        ) : (
          <div className="pg-heat">
            {rows.map((r) => (
              <button
                key={r.n}
                type="button"
                className="pg-cell"
                data-sel={r.n === n}
                data-won={r.won}
                data-k={Math.min(5, r.kills.length)}
                data-hl={highlights.some((h) => h.round === r.n)}
                title={`Round ${r.n}: ${r.kills.length} kills, ${r.won ? 'won' : 'lost'}`}
                onClick={() => pick(r)}
              >
                {r.n}
              </button>
            ))}
          </div>
        )}

        <p className="pg-rounds-foot">
          {rows.length} of {detail.rounds.length} rounds &middot; {kills} kills in {withKills}{' '}
          rounds
        </p>
      </section>

      <section className="pg-rounds-detail" aria-label="Round">
        {round && (
          <>
            <div className="pg-rounds-title">
              <h2 className="pg-h2">Round {round.n}</h2>

              <span className="pg-side" data-side={round.side}>
                {round.side}
              </span>

              <span className="pg-badge-result" data-won={round.won}>
                {round.won ? 'Won' : 'Lost'}
              </span>

              {hl && <KindBadge kind={hl.kind} />}

              <span className="pg-muted">
                {clock(round.start)} to {clock(round.end)}
              </span>

              <span className="pg-spacer" />
              <IconButton name="up" label="Previous round" onClick={() => step(-1)} />
              <IconButton name="down" label="Next round" onClick={() => step(1)} />
            </div>

            <div className="pg-fit">
              <FakePreview t={t} />
            </div>

            <Transport />

            <div className="pg-rounds-cols">
              <div>
                <h3 className="pg-h3">Kills in this round</h3>

                {round.kills.length === 0 ? (
                  <p className="pg-muted">No kills for the player.</p>
                ) : (
                  <ol className="pg-klist">
                    {round.kills.map((k, i) => (
                      <li key={k.id}>
                        <JumpKill k={k} i={i} />
                      </li>
                    ))}
                  </ol>
                )}
              </div>

              <div className="pg-rounds-actions">
                <ClipAction n={round.n} />

                {hl && (
                  <p className="pg-muted">
                    {kindTitle(hl)}, score {hl.score}
                  </p>
                )}

                <RenderBox compact />
              </div>
            </div>
          </>
        )}
      </section>
    </div>
  );
}

function useRoundsApi() {
  const pg = usePg();
  const { seek } = useTime();

  return { ...pg, seekRound: (r: Round) => seek(r.start) };
}

function JumpKill({ k, i }: { k: Round['kills'][number]; i: number }) {
  const { t, seek } = useTime();

  return (
    <button
      type="button"
      data-now={t >= k.t - 0.2 && t < k.t + 1.5}
      onClick={() => seek(k.t - 1.5)}
    >
      <span className="pg-kn">{i + 1}</span>
      <span className="pg-kv">{k.victim}</span>
      <span className="pg-kw">{weaponName(k.weapon)}</span>
      {k.hs && <u className="pg-hs">HS</u>}
      <span className="pg-kt">{clock(k.t)}</span>
    </button>
  );
}

function ClipAction({ n }: { n: number }) {
  const { highlights, isOn, toggle, addClip } = usePg();
  const h = highlights.find((x) => x.round === n);
  if (!h) {
    return (
      <button type="button" className="btn" onClick={() => addClip(n)}>
        <Icon name="plus" /> Make a clip from this round
      </button>
    );
  }

  const on = isOn(h.id);

  return (
    <button type="button" className={`btn ${on ? '' : 'btn-primary'}`} onClick={() => toggle(h.id)}>
      <Icon name={on ? 'check' : 'plus'} /> {on ? 'In the render' : 'Add to the render'}
    </button>
  );
}
