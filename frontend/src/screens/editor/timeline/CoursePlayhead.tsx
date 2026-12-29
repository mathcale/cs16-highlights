import { useEffect } from 'react';

import Box from '@mui/material/Box';

import { clock } from '../../../format';
import { useStore } from '../../../store';

/** The only part of the timeline that follows the playhead while the demo plays. */
export function CoursePlayhead({
  duration,
  slider,
}: {
  duration: number;
  slider: React.RefObject<HTMLDivElement | null>;
}) {
  const cursor = useStore((s) => s.cursor);

  useEffect(() => {
    slider.current?.setAttribute('aria-valuenow', String(Math.round(cursor)));
    slider.current?.setAttribute('aria-valuetext', clock(cursor));
  }, [cursor, slider]);

  return (
    <Box
      aria-hidden
      data-testid="course-playhead"
      style={{ transform: `translateX(${(Math.min(cursor, duration) / duration) * 100}%)` }}
      sx={{ position: 'absolute', inset: 0, pointerEvents: 'none' }}
    >
      <Box sx={{ width: '2px', ml: '-1px', height: '100%', bgcolor: 'common.white' }} />
    </Box>
  );
}
