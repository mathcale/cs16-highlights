import { useMemo, useRef, useState } from 'react';

import Box from '@mui/material/Box';

import type {
  HighlightDTO,
  KillDTO,
} from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { collisionOffsets, killsIn } from '../../../ui/kills';
import { RulerLabels, RulerTicks } from '../../../ui/ruler';
import { percent } from '../../../ui/scale';
import { StripKill, stripSx } from './StripKill';
import { TrimPlayhead } from './TrimPlayhead';

import { raised, sunken } from '../../../theme';
import { clock, clockFine, weaponName } from '../../../format';
import { addHighlightClip, setClipRange, setScrubbing } from '../../../store';
import type { Clip } from '../../../store';
import { followPointer, scrub, timeUnder } from '../drag';

/** Seconds shown around the moment being trimmed. */
const PAD = 4;
const FINE_STEP = 0.1;
const COARSE_STEP = 1;
// Kills closer than this share of the strip share one weapon label.
const LABEL_SHARE = 0.09;

type Edge = 'start' | 'end';

type StripProps = {
  kills: KillDTO[];
  clip: Clip | null;
  highlight: HighlightDTO | null;
  duration: number;
};

const Kills = ({ kills, from, to }: { kills: KillDTO[]; from: number; to: number }) => {
  const span = to - from;
  const offsets = collisionOffsets(
    kills.map((k) => k.time),
    span * 0.012,
    9,
  );
  const groups: KillDTO[][] = [];

  for (const k of kills) {
    const group = groups.at(-1);

    if (group && k.time - group[0].time < span * LABEL_SHARE) {
      group.push(k);
    } else {
      groups.push([k]);
    }
  }

  return (
    <>
      {kills.map((k, i) => (
        <StripKill key={i} kill={k} from={from} to={to} offset={offsets[i]} />
      ))}

      {groups.map((group, i) => {
        const names = [...new Set(group.map((k) => weaponName(k.weapon)))];
        const count = group.length > names.length ? ` x${group.length}` : '';

        return (
          <Box
            key={i}
            component="span"
            style={{ left: percent((group[0].time + group.at(-1)!.time) / 2, from, to) }}
            sx={{
              position: 'absolute',
              bottom: 4,
              zIndex: 1,
              transform: 'translateX(-50%)',
              fontSize: '0.75rem',
              lineHeight: '14px',
              fontWeight: 600,
              whiteSpace: 'nowrap',
              pointerEvents: 'none',
            }}
          >
            {names.join(', ')}
            {count}
          </Box>
        );
      })}
    </>
  );
};

function liveWindow(range: { start: number; end: number }, h: HighlightDTO | null, max: number) {
  const from = Math.min(h?.start ?? range.start, range.start) - PAD;
  const to = Math.max(h?.end ?? range.end, range.end) + PAD;

  return [Math.max(0, from), Math.max(Math.min(max, to), range.end)] as const;
}

/** A ruler, a slim strip with full height handles and each kill with its weapon below. */
export function TrimStrip({ kills, clip, highlight, duration }: StripProps) {
  const range = (clip ?? highlight)!;
  // The window holds still while a handle is dragged, or the handle would run from the pointer.
  const [held, setHeld] = useState<readonly [number, number] | null>(null);
  const [from, to] = held ?? liveWindow(range, highlight, duration);
  const area = useRef<HTMLDivElement>(null);
  const track = useRef<HTMLDivElement>(null);
  const shown = useMemo(() => killsIn(kills, from, to), [kills, from, to]);

  // Gold only when the range is in the video; otherwise the pale selection ink.
  const tone = clip ? 'video.main' : 'text.primary';

  const move = (edge: Edge, seconds: number) => {
    const id = clip?.id ?? addHighlightClip(highlight!);
    setClipRange(id, { [edge]: Math.round(seconds * 10) / 10 }, duration);
  };

  const handle = (edge: Edge) => (
    <Box
      role="slider"
      tabIndex={0}
      aria-label={edge === 'start' ? 'In point' : 'Out point'}
      aria-valuemin={Math.round(from)}
      aria-valuemax={Math.round(to)}
      aria-valuenow={range[edge]}
      aria-valuetext={clockFine(range[edge])}
      onPointerDown={(e: React.PointerEvent) => {
        e.stopPropagation();

        if (e.button !== 0) {
          return;
        }

        setHeld([from, to]);
        setScrubbing(true);
        followPointer(
          e,
          (ev) => move(edge, timeUnder(track.current!, ev.clientX, from, to)),
          () => {
            setScrubbing(false);
            setHeld(null);
          },
        );
      }}
      onKeyDown={(e: React.KeyboardEvent) => {
        const dir = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;

        if (dir !== 0) {
          e.preventDefault();
          move(edge, range[edge] + dir * (e.shiftKey ? COARSE_STEP : FINE_STEP));
        }
      }}
      style={{ left: percent(range[edge], from, to) }}
      sx={{
        position: 'absolute',
        top: 0,
        bottom: 0,
        width: 14,
        zIndex: 4,
        display: 'grid',
        placeItems: 'center',
        transform: edge === 'start' ? 'translateX(-100%)' : 'none',
        borderRadius: edge === 'start' ? '3px 0 0 3px' : '0 3px 3px 0',
        bgcolor: tone,
        boxShadow: raised,
        cursor: 'ew-resize',
        touchAction: 'none',
      }}
    >
      <Box sx={{ width: 2, height: 18, bgcolor: 'video.ink' }} />
    </Box>
  );

  const dim = {
    position: 'absolute',
    top: 0,
    bottom: 0,
    zIndex: 2,
    bgcolor: 'rgba(20,23,16,0.6)',
    pointerEvents: 'none',
  } as const;

  return (
    <Box sx={{ px: '22px', userSelect: 'none' }}>
      <Box ref={area} sx={{ position: 'relative' }}>
        <RulerLabels from={from} to={to} />

        <Box
          ref={track}
          data-testid="trim"
          aria-label={`Strip from ${clock(from)} to ${clock(to)}`}
          onPointerDown={(e: React.PointerEvent) => scrub(e, from, to)}
          sx={{ ...stripSx, boxShadow: sunken }}
        >
          <Box
            style={{
              left: percent(range.start, from, to),
              right: percent(to - range.end, 0, to - from),
            }}
            sx={{
              position: 'absolute',
              top: 0,
              bottom: 0,
              bgcolor: clip ? 'video.tint' : 'action.selected',
              borderTop: 2,
              borderBottom: 2,
              borderColor: tone,
            }}
          />

          <RulerTicks from={from} to={to} />
          <Kills kills={shown} from={from} to={to} />

          <Box style={{ width: percent(range.start, from, to) }} sx={{ ...dim, left: 0 }} />
          <Box style={{ left: percent(range.end, from, to) }} sx={{ ...dim, right: 0 }} />

          {handle('start')}
          {handle('end')}
        </Box>

        <TrimPlayhead from={from} to={to} area={area} />
      </Box>
    </Box>
  );
}
