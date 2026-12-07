import type { MatchResult } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Icon } from './Icon';

import { clock } from '../format';
import {
  PRESETS,
  fileName,
  goHome,
  setMatch,
  setPlayer,
  setPreset,
  startRender,
  totalSeconds,
  useStore,
} from '../store';

const STATUS_TEXT = {
  idle: '',
  saving: 'Saving',
  saved: 'Saved',
  error: 'Could not save',
};

export function ToolbarShell({ children }: { children?: React.ReactNode }) {
  const path = useStore((s) => s.selectedPath);

  return (
    <header className="toolbar">
      <button type="button" className="btn" onClick={() => void goHome()}>
        <Icon name="grid" />
        Projects
      </button>

      <h1 className="project-name">{path ? fileName(path) : ''}</h1>
      {children}
    </header>
  );
}

export function Toolbar({ matches, match }: { matches: MatchResult[]; match: MatchResult }) {
  const matchIndex = useStore((s) => s.matchIndex);
  const player = useStore((s) => s.player);
  const preset = useStore((s) => s.preset);
  const status = useStore((s) => s.saveStatus);
  const clips = useStore((s) => s.clips);
  const starting = useStore((s) => s.render.starting);
  const server = useStore((s) => s.demos.find((d) => d.path === s.selectedPath)?.server ?? '');
  const total = totalSeconds(clips);

  return (
    <header className="toolbar">
      <button type="button" className="btn" onClick={() => void goHome()}>
        <Icon name="grid" />
        Projects
      </button>

      <h1 className="project-name">
        {match.map}
        {server && <span className="project-server">{server}</span>}
      </h1>

      <span className={`save save-${status}`} role="status">
        {STATUS_TEXT[status]}
      </span>

      <span className="spacer" />

      {matches.length > 1 && (
        <label className="tb-field">
          <span>Match</span>

          <select
            className="field"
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

      <label className="tb-field">
        <span>Player</span>

        <select
          className="field"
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

      <label className="tb-field">
        <span>Output</span>

        <select className="field" value={preset} onChange={(e) => setPreset(e.target.value)}>
          {PRESETS.map((p) => (
            <option key={p.id} value={p.id}>
              {p.label}
            </option>
          ))}
        </select>
      </label>

      <button
        type="button"
        className="btn btn-primary"
        disabled={clips.length === 0 || starting}
        data-tip={
          clips.length === 0
            ? 'Add at least one clip to render'
            : `Render ${clips.length} ${clips.length === 1 ? 'clip' : 'clips'}, ${clock(total)}`
        }
        onClick={() => void startRender()}
      >
        Render
      </button>
    </header>
  );
}
