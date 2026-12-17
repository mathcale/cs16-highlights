import type { MatchResult } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Icon } from './Icon';

import { fileName, goHome, useStore } from '../store';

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

export function Toolbar({ match }: { match: MatchResult }) {
  const status = useStore((s) => s.saveStatus);
  const server = useStore((s) => s.demos.find((d) => d.path === s.selectedPath)?.server ?? '');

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
    </header>
  );
}
