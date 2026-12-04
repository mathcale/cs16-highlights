import { eta } from "../format";
import {
  PRESETS,
  cancelRender,
  dismissRender,
  isRendering,
  openRenderFolder,
  setPreset,
  startRender,
  useStore,
} from "../store";

function stageText(p: {
  stage: string;
  clip: number;
  clips: number;
  frame: number;
  frames: number;
} | null): string {
  if (!p) return "Starting";
  switch (p.stage) {
    case "queued":
      return "Waiting for the render in progress";
    case "join":
      return "Joining the clips";
    default:
      return p.frames > 0
        ? `Clip ${p.clip} of ${p.clips}, frame ${p.frame}/${p.frames}`
        : `Clip ${p.clip} of ${p.clips}, starting`;
  }
}

export function RenderPanel() {
  const preset = useStore((s) => s.preset);
  const clips = useStore((s) => s.clips.length);
  const render = useStore((s) => s.render);
  const busy = isRendering(render);

  return (
    <section className="panel render" aria-label="Render">
      <h3 className="panel-title">Render</h3>
      <label className="labeled labeled-wide">
        <span>Output</span>
        <select
          className="field"
          value={preset}
          disabled={busy}
          onChange={(e) => setPreset(e.target.value)}
        >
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
        disabled={clips === 0 || busy}
        aria-describedby="render-note"
        onClick={() => void startRender()}
      >
        Render
      </button>

      {clips === 0 && !busy && (
        <p className="note" id="render-note">
          Add at least one clip to render.
        </p>
      )}

      {render.status === "starting" && (
        <p className="note" id="render-note" role="status">
          Choose where to save the video.
        </p>
      )}

      {render.status === "running" && (
        <div className="render-run" id="render-note">
          <progress
            className="render-bar"
            max={100}
            value={Math.max(0, render.progress?.percent ?? 0)}
            aria-label="Render progress"
          />
          <p className="render-stage" role="status">
            {render.cancelling ? "Cancelling" : stageText(render.progress)}
            {!render.cancelling && render.progress && render.progress.stage !== "queued" && (
              <span className="render-eta">{eta(render.progress.etaSeconds)}</span>
            )}
          </p>
          <button
            type="button"
            className="btn"
            disabled={render.cancelling}
            onClick={cancelRender}
          >
            Cancel
          </button>
        </div>
      )}

      {render.status === "done" && (
        <div className="render-result" id="render-note" role="status">
          <p className="render-path">
            Saved{" "}
            {render.path.split("/").map((part, i) => (
              <span key={i}>
                {i > 0 && "/"}
                <wbr />
                {part}
              </span>
            ))}
          </p>
          <div className="render-actions">
            <button type="button" className="btn" onClick={openRenderFolder}>
              Open folder
            </button>
            <button type="button" className="btn" onClick={dismissRender}>
              Dismiss
            </button>
          </div>
        </div>
      )}

      {render.status === "cancelled" && (
        <div className="render-result" id="render-note" role="status">
          <p className="note">Render cancelled.</p>
          <button type="button" className="btn" onClick={dismissRender}>
            Dismiss
          </button>
        </div>
      )}

      {render.status === "error" && (
        <div className="render-result" id="render-note" role="alert">
          <p className="note note-error">{render.message}</p>
          <button type="button" className="btn" onClick={dismissRender}>
            Dismiss
          </button>
        </div>
      )}
    </section>
  );
}
