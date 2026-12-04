import { Fragment } from "react";
import { clock, clockFine, length } from "../format";
import {
  TRANSITIONS,
  TRANSITION_MAX,
  TRANSITION_MIN,
  moveClip,
  removeClip,
  requestSeek,
  setTransition,
  totalSeconds,
  useStore,
} from "../store";

const STATUS_TEXT = {
  idle: "",
  saving: "Saving",
  saved: "Saved",
  error: "Could not save",
};

export function ClipPanel({ duration }: { duration: number }) {
  const clips = useStore((s) => s.clips);
  const status = useStore((s) => s.saveStatus);
  const total = totalSeconds(clips);

  return (
    <section className="panel clips" aria-label="Clip list">
      <div className="panel-head">
        <h3 className="panel-title">Clips</h3>
        <p className="panel-total">
          <strong>{clockFine(total)}</strong>
          <span className={`save save-${status}`}>{STATUS_TEXT[status]}</span>
        </p>
      </div>

      {clips.length === 0 ? (
        <p className="note">
          No clips yet. Click a highlight on the timeline, or place the cursor and add a clip.
        </p>
      ) : (
        <ol className="clip-list">
          {clips.map((c, i) => (
            <Fragment key={c.id}>
              <li className="clip">
                <button
                  type="button"
                  className="clip-main"
                  data-tip="Show the start of this clip in the preview"
                  onClick={() => requestSeek(Math.min(c.start, duration))}
                >
                  <span className="clip-label">{c.label || "Clip"}</span>
                  <span className="clip-time">
                    {clock(c.start)} to {clock(c.end)} &middot; {length(c.end - c.start)}
                  </span>
                </button>
                <div className="clip-actions">
                  <button
                    type="button"
                    className="btn btn-icon"
                    aria-label={`Move ${c.label} up`}
                    disabled={i === 0}
                    onClick={() => moveClip(c.id, -1)}
                  >
                    <svg viewBox="0 0 16 16" aria-hidden="true">
                      <path d="M4 10l4-4 4 4" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    className="btn btn-icon"
                    aria-label={`Move ${c.label} down`}
                    disabled={i === clips.length - 1}
                    onClick={() => moveClip(c.id, 1)}
                  >
                    <svg viewBox="0 0 16 16" aria-hidden="true">
                      <path d="M4 6l4 4 4-4" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    className="btn btn-icon"
                    aria-label={`Remove ${c.label}`}
                    onClick={() => removeClip(c.id)}
                  >
                    <svg viewBox="0 0 16 16" aria-hidden="true">
                      <path d="M4 4l8 8M12 4l-8 8" />
                    </svg>
                  </button>
                </div>
              </li>
              {i < clips.length - 1 && (
                <li className="join" aria-label={`Transition after clip ${i + 1}`}>
                  <select
                    className="field field-small"
                    aria-label="Transition"
                    value={c.transition}
                    onChange={(e) => setTransition(c.id, { name: e.target.value })}
                  >
                    {TRANSITIONS.map((t) => (
                      <option key={t.id} value={t.id}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                  {c.transition !== "none" && (
                    <label className="join-duration">
                      <input
                        type="range"
                        min={TRANSITION_MIN}
                        max={TRANSITION_MAX}
                        step={0.1}
                        aria-label="Transition duration"
                        value={c.transitionDuration}
                        onChange={(e) =>
                          setTransition(c.id, { duration: Number(e.target.value) })
                        }
                      />
                      <span>{c.transitionDuration.toFixed(1)}s</span>
                    </label>
                  )}
                </li>
              )}
            </Fragment>
          ))}
        </ol>
      )}
    </section>
  );
}
