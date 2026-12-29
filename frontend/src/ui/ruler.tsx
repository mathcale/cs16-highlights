import { memo } from 'react';

import Box from '@mui/material/Box';

import { clock } from '../format';
import { percent, rulerTicks, tickStep } from './scale';

type RulerProps = { from: number; to: number };

/** The time labels above a strip. A playhead readout can find them by `data-seconds`. */
export const RulerLabels = memo(function RulerLabels({ from, to }: RulerProps) {
  const step = tickStep(to - from);

  return (
    <Box
      aria-hidden
      sx={{
        position: 'relative',
        height: 18,
        fontSize: '0.75rem',
        lineHeight: '17px',
        color: 'text.secondary',
      }}
    >
      {rulerTicks(from, to)
        .filter((s) => s % step === 0)
        .map((s) => (
          <Box
            key={s}
            component="span"
            data-seconds={s}
            style={{ left: percent(s, from, to) }}
            sx={{ position: 'absolute', transform: 'translateX(-50%)' }}
          >
            {clock(s)}
          </Box>
        ))}
    </Box>
  );
});

/** One tick a second along the top of a strip, taller where a label sits. */
export const RulerTicks = memo(function RulerTicks({ from, to }: RulerProps) {
  const step = tickStep(to - from);

  return rulerTicks(from, to).map((s) => (
    <Box
      key={s}
      component="span"
      aria-hidden
      style={{ left: percent(s, from, to), height: s % step === 0 ? 9 : 5 }}
      sx={{ position: 'absolute', top: 0, width: '1px', bgcolor: 'text.disabled' }}
    />
  ));
});
