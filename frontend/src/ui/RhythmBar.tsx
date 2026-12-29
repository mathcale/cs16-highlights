import { memo } from 'react';

import Box from '@mui/material/Box';

import { collisionOffsets } from './kills';
import { KillMark } from './marks';
import { percent } from './scale';

type RhythmBarProps = {
  start: number;
  end: number;
  /** The kills between start and end, sorted by time. */
  kills: { time: number; headshot: boolean }[];
  /** Seconds the full width stands for, see secondsScale. */
  scale: number;
  added: boolean;
  big?: boolean;
};

/** A highlight's length and kill timing, on the seconds scale all rows share. */
export const RhythmBar = memo(function RhythmBar({
  start,
  end,
  kills,
  scale,
  added,
  big = false,
}: RhythmBarProps) {
  const offsets = collisionOffsets(kills.map((k) => k.time));

  return (
    <Box
      component="span"
      sx={{
        position: 'relative',
        display: 'block',
        flex: 'none',
        height: big ? 28 : 6,
        mt: big ? 0 : '2px',
      }}
    >
      <Box
        component="span"
        style={{ width: percent(end - start, 0, scale) }}
        sx={{
          position: 'absolute',
          left: 0,
          top: '50%',
          mt: big ? '-7px' : '-1.5px',
          height: big ? 14 : 3,
          bgcolor: added ? 'video.main' : 'text.disabled',
          opacity: added ? 0.75 : 0.55,
        }}
      />

      {kills.map((k, i) => (
        <KillMark
          key={i}
          left={percent(k.time - start, 0, scale)}
          offset={offsets[i]}
          height={big ? 28 : 7}
          headshot={k.headshot}
        />
      ))}
    </Box>
  );
});
