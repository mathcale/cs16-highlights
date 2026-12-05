// Mock data for the layout playground. Everything is deterministic (seeded) so screenshots and
// reloads show the same demo. Nothing here talks to the backend.

export interface HlSpec {
  kind: string;
  round: number;
  score: number;
  kills: number;
  hs?: boolean;
  weapon?: string;
}

export interface Demo {
  id: string;
  file: string;
  map: string;
  server: string;
  date: number;
  size: number;
  duration: number;
  rounds: number;
  kills: number;
  deaths: number;
  hsPct: number;
  multi: { k2: number; k3: number; k4: number; k5: number };
  hls: HlSpec[];
}

export interface Kill {
  id: string;
  t: number;
  round: number;
  victim: string;
  weapon: string;
  hs: boolean;
}

export interface Round {
  n: number;
  start: number;
  end: number;
  won: boolean;
  side: "T" | "CT";
  kills: Kill[];
  hl?: string;
}

export interface Highlight {
  id: string;
  kind: string;
  round: number;
  start: number;
  end: number;
  score: number;
  kills: Kill[];
  note: string;
  custom?: boolean;
}

export interface Detail {
  demo: Demo;
  rounds: Round[];
  kills: Kill[];
  highlights: Highlight[];
}

export const PLAYER = "mthx";

function hash(s: string): number {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
  return h >>> 0;
}

function rng(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const MAPS = [
  "de_dust2",
  "de_inferno",
  "de_nuke",
  "de_train",
  "cs_assault",
  "de_aztec",
  "de_cbble",
  "de_prodigy",
  "cs_italy",
  "de_dust",
];
const SERVERS = [
  "Fragshack #2 | Public",
  "GameTracker EU | Classic",
  "LAN Porto 2026",
  "dust2only 24/7",
  "Old School 1.6 | Lisboa",
  "Clan Scrim Room",
  "[BR] Pro 1.6 Competitivo",
  "Casual Friday",
];
const VICTIMS = [
  "xXsn1perXx",
  "kolbasa",
  "n0thing_",
  "pedro",
  "ZeroCool",
  "bot_lenny",
  "Gizmo",
  "tavares",
  "R4ndom",
  "floppy",
  "sabrina",
  "H0ney",
  "Mr.Pink",
  "dutch",
  "wiggum",
  "eXtreme",
];
const WEAPONS = ["ak47", "m4a1", "awp", "deagle", "usp", "glock18", "famas", "galil", "scout", "p90", "mp5navy"];

const HERO_HLS: HlSpec[] = [
  { kind: "ace", round: 87, score: 98, kills: 5, weapon: "ak47" },
  { kind: "quad_kill", round: 142, score: 91, kills: 4, weapon: "m4a1" },
  { kind: "triple_kill", round: 203, score: 78, kills: 3, weapon: "awp" },
  { kind: "clutch", round: 266, score: 84, kills: 2, weapon: "usp" },
  { kind: "headshot_streak", round: 318, score: 82, kills: 4, hs: true, weapon: "deagle" },
  { kind: "knife_kill", round: 355, score: 61, kills: 1, weapon: "knife" },
];

const RANDOM_KINDS: { kind: string; kills: number; score: [number, number]; hs?: boolean }[] = [
  { kind: "triple_kill", kills: 3, score: [66, 82] },
  { kind: "triple_kill", kills: 3, score: [66, 82] },
  { kind: "quad_kill", kills: 4, score: [84, 93] },
  { kind: "clutch", kills: 2, score: [70, 88] },
  { kind: "clutch", kills: 3, score: [78, 92] },
  { kind: "headshot_streak", kills: 3, score: [60, 80], hs: true },
  { kind: "knife_kill", kills: 1, score: [50, 68] },
  { kind: "ace", kills: 5, score: [94, 99] },
  { kind: "awp_multi", kills: 3, score: [64, 80] },
];

function buildLibrary(): Demo[] {
  const r = rng(1601);
  const base = Date.UTC(2026, 11, 3, 21, 40) / 1000;
  const out: Demo[] = [];
  for (let i = 0; i < 30; i++) {
    const hero = i === 0;
    const map = hero ? "de_dust2" : MAPS[Math.floor(r() * MAPS.length)];
    const date = hero ? base : base - Math.round(i * 86400 * (5 + r() * 6));
    const rounds = hero ? 400 : 22 + Math.floor(r() * 40);
    const duration = hero ? 7200 : Math.round(rounds * (70 + r() * 40));
    const d = new Date(date * 1000);
    const stamp = `${d.getUTCFullYear()}${String(d.getUTCMonth() + 1).padStart(2, "0")}${String(d.getUTCDate()).padStart(2, "0")}`;
    let hls: HlSpec[];
    if (hero) hls = HERO_HLS;
    else {
      const count = 2 + Math.floor(r() * 5);
      const used = new Set<number>();
      hls = [];
      for (let k = 0; k < count; k++) {
        const pick = RANDOM_KINDS[Math.floor(r() * RANDOM_KINDS.length)];
        let round = 1 + Math.floor(r() * rounds);
        while (used.has(round)) round = 1 + Math.floor(r() * rounds);
        used.add(round);
        hls.push({
          kind: pick.kind,
          round,
          score: Math.round(pick.score[0] + r() * (pick.score[1] - pick.score[0])),
          kills: pick.kills,
          hs: pick.hs,
          weapon: pick.kind === "knife_kill" ? "knife" : WEAPONS[Math.floor(r() * 5)],
        });
      }
      hls.sort((a, b) => a.round - b.round);
    }
    const hlKills = hls.reduce((n, h) => n + h.kills, 0);
    const room = Math.floor((rounds - hls.length) * 0.5);
    const kills = hero ? 25 : Math.min(hlKills + room, Math.max(hlKills + 2, 12 + Math.floor(r() * 26)));
    const count = (k: string) => hls.filter((h) => h.kind === k).length;
    const k5 = count("ace");
    const k4 = count("quad_kill");
    const k3 = count("triple_kill") + count("awp_multi");
    out.push({
      id: `d${String(i).padStart(2, "0")}`,
      file: `${map}-${stamp}.dem`,
      map,
      server: hero ? "Fragshack #2 | Public" : SERVERS[Math.floor(r() * SERVERS.length)],
      date,
      size: hero ? 468 * 1048576 : Math.round((28 + r() * 160) * 1048576),
      duration,
      rounds,
      kills,
      deaths: Math.max(4, Math.round(kills * (0.55 + r() * 0.8))),
      hsPct: Math.round(28 + r() * 40),
      multi: { k2: Math.round(1 + r() * 5), k3, k4, k5 },
      hls,
    });
  }
  return out;
}

export const LIBRARY: Demo[] = buildLibrary();

export function demoById(id: string): Demo {
  return LIBRARY.find((d) => d.id === id) ?? LIBRARY[0];
}

const cache = new Map<string, Detail>();

export function buildDetail(demo: Demo): Detail {
  const hit = cache.get(demo.id);
  if (hit) return hit;
  const r = rng(hash(demo.id));
  const hlRounds = new Map<number, HlSpec>(demo.hls.map((h) => [h.round, h]));
  const weights: number[] = [];
  for (let n = 1; n <= demo.rounds; n++) weights.push(hlRounds.has(n) ? 2.4 : 0.6 + r() * 0.8);
  const total = weights.reduce((a, b) => a + b, 0);
  const scale = (demo.duration - 20) / total;
  const rounds: Round[] = [];
  let cursor = 10;
  for (let n = 1; n <= demo.rounds; n++) {
    const len = weights[n - 1] * scale;
    const spec = hlRounds.get(n);
    rounds.push({
      n,
      start: cursor,
      end: cursor + len,
      won: spec ? true : r() < 0.5,
      side: Math.floor((n - 1) / 15) % 2 === 0 ? "T" : "CT",
      kills: [],
    });
    cursor += len;
  }

  const mk = (round: Round, t: number, hs: boolean, weapon: string, i: number): Kill => ({
    id: `${demo.id}-k${round.n}-${i}`,
    t,
    round: round.n,
    victim: VICTIMS[Math.floor(r() * VICTIMS.length)],
    weapon,
    hs,
  });

  const highlights: Highlight[] = [];
  demo.hls.forEach((spec, i) => {
    const round = rounds[Math.min(spec.round, rounds.length) - 1];
    const avail = round.end - round.start - 3;
    const gap = spec.kills > 1 ? Math.min(2 + r() * 3, avail / (spec.kills - 1)) : 0;
    const slack = Math.max(0, avail - gap * (spec.kills - 1));
    const first = round.start + 2 + r() * slack * 0.6;
    const kills: Kill[] = [];
    for (let k = 0; k < spec.kills; k++) {
      const weapon = spec.weapon ?? WEAPONS[Math.floor(r() * WEAPONS.length)];
      kills.push(mk(round, first + gap * k, spec.hs ? true : r() < 0.3, weapon, k));
    }
    round.kills.push(...kills);
    const start = Math.max(0, kills[0].t - 3);
    const end = Math.min(demo.duration, kills[kills.length - 1].t + 4);
    const span = kills[kills.length - 1].t - kills[0].t;
    round.hl = `${demo.id}-h${i}`;
    highlights.push({
      id: `${demo.id}-h${i}`,
      kind: spec.kind,
      round: round.n,
      start,
      end,
      score: spec.score,
      kills,
      note: kills.length > 1 ? `${kills.length} kills in ${span.toFixed(1)}s` : "1 kill",
    });
  });

  const free = rounds.filter((rd) => rd.kills.length === 0);
  let fillers = Math.min(
    free.length,
    Math.max(0, demo.kills - highlights.reduce((n, h) => n + h.kills.length, 0)),
  );
  while (fillers > 0) {
    const round = rounds[Math.floor(r() * rounds.length)];
    if (round.kills.length > 0) continue;
    const t = round.start + 3 + r() * Math.max(1, round.end - round.start - 4);
    round.kills.push(mk(round, t, r() < 0.3, WEAPONS[Math.floor(r() * WEAPONS.length)], 0));
    fillers--;
  }
  for (const round of rounds) round.kills.sort((a, b) => a.t - b.t);
  const kills = rounds.flatMap((rd) => rd.kills);
  const detail = { demo, rounds, kills, highlights };
  cache.set(demo.id, detail);
  return detail;
}

export function roundAt(rounds: Round[], t: number): Round {
  let lo = 0;
  let hi = rounds.length - 1;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (rounds[mid].start <= t) lo = mid;
    else hi = mid - 1;
  }
  return rounds[lo];
}

export function customClip(demo: Detail, round: Round): Highlight {
  const kills = round.kills;
  const first = kills.length ? kills[0].t : round.start + 2;
  const last = kills.length ? kills[kills.length - 1].t : first;
  return {
    id: `${demo.demo.id}-c${round.n}`,
    kind: "custom",
    round: round.n,
    start: Math.max(0, first - 3),
    end: Math.min(demo.demo.duration, last + 4),
    score: 0,
    kills,
    note: kills.length ? `${kills.length} kill${kills.length > 1 ? "s" : ""}` : "no kills",
    custom: true,
  };
}
