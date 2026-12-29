import Box from '@mui/material/Box';

import { BlockBar } from '../../ui/BlockBar';

import { joinLabel, type JoinProgress } from './progress';

export function JoinStep({ clips, join }: { clips: number; join?: JoinProgress }) {
  const active = join !== undefined && join.state !== 'waiting';
  const failed = join?.state === 'failed';

  return (
    <Box data-testid="join" sx={{ mt: 1.5 }}>
      <Box
        sx={{
          display: 'flex',
          justifyContent: 'space-between',
          mb: 0.5,
          color: failed ? 'error.main' : active ? 'text.primary' : 'text.secondary',
          fontWeight: active ? 600 : 400,
        }}
      >
        <span>{joinLabel(clips)}</span>

        <span>{join && `${Math.floor(join.fill * 100)}%`}</span>
      </Box>

      <BlockBar fill={join?.fill ?? 0} height={26} failed={failed} />
    </Box>
  );
}
