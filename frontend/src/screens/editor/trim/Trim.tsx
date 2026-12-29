import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { FreeStrip } from './FreeStrip';
import { TrimHeader } from './TrimHeader';
import { TrimStrip } from './TrimStrip';

import { useStore } from '../../../store';

/** Trims the selected clip or highlight; with neither, scrubs around the playhead. */
export function Trim({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const clipId = useStore((s) => s.selectedClipId);
  const highlightId = useStore((s) => s.selectedHighlightId);

  const index = clips.findIndex((c) => c.id === clipId);
  const clip = index >= 0 ? clips[index] : null;
  const highlight = (match.highlights ?? []).find((h) => h.id === highlightId) ?? null;
  const duration = match.durationSeconds;

  if (!clip && !highlight) {
    return <FreeStrip match={match} />;
  }

  return (
    <>
      <TrimHeader
        clip={clip}
        highlight={highlight}
        number={index + 1}
        count={clips.length}
        duration={duration}
      />

      <TrimStrip
        key={clip && clip.source === 'manual' ? clip.id : (highlight?.id ?? clip?.id)}
        kills={match.kills ?? []}
        clip={clip}
        highlight={highlight}
        duration={duration}
      />
    </>
  );
}
