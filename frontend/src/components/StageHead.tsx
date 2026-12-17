import type { MatchResult } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { clock } from '../format';
import { PRESETS, setMatch, setPlayer, setPreset, useStore } from '../store';

export function StageHead({ matches, match }: { matches: MatchResult[]; match: MatchResult }) {
  const matchIndex = useStore((s) => s.matchIndex);
  const player = useStore((s) => s.player);
  const preset = useStore((s) => s.preset);

  return (
    <div className="stage-head">
      <dl className="stats">
        <div>
          <dt>Rounds</dt>
          <dd>{(match.rounds ?? []).length}</dd>
        </div>

        <div>
          <dt>Kills</dt>
          <dd>{(match.kills ?? []).length}</dd>
        </div>

        <div>
          <dt>Highlights</dt>
          <dd>{(match.highlights ?? []).length}</dd>
        </div>

        <div>
          <dt>Length</dt>
          <dd>{clock(match.durationSeconds)}</dd>
        </div>
      </dl>

      <div className="stage-selects">
        {matches.length > 1 && (
          <label className="labeled">
            <span>Match</span>

            <select
              className="field"
              aria-label="Match"
              value={matchIndex}
              onChange={(e) => void setMatch(Number(e.target.value))}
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
            aria-label="Player"
            value={player === '' ? String(match.player.slot) : player}
            onChange={(e) => void setPlayer(e.target.value)}
          >
            {(match.players ?? []).map((p) => (
              <option key={p.slot} value={String(p.slot)}>
                {p.name}
              </option>
            ))}
          </select>
        </label>

        <label className="labeled">
          <span>Output</span>

          <select
            className="field"
            aria-label="Output"
            value={preset}
            onChange={(e) => setPreset(e.target.value)}
          >
            {PRESETS.map((p) => (
              <option key={p.id} value={p.id}>
                {p.label}
              </option>
            ))}
          </select>
        </label>
      </div>

      {!match.roundBased && <span className="stage-note">Not round based</span>}
    </div>
  );
}
