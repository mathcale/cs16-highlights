import { useCallback, useMemo, useRef, useState, type ReactNode } from 'react';

import type {
  DemoSummary,
  ProjectDTO,
} from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { ConfirmRemove } from './ConfirmRemove';
import { DataTable, type Column } from './DataTable';
import { Icon } from './Icon';

import { clock, date, size } from '../format';
import {
  chooseDemo,
  chooseFolder,
  fileName,
  isDuplicateClick,
  openDemo,
  refreshProjects,
  scan,
  setHomeTab,
  useStore,
} from '../store';

type ProjectRow = {
  project: ProjectDTO;
  demo: DemoSummary | undefined;
  name: string;
  server: string;
  file: string;
};

type DemoRow = { demo: DemoSummary; project: ProjectDTO | undefined };

const matches = (q: string, ...parts: string[]) =>
  parts.join(' ').toLowerCase().includes(q.trim().toLowerCase());

function Skeleton({ rows }: { rows: number }) {
  return (
    <div className="skeleton" aria-hidden="true">
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="skeleton-row">
          <span style={{ width: `${14 + ((i * 7) % 9)}%` }} />
          <span style={{ width: `${22 + ((i * 11) % 17)}%` }} />
          <span style={{ width: '9%' }} />
        </div>
      ))}
    </div>
  );
}

function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      <p className="empty-title">{title}</p>
      {children}
    </div>
  );
}

function clipsText(n: number): string {
  return `${n} ${n === 1 ? 'clip' : 'clips'}`;
}

function ProjectsPane({ query }: { query: string }) {
  const projects = useStore((s) => s.projects);
  const status = useStore((s) => s.projectsStatus);
  const error = useStore((s) => s.projectsError);
  const demos = useStore((s) => s.demos);
  const [selected, setSelected] = useState<string | null>(null);
  const [removing, setRemoving] = useState<ProjectRow | null>(null);

  const rows = useMemo<ProjectRow[]>(() => {
    const byPath = new Map(demos.map((d) => [d.path, d]));

    return projects.map((project) => {
      const demo = byPath.get(project.demoPath);
      const file = fileName(project.demoPath);

      return { project, demo, name: demo?.map || file, server: demo?.server ?? '', file };
    });
  }, [projects, demos]);

  const shown = useMemo(
    () => (query ? rows.filter((r) => matches(query, r.name, r.server, r.file)) : rows),
    [rows, query],
  );

  const columns = useMemo<Column<ProjectRow>[]>(
    () => [
      { key: 'name', label: 'Map', width: '18%', sort: (r) => r.name, cell: (r) => r.name },
      {
        key: 'server',
        label: 'Server',
        width: '28%',
        sort: (r) => r.server,
        cell: (r) => r.server || <span className="dim">-</span>,
      },
      {
        key: 'file',
        label: 'Demo',
        width: '22%',
        sort: (r) => r.file,
        cell: (r) => (
          <span className="cell">
            <span className="cell-text">{r.file}</span>
            {r.project.missing && <span className="tag tag-danger">Missing</span>}
          </span>
        ),
      },
      {
        key: 'clips',
        label: 'Clips',
        width: '6rem',
        numeric: true,
        sort: (r) => r.project.clips,
        cell: (r) => r.project.clips,
      },
      {
        key: 'length',
        label: 'Video length',
        width: '7rem',
        numeric: true,
        sort: (r) => r.project.totalSeconds,
        cell: (r) => (r.project.totalSeconds > 0 ? clock(r.project.totalSeconds) : '-'),
      },
      {
        key: 'edited',
        label: 'Last edited',
        width: '10.5rem',
        numeric: true,
        sort: (r) => r.project.savedAt,
        cell: (r) => (r.project.savedAt > 0 ? date(r.project.savedAt) : '-'),
      },
    ],
    [],
  );

  const open = useCallback((r: ProjectRow) => {
    if (r.project.missing || isDuplicateClick(`open-${r.project.demoPath}`, performance.now())) {
      return;
    }

    void openDemo(r.project.demoPath);
  }, []);

  const current = rows.find((r) => r.project.demoPath === selected);

  let body: ReactNode;
  if (status === 'loading' && projects.length === 0) {
    body = <Skeleton rows={6} />;
  } else if (status === 'error') {
    body = (
      <Empty title="The projects could not be read">
        <p className="empty-text error">{error}</p>

        <button type="button" className="btn" onClick={() => void refreshProjects()}>
          Try again
        </button>
      </Empty>
    );
  } else if (rows.length === 0) {
    body = (
      <Empty title="No projects yet">
        <p className="empty-text">A project is created when you open a demo.</p>

        <button type="button" className="btn btn-primary" onClick={() => setHomeTab('demos')}>
          Browse demos
        </button>
      </Empty>
    );
  } else if (shown.length === 0) {
    body = <Empty title={`No project matches "${query.trim()}"`} />;
  } else {
    body = (
      <DataTable
        label="Projects"
        rows={shown}
        columns={columns}
        rowKey={(r) => r.project.demoPath}
        selected={selected}
        onSelect={setSelected}
        onOpen={open}
        onRemove={setRemoving}
        rowState={(r) => (r.project.missing ? 'missing' : undefined)}
        initialSort={{ key: 'edited', desc: true }}
      />
    );
  }

  return (
    <>
      <div className="home-body">{body}</div>

      <footer className="home-foot">
        <p className="home-count">
          {rows.length === 0 ? '' : `${rows.length} ${rows.length === 1 ? 'project' : 'projects'}`}
        </p>

        <button
          type="button"
          className="btn"
          disabled={!current}
          onClick={() => current && setRemoving(current)}
        >
          Remove project
        </button>

        <button
          type="button"
          className="btn btn-primary"
          disabled={!current || current.project.missing}
          data-tip={current?.project.missing ? 'The demo file is missing' : undefined}
          onClick={() => current && open(current)}
        >
          Open project
        </button>
      </footer>

      <ConfirmRemove row={removing} onClose={() => setRemoving(null)} />
    </>
  );
}

function DemosPane({ query }: { query: string }) {
  const dir = useStore((s) => s.dir);
  const demos = useStore((s) => s.demos);
  const projects = useStore((s) => s.projects);
  const scanning = useStore((s) => s.scanning);
  const scanError = useStore((s) => s.scanError);
  const [selected, setSelected] = useState<string | null>(null);

  const rows = useMemo<DemoRow[]>(() => {
    const byPath = new Map(projects.map((p) => [p.demoPath, p]));

    return demos.map((demo) => ({ demo, project: byPath.get(demo.path) }));
  }, [demos, projects]);

  const shown = useMemo(
    () =>
      query ? rows.filter((r) => matches(query, r.demo.map, r.demo.server, r.demo.name)) : rows,
    [rows, query],
  );

  const columns = useMemo<Column<DemoRow>[]>(
    () => [
      {
        key: 'map',
        label: 'Map',
        width: '16%',
        sort: (r) => r.demo.map,
        cell: (r) => r.demo.map || <span className="dim">unknown</span>,
      },
      {
        key: 'server',
        label: 'Server',
        width: '26%',
        sort: (r) => r.demo.server,
        cell: (r) => r.demo.server || <span className="dim">-</span>,
      },
      {
        key: 'name',
        label: 'Demo',
        width: '20%',
        sort: (r) => r.demo.name,
        cell: (r) => (
          <span className="cell">
            <span className="cell-text">{r.demo.name}</span>
            {r.demo.truncated && <span className="tag">Truncated</span>}
            {r.demo.error && <span className="tag tag-danger">Unreadable</span>}
          </span>
        ),
      },
      {
        key: 'length',
        label: 'Length',
        width: '6rem',
        numeric: true,
        sort: (r) => r.demo.durationSeconds,
        cell: (r) => (r.demo.durationSeconds > 0 ? clock(r.demo.durationSeconds) : '-'),
      },
      {
        key: 'size',
        label: 'Size',
        width: '6.5rem',
        numeric: true,
        sort: (r) => r.demo.size,
        cell: (r) => size(r.demo.size),
      },
      {
        key: 'modified',
        label: 'Modified',
        width: '10.5rem',
        numeric: true,
        sort: (r) => r.demo.modTime,
        cell: (r) => date(r.demo.modTime),
      },
      {
        key: 'project',
        label: 'Project',
        width: '7rem',
        sort: (r) => r.project?.clips ?? -1,
        cell: (r) => (r.project ? clipsText(r.project.clips) : <span className="dim">None</span>),
      },
    ],
    [],
  );

  const open = useCallback((r: DemoRow) => {
    if (!isDuplicateClick(`open-${r.demo.path}`, performance.now())) {
      void openDemo(r.demo.path);
    }
  }, []);

  const current = rows.find((r) => r.demo.path === selected);

  let body: ReactNode;
  if (scanError) {
    body = (
      <Empty title="The folder could not be scanned">
        <p className="empty-text error">{scanError}</p>

        <button type="button" className="btn" onClick={() => void chooseFolder()}>
          Choose another folder
        </button>
      </Empty>
    );
  } else if (scanning && demos.length === 0) {
    body = <Skeleton rows={8} />;
  } else if (demos.length === 0) {
    body = (
      <Empty title={dir ? 'No demos in this folder' : 'No demo folder chosen'}>
        <p className="empty-text">{dir || 'Choose the folder where your .dem files are.'}</p>

        <div className="empty-actions">
          <button type="button" className="btn btn-primary" onClick={() => void chooseFolder()}>
            Choose folder
          </button>

          <button type="button" className="btn" onClick={() => void chooseDemo()}>
            Open file
          </button>
        </div>
      </Empty>
    );
  } else if (shown.length === 0) {
    body = <Empty title={`No demo matches "${query.trim()}"`} />;
  } else {
    body = (
      <DataTable
        label="Demos"
        rows={shown}
        columns={columns}
        rowKey={(r) => r.demo.path}
        selected={selected}
        onSelect={setSelected}
        onOpen={open}
        initialSort={{ key: 'modified', desc: true }}
      />
    );
  }

  const resume = current?.project !== undefined;

  return (
    <>
      <div className="home-sub">
        <button
          type="button"
          className="btn home-folder"
          data-tip={dir ? `${dir}\nChange the demo folder` : 'Choose the demo folder'}
          disabled={scanning}
          onClick={() => void chooseFolder()}
        >
          <Icon name="folder" />

          <span className="home-folder-path">
            <bdo dir="ltr">{dir || 'Choose folder'}</bdo>
          </span>
        </button>

        <button type="button" className="btn" onClick={() => void chooseDemo()}>
          Open file
        </button>

        <button
          type="button"
          className="btn btn-icon"
          aria-label={scanning ? 'Scanning' : 'Rescan the folder'}
          data-tip={scanning ? 'Scanning' : 'Rescan the folder'}
          disabled={scanning}
          onClick={() => void scan()}
        >
          <Icon name="rescan" className={scanning ? 'spin' : undefined} />
        </button>
      </div>

      <div className="home-body">{body}</div>

      <footer className="home-foot">
        <p className="home-count">
          {scanning
            ? 'Scanning'
            : demos.length === 0
              ? ''
              : `${shown.length} of ${demos.length} demos`}
        </p>

        <p className="home-hint">
          {current && resume
            ? 'This demo already has a project. Opening it resumes the project.'
            : ''}
        </p>

        <button
          type="button"
          className="btn btn-primary"
          disabled={!current}
          onClick={() => current && open(current)}
        >
          {resume ? 'Resume project' : 'Create project'}
        </button>
      </footer>
    </>
  );
}

export function Home() {
  const tab = useStore((s) => s.homeTab);
  const count = useStore((s) => s.projects.length);
  const [queries, setQueries] = useState({ projects: '', demos: '' });
  const inputRef = useRef<HTMLInputElement>(null);
  const query = queries[tab];

  const tabButton = (id: 'projects' | 'demos', text: string) => (
    <button
      type="button"
      role="tab"
      className="tab"
      aria-selected={tab === id}
      onClick={() => setHomeTab(id)}
    >
      {text}
    </button>
  );

  return (
    <div className="home">
      <header className="toolbar">
        <h1 className="app-name">CS 1.6 Highlights</h1>

        <div className="tabs" role="tablist" aria-label="Home">
          {tabButton('projects', count > 0 ? `Projects (${count})` : 'Projects')}
          {tabButton('demos', 'New project')}
        </div>

        <span className="spacer" />

        <label className="search">
          <Icon name="search" />

          <input
            ref={inputRef}
            type="search"
            className="field"
            placeholder={tab === 'projects' ? 'Filter projects' : 'Filter demos'}
            aria-label="Filter"
            value={query}
            onChange={(e) => setQueries({ ...queries, [tab]: e.target.value })}
            onKeyDown={(e) => {
              if (e.key === 'ArrowDown') {
                e.preventDefault();
                document.querySelector<HTMLElement>('.table-wrap')?.focus();
              }
            }}
          />
        </label>
      </header>

      {tab === 'projects' ? <ProjectsPane query={query} /> : <DemosPane query={query} />}
    </div>
  );
}
