import { useMemo, useState } from 'react';

import Box from '@mui/material/Box';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import Typography from '@mui/material/Typography';

import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { killsIn } from '../../../ui/kills';
import { secondsScale } from '../../../ui/scale';
import { listCell, TALL } from '../layout';
import { HighlightRow } from './HighlightRow';
import { NoHighlights } from './NoHighlights';

import { sunken } from '../../../theme';
import { highlightClipId, useStore } from '../../../store';

/** With this few highlights the rows grow and tell each kill. */
const ROOMY = 4;

export function Highlights({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const selectedId = useStore((s) => s.selectedHighlightId);
  const cutSelected = useStore((s) => s.cutSelected);
  const [sort, setSort] = useState<'time' | 'score'>('time');

  const highlights = match.highlights ?? [];
  const rows = useMemo(
    () =>
      (match.highlights ?? [])
        .map((h) => ({ h, kills: killsIn(match.kills ?? [], h.start, h.end) }))
        .sort((a, b) =>
          sort === 'time' ? a.h.start - b.h.start : b.h.score - a.h.score || a.h.start - b.h.start,
        ),
    [match, sort],
  );

  if (highlights.length === 0) {
    return <NoHighlights match={match} />;
  }

  const numbers = new Map(clips.map((c, i) => [c.id, i]));
  const added = highlights.filter((h) => numbers.has(highlightClipId(h))).length;
  const scale = secondsScale(highlights);
  const roomy = highlights.length <= ROOMY;

  return (
    <Panel
      meta={`${added} of ${highlights.length} in video`}
      action={
        <ToggleButtonGroup
          exclusive
          value={sort}
          onChange={(_, v) => v && setSort(v)}
          aria-label="Sort highlights"
          sx={{ ml: 'auto' }}
        >
          <ToggleButton value="time">Time</ToggleButton>
          <ToggleButton value="score">Score</ToggleButton>
        </ToggleButtonGroup>
      }
    >
      <Box
        component="ul"
        sx={{
          flex: 1,
          minHeight: 0,
          overflowY: 'auto',
          listStyle: 'none',
          m: '0 6px 4px',
          p: 0,
          display: 'flex',
          flexDirection: 'column',
          boxShadow: sunken,
          // Across the full width, a few detailed rows stand side by side.
          ...(roomy && {
            [TALL]: {
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(360px,1fr))',
              alignContent: 'start',
              '& > li': { borderRight: 1, borderColor: 'divider' },
            },
          }),
        }}
      >
        {rows.map(({ h, kills }) => {
          const index = numbers.get(highlightClipId(h));
          const clip = index === undefined ? undefined : clips[index];

          return (
            <HighlightRow
              key={h.id}
              highlight={h}
              kills={kills}
              n={index === undefined ? 0 : index + 1}
              seconds={clip ? clip.end - clip.start : h.end - h.start}
              selected={!cutSelected && selectedId === h.id}
              scale={scale}
              roomy={roomy}
            />
          );
        })}
      </Box>
    </Panel>
  );
}

export function Panel({
  meta,
  action,
  children,
}: {
  meta: string;
  action?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <Box
      component="section"
      aria-label="Highlights"
      sx={{
        display: 'flex',
        flexDirection: 'column',
        minHeight: 0,
        minWidth: 0,
        ...listCell,
      }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, px: 1, height: 30, flex: 'none' }}>
        <Typography variant="h1" component="h2">
          Highlights
        </Typography>

        <Typography variant="caption" noWrap sx={{ color: 'text.secondary' }}>
          {meta}
        </Typography>

        {action}
      </Box>

      {children}
    </Box>
  );
}
