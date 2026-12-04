import { useMemo } from "react";
import { date, clock, size } from "../format";
import { openDemo, scan, setFilter, useStore } from "../store";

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
    return demos.filter((d) => `${d.map} ${d.name}`.toLowerCase().includes(q));
  }, [demos, filter]);

  return (
    <aside className="library" id="library" aria-label="Demo library">
      <div className="library-head">
        <div className="library-title">
          <h1>Demos</h1>
          <button type="button" className="btn" disabled={scanning} onClick={() => void scan()}>
            {scanning ? "Scanning" : "Rescan"}
          </button>
        </div>
        <p className="folder" data-tip={dir}>
          <bdo dir="ltr">{dir || "No folder"}</bdo>
        </p>
        <input
          type="search"
          className="field"
          placeholder="Filter by map or name"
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
