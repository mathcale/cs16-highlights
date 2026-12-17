import { clock } from '../format';
import { startRender, totalSeconds, useStore } from '../store';

export function RenderBox() {
  const clips = useStore((s) => s.clips);
  const starting = useStore((s) => s.render.starting);
  const n = clips.length;

  return (
    <div className="render-box">
      <div className="render-box-row">
        <span className="render-box-sum">
          {n} {n === 1 ? 'clip' : 'clips'} &middot; {clock(totalSeconds(clips))}
        </span>

        <button
          type="button"
          className="btn btn-primary"
          disabled={n === 0 || starting}
          data-tip={n === 0 ? 'Add at least one clip to render' : undefined}
          onClick={() => void startRender()}
        >
          Render
        </button>
      </div>
    </div>
  );
}
