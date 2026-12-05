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
const DEFAULT_MUSIC_VOLUME = 0.35;
const MUSIC_SAVE_DELAY_MS = 400;

export type AnalysisState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; result: AnalysisResult };

export type SaveStatus = "idle" | "saving" | "saved" | "error";

export type JobState = "queued" | "rendering" | "done" | "failed" | "cancelled";

// One render of the queue. Demo is the file name, Output the mp4 path.
export type RenderJob = {
  id: string;
  demo: string;
  map: string;
  output: string;
  clips: number;
  state: JobState;
  progress: RenderProgress | null;
  message: string;
  cancelling: boolean;
};

// Starting is the time between pressing Render and the job being queued (the save dialog).
// Notice is the last thing that went wrong outside a job (the dialog, a bad request).
export type RenderUi = { starting: boolean; notice: string };

export type Music = { path: string; volume: number };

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
  seekProgress: number;
  volume: number;
  render: RenderUi;
  queue: RenderJob[];
  music: Music;
};

// The preview volume, 0 to 1. The engine plays loud at its own default, so it starts at half.
const VOLUME_KEY = "cs16hl.previewVolume";
const DEFAULT_VOLUME = 0.5;

function loadVolume(): number {
  const v = Number(localStorage.getItem(VOLUME_KEY));
  return localStorage.getItem(VOLUME_KEY) !== null && v >= 0 && v <= 1 ? v : DEFAULT_VOLUME;
}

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
  seekProgress: 0,
  volume: loadVolume(),
  render: { starting: false, notice: "" },
  queue: [],
  music: { path: "", volume: DEFAULT_MUSIC_VOLUME },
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
  void loadMusic();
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

// chooseFolder asks for a demo folder with the native dialog and rescans it. Cancelling does
// nothing. The folder is remembered by the backend for the next start.
export async function chooseFolder() {
  try {
    const dir = await LibraryService.ChooseFolder(state.dir);
    if (dir) await scan(dir);
  } catch (err) {
    set({ scanError: message(err) });
  }
}

// chooseDemo asks for one .dem file, even outside the current folder, and opens it.
export async function chooseDemo() {
  try {
    const path = await LibraryService.ChooseDemo(state.dir);
    if (path) await openDemo(path);
  } catch (err) {
    set({ scanError: message(err) });
  }
}

export const setFilter = (filter: string) => set({ filter });
export const setDrawer = (drawerOpen: boolean) => set({ drawerOpen });
export const setPreset = (preset: string) => set({ preset });
export const setSeeking = (seeking: boolean) => set({ seeking, seekProgress: 0 });
export const setSeekProgress = (seekProgress: number) => set({ seekProgress });

export function setVolume(volume: number) {
  const v = Math.min(1, Math.max(0, volume));
  localStorage.setItem(VOLUME_KEY, String(v));
  set({ volume: v });
}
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

export const isActive = (j: RenderJob) => j.state === "queued" || j.state === "rendering";

// Music

async function loadMusic() {
  try {
    const saved = await RenderService.LoadSettings();
    set({ music: { path: saved.musicPath, volume: saved.musicVolume || DEFAULT_MUSIC_VOLUME } });
  } catch {
    // The defaults stand: remembering the music is a convenience.
  }
}

let musicSaveTimer: number | undefined;

function saveMusic() {
  window.clearTimeout(musicSaveTimer);
  musicSaveTimer = window.setTimeout(() => {
    const { path, volume } = state.music;
    RenderService.SaveSettings({ musicPath: path, musicVolume: volume }).catch(() => {});
  }, MUSIC_SAVE_DELAY_MS);
}

export async function chooseMusic() {
  try {
    const path = await RenderService.ChooseMusic();
    if (!path) return;
    set({ music: { ...state.music, path }, render: { ...state.render, notice: "" } });
    saveMusic();
  } catch (err) {
    set({ render: { ...state.render, notice: message(err) } });
  }
}

export function clearMusic() {
  set({ music: { ...state.music, path: "" } });
  saveMusic();
}

export function setMusicVolume(volume: number) {
  set({ music: { ...state.music, volume } });
  saveMusic();
}

// Queue

function setRender(patch: Partial<RenderUi>) {
  set({ render: { ...state.render, ...patch } });
}

// Queues a render of the clip list. Without an output path the native save dialog asks for one;
// an explicit path skips it (used to drive the app without a person at the dialog). Several
// renders can wait at once, of any demo: the backend runs them one at a time.
export async function startRender(output?: string) {
  const { selectedPath, clips, preset, music } = state;
  if (!selectedPath || clips.length === 0 || state.render.starting) return;
  setRender({ starting: true, notice: "" });
  try {
    const map = currentMap();
    const path = output ?? (await RenderService.ChooseOutput(map));
    if (!path) {
      setRender({ starting: false });
      return;
    }
    const id = await RenderService.Start({
      demo: selectedPath,
      map,
      clips,
      preset,
      output: path,
      musicPath: music.path,
      musicVolume: music.volume,
      gameVolume: 0,
    });
    addJob({
      id,
      demo: selectedPath.split("/").pop() ?? selectedPath,
      map,
      output: path,
      clips: clips.length,
      state: "queued",
      progress: null,
      message: "",
      cancelling: false,
    });
    setRender({ starting: false });
  } catch (err) {
    setRender({ starting: false, notice: message(err) });
  }
}

// Events can arrive before Start has returned the job id; their effect is kept and applied
// when the job is added. Only the most recent maxEarly unknown ids are kept.
const maxEarly = 50;
const early = new Map<string, Partial<RenderJob>>();

const isTerminal = (j: Pick<RenderJob, "state">) =>
  j.state === "done" || j.state === "failed" || j.state === "cancelled";

// A job never leaves a terminal state, and a late queued event never undoes rendering.
function applicable(current: Pick<RenderJob, "state">, patch: Partial<RenderJob>): boolean {
  if (isTerminal(current)) return false;
  return !(current.state === "rendering" && patch.state === "queued");
}

function addJob(job: RenderJob) {
  const pending = early.get(job.id);
  early.delete(job.id);
  const merged = pending && applicable(job, pending) ? { ...job, ...pending } : job;
  set({ queue: [...state.queue, merged] });
}

function patchJob(id: string, patch: Partial<RenderJob>) {
  const job = state.queue.find((j) => j.id === id);
  if (!job) {
    const prev = early.get(id);
    if (prev && !applicable(prev as Pick<RenderJob, "state">, patch)) return;
    early.delete(id);
    early.set(id, { ...prev, ...patch });
    while (early.size > maxEarly) early.delete(early.keys().next().value as string);
    return;
  }
  if (!applicable(job, patch)) return;
  set({ queue: state.queue.map((j) => (j.id === id ? { ...j, ...patch } : j)) });
}

export function cancelJob(id: string) {
  const job = state.queue.find((j) => j.id === id);
  if (!job || !isActive(job) || job.cancelling) return;
  patchJob(id, { cancelling: true });
  void RenderService.Cancel(id);
}

export function clearFinished() {
  set({ queue: state.queue.filter(isActive) });
}

export function dismissNotice() {
  setRender({ notice: "" });
}

export function openRenderFolder(path: string) {
  RenderService.OpenFolder(path).catch((err: unknown) => setRender({ notice: message(err) }));
}

let renderEventsInstalled = false;

function installRenderEvents() {
  if (renderEventsInstalled) return;
  renderEventsInstalled = true;
  Events.On("render:progress", (e) => {
    const p = e.data as RenderProgress;
    patchJob(p.jobID, {
      state: p.stage === "queued" ? "queued" : "rendering",
      progress: p,
    });
  });
  Events.On("render:done", (e) => {
    const d = e.data as { jobID: string; path: string };
    patchJob(d.jobID, { state: "done", output: d.path, cancelling: false });
  });
  Events.On("render:error", (e) => {
    const d = e.data as { jobID: string; message: string };
    patchJob(d.jobID, { state: "failed", message: d.message, cancelling: false });
  });
  Events.On("render:cancelled", (e) => {
    const d = e.data as { jobID: string };
    patchJob(d.jobID, { state: "cancelled", cancelling: false });
  });
}
