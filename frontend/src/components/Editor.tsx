import { useEffect, useState } from 'react';

import { HighlightList } from './HighlightList';
import { Icon } from './Icon';
import { Inspector } from './Inspector';
import { Preview } from './Preview';
import { Timeline } from './Timeline';
import { Toolbar, ToolbarShell } from './Toolbar';

import { clock } from '../format';
import {
  dismissNotice,
  getState,
  reloadClips,
  removeClip,
  selectHighlight,
  useStore,
} from '../store';

const HEIGHT_KEY = 'cs16hl.timelineHeight';
const HEIGHT_MIN = 170;
const HEIGHT_KEY_STEP = 24;

function loadHeight(): number | null {
  const v = Number(localStorage.getItem(HEIGHT_KEY));

  return v >= HEIGHT_MIN ? v : null;
}

function typing(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLInputElement ||
    target instanceof HTMLTextAreaElement ||
    target instanceof HTMLSelectElement ||
    (target instanceof HTMLElement && target.isContentEditable)
  );
}

function Status({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="editor editor-status">
      <ToolbarShell />

      <main className="status" aria-busy={children === undefined}>
        <p className="empty-title">{title}</p>
        {children}
      </main>
    </div>
  );
}

export function Editor() {
  const analysis = useStore((s) => s.analysis);
  const matchIndex = useStore((s) => s.matchIndex);
  const clipsError = useStore((s) => s.clipsError);
  const starting = useStore((s) => s.render.starting);
  const notice = useStore((s) => s.render.notice);
  const [height, setHeight] = useState(loadHeight);

  useEffect(() => {
    if (height !== null) {
      localStorage.setItem(HEIGHT_KEY, String(Math.round(height)));
    }
  }, [height]);

  if (analysis.status === 'loading' || analysis.status === 'idle') {
    return (
      <Status title="Reading the demo">
        <p className="status-text">Large demos take a few seconds.</p>
      </Status>
    );
  }

  if (analysis.status === 'error') {
    return (
      <Status title="This demo could not be analyzed">
        <p className="status-text error">{analysis.message}</p>
      </Status>
    );
  }

  const matches = analysis.result.matches ?? [];
  const match = matches[Math.min(matchIndex, matches.length - 1)];

  if (!match) {
    return <Status title="No match found in this demo" />;
  }

  if (clipsError) {
    return (
      <Status title="The saved clips could not be read">
        <p className="status-text error">{clipsError}</p>
        <p className="status-text">Editing is off so the saved list is not overwritten.</p>

        <button type="button" className="btn" onClick={() => void reloadClips()}>
          Try again
        </button>
      </Status>
    );
  }

  const warnings = [...(analysis.result.warnings ?? []), ...(match.warnings ?? [])];

  const startResize = (e: React.PointerEvent<HTMLDivElement>) => {
    const y0 = e.clientY;
    const target = e.currentTarget;
    const h0 = target.nextElementSibling?.getBoundingClientRect().height ?? HEIGHT_MIN;
    target.setPointerCapture(e.pointerId);

    const move = (ev: PointerEvent) => {
      const max = window.innerHeight - 36 - 240;
      setHeight(Math.min(max, Math.max(HEIGHT_MIN, h0 + (y0 - ev.clientY))));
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

  return (
    <div
      className="editor"
      style={height === null ? undefined : ({ '--tl-h': `${height}px` } as React.CSSProperties)}
      {...(starting ? { inert: '' } : {})}
    >
      <Toolbar matches={matches} match={match} />
      <Shortcuts />

      {warnings.length > 0 && (
        <p className="strip" data-tip={warnings.join('\n')}>
          <Icon name="warning" />
          <span>{warnings.join(' / ')}</span>
        </p>
      )}

      {notice && (
        <p className="strip strip-error" role="alert">
          <Icon name="warning" />
          <span>{notice}</span>

          <button type="button" className="btn btn-quiet" onClick={dismissNotice}>
            Dismiss
          </button>
        </p>
      )}

      <div className="editor-top">
        <HighlightList match={match} />

        <section className="panel viewer-panel" aria-label="Viewer">
          <header className="panel-head">
            <h2 className="panel-title">Viewer</h2>

            <span className="panel-meta">
              {clock(match.durationSeconds)}, {(match.rounds ?? []).length} rounds,{' '}
              {(match.kills ?? []).length} kills
              {!match.roundBased && ', not round based'}
            </span>
          </header>

          <Preview duration={match.durationSeconds} />
        </section>

        <Inspector match={match} />
      </div>

      <div
        className="splitter"
        role="separator"
        aria-orientation="horizontal"
        aria-label="Resize the timeline"

        tabIndex={0}
        onPointerDown={startResize}
        onKeyDown={(e) => {
          const dir = e.key === 'ArrowUp' ? 1 : e.key === 'ArrowDown' ? -1 : 0;
          if (dir !== 0) {
            e.preventDefault();
            const now = e.currentTarget.nextElementSibling?.getBoundingClientRect().height;
            setHeight(Math.max(HEIGHT_MIN, (now ?? HEIGHT_MIN) + dir * HEIGHT_KEY_STEP));
          }
        }}
      />

      <Timeline match={match} />
    </div>
  );
}

function Shortcuts() {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const blocked = getState().render.starting;
      if (blocked || e.defaultPrevented || typing(e.target) || e.ctrlKey || e.metaKey || e.altKey) {
        return;
      }

      if (e.key === 'Delete' || e.key === 'Backspace') {
        const id = getState().selectedClipId;

        if (id) {
          e.preventDefault();
          removeClip(id);
        }
      } else if (e.key === 'Escape') {
        selectHighlight(null);
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, []);

  return null;
}
