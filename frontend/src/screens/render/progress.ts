import type { RenderJob } from '../../store';

export type ClipState = 'waiting' | 'rendering' | 'rendered' | 'failed' | 'skipped';

export type ClipProgress = { fill: number; state: ClipState };

export type JoinState = 'waiting' | 'joining' | 'done' | 'failed';

export type JoinProgress = { fill: number; state: JoinState };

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

/** The last step, after every clip: its frames count up once the clips are being joined. */
export function joinProgress(job: RenderJob): JoinProgress {
  if (job.state === 'done') {
    return { fill: 1, state: 'done' };
  }

  const p = job.progress;
  if (p?.stage !== 'join') {
    return { fill: 0, state: 'waiting' };
  }

  const fill = p.frames > 0 ? Math.min(1, Math.max(0, p.frame / p.frames)) : 0;

  return { fill, state: job.state === 'failed' ? 'failed' : 'joining' };
}

// One clip has nothing to be joined to, but the video is still being written.
export function joinLabel(clips: number): string {
  return clips === 1 ? 'Writing the video' : 'Joining the clips';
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

  if (p.stage === 'join') {
    return job.clips.length === 1
      ? 'Clip rendered, writing the video'
      : 'All clips rendered, joining them';
  }

  return `Clip ${Math.max(1, p.clip)} of ${p.clips || job.clips.length}`;
}

export function failureTitle(job: RenderJob): string {
  const p = job.progress;

  if (p?.stage === 'capture') {
    return `Clip ${Math.max(1, p.clip)} could not be rendered`;
  }

  if (p?.stage === 'join') {
    return job.clips.length === 1
      ? 'The video could not be written'
      : 'The clips could not be joined';
  }

  return 'The export could not start';
}
