import { eta } from "../format";
import {
  PRESETS,
  cancelJob,
  chooseMusic,
  clearFinished,
  clearMusic,
  dismissNotice,
  isActive,
  openRenderFolder,
  setMusicVolume,
  setPreset,
  startRender,
  useStore,
  type RenderJob,
} from "../store";

const MUSIC_VOLUME_MIN = 0.05;

function fileName(path: string): string {
  return path.split("/").pop() || path;
}

function stateText(job: RenderJob): string {
  const p = job.progress;
  if (job.cancelling) return "Cancelling";
  switch (job.state) {
    case "queued":
      return "Waiting";
    case "done":
      return "Done";
    case "cancelled":
      return "Cancelled";
    case "failed":
      return "Failed";
  }
  if (!p) return "Starting";
  if (p.stage === "join") return "Joining the clips";
  return p.frames > 0 ? `Clip ${p.clip} of ${p.clips}` : `Clip ${p.clip} of ${p.clips}, starting`;
}

// Running and waiting renders first, in the order they run; finished ones after, newest first.
function ordered(queue: RenderJob[]): RenderJob[] {
  return [...queue.filter(isActive), ...queue.filter((j) => !isActive(j)).reverse()];
}

function MusicRow() {
  const music = useStore((s) => s.music);
  const percent = Math.round(music.volume * 100);

  return (
    <div className="render-music">
      <span className="render-music-label" id="music-label">
        Music
      </span>
      <button
        type="button"
        className="btn render-music-pick"
        aria-labelledby="music-label music-file"
        data-tip={music.path || "Play a song under the game audio"}
        onClick={() => void chooseMusic()}
      >
        <span id="music-file" className="render-music-file">
          {music.path ? fileName(music.path) : "Choose a file"}
        </span>
      </button>
      {music.path && (
        <>
          <button
            type="button"
            className="btn btn-icon"
            aria-label="Remove the music"
            data-tip="Render without music"
            onClick={clearMusic}
          >
            <svg viewBox="0 0 16 16" aria-hidden="true">
              <path d="M4 4l8 8M12 4l-8 8" />
            </svg>
          </button>
          <label className="render-music-volume">
            <span>Volume</span>
            <input
              type="range"
              min={MUSIC_VOLUME_MIN * 100}
              max={100}
              step={5}
              value={percent}
              aria-valuetext={`${percent} percent`}
              onChange={(e) => setMusicVolume(Number(e.target.value) / 100)}
            />
            <output>{percent}%</output>
          </label>
        </>
      )}
    </div>
  );
}

function QueueJob({ job }: { job: RenderJob }) {
  const p = job.progress;
  const percent = Math.max(0, Math.min(100, p?.percent ?? 0));
  return (
    <li className="queue-job" data-state={job.state}>
      <div className="queue-main">
        <span className="queue-name" data-tip={job.output}>
          {fileName(job.output)}
        </span>
        <span className="queue-sub">
          {job.map || job.demo} &middot; {job.clips} {job.clips === 1 ? "clip" : "clips"}
        </span>
      </div>
      <div className="queue-actions">
        {isActive(job) && (
          <button
            type="button"
            className="btn"
            disabled={job.cancelling}
            aria-label={`Cancel ${fileName(job.output)}`}
            onClick={() => cancelJob(job.id)}
          >
            Cancel
          </button>
        )}
        {job.state === "done" && (
          <button
            type="button"
            className="btn"
            aria-label={`Open the folder of ${fileName(job.output)}`}
            onClick={() => openRenderFolder(job.output)}
          >
            Open folder
          </button>
        )}
      </div>
      {job.state === "rendering" && (
        <progress
          className="render-bar queue-bar"
          max={100}
          value={percent}
          aria-label={`Progress of ${fileName(job.output)}`}
        />
      )}
      <p className="queue-state" role={job.state === "failed" ? "alert" : "status"}>
        <span className={job.state === "failed" ? "queue-failed" : undefined}>
          {stateText(job)}
        </span>
        {job.state === "rendering" && !job.cancelling && (
          <span className="render-eta">
            {Math.round(percent)}%
            {p && p.stage !== "join" && eta(p.etaSeconds) && ` · ${eta(p.etaSeconds)}`}
          </span>
        )}
      </p>
      {job.state === "failed" && job.message && (
        <p className="queue-message note-error" data-tip={job.message}>
          {job.message}
        </p>
      )}
    </li>
  );
}

function Queue() {
  const queue = useStore((s) => s.queue);
  if (queue.length === 0) return null;
  const finished = queue.filter((j) => !isActive(j)).length;
  const active = queue.length - finished;

  return (
    <section className="queue" id="render-queue" aria-label="Render queue">
      <div className="queue-head">
        <h4 className="queue-title">
          Queue
          {active > 0 && <span className="queue-count">{active} active</span>}
        </h4>
        {finished > 0 && (
          <button type="button" className="btn btn-quiet" onClick={clearFinished}>
            Clear finished
          </button>
        )}
      </div>
      <ul className="queue-list">
        {ordered(queue).map((job) => (
          <QueueJob key={job.id} job={job} />
        ))}
      </ul>
    </section>
  );
}

export function RenderPanel() {
  const preset = useStore((s) => s.preset);
  const clips = useStore((s) => s.clips.length);
  const starting = useStore((s) => s.render.starting);
  const notice = useStore((s) => s.render.notice);

  return (
    <section className="panel render" aria-label="Render">
      <h3 className="panel-title">Render</h3>
      <label className="labeled labeled-wide">
        <span>Output</span>
        <select className="field" value={preset} onChange={(e) => setPreset(e.target.value)}>
          {PRESETS.map((p) => (
            <option key={p.id} value={p.id}>
              {p.label}
            </option>
          ))}
        </select>
      </label>
      <button
        type="button"
        className="btn btn-primary"
        disabled={clips === 0 || starting}
        aria-describedby="render-note"
        onClick={() => void startRender()}
      >
        Render
      </button>
      <MusicRow />

      {clips === 0 && (
        <p className="note" id="render-note">
          Add at least one clip to render.
        </p>
      )}
      {starting && (
        <p className="note" id="render-note" role="status">
          Choose where to save the video.
        </p>
      )}
      {notice && (
        <div className="render-result" id="render-note" role="alert">
          <p className="note note-error">{notice}</p>
          <button type="button" className="btn" onClick={dismissNotice}>
            Dismiss
          </button>
        </div>
      )}

      <Queue />
    </section>
  );
}
