import { useSyncExternalStore } from "react";
import { Events } from "@wailsio/runtime";
import {
  AnalysisService,
  ClipService,
  LibraryService,
  RenderService,
} from "../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app";
import type {
  AnalysisResult,
  ClipDTO,
  DemoSummary,
  HighlightDTO,
  RenderProgress,
} from "../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models";

export type Clip = ClipDTO;
export type Highlight = HighlightDTO;

export type Transition = { id: string; label: string };

export const TRANSITIONS: Transition[] = [
  { id: "none", label: "None" },
  { id: "fade", label: "Fade" },
  { id: "wipeleft", label: "Wipe left" },
  { id: "slideleft", label: "Slide left" },
  { id: "zoomin", label: "Zoom in" },
  { id: "dissolve", label: "Dissolve" },
];

export const PRESETS = [
  { id: "1080p60", label: "1080p60 H.264" },
  { id: "720p60", label: "720p60 H.264" },
];

export const TRANSITION_MIN = 0.2;
export const TRANSITION_MAX = 1.5;
const DEFAULT_TRANSITION_SECONDS = 0.5;
const MANUAL_CLIP_SECONDS = 10;
const MIN_CLIP_SECONDS = 0.5;
const SAVE_DELAY_MS = 600;

export type AnalysisState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; result: AnalysisResult };

export type SaveStatus = "idle" | "saving" | "saved" | "error";

export type RenderState =
  | { status: "idle" }
  | { status: "starting" }
  | { status: "running"; jobID: string; progress: RenderProgress | null; cancelling: boolean }
  | { status: "done"; path: string }
  | { status: "cancelled" }
  | { status: "error"; message: string };

type State = {
  dir: string;
  demos: DemoSummary[];
  scanning: boolean;
  scanError: string;
  filter: string;
  drawerOpen: boolean;
  selectedPath: string | null;
  analysis: AnalysisState;
  matchIndex: number;
  player: string;
  clips: Clip[];
  saveStatus: SaveStatus;
  cursor: number;
  seek: { time: number; n: number };
  zoom: number;
  preset: string;
  seeking: boolean;
  render: RenderState;
};

let state: State = {
  dir: "",
  demos: [],
  scanning: false,
  scanError: "",
  filter: "",
  drawerOpen: false,
  selectedPath: null,
  analysis: { status: "idle" },
  matchIndex: 0,
  player: "",
  clips: [],
  saveStatus: "idle",
  cursor: 0,
  seek: { time: 0, n: 0 },
  zoom: 1,
  preset: PRESETS[0].id,
  seeking: false,
  render: { status: "idle" },
};

const listeners = new Set<() => void>();

function set(patch: Partial<State>) {
  state = { ...state, ...patch };
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function useStore<T>(select: (s: State) => T): T {
  return useSyncExternalStore(subscribe, () => select(state));
}

export function getState(): State {
  return state;
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

// Library

export async function init() {
  installRenderEvents();
  const dir = await LibraryService.DefaultDir();
  set({ dir });
  await scan(dir);
}

export async function scan(dir: string = state.dir) {
  set({ dir, scanning: true, scanError: "" });
  try {
    const demos = (await LibraryService.Scan(dir)) ?? [];
    set({ demos, scanning: false });
  } catch (err) {
    set({ demos: [], scanning: false, scanError: message(err) });
  }
}

export const setFilter = (filter: string) => set({ filter });
export const setDrawer = (drawerOpen: boolean) => set({ drawerOpen });
export const setPreset = (preset: string) => set({ preset });
export const setSeeking = (seeking: boolean) => set({ seeking });
// The cursor is UI state: it moves the moment the user clicks, long before the engine has
// finished seeking. The preview only reports its own time through setCursor while playing.
// requestSeek also asks the preview to jump there.
export const setCursor = (cursor: number) => set({ cursor });
export const requestSeek = (time: number) =>
  set({ cursor: time, seek: { time, n: state.seek.n + 1 } });
export const setZoom = (zoom: number) => set({ zoom: Math.min(16, Math.max(1, zoom)) });

// Demo analysis

export async function openDemo(path: string) {
  await flushSave();
  set({
    selectedPath: path,
    drawerOpen: false,
    analysis: { status: "loading" },
    clips: [],
    saveStatus: "idle",
    matchIndex: 0,
    player: "",
    cursor: 0,
    seek: { time: 0, n: state.seek.n + 1 },
    zoom: 1,
  });
  const [analysis, clips] = await Promise.allSettled([
    AnalysisService.Analyze(path, ""),
    ClipService.Load(path, 0),
  ]);
  if (state.selectedPath !== path) return;
  set({
    analysis:
      analysis.status === "fulfilled"
        ? { status: "ready", result: analysis.value }
        : { status: "error", message: message(analysis.reason) },
    clips: clips.status === "fulfilled" ? (clips.value.clips ?? []) : [],
  });
}

export async function setPlayer(slot: string) {
  const path = state.selectedPath;
  if (!path) return;
  set({ player: slot });
  try {
    const result = await AnalysisService.Analyze(path, slot);
    if (state.selectedPath === path && state.player === slot) {
      set({ analysis: { status: "ready", result } });
    }
  } catch (err) {
    set({ analysis: { status: "error", message: message(err) } });
  }
}

// Clip times are relative to a match, so every match of a demo keeps its own clip list.
export async function setMatch(matchIndex: number) {
  const path = state.selectedPath;
  if (!path || matchIndex === state.matchIndex) return;
  await flushSave();
  set({
    matchIndex,
    clips: [],
    saveStatus: "idle",
    cursor: 0,
    seek: { time: 0, n: state.seek.n + 1 },
    zoom: 1,
  });
  try {
    const list = await ClipService.Load(path, matchIndex);
    if (state.selectedPath === path && state.matchIndex === matchIndex) {
      set({ clips: list.clips ?? [] });
    }
  } catch {
    if (state.selectedPath === path && state.matchIndex === matchIndex) {
      set({ saveStatus: "error" });
    }
  }
}

// Clip list

let saveTimer: ReturnType<typeof setTimeout> | undefined;
let pending: { path: string; match: number; clips: Clip[] } | null = null;

function changeClips(clips: Clip[]) {
  set({ clips, saveStatus: "saving" });
  if (!state.selectedPath) return;
  pending = { path: state.selectedPath, match: state.matchIndex, clips };
  clearTimeout(saveTimer);
  saveTimer = setTimeout(() => void flushSave(), SAVE_DELAY_MS);
}

async function flushSave() {
  clearTimeout(saveTimer);
  const job = pending;
  pending = null;
  if (!job) return;
  try {
    await ClipService.Save(job.path, job.match, { clips: job.clips });
    if (state.selectedPath === job.path && state.matchIndex === job.match && !pending) set({ saveStatus: "saved" });
  } catch {
    if (state.selectedPath === job.path && state.matchIndex === job.match) {
      set({ saveStatus: "error" });
    }
  }
}

export function highlightClipId(h: Highlight): string {
  return `hl-${h.id}`;
}

function newClip(patch: Pick<Clip, "id" | "start" | "end" | "label" | "source">): Clip {
  return { ...patch, transition: "none", transitionDuration: DEFAULT_TRANSITION_SECONDS };
}

// While the engine seeks the UI thread is blocked, so one click can be delivered twice or
// several clicks arrive together. A click is judged by when it happened (the event timestamp),
// not by when it is handled, so a second click of the same action within the window is a
// duplicate.
const DUPLICATE_CLICK_MS = 400;
const lastClick = new Map<string, number>();

export function isDuplicateClick(action: string, at: number): boolean {
  const prev = lastClick.get(action);
  lastClick.set(action, at);
  return prev !== undefined && Math.abs(at - prev) < DUPLICATE_CLICK_MS;
}

export function toggleHighlight(h: Highlight, at: number = performance.now()) {
  if (isDuplicateClick(`hl-${h.id}`, at)) return;
  const id = highlightClipId(h);
  if (state.clips.some((c) => c.id === id)) {
    changeClips(state.clips.filter((c) => c.id !== id));
    return;
  }
  const clip = newClip({ id, start: h.start, end: h.end, label: h.title, source: h.id });
  changeClips([...state.clips, clip]);
}

export function addManualClip(duration: number, at: number = performance.now()) {
  if (isDuplicateClick("add-clip", at)) return;
  const start = Math.max(0, Math.min(state.cursor, duration - MANUAL_CLIP_SECONDS));
  const end = Math.min(duration, start + MANUAL_CLIP_SECONDS);
  const id = `manual-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`;
  changeClips([...state.clips, newClip({ id, start, end, label: "Manual clip", source: "manual" })]);
}

export function removeClip(id: string) {
  changeClips(state.clips.filter((c) => c.id !== id));
}

export function moveClip(id: string, delta: -1 | 1) {
  const i = state.clips.findIndex((c) => c.id === id);
  const j = i + delta;
  if (i < 0 || j < 0 || j >= state.clips.length) return;
  const clips = [...state.clips];
  [clips[i], clips[j]] = [clips[j], clips[i]];
  changeClips(clips);
}

export function setClipRange(id: string, patch: { start?: number; end?: number }, max: number) {
  changeClips(
    state.clips.map((c) => {
      if (c.id !== id) return c;
      const start = Math.min(Math.max(0, patch.start ?? c.start), c.end - MIN_CLIP_SECONDS);
      const end = Math.max(Math.min(max, patch.end ?? c.end), c.start + MIN_CLIP_SECONDS);
      return {
        ...c,
        start: patch.start !== undefined ? start : c.start,
        end: patch.end !== undefined ? end : c.end,
      };
    }),
  );
}

export function setTransition(id: string, patch: { name?: string; duration?: number }) {
  changeClips(
    state.clips.map((c) =>
      c.id === id
        ? {
            ...c,
            transition: patch.name ?? c.transition,
            transitionDuration: patch.duration ?? c.transitionDuration,
          }
        : c,
    ),
  );
}

// The length of the video: the clips minus the overlap of every transition that is not none.
export function totalSeconds(clips: Clip[]): number {
  return clips.reduce((sum, c, i) => {
    const overlap =
      i < clips.length - 1 && c.transition !== "none" ? c.transitionDuration : 0;
    return sum + (c.end - c.start) - overlap;
  }, 0);
}

// Render

export function currentMap(): string {
  const a = state.analysis;
  if (a.status !== "ready") return "";
  const matches = a.result.matches ?? [];
  return matches[Math.min(state.matchIndex, matches.length - 1)]?.map ?? "";
}

export const isRendering = (r: RenderState) => r.status === "starting" || r.status === "running";

// Starts a render of the clip list. Without an output path the native save dialog asks for one;
// an explicit path skips it (used to drive the app without a person at the dialog).
export async function startRender(output?: string) {
  const { selectedPath, clips, preset } = state;
  if (!selectedPath || clips.length === 0 || isRendering(state.render)) return;
  set({ render: { status: "starting" } });
  try {
    const map = currentMap();
    const path = output ?? (await RenderService.ChooseOutput(map));
    if (!path) {
      set({ render: { status: "idle" } });
      return;
    }
    const jobID = await RenderService.Start({ demo: selectedPath, map, clips, preset, output: path });
    if (getState().render.status === "starting") {
      set({ render: { status: "running", jobID, progress: null, cancelling: false } });
    }
  } catch (err) {
    set({ render: { status: "error", message: message(err) } });
  }
}

export function cancelRender() {
  const r = state.render;
  if (r.status !== "running" || r.cancelling) return;
  set({ render: { ...r, cancelling: true } });
  void RenderService.Cancel(r.jobID);
}

export const dismissRender = () => {
  if (!isRendering(state.render)) set({ render: { status: "idle" } });
};

export function openRenderFolder() {
  const r = state.render;
  if (r.status !== "done") return;
  RenderService.OpenFolder(r.path).catch((err: unknown) =>
    set({ render: { status: "error", message: message(err) } }),
  );
}

// Events can arrive before Start has returned its job id, so a render that is still starting
// adopts the id of the first event it sees; only one render runs from this UI at a time.
function ownsJob(jobID: string): boolean {
  const r = state.render;
  if (r.status === "starting") {
    set({ render: { status: "running", jobID, progress: null, cancelling: false } });
    return true;
  }
  return r.status === "running" && r.jobID === jobID;
}

let renderEventsInstalled = false;

function installRenderEvents() {
  if (renderEventsInstalled) return;
  renderEventsInstalled = true;
  Events.On("render:progress", (e) => {
    const p = e.data as RenderProgress;
    if (!ownsJob(p.jobID)) return;
    const r = state.render;
    if (r.status === "running") set({ render: { ...r, progress: p } });
  });
  Events.On("render:done", (e) => {
    const d = e.data as { jobID: string; path: string };
    if (ownsJob(d.jobID)) set({ render: { status: "done", path: d.path } });
  });
  Events.On("render:error", (e) => {
    const d = e.data as { jobID: string; message: string };
    if (ownsJob(d.jobID)) set({ render: { status: "error", message: d.message } });
  });
  Events.On("render:cancelled", (e) => {
    const d = e.data as { jobID: string };
    if (ownsJob(d.jobID)) set({ render: { status: "cancelled" } });
  });
}
