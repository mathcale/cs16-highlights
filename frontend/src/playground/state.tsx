import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';

import {
  LIBRARY,
  buildDetail,
  customClip,
  demoById,
  roundAt,
  type Demo,
  type Detail,
  type Highlight,
} from './mock';

export const CONCEPTS = [
  { id: 'editor', label: 'Editor', hint: 'NLE with multi-track timeline' },
  { id: 'reel', label: 'Reel', hint: 'Highlight cards and a reel tray' },
  { id: 'rounds', label: 'Rounds', hint: 'Round browser and heatmap' },
  { id: 'focus', label: 'Focus', hint: 'Full-bleed preview, Ctrl+K library' },
  { id: 'dashboard', label: 'Dashboard', hint: 'Stats across the library' },
] as const;
export type ConceptId = (typeof CONCEPTS)[number]['id'];

interface Shell {
  demoId: string;
  setDemoId: (id: string) => void;
  concept: ConceptId;
  setConcept: (c: ConceptId) => void;
  palette: boolean;
  setPalette: (open: boolean) => void;
}

const ShellCtx = createContext<Shell | null>(null);

export function useShell(): Shell {
  const v = useContext(ShellCtx);
  if (!v) {
    throw new Error('no shell');
  }

  return v;
}

export interface Trim {
  a: number;
  b: number;
}

export interface RenderState {
  status: 'idle' | 'running' | 'done';
  pct: number;
}

export interface Pg {
  demo: Demo;
  detail: Detail;
  highlights: Highlight[];
  selId: string | null;
  sel: Highlight | null;
  select: (id: string | null) => void;
  enabled: string[];
  isOn: (id: string) => boolean;
  toggle: (id: string) => void;
  move: (from: number, to: number) => void;
  clipOf: (h: Highlight) => Trim;
  setTrim: (id: string, a: number, b: number) => void;
  total: number;
  playing: boolean;
  setPlaying: (p: boolean) => void;
  render: RenderState;
  startRender: () => void;
  addClip: (round: number) => void;
}

const PgCtx = createContext<Pg | null>(null);
const TimeCtx = createContext<{ t: number; seek: (t: number) => void } | null>(null);

export function usePg(): Pg {
  const v = useContext(PgCtx);
  if (!v) {
    throw new Error('no playground state');
  }

  return v;
}

export function useTime() {
  const v = useContext(TimeCtx);
  if (!v) {
    throw new Error('no time');
  }

  return v;
}

function conceptFromHash(): ConceptId {
  const h = window.location.hash.replace('#', '');

  return CONCEPTS.find((c) => c.id === h)?.id ?? 'editor';
}

export function PgProvider({ children }: { children: ReactNode }) {
  const [demoId, setDemoId] = useState(LIBRARY[0].id);
  const [concept, setConceptState] = useState<ConceptId>(conceptFromHash);
  const [palette, setPalette] = useState(false);
  const setConcept = useCallback((c: ConceptId) => {
    setConceptState(c);
    window.history.replaceState(null, '', `#${c}`);
  }, []);

  const shell = useMemo(
    () => ({ demoId, setDemoId, concept, setConcept, palette, setPalette }),
    [demoId, concept, setConcept, palette],
  );

  return (
    <ShellCtx.Provider value={shell}>
      <DemoState key={demoId} demo={demoById(demoId)}>
        {children}
      </DemoState>
    </ShellCtx.Provider>
  );
}

function DemoState({ demo, children }: { demo: Demo; children: ReactNode }) {
  const detail = useMemo(() => buildDetail(demo), [demo]);
  const [extra, setExtra] = useState<Highlight[]>([]);
  const highlights = useMemo(
    () => [...detail.highlights, ...extra].sort((a, b) => a.start - b.start),
    [detail, extra],
  );

  const [enabled, setEnabled] = useState<string[]>(() =>
    detail.highlights.filter((h) => h.score >= 80).map((h) => h.id),
  );

  const [trims, setTrims] = useState<Record<string, Trim>>({});
  const [selId, setSelId] = useState<string | null>(detail.highlights[0]?.id ?? null);
  const [t, setT] = useState(() => detail.highlights[0]?.start ?? 0);
  const [playing, setPlaying] = useState(false);
  const [render, setRender] = useState<RenderState>({ status: 'idle', pct: 0 });

  const clipOf = useCallback(
    (h: Highlight): Trim => trims[h.id] ?? { a: h.start, b: h.end },
    [trims],
  );

  const sel = useMemo(() => highlights.find((h) => h.id === selId) ?? null, [highlights, selId]);

  const live = useRef({ t, sel, clipOf });
  live.current = { t, sel, clipOf };

  useEffect(() => {
    if (!playing) {
      return;
    }

    let last = performance.now();
    const id = window.setInterval(() => {
      const now = performance.now();
      const dt = (now - last) / 1000;
      last = now;
      const { t: cur, sel: s, clipOf: co } = live.current;
      let next = cur + dt;
      const stopAt = s ? co(s).b : demo.duration;
      if (next >= stopAt) {
        next = stopAt;
        setPlaying(false);
      }

      setT(next);
    }, 40);

    return () => window.clearInterval(id);
  }, [playing, demo.duration]);

  useEffect(() => {
    if (render.status !== 'running') {
      return;
    }

    const id = window.setInterval(() => {
      setRender((r) => {
        const pct = Math.min(100, r.pct + 1.5 + Math.random() * 3);

        return pct >= 100 ? { status: 'done', pct: 100 } : { status: 'running', pct };
      });
    }, 120);

    return () => window.clearInterval(id);
  }, [render.status]);

  const seek = useCallback(
    (to: number) => setT(Math.min(demo.duration, Math.max(0, to))),
    [demo.duration],
  );

  const select = useCallback(
    (id: string | null) => {
      setSelId(id);
      setPlaying(false);
      const h = highlights.find((x) => x.id === id);
      if (h) {
        setT(live.current.clipOf(h).a);
      }
    },
    [highlights],
  );

  const toggle = useCallback((id: string) => {
    setEnabled((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]));
    setRender({ status: 'idle', pct: 0 });
  }, []);

  const move = useCallback((from: number, to: number) => {
    setEnabled((cur) => {
      if (to < 0 || to >= cur.length || from === to) {
        return cur;
      }

      const next = cur.slice();
      const [item] = next.splice(from, 1);
      next.splice(to, 0, item);

      return next;
    });
  }, []);

  const setTrim = useCallback(
    (id: string, a: number, b: number) =>
      setTrims((cur) => ({
        ...cur,
        [id]: {
          a: Math.max(0, Math.min(a, b - 1)),
          b: Math.min(demo.duration, Math.max(b, a + 1)),
        },
      })),
    [demo.duration],
  );

  const addClip = useCallback(
    (round: number) => {
      const rd = detail.rounds[round - 1];
      if (!rd) {
        return;
      }

      const exists = highlights.find((h) => h.round === round);
      if (exists) {
        setEnabled((cur) => (cur.includes(exists.id) ? cur : [...cur, exists.id]));
        setSelId(exists.id);

        return;
      }

      const clip = customClip(detail, rd);
      setExtra((cur) => [...cur, clip]);
      setEnabled((cur) => [...cur, clip.id]);
      setSelId(clip.id);
      setT(clip.start);
    },
    [detail, highlights],
  );

  const total = useMemo(
    () =>
      enabled.reduce((sum, id) => {
        const h = highlights.find((x) => x.id === id);
        if (!h) {
          return sum;
        }

        const c = clipOf(h);

        return sum + (c.b - c.a);
      }, 0),
    [enabled, highlights, clipOf],
  );

  const startRender = useCallback(() => setRender({ status: 'running', pct: 0 }), []);

  const pg = useMemo<Pg>(
    () => ({
      demo,
      detail,
      highlights,
      selId,
      sel,
      select,
      enabled,
      isOn: (id) => enabled.includes(id),
      toggle,
      move,
      clipOf,
      setTrim,
      total,
      playing,
      setPlaying,
      render,
      startRender,
      addClip,
    }),
    [
      demo,
      detail,
      highlights,
      selId,
      sel,
      select,
      enabled,
      toggle,
      move,
      clipOf,
      setTrim,
      total,
      playing,
      render,
      startRender,
      addClip,
    ],
  );

  const time = useMemo(() => ({ t, seek }), [t, seek]);

  return (
    <PgCtx.Provider value={pg}>
      <TimeCtx.Provider value={time}>{children}</TimeCtx.Provider>
    </PgCtx.Provider>
  );
}

export function useRoundAt(t: number) {
  const { detail } = usePg();

  return roundAt(detail.rounds, t);
}
