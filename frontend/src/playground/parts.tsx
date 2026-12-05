import { useEffect, useMemo, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { clock, date, kindLabel, length, size, weaponName } from "../format";
import { LIBRARY, PLAYER, type Highlight, type Kill } from "./mock";
import { useRoundAt, usePg, useShell, useTime } from "./state";

const ICONS: Record<string, ReactNode> = {
  play: <path d="M7 5l11 7-11 7z" />,
  pause: <path d="M8 5v14M16 5v14" />,
  prev: <path d="M6 5v14M18 5l-9 7 9 7z" />,
  next: <path d="M18 5v14M6 5l9 7-9 7z" />,
  check: <path d="M5 12.5l4.5 4.5L19 7.5" />,
  plus: <path d="M12 5v14M5 12h14" />,
  close: <path d="M6 6l12 12M18 6L6 18" />,
  search: (
    <>
      <circle cx="11" cy="11" r="6" />
      <path d="M20 20l-4-4" />
    </>
  ),
  grip: <path d="M9 6h.01M15 6h.01M9 12h.01M15 12h.01M9 18h.01M15 18h.01" />,
  film: (
    <>
      <rect x="4" y="5" width="16" height="14" rx="2" />
      <path d="M4 9h16M4 15h16M9 5v14M15 5v14" />
    </>
  ),
  list: <path d="M8 6h12M8 12h12M8 18h12M4 6h.01M4 12h.01M4 18h.01" />,
  sheet: (
    <>
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="M15 5v14" />
    </>
  ),
  up: <path d="M6 14l6-6 6 6" />,
  down: <path d="M6 10l6 6 6-6" />,
  back: <path d="M15 5l-7 7 7 7" />,
  library: <path d="M5 5v14M10 5v14M15 6l4 13" />,
  skull: (
    <>
      <circle cx="12" cy="10" r="6" />
      <path d="M9 16v3h6v-3M10 10h.01M14 10h.01" />
    </>
  ),
};

export function Icon({ name }: { name: string }) {
  return (
    <svg className="pg-icon" viewBox="0 0 24 24" aria-hidden="true">
      {ICONS[name]}
    </svg>
  );
}

export function IconButton({
  name,
  label,
  onClick,
  pressed,
  disabled,
  className = "",
}: {
  name: string;
  label: string;
  onClick: () => void;
  pressed?: boolean;
  disabled?: boolean;
  className?: string;
}) {
  return (
    <button
      type="button"
      className={`btn btn-icon ${className}`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={onClick}
    >
      <Icon name={name} />
    </button>
  );
}

const TIER: Record<string, string> = {
  ace: "top",
  penta_kill: "top",
  quad_kill: "top",
  clutch: "cool",
  triple_kill: "mid",
  awp_multi: "mid",
  headshot_streak: "hs",
  knife_kill: "low",
  custom: "plain",
};

export function kindText(kind: string): string {
  return kind === "custom" ? "CLIP" : kindLabel(kind);
}

export function KindBadge({ kind, className = "" }: { kind: string; className?: string }) {
  return (
    <span className={`pg-kind ${className}`} data-tier={TIER[kind] ?? "plain"}>
      {kindText(kind)}
    </span>
  );
}

export function kindTitle(h: Highlight): string {
  switch (h.kind) {
    case "ace":
      return "Ace";
    case "quad_kill":
      return "Quad kill";
    case "triple_kill":
      return "Triple kill";
    case "clutch":
      return `Clutch 1v${h.kills.length}`;
    case "headshot_streak":
      return "Headshot streak";
    case "knife_kill":
      return "Knife kill";
    case "awp_multi":
      return "AWP multi-kill";
    case "custom":
      return "Custom clip";
    default:
      return h.kind;
  }
}

export function KillPips({ kills, max = 5 }: { kills: Kill[]; max?: number }) {
  return (
    <span className="pg-pips" aria-label={`${kills.length} kills`}>
      {kills.slice(0, max).map((k) => (
        <i key={k.id} data-hs={k.hs} title={`${weaponName(k.weapon)} ${k.hs ? "HS" : ""}`} />
      ))}
      {kills.length > max && <b>+{kills.length - max}</b>}
    </span>
  );
}

export function Check({ on }: { on: boolean }) {
  return (
    <span className="pg-check" data-on={on} aria-hidden="true">
      {on && <Icon name="check" />}
    </span>
  );
}

// A fake game view: gradient scene, crosshair, HUD and kill feed driven by the playhead.
export function FakePreview({
  t,
  className = "",
  children,
}: {
  t: number;
  className?: string;
  children?: ReactNode;
}) {
  const { detail, demo } = usePg();
  const round = useRoundAt(t);
  const feed = detail.kills.filter((k) => k.t <= t && t - k.t < 5);
  const hue = (demo.map.length * 37) % 40;
  const style = { "--pg-hue": hue } as CSSProperties;
  const inRound = Math.max(0, t - round.start);
  return (
    <div className={`pg-prev ${className}`} style={style}>
      <div className="pg-prev-scene" />
      <div className="pg-prev-top">
        <span>
          {round.side} {round.won ? "W" : "L"}
        </span>
        <b>{clock(inRound)}</b>
        <span>Round {round.n}</span>
      </div>
      <ul className="pg-prev-feed">
        {feed.map((k) => (
          <li key={k.id}>
            <b>{PLAYER}</b>
            <em>{weaponName(k.weapon)}</em>
            {k.hs && <u>HS</u>}
            <span>{k.victim}</span>
          </li>
        ))}
      </ul>
      <div className="pg-prev-cross" />
      <div className="pg-prev-hud pg-prev-hp">
        <b>100</b>
        <span>HP</span>
        <b>87</b>
        <span>AP</span>
      </div>
      <div className="pg-prev-hud pg-prev-ammo">
        <b>{Math.max(0, 30 - (Math.floor(t * 2) % 31))}</b>
        <span>/ 90</span>
      </div>
      <span className="pg-prev-tag">preview placeholder</span>
      {children}
    </div>
  );
}

export function Transport({ compact = false }: { compact?: boolean }) {
  const { detail, playing, setPlaying, demo, sel, clipOf } = usePg();
  const { t, seek } = useTime();
  const jump = (dir: 1 | -1) => {
    const ks = detail.kills;
    const target =
      dir === 1 ? ks.find((k) => k.t > t + 0.5) : [...ks].reverse().find((k) => k.t < t - 0.5);
    if (target) seek(target.t - 1.5);
  };
  const toggle = () => {
    if (!playing && sel) {
      const c = clipOf(sel);
      if (t >= c.b - 0.05) seek(c.a);
    }
    setPlaying(!playing);
  };
  return (
    <div className="pg-transport" data-compact={compact}>
      <IconButton name="prev" label="Previous kill" onClick={() => jump(-1)} />
      <IconButton
        name={playing ? "pause" : "play"}
        label={playing ? "Pause" : "Play"}
        onClick={toggle}
        className="pg-play"
      />
      <IconButton name="next" label="Next kill" onClick={() => jump(1)} />
      <span className="pg-readout">
        {clock(t)}
        <span> / {clock(demo.duration)}</span>
      </span>
    </div>
  );
}

// Starts a drag on a window level so the pointer can leave the handle. dx is in CSS pixels.
export function startDrag(e: React.PointerEvent, onMove: (dx: number) => void) {
  e.preventDefault();
  e.stopPropagation();
  const x0 = e.clientX;
  const move = (ev: PointerEvent) => onMove(ev.clientX - x0);
  const up = () => {
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
  };
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
}

// Trim view of one highlight: its clip range inside a bit of surrounding context.
export function TrimBar({ h }: { h: Highlight }) {
  const { clipOf, setTrim, demo, isOn } = usePg();
  const { t, seek } = useTime();
  const ref = useRef<HTMLDivElement>(null);
  const c = clipOf(h);
  const pad = 14;
  const lo = Math.max(0, Math.min(h.start, c.a) - pad);
  const hi = Math.min(demo.duration, Math.max(h.end, c.b) + pad);
  const span = hi - lo;
  const pct = (x: number) => `${((x - lo) / span) * 100}%`;
  const secPerPx = () => span / (ref.current?.clientWidth || 1);
  const handle = (side: "a" | "b") => (e: React.PointerEvent) => {
    const base = { ...c };
    const k = secPerPx();
    startDrag(e, (dx) =>
      side === "a"
        ? setTrim(h.id, base.a + dx * k, base.b)
        : setTrim(h.id, base.a, base.b + dx * k),
    );
  };
  const scrub = (e: React.PointerEvent) => {
    const box = ref.current?.getBoundingClientRect();
    if (!box) return;
    const at = (x: number) => seek(lo + ((x - box.left) / box.width) * span);
    at(e.clientX);
    startDrag(e, (dx) => at(e.clientX + dx));
  };
  return (
    <div className="pg-trim">
      <div className="pg-trim-bar" ref={ref} onPointerDown={scrub}>
        <div
          className="pg-trim-clip"
          data-on={isOn(h.id)}
          style={{ left: pct(c.a), width: `${((c.b - c.a) / span) * 100}%` }}
        />
        {h.kills.map((k) => (
          <i key={k.id} className="pg-trim-kill" data-hs={k.hs} style={{ left: pct(k.t) }} />
        ))}
        <span
          className="pg-handle pg-handle-a"
          style={{ left: pct(c.a) }}
          onPointerDown={handle("a")}
          aria-label="Trim start"
        />
        <span
          className="pg-handle pg-handle-b"
          style={{ left: pct(c.b) }}
          onPointerDown={handle("b")}
          aria-label="Trim end"
        />
        <i className="pg-playhead" style={{ left: pct(Math.min(hi, Math.max(lo, t))) }} />
      </div>
      <div className="pg-trim-read">
        <span>{clock(lo)}</span>
        <span>
          in {clock(c.a)} &middot; out {clock(c.b)} &middot; {length(c.b - c.a)}
        </span>
        <span>{clock(hi)}</span>
      </div>
    </div>
  );
}

export function RenderBox({ compact = false }: { compact?: boolean }) {
  const { enabled, total, render, startRender } = usePg();
  const n = enabled.length;
  return (
    <div className="pg-render" data-compact={compact} data-status={render.status}>
      {render.status === "running" && (
        <div className="pg-bar" role="progressbar" aria-valuenow={Math.round(render.pct)}>
          <i style={{ width: `${render.pct}%` }} />
        </div>
      )}
      <div className="pg-render-row">
        <span className="pg-render-sum">
          {n} clip{n === 1 ? "" : "s"} &middot; {clock(total)}
        </span>
        {render.status === "done" ? (
          <span className="pg-render-done">Rendered (mock)</span>
        ) : null}
        <button
          type="button"
          className="btn btn-primary"
          disabled={n === 0 || render.status === "running"}
          onClick={startRender}
        >
          {render.status === "running" ? `Rendering ${Math.round(render.pct)}%` : "Render"}
        </button>
      </div>
    </div>
  );
}

export function DemoChip({ className = "" }: { className?: string }) {
  const { demo } = usePg();
  const { setPalette } = useShell();
  return (
    <button
      type="button"
      className={`btn pg-demo-chip ${className}`}
      onClick={() => setPalette(true)}
      title="Switch demo (Ctrl+K)"
    >
      <Icon name="library" />
      <span className="pg-demo-chip-map">{demo.map}</span>
      <span className="pg-demo-chip-sub">{date(demo.date)}</span>
    </button>
  );
}

export function DemoStats() {
  const { demo, detail, highlights } = usePg();
  return (
    <dl className="stats pg-stats">
      <div>
        <dt>Rounds</dt>
        <dd>{detail.rounds.length}</dd>
      </div>
      <div>
        <dt>Kills</dt>
        <dd>{detail.kills.length}</dd>
      </div>
      <div>
        <dt>Highlights</dt>
        <dd>{highlights.length}</dd>
      </div>
      <div>
        <dt>Length</dt>
        <dd>{clock(demo.duration)}</dd>
      </div>
    </dl>
  );
}

export function PlayerSelect() {
  return (
    <label className="labeled">
      <span>Player</span>
      <select className="field" defaultValue="0" aria-label="Player">
        <option value="0">{PLAYER}</option>
        <option value="1">kolbasa</option>
        <option value="2">pedro</option>
      </select>
    </label>
  );
}

// The library as a searchable list, used by the palette and the Editor sidebar.
export function LibraryList({
  query = "",
  onPick,
  active,
  className = "",
}: {
  query?: string;
  onPick: (id: string) => void;
  active: number;
  className?: string;
}) {
  const { demo } = usePg();
  const rows = useMemo(() => filterLibrary(query), [query]);
  const ref = useRef<HTMLUListElement>(null);
  useEffect(() => {
    ref.current?.querySelector('[data-active="true"]')?.scrollIntoView({ block: "nearest" });
  }, [active]);
  if (rows.length === 0) return <p className="note pg-pad">No demo matches "{query}".</p>;
  return (
    <ul className={`pg-lib ${className}`} ref={ref}>
      {rows.map((d, i) => (
        <li key={d.id}>
          <button
            type="button"
            className="pg-lib-row"
            data-active={i === active}
            aria-current={d.id === demo.id}
            onClick={() => onPick(d.id)}
          >
            <span className="pg-lib-map">{d.map}</span>
            <span className="pg-lib-dur">{clock(d.duration)}</span>
            <span className="pg-lib-name">{d.server}</span>
            <span className="pg-lib-meta">
              {date(d.date)} &middot; {size(d.size)} &middot; {d.hls.length} hl
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

export function filterLibrary(query: string) {
  const q = query.trim().toLowerCase();
  if (!q) return LIBRARY;
  return LIBRARY.filter((d) => `${d.map} ${d.server} ${d.file}`.toLowerCase().includes(q));
}

// Ctrl+K command palette over the library.
export function Palette() {
  const { palette, setPalette, setDemoId, demoId } = useShell();
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (palette) {
      setQuery("");
      setActive(Math.max(0, LIBRARY.findIndex((d) => d.id === demoId)));
      input.current?.focus();
    }
  }, [palette, demoId]);
  if (!palette) return null;
  const rows = filterLibrary(query);
  const pick = (id: string) => {
    setDemoId(id);
    setPalette(false);
  };
  return (
    <div className="pg-palette-wrap" onMouseDown={() => setPalette(false)}>
      <div
        className="pg-palette"
        role="dialog"
        aria-label="Library"
        onMouseDown={(e) => e.stopPropagation()}
        onKeyDown={(e) => {
          if (e.key === "Escape") setPalette(false);
          else if (e.key === "ArrowDown") {
            e.preventDefault();
            setActive((a) => Math.min(rows.length - 1, a + 1));
          } else if (e.key === "ArrowUp") {
            e.preventDefault();
            setActive((a) => Math.max(0, a - 1));
          } else if (e.key === "Enter" && rows[active]) pick(rows[active].id);
        }}
      >
        <div className="pg-palette-input">
          <Icon name="search" />
          <input
            ref={input}
            value={query}
            placeholder={`Search ${LIBRARY.length} demos by map or server`}
            onChange={(e) => {
              setQuery(e.target.value);
              setActive(0);
            }}
          />
          <kbd>Esc</kbd>
        </div>
        <LibraryList query={query} onPick={pick} active={active} className="pg-palette-list" />
      </div>
    </div>
  );
}

export function HighlightRow({ h, dense = false }: { h: Highlight; dense?: boolean }) {
  const { selId, select, isOn, toggle, clipOf } = usePg();
  const c = clipOf(h);
  const on = isOn(h.id);
  return (
    <li className="pg-hrow" data-sel={selId === h.id} data-on={on} data-dense={dense}>
      <button
        type="button"
        className="pg-hrow-toggle"
        role="checkbox"
        aria-checked={on}
        aria-label={`Include ${kindTitle(h)} in the render`}
        onClick={() => toggle(h.id)}
      >
        <Check on={on} />
      </button>
      <button type="button" className="pg-hrow-main" onClick={() => select(h.id)}>
        <KindBadge kind={h.kind} />
        <span className="pg-hrow-title">{kindTitle(h)}</span>
        <span className="pg-hrow-sub">
          R{h.round} &middot; {clock(h.start)} &middot; {length(c.b - c.a)}
        </span>
        {!dense && <KillPips kills={h.kills} />}
        {h.score > 0 && <span className="pg-score">{h.score}</span>}
      </button>
    </li>
  );
}
