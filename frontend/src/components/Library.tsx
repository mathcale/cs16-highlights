import { useMemo } from "react";
import { date, clock, size } from "../format";
import { chooseDemo, chooseFolder, openDemo, scan, setFilter, useStore } from "../store";

export function Library() {
  const dir = useStore((s) => s.dir);
  const demos = useStore((s) => s.demos);
  const scanning = useStore((s) => s.scanning);
  const scanError = useStore((s) => s.scanError);
  const filter = useStore((s) => s.filter);
  const selected = useStore((s) => s.selectedPath);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return demos;
    return demos.filter((d) => `${d.map} ${d.server} ${d.name}`.toLowerCase().includes(q));
  }, [demos, filter]);

  return (
    <aside className="library" id="library" aria-label="Demo library">
      <div className="library-head">
        <div className="library-title">
          <h1>Demos</h1>
          <button
            type="button"
            className="btn btn-icon"
            aria-label={scanning ? "Scanning" : "Rescan"}
            data-tip={scanning ? "Scanning" : "Rescan the folder"}
            disabled={scanning}
            onClick={() => void scan()}
          >
            <svg viewBox="0 0 16 16" aria-hidden="true" className={scanning ? "spin" : undefined}>
              <path d="M13 8a5 5 0 1 1-1.5-3.6M13 2.5v2.5h-2.5" />
            </svg>
          </button>
        </div>
        <div className="library-source">
          <button
            type="button"
            className="btn folder"
            data-tip={dir ? `${dir} (click to change)` : "Choose the demo folder"}
            disabled={scanning}
            onClick={() => void chooseFolder()}
          >
            <svg viewBox="0 0 16 16" aria-hidden="true">
              <path d="M2 4.5h4l1.5 1.5H14v6.5H2z" />
            </svg>
            <span className="folder-path">
              <bdo dir="ltr">{dir ? shortDir(dir) : "Choose folder"}</bdo>
            </span>
          </button>
          <button
            type="button"
            className="btn"
            data-tip="Open a .dem file from anywhere"
            onClick={() => void chooseDemo()}
          >
            Open file
          </button>
        </div>
        <input
          type="search"
          className="field"
          placeholder="Filter by map, server or name"
          aria-label="Filter demos"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
      </div>

      <div className="library-list" role="list">
        {scanError && <p className="note note-error">{scanError}</p>}
        {!scanError && !scanning && demos.length === 0 && (
          <p className="note">No demos found in this folder.</p>
        )}
        {!scanError && demos.length > 0 && shown.length === 0 && (
          <p className="note">No demo matches the filter.</p>
        )}
        {shown.map((d) => (
          <button
            type="button"
            role="listitem"
            key={d.path}
            className="demo-row"
            aria-current={d.path === selected}
            onClick={() => void openDemo(d.path)}
          >
            <span className="demo-name">
              <span className="demo-map">{d.map || "unknown map"}</span>
              {d.truncated && <span className="demo-flag">truncated</span>}
            </span>
            {d.server && (
              <span className="demo-server" data-tip={d.server}>
                {d.server}
              </span>
            )}
            <span className="demo-duration">
              {d.error ? "unreadable" : d.durationSeconds > 0 ? clock(d.durationSeconds) : "-"}
            </span>
            <span className="demo-meta">
              {date(d.modTime)} &middot; {size(d.size)}
            </span>
          </button>
        ))}
      </div>
      <p className="library-foot">
        {shown.length} of {demos.length} demos
      </p>
    </aside>
  );
}

// The last two folders of a path, which is what tells demo folders apart; the full path is in
// the tooltip.
function shortDir(dir: string): string {
  const parts = dir.split(/[\\/]/).filter(Boolean);
  return parts.length > 2 ? parts.slice(-2).join("/") : dir;
}
