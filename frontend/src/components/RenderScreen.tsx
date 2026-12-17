import { Icon } from './Icon';

import { eta } from '../format';
import {
  backToEditor,
  cancelRender,
  fileName,
  goHome,
  openRenderFolder,
  openVideo,
  retryRender,
  useStore,
  type RenderJob,
} from '../store';

function segmentFill(job: RenderJob, index: number): number {
  const p = job.progress;

  if (job.state === 'done') {
    return 1;
  }

  if (!p) {
    return 0;
  }

  if (p.stage === 'join') {
    return 1;
  }

  const current = p.clip - 1;
  if (index < current) {
    return 1;
  }

  if (index > current || p.frames <= 0) {
    return 0;
  }

  return Math.min(1, Math.max(0, p.frame / p.frames));
}

function status(job: RenderJob): string {
  const p = job.progress;

  if (job.cancelling) {
    return 'Cancelling';
  }

  if (job.state === 'starting' || (job.state === 'queued' && !p)) {
    return 'Starting';
  }

  if (job.state === 'queued') {
    return 'Waiting';
  }

  if (!p) {
    return 'Starting';
  }

  return p.stage === 'join'
    ? 'Joining the clips'
    : `Clip ${Math.max(1, p.clip)} of ${p.clips || job.segments.length}`;
}

function Bar({ job }: { job: RenderJob }) {
  const total = job.segments.reduce((a, b) => a + b, 0) || 1;
  const joining = job.progress?.stage === 'join' && job.state !== 'done';

  return (
    <div
      className="rbar"
      role="progressbar"
      aria-label="Render progress"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(job.state === 'done' ? 100 : (job.progress?.percent ?? 0))}
      data-joining={joining}
    >
      {job.segments.map((len, i) => (
        <span key={i} className="rbar-seg" style={{ flexGrow: len / total, flexBasis: 0 }}>
          <i style={{ transform: `scaleX(${segmentFill(job, i)})` }} />
          <b>{i + 1}</b>
        </span>
      ))}
    </div>
  );
}

export function RenderScreen() {
  const job = useStore((s) => s.job);
  const notice = useStore((s) => s.render.notice);

  if (!job) {
    return null;
  }

  const name = fileName(job.output);
  const percent = Math.round(Math.max(0, Math.min(100, job.progress?.percent ?? 0)));
  const joining = job.progress?.stage === 'join';
  const running = job.state === 'starting' || job.state === 'queued' || job.state === 'rendering';

  const heading =
    job.state === 'done'
      ? 'Render finished'
      : job.state === 'failed'
        ? 'Render failed'
        : 'Rendering';

  return (
    <div className="render-screen">
      <header className="toolbar">
        <h1 className="app-name">CS 1.6 Highlights</h1>
        <span className="project-name">{heading}</span>
      </header>

      <main className="render-main" aria-labelledby="render-name">
        <div className="render-body">
          <h2 id="render-name" className="render-name">
            {name}
          </h2>

          <p className="render-sub">
            {job.map} / {job.segments.length} {job.segments.length === 1 ? 'clip' : 'clips'}
          </p>

          <Bar job={job} />

          <div className="render-stats" role={job.state === 'failed' ? 'alert' : 'status'}>
            {running && (
              <>
                <span className="render-state">{status(job)}</span>
                <span className="render-percent">{percent}%</span>

                <span className="render-eta">
                  {job.progress && !joining && !job.cancelling ? eta(job.progress.etaSeconds) : ''}
                </span>
              </>
            )}

            {job.state === 'done' && <span className="render-state render-done">Video ready</span>}

            {job.state === 'failed' && (
              <span className="render-state render-fail-title">The render failed</span>
            )}
          </div>

          <div className="render-actions">
            {running && (
              <button
                type="button"
                className="btn btn-wide"
                disabled={job.cancelling || job.id === ''}
                onClick={cancelRender}
              >
                Cancel render
              </button>
            )}

            {job.state === 'done' && (
              <>
                <button
                  type="button"
                  className="btn btn-big btn-primary"
                  onClick={() => openVideo(job.output)}
                >
                  Open video
                </button>

                <button type="button" className="btn btn-big" onClick={backToEditor}>
                  Back to editor
                </button>

                <button type="button" className="btn btn-big" onClick={() => void goHome('demos')}>
                  New project
                </button>
              </>
            )}

            {job.state === 'failed' && (
              <>
                <button
                  type="button"
                  className="btn btn-big btn-primary"
                  onClick={() => void retryRender()}
                >
                  Try again
                </button>

                <button type="button" className="btn btn-big" onClick={backToEditor}>
                  Back to editor
                </button>
              </>
            )}
          </div>

          <div className="render-detail">
            {job.state === 'done' && (
              <>
                <p className="render-path">
                  <span className="selectable">{job.output}</span>

                  <button
                    type="button"
                    className="btn btn-quiet"
                    onClick={() => openRenderFolder(job.output)}
                  >
                    <Icon name="folder" />
                    Show in folder
                  </button>
                </p>

                {notice && (
                  <p className="render-error" role="alert">
                    {notice}
                  </p>
                )}
              </>
            )}

            {job.state === 'failed' && (
              <p className="render-error selectable">
                {job.message || 'No details were reported.'}
              </p>
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
