import { useEffect, useRef, useState } from 'react';

import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Course, COURSE_HEIGHT } from './Course';
import { CoursePlayhead } from './CoursePlayhead';
import { Legend } from './Legend';

import { sunken } from '../../../theme';
import { clock } from '../../../format';
import { getState, requestSeek, useStore } from '../../../store';
import { scrub } from '../drag';

const KEY_STEP = 5;

export function Timeline({ match }: { match: MatchResult }) {
  const duration = Math.max(match.durationSeconds, 1);
  const clips = useStore((s) => s.clips);
  const highlightId = useStore((s) => s.selectedHighlightId);
  const clipId = useStore((s) => s.selectedClipId);
  const cutSelected = useStore((s) => s.cutSelected);
  const slider = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  const rounds = match.rounds?.length ?? 0;

  useEffect(() => {
    const el = slider.current;
    if (!el) {
      return;
    }

    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(el);

    return () => observer.disconnect();
  }, []);

  const highlighted = (match.highlights ?? []).some((h) => h.id === highlightId);
  const selected = cutSelected ? null : highlighted ? highlightId : clipId;

  const onKeyDown = (e: React.KeyboardEvent) => {
    const cursor = getState().cursor;
    const to: Record<string, number> = {
      ArrowLeft: cursor - KEY_STEP,
      ArrowRight: cursor + KEY_STEP,
      Home: 0,
      End: duration,
    };

    if (e.target === e.currentTarget && e.key in to) {
      e.preventDefault();
      requestSeek(Math.max(0, Math.min(duration, to[e.key])));
    }
  };

  return (
    <Box
      component="section"
      aria-label="Timeline"
      sx={{
        flex: 'none',
        px: 1.5,
        pt: 0.25,
        pb: 0.5,
        borderBottom: 1,
        borderColor: 'divider',
      }}
    >
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 1,
          height: 20,
          whiteSpace: 'nowrap',
          typography: 'caption',
          color: 'text.secondary',
        }}
      >
        <Typography variant="h2" component="h2" sx={{ color: 'text.primary' }}>
          Timeline
        </Typography>

        <span>
          {clock(match.durationSeconds)}, {rounds} {rounds === 1 ? 'round' : 'rounds'},{' '}
          {match.kills?.length ?? 0} kills
        </span>

        <Legend />
      </Box>

      <Box sx={{ bgcolor: 'well.main', boxShadow: sunken, p: '1px' }}>
        <Box
          ref={slider}
          role="slider"
          tabIndex={0}
          aria-label="Match position"
          aria-valuemin={0}
          aria-valuemax={Math.round(duration)}
          data-testid="course"
          onPointerDown={(e) => scrub(e, 0, duration)}
          onKeyDown={onKeyDown}
          sx={{
            position: 'relative',
            height: COURSE_HEIGHT,
            overflow: 'hidden',
            cursor: 'pointer',
            touchAction: 'none',
          }}
        >
          {width > 0 && (
            <Course
              match={match}
              clips={clips}
              selectedId={selected}
              width={width}
              duration={duration}
            />
          )}

          <CoursePlayhead duration={duration} slider={slider} />
        </Box>
      </Box>
    </Box>
  );
}
