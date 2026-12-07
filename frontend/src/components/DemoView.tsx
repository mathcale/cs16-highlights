import { ClipPanel } from './ClipPanel';
import { Preview } from './Preview';
import { RenderPanel } from './RenderPanel';
import { Timeline } from './Timeline';

import { useStore, setMatch, setPlayer } from '../store';
import { clock } from '../format';

export function DemoView() {
  const analysis = useStore((s) => s.analysis);
  const path = useStore((s) => s.selectedPath);
  const matchIndex = useStore((s) => s.matchIndex);
  const player = useStore((s) => s.player);

  if (!path || analysis.status === 'idle') {
    return (
      <main className="main main-empty">
        <p className="empty-title">Pick a demo</p>
        <p className="note">Choose one from the library to find its highlights.</p>
      </main>
    );
  }

  if (analysis.status === 'loading') {
    return (
      <main className="main main-empty" aria-busy="true">
        <p className="empty-title">Reading the demo</p>
        <p className="note">Large demos take a few seconds.</p>
      </main>
    );
  }

  if (analysis.status === 'error') {
    return (
      <main className="main main-empty">
        <p className="empty-title">This demo could not be analyzed</p>
        <p className="note note-error">{analysis.message}</p>
      </main>
    );
  }

  const matches = analysis.result.matches ?? [];
  const match = matches[Math.min(matchIndex, matches.length - 1)];
  if (!match) {
    return (
      <main className="main main-empty">
        <p className="empty-title">No match found in this demo</p>
      </main>
    );
  }

  const players = match.players ?? [];
  const warnings = [...(analysis.result.warnings ?? []), ...(match.warnings ?? [])];
  const kills = (match.kills ?? []).length;
  const highlights = (match.highlights ?? []).length;
  const duration = match.durationSeconds;

  return (
    <main className="main">
      <section className="demo-head" aria-label="Demo">
        <div className="demo-head-main">
          <h2 className="demo-title">{match.map}</h2>

          <p className="demo-sub">
            {clock(duration)} &middot; {(match.rounds ?? []).length} rounds
            {!match.roundBased && ' (not round based)'}
          </p>
        </div>

        <dl className="stats">
          <div>
            <dt>Kills</dt>
            <dd>{kills}</dd>
          </div>

          <div>
            <dt>Highlights</dt>
            <dd>{highlights}</dd>
          </div>
        </dl>

        <div className="demo-head-controls">
          {matches.length > 1 && (
            <label className="labeled">
              <span>Match</span>

              <select
                className="field"
                value={matchIndex}
                onChange={(e) => setMatch(Number(e.target.value))}
              >
                {matches.map((m, i) => (
                  <option key={m.index} value={i}>
                    {m.map}
                  </option>
                ))}
              </select>
            </label>
          )}

          <label className="labeled">
            <span>Player</span>

            <select
              className="field"
              value={player === '' ? String(match.player.slot) : player}
              onChange={(e) => void setPlayer(e.target.value)}
            >
              {players.map((p) => (
                <option key={p.slot} value={String(p.slot)}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
        </div>

        {warnings.length > 0 && <p className="note note-warn">{warnings.join(' / ')}</p>}
      </section>

      <div className="stage">
        <Preview duration={duration} />
        <Timeline match={match} />
      </div>

      <aside className="side">
        <ClipPanel duration={duration} />
        <RenderPanel />
      </aside>
    </main>
  );
}
