import { useMemo, useState } from 'react';

import { KindBadge, kindText } from '../parts';

import { clock, date, kindLabel, size } from '../../format';
import { LIBRARY, buildDetail, type Demo } from '../mock';
import { useShell } from '../state';

const MULTI = [
  { key: 'k2', label: '2K', tone: '#46515f' },
  { key: 'k3', label: '3K', tone: '#6f7f92' },
  { key: 'k4', label: '4K', tone: '#d79a3d' },
  { key: 'k5', label: 'ACE', tone: 'var(--accent)' },
] as const;

const day = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short' });

function kd(d: { kills: number; deaths: number }): number {
  return d.kills / Math.max(1, d.deaths);
}

export function Dashboard() {
  const { demoId, setDemoId, setConcept } = useShell();
  const [map, setMap] = useState('all');
  const [last, setLast] = useState(0);
  const [sort, setSort] = useState<'date' | 'kd' | 'hs' | 'hl'>('date');
  const [hover, setHover] = useState<Demo | null>(null);

  const maps = useMemo(() => [...new Set(LIBRARY.map((d) => d.map))].sort(), []);
  const demos = useMemo(() => {
    let list = LIBRARY.filter((d) => map === 'all' || d.map === map).sort(
      (a, b) => a.date - b.date,
    );

    if (last > 0) {
      list = list.slice(-last);
    }

    return list;
  }, [map, last]);

  const sum = (f: (d: Demo) => number) => demos.reduce((n, d) => n + f(d), 0);
  const kills = sum((d) => d.kills);
  const deaths = sum((d) => d.deaths);
  const hs = kills ? sum((d) => d.hsPct * d.kills) / kills : 0;
  const hl = sum((d) => d.hls.length);
  const hours = sum((d) => d.duration) / 3600;
  const multi = sum((d) => d.multi.k3 + d.multi.k4 + d.multi.k5);

  const byMap = useMemo(() => {
    const m = new Map<string, Demo[]>();

    for (const d of demos) {
      m.set(d.map, [...(m.get(d.map) ?? []), d]);
    }

    return [...m.entries()].sort((a, b) => b[1].length - a[1].length);
  }, [demos]);

  const table = useMemo(() => {
    const list = demos.slice();
    const key = {
      date: (d: Demo) => d.date,
      kd: (d: Demo) => kd(d),
      hs: (d: Demo) => d.hsPct,
      hl: (d: Demo) => d.hls.length,
    }[sort];

    return list.sort((a, b) => key(b) - key(a));
  }, [demos, sort]);

  const open = (id: string) => {
    setDemoId(id);
    setConcept('reel');
  };

  return (
    <div className="pg-dash">
      <header className="pg-dash-head">
        <div>
          <h2 className="pg-h2">Library overview</h2>

          <p className="pg-muted">
            {demos.length} demos &middot; {hours.toFixed(1)} h played
          </p>
        </div>

        <span className="pg-spacer" />

        <label className="labeled">
          <span>Map</span>

          <select className="field" value={map} onChange={(e) => setMap(e.target.value)}>
            <option value="all">All maps</option>

            {maps.map((m) => (
              <option key={m}>{m}</option>
            ))}
          </select>
        </label>

        <label className="labeled">
          <span>Range</span>

          <select className="field" value={last} onChange={(e) => setLast(Number(e.target.value))}>
            <option value={0}>Everything</option>
            <option value={20}>Last 20 demos</option>
            <option value={10}>Last 10 demos</option>
            <option value={5}>Last 5 demos</option>
          </select>
        </label>
      </header>

      <div className="pg-kpis">
        <Kpi
          label="K/D"
          value={(kills / Math.max(1, deaths)).toFixed(2)}
          sub={`${kills} / ${deaths}`}
        />

        <Kpi label="Headshots" value={`${hs.toFixed(0)}%`} sub="of kills" />

        <Kpi
          label="3K or better"
          value={String(multi)}
          sub={`${(multi / Math.max(1, demos.length)).toFixed(1)} per demo`}
        />

        <Kpi label="Highlights" value={String(hl)} sub="found" accent />
      </div>

      <div className="pg-dash-grid">
        <div className="pg-dash-col">
          <section className="pg-card-box" aria-label="K/D over time">
            <ChartHead
              title="K/D per demo"
              readout={
                hover
                  ? `${day.format(hover.date * 1000)} ${hover.map}: ${kd(hover).toFixed(2)}`
                  : 'oldest to newest'
              }
            />

            <Line demos={demos} current={demoId} onHover={setHover} onPick={setDemoId} />
          </section>

          <section className="pg-card-box" aria-label="Headshot percentage">
            <ChartHead
              title="Headshot %"
              readout={
                hover
                  ? `${day.format(hover.date * 1000)} ${hover.map}: ${hover.hsPct}%`
                  : 'per demo'
              }
            />

            <Bars demos={demos} current={demoId} onHover={setHover} onPick={setDemoId} />
          </section>

          <section className="pg-card-box" aria-label="Multi-kills">
            <ChartHead
              title="Multi-kills per demo"
              readout={
                <span className="pg-legend">
                  {MULTI.map((m) => (
                    <span key={m.key}>
                      <i style={{ background: m.tone }} />
                      {m.label}
                    </span>
                  ))}
                </span>
              }
            />

            <Stacked demos={demos} current={demoId} onHover={setHover} onPick={setDemoId} />
          </section>

          <section className="pg-card-box" aria-label="Demos">
            <div className="pg-chart-head">
              <h3 className="pg-h3">Demos</h3>

              <div className="pg-seg" role="group" aria-label="Sort demos">
                {(
                  [
                    ['date', 'Newest'],
                    ['kd', 'K/D'],
                    ['hs', 'HS%'],
                    ['hl', 'Highlights'],
                  ] as const
                ).map(([k, label]) => (
                  <button
                    key={k}
                    type="button"
                    aria-pressed={sort === k}
                    onClick={() => setSort(k)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            <div className="pg-table-wrap">
              <table className="pg-table">
                <thead>
                  <tr>
                    <th>Map</th>
                    <th className="pg-hide-s">Server</th>
                    <th>Date</th>
                    <th className="pg-hide-s">Length</th>
                    <th className="pg-hide-s">Size</th>
                    <th>K/D</th>
                    <th>HS</th>
                    <th>HL</th>
                    <th />
                  </tr>
                </thead>

                <tbody>
                  {table.map((d) => (
                    <tr key={d.id} data-cur={d.id === demoId}>
                      <td>{d.map}</td>
                      <td className="pg-hide-s pg-trunc">{d.server}</td>
                      <td>{date(d.date)}</td>
                      <td className="pg-hide-s">{clock(d.duration)}</td>
                      <td className="pg-hide-s">{size(d.size)}</td>
                      <td>{kd(d).toFixed(2)}</td>
                      <td>{d.hsPct}%</td>
                      <td>{d.hls.length}</td>

                      <td>
                        <button type="button" className="btn" onClick={() => open(d.id)}>
                          Open
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        </div>

        <aside className="pg-dash-col" aria-label="Highlights by map">
          <section className="pg-card-box">
            <h3 className="pg-h3">Per map</h3>

            <table className="pg-table pg-table-map">
              <thead>
                <tr>
                  <th>Map</th>
                  <th>Demos</th>
                  <th>K/D</th>
                  <th>HS</th>
                </tr>
              </thead>

              <tbody>
                {byMap.map(([m, ds]) => {
                  const k = ds.reduce((n, d) => n + d.kills, 0);
                  const de = ds.reduce((n, d) => n + d.deaths, 0);
                  const h = ds.reduce((n, d) => n + d.hsPct * d.kills, 0) / Math.max(1, k);

                  return (
                    <tr key={m}>
                      <td>{m}</td>
                      <td>{ds.length}</td>
                      <td>{(k / Math.max(1, de)).toFixed(2)}</td>
                      <td>{h.toFixed(0)}%</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </section>

          <section className="pg-card-box">
            <h3 className="pg-h3">Best highlights by map</h3>

            {byMap.map(([m, ds], i) => (
              <MapGroup key={m} map={m} demos={ds} open={i < 2} onOpen={open} />
            ))}
          </section>
        </aside>
      </div>
    </div>
  );
}

function Kpi({
  label,
  value,
  sub,
  accent,
}: {
  label: string;
  value: string;
  sub: string;
  accent?: boolean;
}) {
  return (
    <div className="pg-kpi" data-accent={accent}>
      <span>{label}</span>
      <b>{value}</b>
      <em>{sub}</em>
    </div>
  );
}

function ChartHead({ title, readout }: { title: string; readout: React.ReactNode }) {
  return (
    <div className="pg-chart-head">
      <h3 className="pg-h3">{title}</h3>
      <span className="pg-muted pg-readout-line">{readout}</span>
    </div>
  );
}

interface ChartProps {
  demos: Demo[];
  current: string;
  onHover: (d: Demo | null) => void;
  onPick: (id: string) => void;
}

const W = 600;
const H = 120;

function Line({ demos, current, onHover, onPick }: ChartProps) {
  const vals = demos.map(kd);
  const max = Math.max(2, ...vals);
  const x = (i: number) => (demos.length < 2 ? W / 2 : 10 + (i / (demos.length - 1)) * (W - 20));
  const y = (v: number) => H - 8 - (v / max) * (H - 16);
  const pts = vals.map((v, i) => `${x(i)},${y(v)}`).join(' ');

  return (
    <div className="pg-chart" onPointerLeave={() => onHover(null)}>
      <span className="pg-axis pg-axis-top">{max.toFixed(1)}</span>

      <svg
        viewBox={`0 0 ${W} ${H}`}
        preserveAspectRatio="none"
        role="img"
        aria-label="K/D per demo"
      >
        <line x1="0" x2={W} y1={y(1)} y2={y(1)} className="pg-ref" />
        <polyline points={pts} className="pg-line" />

        {demos.map((d, i) => (
          <circle
            key={d.id}
            cx={x(i)}
            cy={y(vals[i])}
            r="4.5"
            data-cur={d.id === current}
            className="pg-dot"
            onPointerEnter={() => onHover(d)}
            onClick={() => onPick(d.id)}
          />
        ))}
      </svg>

      <span
        className="pg-axis pg-axis-ref"
        style={{ bottom: `${(((1 / max) * (H - 16) + 8) / H) * 100}%` }}
      >
        1.0
      </span>
    </div>
  );
}

function Bars({ demos, current, onHover, onPick }: ChartProps) {
  return (
    <div className="pg-chart pg-bars" onPointerLeave={() => onHover(null)}>
      <span className="pg-axis pg-axis-top">100%</span>

      {demos.map((d) => (
        <button
          key={d.id}
          type="button"
          className="pg-bar-col"
          data-cur={d.id === current}
          aria-label={`${d.map} ${d.hsPct}%`}
          onPointerEnter={() => onHover(d)}
          onFocus={() => onHover(d)}
          onClick={() => onPick(d.id)}
        >
          <i style={{ height: `${d.hsPct}%` }} />
        </button>
      ))}
    </div>
  );
}

function Stacked({ demos, current, onHover, onPick }: ChartProps) {
  const max = Math.max(4, ...demos.map((d) => d.multi.k2 + d.multi.k3 + d.multi.k4 + d.multi.k5));

  return (
    <div className="pg-chart pg-bars" onPointerLeave={() => onHover(null)}>
      <span className="pg-axis pg-axis-top">{max}</span>

      {demos.map((d) => (
        <button
          key={d.id}
          type="button"
          className="pg-bar-col pg-stack"
          data-cur={d.id === current}
          aria-label={`${d.map} multi-kills`}
          onPointerEnter={() => onHover(d)}
          onFocus={() => onHover(d)}
          onClick={() => onPick(d.id)}
        >
          {MULTI.slice()
            .reverse()
            .map((m) => (
              <i
                key={m.key}
                style={{ height: `${(d.multi[m.key] / max) * 100}%`, background: m.tone }}
              />
            ))}
        </button>
      ))}
    </div>
  );
}

function MapGroup({
  map,
  demos,
  open,
  onOpen,
}: {
  map: string;
  demos: Demo[];
  open: boolean;
  onOpen: (id: string) => void;
}) {
  const items = useMemo(
    () =>
      demos
        .flatMap((d) => buildDetail(d).highlights.map((h) => ({ d, h })))
        .sort((a, b) => b.h.score - a.h.score)
        .slice(0, 6),
    [demos],
  );

  return (
    <details className="pg-group" open={open}>
      <summary>
        <span>{map}</span>
        <span className="pg-muted">{demos.reduce((n, d) => n + d.hls.length, 0)} highlights</span>
      </summary>

      <ul>
        {items.map(({ d, h }) => (
          <li key={h.id}>
            <button type="button" onClick={() => onOpen(d.id)} title={kindLabel(h.kind)}>
              <KindBadge kind={h.kind} />
              <span>{kindText(h.kind) === 'CLIP' ? 'Clip' : h.note}</span>
              <span className="pg-muted">{day.format(d.date * 1000)}</span>
              <span className="pg-score">{h.score}</span>
            </button>
          </li>
        ))}
      </ul>
    </details>
  );
}
