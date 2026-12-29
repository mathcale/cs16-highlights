import Box from '@mui/material/Box';
import Skeleton from '@mui/material/Skeleton';

import { well } from './well';

const ROWS = 30;

export function GridSkeleton() {
  return (
    <Box aria-busy aria-label="Loading demos" sx={well}>
      <Box sx={{ height: 30, bgcolor: 'background.paper' }} />

      {Array.from({ length: ROWS }, (_, i) => (
        <Box
          key={i}
          sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 2,
            height: 28,
            px: 1.25,
            borderBottom: 1,
            borderColor: 'divider',
          }}
        >
          <Skeleton variant="rectangular" height={10} width={60 + ((i * 7) % 30)} />

          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Skeleton variant="rectangular" height={10} width={`${40 + ((i * 13) % 45)}%`} />
          </Box>

          <Skeleton variant="rectangular" height={10} width={40} />

          <Skeleton variant="rectangular" height={10} width={90} />
        </Box>
      ))}
    </Box>
  );
}
