import type { RenderJob } from '../../store';

export type ClipState = 'waiting' | 'rendering' | 'rendered' | 'failed' | 'skipped';

export type ClipProgress = { fill: number; state: ClipState };

export function isRunning(job: RenderJob): boolean {
  return job.state === 'starting' || job.state === 'queued' || job.state === 'rendering';
}

/** How far each clip is, from the stage, clip number and frame counts of the last event. */
export function clipProgress(job: RenderJob): ClipProgress[] {
  const p = job.progress;
  const failed = job.state === 'failed';
  const allCaptured = job.state === 'done' || p?.stage === 'join';
  const current = p?.stage === 'capture' ? p.clip - 1 : -1;

  return job.clips.map((_, i) => {
    if (allCaptured || i < current) {
      return { fill: 1, state: 'rendered' };
    }

    if (i !== current || !p) {
      return { fill: 0, state: failed ? 'skipped' : 'waiting' };
    }

    const fill = p.frames > 0 ? Math.min(1, Math.max(0, p.frame / p.frames)) : 0;

    return { fill, state: failed ? 'failed' : 'rendering' };
  });
}

export function statusLine(job: RenderJob): string {
  const p = job.progress;

  if (job.state === 'done') {
    return job.clips.length === 1
      ? 'The clip was rendered'
      : `All ${job.clips.length} clips rendered`;
  }

  if (job.state === 'failed') {
    return '';
  }

  if (job.cancelling) {
    return 'Cancelling';
  }

  if (p?.stage === 'queued') {
    return 'Waiting for another export to finish';
  }

  if (!p) {
    return 'Starting';
  }

  return p.stage === 'join'
    ? 'Joining the clips'
    : `Clip ${Math.max(1, p.clip)} of ${p.clips || job.clips.length}`;
}

export function failureTitle(job: RenderJob): string {
  const p = job.progress;

  if (p?.stage === 'capture') {
    return `Clip ${Math.max(1, p.clip)} could not be rendered`;
  }

  return p?.stage === 'join' ? 'The clips could not be joined' : 'The export could not start';
}
