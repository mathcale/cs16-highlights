import { useEffect, useMemo, useRef } from 'react';

import type { MatchResult } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Icon } from './Icon';
import { RenderBox } from './RenderBox';

import { clock, kindLabel, kindTier, length } from '../format';
import { highlightClipId, requestSeek, selectHighlight, toggleHighlight, useStore } from '../store';

const PIPS_MAX = 5;

export function HighlightList({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const selectedId = useStore((s) => s.selectedHighlightId);
  const listRef = useRef<HTMLUListElement>(null);
  const highlights = useMemo(
    () => [...(match.highlights ?? [])].sort((a, b) => a.start - b.start),
    [match.highlights],
  );

  useEffect(() => {
    listRef.current?.querySelector('[data-selected="true"]')?.scrollIntoView({ block: 'nearest' });
  }, [selectedId]);

  return (
    <section className="panel highlights" aria-label="Highlights">
      <header className="panel-head">
        <h2 className="panel-title">Highlights</h2>

        <span className="panel-meta">
          {highlights.length} in {match.map}
        </span>
      </header>

      {highlights.length === 0 ? (
        <p className="panel-empty">
          No highlights found for this player. Use Add clip on the timeline to cut one by hand.
        </p>
      ) : (
        <ul className="hl-list" ref={listRef}>
          {highlights.map((h) => {
            const clip = clips.find((c) => c.id === highlightClipId(h));
            const on = clip !== undefined;
            const span = clip ? clip.end - clip.start : h.end - h.start;

            return (
              <li key={h.id} className="hl-row" data-selected={selectedId === h.id} data-on={on}>
                <button
                  type="button"
                  className="check"
                  role="checkbox"
                  aria-checked={on}
                  aria-label={`${on ? 'Remove' : 'Add'} ${h.title}`}
                  data-tip={on ? 'Remove from the video' : 'Add to the video'}
                  onClick={(e) => toggleHighlight(h, e.timeStamp)}
                >
                  {on && <Icon name="check" />}
                </button>

                <button
                  type="button"
                  className="hl-main"
                  onClick={() => {
                    selectHighlight(h.id);
                    requestSeek(h.start);
                  }}
                >
                  <span className="kind" data-tier={kindTier(h.kind)}>
                    {kindLabel(h.kind)}
                  </span>

                  <span className="hl-title">{h.title}</span>

                  <span className="hl-sub">
                    R{h.round} &middot; {clock(h.start)} &middot; {length(span)}
                  </span>

                  <span className="pips" aria-label={`${h.kills} kills`}>
                    {Array.from({ length: Math.min(h.kills, PIPS_MAX) }, (_, i) => (
                      <i key={i} />
                    ))}

                    {h.kills > PIPS_MAX && <b>+{h.kills - PIPS_MAX}</b>}
                  </span>

                  {h.score > 0 && <span className="score">{Math.round(h.score)}</span>}
                </button>
              </li>
            );
          })}
        </ul>
      )}

      <RenderBox />
    </section>
  );
}
