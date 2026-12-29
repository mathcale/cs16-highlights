import { useRef, useState } from 'react';

import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { killsIn } from '../../../ui/kills';
import { RulerLabels, RulerTicks } from '../../../ui/ruler';
import { percent } from '../../../ui/scale';
import { winnerColor } from '../../../ui/team';
import { Transport } from '../viewer/Transport';
import { StripKill, stripSx } from './StripKill';
import { AddClip, headerSx } from './TrimHeader';
import { TrimPlayhead } from './TrimPlayhead';

import { sunken } from '../../../theme';
import { getState, requestSeek, useStore } from '../../../store';
import { scrub } from '../drag';

const SPAN = 30;
// The window turns a page when the playhead nears an edge, so playback repaints only the line.
const PAGE = 20;
const MARGIN = 5;

function pageStart(cursor: number, duration: number): number {
  const page = Math.floor((cursor - MARGIN) / PAGE) * PAGE;

  return Math.max(0, Math.min(page, duration - SPAN));
}

/** Nothing selected: 30 seconds around the playhead, to scrub and cut from. */
export function FreeStrip({ match }: { match: MatchResult }) {
  const duration = Math.max(match.durationSeconds, 1);
  const paged = useStore((s) => pageStart(s.cursor, duration));
  const [held, setHeld] = useState<number | null>(null);
  const area = useRef<HTMLDivElement>(null);
  const slider = useRef<HTMLDivElement>(null);
  const from = held ?? paged;
  const to = Math.min(duration, from + SPAN);
  const rounds = (match.rounds ?? []).filter((r) => r.end > from && r.start < to);

  return (
    <>
      <Box sx={headerSx}>
        <Transport />

        <Typography variant="h2" component="p">
          Nothing selected
        </Typography>

        <Typography variant="caption" noWrap sx={{ color: 'text.secondary', minWidth: 0 }}>
          30 seconds around the playhead
        </Typography>

        <Box sx={{ ml: 'auto' }}>
          <AddClip duration={match.durationSeconds} primary />
        </Box>
      </Box>

      <Box sx={{ px: '22px', userSelect: 'none' }}>
        <Box ref={area} sx={{ position: 'relative' }}>
          <RulerLabels from={from} to={to} />

          <Box
            ref={slider}
            role="slider"
            tabIndex={0}
            aria-label="Playhead"
            aria-valuemin={0}
            aria-valuemax={Math.round(duration)}
            data-testid="free-trim"
            onPointerDown={(e: React.PointerEvent) => {
              if (e.button !== 0) {
                return;
              }

              setHeld(from);
              scrub(e, from, to);
              window.addEventListener('pointerup', () => setHeld(null), { once: true });
            }}
            onKeyDown={(e: React.KeyboardEvent) => {
              const dir = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;

              if (dir !== 0) {
                e.preventDefault();
                const t = getState().cursor + dir * (e.shiftKey ? 5 : 0.1);
                requestSeek(Math.max(0, Math.min(duration, t)));
              }
            }}
            sx={{ ...stripSx, overflow: 'hidden', boxShadow: sunken }}
          >
            <RulerTicks from={from} to={to} />

            {rounds.map((r) => {
              const start = Math.max(from, r.start);
              const seconds = Math.min(to, r.end) - start;

              return (
                <Box
                  key={r.number}
                  style={{ left: percent(start, from, to), width: percent(seconds, 0, to - from) }}
                  sx={{ position: 'absolute', bottom: 0, height: 20, pointerEvents: 'none' }}
                >
                  <Box
                    sx={{
                      position: 'absolute',
                      left: '1px',
                      right: '1px',
                      bottom: 0,
                      height: 4,
                      bgcolor: winnerColor(r.winner),
                    }}
                  />

                  {seconds > 4 && (
                    <Box
                      component="span"
                      sx={{
                        position: 'absolute',
                        left: 6,
                        bottom: 6,
                        fontSize: '0.75rem',
                        lineHeight: '14px',
                        color: 'text.secondary',
                        whiteSpace: 'nowrap',
                      }}
                    >
                      R{r.number}
                    </Box>
                  )}
                </Box>
              );
            })}

            {rounds
              .filter((r) => r.start > from)
              .map((r) => (
                <Box
                  key={r.number}
                  style={{ left: percent(r.start, from, to) }}
                  sx={{
                    position: 'absolute',
                    top: 0,
                    bottom: 0,
                    width: '1px',
                    bgcolor: 'text.secondary',
                  }}
                />
              ))}

            {killsIn(match.kills ?? [], from, to).map((k, i) => (
              <StripKill key={i} kill={k} from={from} to={to} />
            ))}
          </Box>

          <TrimPlayhead from={from} to={to} area={area} slider={slider} />
        </Box>
      </Box>
    </>
  );
}
