import { useSyncExternalStore } from 'react';
import { Events } from '@wailsio/runtime';

import {
  AnalysisService,
  ClipService,
  LibraryService,
  RenderService,
} from '../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app';
import type {
  AnalysisResult,
  ClipDTO,
  DemoSummary,
  HighlightDTO,
  ProjectDTO,
  RenderProgress,
} from '../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

export type Clip = ClipDTO;
export type Highlight = HighlightDTO;
export type Project = ProjectDTO;

export type Transition = { id: string; label: string };

export const TRANSITIONS: Transition[] = [
  { id: 'none', label: 'None' },
  { id: 'fade', label: 'Fade' },
  { id: 'wipeleft', label: 'Wipe left' },
  { id: 'slideleft', label: 'Slide left' },
  { id: 'zoomin', label: 'Zoom in' },
  { id: 'dissolve', label: 'Dissolve' },
];

export const PRESETS = [
  { id: '1080p60', label: '1080p60 H.264', name: '1080p', detail: '1920 x 1080, 60 fps' },
  { id: '720p60', label: '720p60 H.264', name: '720p', detail: '1280 x 720, 60 fps' },
];

export const TRANSITION_MIN = 0.2;
export const TRANSITION_MAX = 1.5;
const DEFAULT_TRANSITION_SECONDS = 0.5;
const MANUAL_CLIP_SECONDS = 10;
const MIN_CLIP_SECONDS = 0.5;
const SAVE_DELAY_MS = 600;
const VIEW_SAVE_DELAY_MS = 400;

export type View = 'home' | 'editor' | 'render';

export type AnalysisState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; result: AnalysisResult };

export type SaveStatus = 'idle' | 'saving' | 'saved' | 'error';
export type ProjectsStatus = 'loading' | 'ready' | 'error';

export type JobState = 'starting' | 'queued' | 'rendering' | 'done' | 'failed' | 'cancelled';

export type RenderJob = {
  id: string;
  output: string;
  map: string;
  segments: number[];
  clips: Clip[];
  preset: string;
  state: JobState;
  progress: RenderProgress | null;
  message: string;
  cancelling: boolean;
};

export type RenderUi = { starting: boolean; notice: string };

type State = {
  view: View;
  dir: string;
  demos: DemoSummary[];
  scanning: boolean;
  scanError: string;
  projects: Project[];
  projectsStatus: ProjectsStatus;
  projectsError: string;
  selectedPath: string | null;
  analysis: AnalysisState;
  clipsError: string;
  matchIndex: number;
  player: string;
  clips: Clip[];
  saveStatus: SaveStatus;
  selectedClipId: string | null;
  selectedHighlightId: string | null;
  cutSelected: boolean;
  cursor: number;
  seek: { time: number; n: number };
  preset: string;
  seeking: boolean;
  seekProgress: number;
  scrubbing: boolean;
  volume: number;
  render: RenderUi;
  job: RenderJob | null;
};

// The first version of the preview defaulted to 50%, which was far too loud, so the stored
// value moved to a new key and old ones are ignored.
const VOLUME_KEY = 'cs16hl.previewVolume.v2';
const DEFAULT_VOLUME = 0.05;
const VIEW_KEY = 'cs16hl.project.';

function loadVolume(): number {
  const raw = localStorage.getItem(VOLUME_KEY);
  const v = Number(raw);

  return raw !== null && v >= 0 && v <= 1 ? v : DEFAULT_VOLUME;
}

type SavedView = { match: number; player: string; cursor: number };

function loadView(path: string): SavedView {
  const none: SavedView = { match: 0, player: '', cursor: 0 };

  try {
    const raw = JSON.parse(localStorage.getItem(VIEW_KEY + path) ?? 'null') as Partial<SavedView>;
    if (!raw) {
      return none;
    }

    return {
      match: Number.isInteger(raw.match) && (raw.match as number) >= 0 ? (raw.match as number) : 0,
      player: typeof raw.player === 'string' ? raw.player : '',
      cursor: typeof raw.cursor === 'number' && raw.cursor >= 0 ? raw.cursor : 0,
    };
  } catch {
    return none;
  }
}

let state: State = {
  view: 'home',
  dir: '',
  demos: [],
  scanning: false,
  scanError: '',
  projects: [],
  projectsStatus: 'loading',
  projectsError: '',
  selectedPath: null,
  analysis: { status: 'idle' },
  clipsError: '',
  matchIndex: 0,
  player: '',
  clips: [],
  saveStatus: 'idle',
  selectedClipId: null,
  selectedHighlightId: null,
  cutSelected: false,
  cursor: 0,
  seek: { time: 0, n: 0 },
  preset: PRESETS[0].id,
  seeking: false,
  seekProgress: 0,
  scrubbing: false,
  volume: loadVolume(),
  render: { starting: false, notice: '' },
  job: null,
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

export function fileName(path: string): string {
  return path.split(/[\\/]/).pop() || path;
}

let viewTimer: ReturnType<typeof setTimeout> | undefined;

function writeView() {
  clearTimeout(viewTimer);

  if (!state.selectedPath || state.analysis.status !== 'ready') {
    return;
  }

  const saved: SavedView = {
    match: state.matchIndex,
    player: state.player,
    cursor: Math.round(state.cursor * 10) / 10,
  };

  try {
    localStorage.setItem(VIEW_KEY + state.selectedPath, JSON.stringify(saved));
  } catch {}
}

function persistView() {
  clearTimeout(viewTimer);
  viewTimer = setTimeout(writeView, VIEW_SAVE_DELAY_MS);
}

export async function init() {
  installRenderEvents();
  window.addEventListener('beforeunload', writeView);

  const dir = await LibraryService.DefaultDir();
  set({ dir });
  await scan(dir);
}

export async function scan(dir: string = state.dir) {
  set({ dir, scanning: true, scanError: '' });

  try {
    const demos = (await LibraryService.Scan(dir)) ?? [];
    set({ demos, scanning: false });
  } catch (err) {
    set({ demos: [], scanning: false, scanError: message(err) });
  }

  await refreshProjects();
}

let projectsLoading: Promise<void> = Promise.resolve();

export function refreshProjects(): Promise<void> {
  const run = async () => {
    try {
      const known = await LibraryService.DemoPaths(state.dir).catch(() =>
        state.demos.map((d) => d.path),
      );
      const projects = (await ClipService.Projects(known ?? [])) ?? [];
      set({ projects, projectsStatus: 'ready', projectsError: '' });
    } catch (err) {
      set({ projectsStatus: 'error', projectsError: message(err) });
    }
  };

  projectsLoading = run();

  return projectsLoading;
}

export async function removeProject(demoPath: string) {
  await ClipService.DeleteProject(demoPath);

  try {
    localStorage.removeItem(VIEW_KEY + demoPath);
  } catch {}

  await refreshProjects();
}

export async function chooseFolder() {
  try {
    const dir = await LibraryService.ChooseFolder(state.dir);
    if (dir) {
      await scan(dir);
    }
  } catch (err) {
    set({ scanError: message(err) });
  }
}

export async function chooseDemo() {
  try {
    const path = await LibraryService.ChooseDemo(state.dir);
    if (path) {
      await openDemo(path);
    }
  } catch (err) {
    set({ scanError: message(err) });
  }
}

export const setPreset = (preset: string) => set({ preset });
export const setSeeking = (seeking: boolean) => set({ seeking, seekProgress: 0 });
export const setSeekProgress = (seekProgress: number) => set({ seekProgress });
export const setScrubbing = (scrubbing: boolean) => set({ scrubbing });

export function setVolume(volume: number) {
  const v = Math.min(1, Math.max(0, volume));
  localStorage.setItem(VOLUME_KEY, String(v));
  set({ volume: v });
}

export function setCursor(cursor: number) {
  set({ cursor });
  persistView();
}

export function requestSeek(time: number) {
  set({ cursor: time, seek: { time, n: state.seek.n + 1 } });
  persistView();
}

export function selectClip(id: string | null, cut = false) {
  const clip = state.clips.find((c) => c.id === id);
  set({
    selectedClipId: clip ? clip.id : null,
    selectedHighlightId: clip && clip.source !== 'manual' ? clip.source : null,
    cutSelected: clip !== undefined && cut,
  });
}

export function selectHighlight(id: string | null) {
  const clipId = id === null ? undefined : state.clips.find((c) => c.source === id)?.id;
  set({ selectedHighlightId: id, selectedClipId: clipId ?? null, cutSelected: false });
}

function resetProject(patch: Partial<State>) {
  set({
    selectedPath: null,
    analysis: { status: 'idle' },
    clipsError: '',
    clips: [],
    saveStatus: 'idle',
    matchIndex: 0,
    player: '',
    cursor: 0,
    selectedClipId: null,
    selectedHighlightId: null,
    cutSelected: false,
    seeking: false,
    scrubbing: false,
    ...patch,
  });
}

export async function openDemo(path: string) {
  await flushSave();
  const saved = loadView(path);
  resetProject({
    view: 'editor',
    selectedPath: path,
    analysis: { status: 'loading' },
    matchIndex: saved.match,
    player: saved.player,
    cursor: saved.cursor,
    seek: { time: saved.cursor, n: state.seek.n + 1 },
    render: { starting: false, notice: '' },
    job: null,
  });

  const stale = () => state.selectedPath !== path;
  let player = saved.player;
  let matchIndex = saved.match;
  const [first, firstList] = await Promise.all([
    settle(AnalysisService.Analyze(path, player)),
    settle(ClipService.Load(path, matchIndex)),
  ]);

  if (stale()) {
    return;
  }

  let analysis = first;
  let list = firstList;

  if (analysis.status === 'rejected' && player !== '') {
    player = '';
    analysis = await settle(AnalysisService.Analyze(path, ''));

    if (stale()) {
      return;
    }
  }

  if (
    analysis.status === 'fulfilled' &&
    matchIndex !== 0 &&
    matchIndex >= (analysis.value.matches ?? []).length
  ) {
    matchIndex = 0;
    list = await settle(ClipService.Load(path, 0));

    if (stale()) {
      return;
    }
  }

  const cursor =
    analysis.status === 'fulfilled'
      ? Math.min(state.cursor, matchDuration(analysis.value, matchIndex))
      : state.cursor;

  set({
    player,
    matchIndex,
    cursor,
    analysis:
      analysis.status === 'fulfilled'
        ? { status: 'ready', result: analysis.value }
        : { status: 'error', message: message(analysis.reason) },
    clips: list.status === 'fulfilled' ? (list.value.clips ?? []) : [],
    clipsError: list.status === 'fulfilled' ? '' : message(list.reason),
  });

  if (list.status === 'fulfilled' && analysis.status === 'fulfilled') {
    await createProject(path, matchIndex);
  }
}

function settle<T>(p: Promise<T>): Promise<PromiseSettledResult<T>> {
  return Promise.allSettled([p]).then((r) => r[0]);
}

function matchDuration(result: AnalysisResult, index: number): number {
  const matches = result.matches ?? [];

  return matches[Math.min(index, matches.length - 1)]?.durationSeconds ?? 0;
}

// A project exists from the moment its demo is opened. Only a clip list that loaded fine and
// belongs to a demo without a project is written, so an unreadable list is never overwritten.
async function createProject(path: string, match: number) {
  await projectsLoading;

  if (state.projectsStatus !== 'ready' || state.projects.some((p) => p.demoPath === path)) {
    return;
  }

  try {
    await ClipService.Save(path, match, { clips: [] });
  } catch {}
}

export async function reloadClips() {
  const path = state.selectedPath;
  if (!path) {
    return;
  }

  const match = state.matchIndex;

  try {
    const list = await ClipService.Load(path, match);

    if (state.selectedPath === path && state.matchIndex === match) {
      set({ clips: list.clips ?? [], clipsError: '' });
    }
  } catch (err) {
    if (state.selectedPath === path && state.matchIndex === match) {
      set({ clipsError: message(err) });
    }
  }
}

export async function goHome() {
  await flushSave();
  writeView();
  resetProject({ view: 'home', job: null, render: { starting: false, notice: '' } });
  void refreshProjects();
}

export async function setPlayer(slot: string) {
  const path = state.selectedPath;
  if (!path) {
    return;
  }

  set({ player: slot });
  persistView();

  try {
    const result = await AnalysisService.Analyze(path, slot);

    if (state.selectedPath === path && state.player === slot) {
      set({ analysis: { status: 'ready', result } });
    }
  } catch (err) {
    set({ analysis: { status: 'error', message: message(err) } });
  }
}

export async function setMatch(matchIndex: number) {
  const path = state.selectedPath;
  if (!path || matchIndex === state.matchIndex) {
    return;
  }

  await flushSave();
  set({
    matchIndex,
    clips: [],
    clipsError: '',
    saveStatus: 'idle',
    cursor: 0,
    seek: { time: 0, n: state.seek.n + 1 },
    selectedClipId: null,
    selectedHighlightId: null,
    cutSelected: false,
  });
  persistView();
  await reloadClips();
}

let saveTimer: ReturnType<typeof setTimeout> | undefined;
let pending: { path: string; match: number; clips: Clip[] } | null = null;

function editable(): boolean {
  return state.selectedPath !== null && state.analysis.status === 'ready' && !state.clipsError;
}

function changeClips(clips: Clip[]) {
  if (!editable() || !state.selectedPath) {
    return;
  }

  set({ clips, saveStatus: 'saving' });
  pending = { path: state.selectedPath, match: state.matchIndex, clips };
  clearTimeout(saveTimer);
  saveTimer = setTimeout(() => void flushSave(), SAVE_DELAY_MS);
}

async function flushSave() {
  clearTimeout(saveTimer);
  const job = pending;
  pending = null;

  if (!job) {
    return;
  }

  try {
    await ClipService.Save(job.path, job.match, { clips: job.clips });

    if (state.selectedPath === job.path && state.matchIndex === job.match && !pending) {
      set({ saveStatus: 'saved' });
    }
  } catch {
    if (state.selectedPath === job.path && state.matchIndex === job.match) {
      set({ saveStatus: 'error' });
    }
  }
}

export function highlightClipId(h: Highlight): string {
  return `hl-${h.id}`;
}

function newClip(patch: Pick<Clip, 'id' | 'start' | 'end' | 'label' | 'source'>): Clip {
  return { ...patch, transition: 'none', transitionDuration: DEFAULT_TRANSITION_SECONDS };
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
  if (isDuplicateClick(`hl-${h.id}`, at)) {
    return;
  }

  const id = highlightClipId(h);
  if (state.clips.some((c) => c.id === id)) {
    removeClip(id);

    return;
  }

  const clip = newClip({ id, start: h.start, end: h.end, label: h.title, source: h.id });
  changeClips([...state.clips, clip]);
  set({ selectedClipId: id, selectedHighlightId: h.id, cutSelected: false });
}

/** Puts a highlight in the video unless it is there already, and returns the clip's id. */
export function addHighlightClip(h: Highlight): string {
  const id = highlightClipId(h);

  if (!state.clips.some((c) => c.id === id)) {
    const clip = newClip({ id, start: h.start, end: h.end, label: h.title, source: h.id });
    changeClips([...state.clips, clip]);
    set({ selectedClipId: id, selectedHighlightId: h.id, cutSelected: false });
  }

  return id;
}

export function addManualClip(duration: number, at: number = performance.now()) {
  if (isDuplicateClick('add-clip', at)) {
    return;
  }

  const start = Math.max(0, Math.min(state.cursor, duration - MANUAL_CLIP_SECONDS));
  const end = Math.min(duration, start + MANUAL_CLIP_SECONDS);
  const id = `manual-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`;
  changeClips([
    ...state.clips,
    newClip({ id, start, end, label: 'Manual clip', source: 'manual' }),
  ]);
  set({ selectedClipId: id, selectedHighlightId: null, cutSelected: false });
}

export function removeClip(id: string) {
  changeClips(state.clips.filter((c) => c.id !== id));

  if (state.selectedClipId === id) {
    set({ selectedClipId: null, cutSelected: false });
  }
}

export function moveClip(id: string, delta: -1 | 1) {
  const i = state.clips.findIndex((c) => c.id === id);

  reorderClip(id, i + delta);
}

export function reorderClip(id: string, to: number) {
  const from = state.clips.findIndex((c) => c.id === id);
  if (from < 0 || to < 0 || to >= state.clips.length || to === from) {
    return;
  }

  const clips = [...state.clips];
  const [clip] = clips.splice(from, 1);
  clips.splice(to, 0, clip);
  changeClips(clips);
}

export function setClipLabel(id: string, label: string) {
  changeClips(state.clips.map((c) => (c.id === id ? { ...c, label } : c)));
}

export function setClipRange(id: string, patch: { start?: number; end?: number }, max: number) {
  changeClips(
    state.clips.map((c) => {
      if (c.id !== id) {
        return c;
      }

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

export function totalSeconds(clips: Clip[]): number {
  return clips.reduce((sum, c, i) => {
    const overlap = i < clips.length - 1 && c.transition !== 'none' ? c.transitionDuration : 0;

    return sum + (c.end - c.start) - overlap;
  }, 0);
}

export function currentMap(): string {
  const a = state.analysis;
  if (a.status !== 'ready') {
    return '';
  }

  const matches = a.result.matches ?? [];

  return matches[Math.min(state.matchIndex, matches.length - 1)]?.map ?? '';
}

function setRender(patch: Partial<RenderUi>) {
  set({ render: { ...state.render, ...patch } });
}

export function dismissNotice() {
  setRender({ notice: '' });
}

/** The export screen before anything runs: the job is only made once a file is chosen. */
export function openExport() {
  if (!state.selectedPath || state.clips.length === 0 || state.render.starting) {
    return;
  }

  set({ view: 'render', job: null, render: { starting: false, notice: '' } });
}

export async function startRender() {
  const { selectedPath, clips } = state;
  if (!selectedPath || clips.length === 0 || state.render.starting) {
    return;
  }

  setRender({ starting: true, notice: '' });

  try {
    const path = await RenderService.ChooseOutput(currentMap());
    if (!path) {
      setRender({ starting: false });

      return;
    }

    await begin(path);
    setRender({ starting: false });
  } catch (err) {
    setRender({ starting: false, notice: message(err) });
  }
}

export async function retryRender() {
  const job = state.job;
  if (!job) {
    return;
  }

  const next: RenderJob = {
    ...job,
    id: '',
    preset: state.preset,
    state: 'starting',
    progress: null,
    message: '',
    cancelling: false,
  };
  set({ job: next });

  try {
    await begin(job.output);
  } catch (err) {
    set({ job: { ...next, state: 'failed', message: message(err) } });
  }
}

async function begin(output: string) {
  const { selectedPath, clips, preset } = state;
  if (!selectedPath) {
    return;
  }

  const map = currentMap();
  const id = await RenderService.Start({
    demo: selectedPath,
    map,
    clips,
    preset,
    output,
    gameVolume: 0,
  });

  const job: RenderJob = {
    id,
    output,
    map,
    segments: clips.map((c) => c.end - c.start),
    clips,
    preset,
    state: 'queued',
    progress: null,
    message: '',
    cancelling: false,
  };

  const seen = takeEarly(id);
  if (seen?.state === 'cancelled') {
    set({ view: 'editor', job: null });

    return;
  }

  set({ view: 'render', job: seen && applicable(job, seen) ? { ...job, ...seen } : job });
}

export function backToEditor() {
  set({ view: 'editor', job: null, render: { starting: false, notice: '' } });
}

export function cancelRender() {
  const job = state.job;
  if (!job || job.cancelling || job.id === '' || isTerminal(job)) {
    return;
  }

  set({ job: { ...job, cancelling: true } });
  void RenderService.Cancel(job.id).catch(() => {});
}

export function openVideo(path: string) {
  RenderService.OpenVideo(path).catch((err: unknown) => setRender({ notice: message(err) }));
}

export function openRenderFolder(path: string) {
  RenderService.OpenFolder(path).catch((err: unknown) => setRender({ notice: message(err) }));
}

// Events can arrive before Start has returned the job id; their effect is kept and applied
// when the job is created. Only the most recent maxEarly unknown ids are kept.
const maxEarly = 50;
const early = new Map<string, Partial<RenderJob>>();

const isTerminal = (j: Pick<RenderJob, 'state'>) =>
  j.state === 'done' || j.state === 'failed' || j.state === 'cancelled';

function applicable(current: Pick<RenderJob, 'state'>, patch: Partial<RenderJob>): boolean {
  if (isTerminal(current)) {
    return false;
  }

  return !(current.state === 'rendering' && patch.state === 'queued');
}

function takeEarly(id: string): Partial<RenderJob> | undefined {
  const found = early.get(id);
  early.delete(id);

  return found;
}

function patchJob(id: string, patch: Partial<RenderJob>) {
  const job = state.job;
  if (!job || job.id !== id) {
    const prev = early.get(id);
    if (prev && !applicable(prev as Pick<RenderJob, 'state'>, patch)) {
      return;
    }

    early.delete(id);
    early.set(id, { ...prev, ...patch });

    while (early.size > maxEarly) {
      early.delete(early.keys().next().value as string);
    }

    return;
  }

  if (!applicable(job, patch)) {
    return;
  }

  if (patch.state === 'cancelled') {
    set({ view: 'editor', job: null });

    return;
  }

  set({ job: { ...job, ...patch } });
}

let renderEventsInstalled = false;

function installRenderEvents() {
  if (renderEventsInstalled) {
    return;
  }

  renderEventsInstalled = true;
  Events.On('render:progress', (e) => {
    const p = e.data as RenderProgress;
    patchJob(p.jobID, {
      state: p.stage === 'queued' ? 'queued' : 'rendering',
      progress: p,
    });
  });

  Events.On('render:done', (e) => {
    const d = e.data as { jobID: string; path: string };
    patchJob(d.jobID, { state: 'done', output: d.path, cancelling: false });
  });

  Events.On('render:error', (e) => {
    const d = e.data as { jobID: string; message: string };
    patchJob(d.jobID, { state: 'failed', message: d.message, cancelling: false });
  });

  Events.On('render:cancelled', (e) => {
    const d = e.data as { jobID: string };
    patchJob(d.jobID, { state: 'cancelled', cancelling: false });
  });
}
