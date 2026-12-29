import { useEffect } from 'react';

import Box from '@mui/material/Box';

import { clock, clockFine } from '../../../format';
import { useStore } from '../../../store';

// Ruler labels this close to the playhead's readout are hidden under it.
const CLEARANCE = 0.06;

type PlayheadProps = {
  from: number;
  to: number;
  /** The ruler and strip the playhead spans. */
  area: React.RefObject<HTMLDivElement | null>;
  slider?: React.RefObject<HTMLDivElement | null>;
};

/** The time readout and line: the only part of a strip that follows the playhead. */
export function TrimPlayhead({ from, to, area, slider }: PlayheadProps) {
  const cursor = useStore((s) => s.cursor);
  const at = (cursor - from) / (to - from);
  const inside = at >= 0 && at <= 1;
  const pinned = Math.min(1, Math.max(0, at)) * 100;

  useEffect(() => {
    area.current?.querySelectorAll<HTMLElement>('[data-seconds]').forEach((label) => {
      const near = Math.abs(Number(label.dataset.seconds) - cursor) / (to - from) < CLEARANCE;
      label.style.visibility = near ? 'hidden' : '';
    });
    slider?.current?.setAttribute('aria-valuenow', String(Math.round(cursor)));
    slider?.current?.setAttribute('aria-valuetext', clock(cursor));
  }, [cursor, from, to, area, slider]);

  return (
    <Box
      data-testid="trim-playhead"
      style={{ transform: `translateX(${pinned}%)` }}
      sx={{
        position: 'absolute',
        inset: 0,
        containerType: 'inline-size',
        pointerEvents: 'none',
        zIndex: 3,
      }}
    >
      <Box
        component="span"
        data-testid="playhead-time"
        // Centred on the line, but never past either end of the strip.
        style={{ transform: `translateX(clamp(${-pinned}cqw, -50%, ${100 - pinned}cqw - 100%))` }}
        sx={{
          position: 'absolute',
          top: 0,
          left: 0,
          px: 0.5,
          borderRadius: '2px',
          fontSize: '0.75rem',
          lineHeight: '17px',
          bgcolor: 'text.primary',
          color: 'video.ink',
          fontWeight: 600,
          whiteSpace: 'nowrap',
        }}
      >
        {/* Pinned to an edge, the arrow says the playhead is beyond it. */}
        {at < 0 && '\u2039 '}
        {clockFine(cursor)}
        {at > 1 && ' \u203a'}
      </Box>

      <Box
        style={{ visibility: inside ? 'visible' : 'hidden' }}
        sx={{
          position: 'absolute',
          top: 16,
          bottom: 0,
          left: 0,
          width: '2px',
          ml: '-1px',
          bgcolor: 'common.white',
        }}
      />
    </Box>
  );
}
