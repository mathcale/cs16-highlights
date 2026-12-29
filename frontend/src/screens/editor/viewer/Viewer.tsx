import Box from '@mui/material/Box';

import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { CutLoop } from '../cut/CutLoop';
import { CutStrip } from '../cut/CutStrip';
import { Trim } from '../trim/Trim';
import { Preview } from './Preview';

import { useStore } from '../../../store';
import { TRIM_HEIGHT } from '../layout';

export function Viewer({ match }: { match: MatchResult }) {
  const clips = useStore((s) => s.clips);
  const clipId = useStore((s) => s.selectedClipId);
  const cutSelected = useStore((s) => s.cutSelected);
  const index = clips.findIndex((c) => c.id === clipId);
  const cut = cutSelected && index >= 0 && index < clips.length - 1;

  return (
    <Box
      component="section"
      aria-label="Viewer and trim"
      sx={{
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        minWidth: 0,
        minHeight: 0,
        containerType: 'size',
      }}
    >
      <Box
        sx={{
          position: 'relative',
          flex: 'none',
          alignSelf: 'center',
          width: `min(100cqw, (100cqh - ${TRIM_HEIGHT}px) * 16 / 9)`,
          aspectRatio: '16 / 9',
        }}
      >
        <Preview duration={match.durationSeconds} />
        {cut && <CutLoop clip={clips[index]} next={clips[index + 1]} number={index + 1} />}
      </Box>

      <Box data-testid="trim-section" sx={{ flex: 'none', height: TRIM_HEIGHT }}>
        {cut ? (
          <CutStrip clip={clips[index]} next={clips[index + 1]} number={index + 1} />
        ) : (
          <Trim match={match} />
        )}
      </Box>
    </Box>
  );
}
