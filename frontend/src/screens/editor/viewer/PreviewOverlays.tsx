import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import LinearProgress from '@mui/material/LinearProgress';
import Typography from '@mui/material/Typography';
import Refresh from '@mui/icons-material/Refresh';
import WarningAmber from '@mui/icons-material/WarningAmber';

import { sunken } from '../../../theme';
import { useStore } from '../../../store';

const cover = {
  position: 'absolute',
  inset: 0,
  zIndex: 1,
  display: 'flex',
  flexDirection: 'column',
  alignItems: 'center',
  justifyContent: 'center',
  gap: 1,
  px: 3,
  textAlign: 'center',
  bgcolor: 'common.black',
} as const;

export const progressBar = {
  bgcolor: 'well.main',
  boxShadow: sunken,
  '& .MuiLinearProgress-bar': { bgcolor: 'text.primary' },
  '@media (prefers-reduced-motion: reduce)': {
    '& .MuiLinearProgress-bar': { animation: 'none' },
  },
} as const;

export function PreviewLoading({ message }: { message: string }) {
  return (
    <Box role="status" sx={cover}>
      <Typography variant="h1" component="p">
        Loading preview
      </Typography>

      <Typography sx={{ color: 'text.secondary', overflowWrap: 'anywhere' }}>{message}</Typography>
      <LinearProgress aria-label="Loading preview" sx={{ ...progressBar, width: 220, height: 6 }} />
    </Box>
  );
}

export function PreviewError({
  message,
  kind,
  onRetry,
}: {
  message: string;
  kind: string;
  onRetry: () => void;
}) {
  const engine = kind === 'engine';

  return (
    <Box role="alert" sx={cover}>
      <WarningAmber sx={{ color: 'error.main' }} />

      <Typography variant="h1" component="p">
        The preview could not start
      </Typography>

      <Typography
        sx={{
          color: 'error.main',
          maxWidth: 460,
          userSelect: 'text',
          overflowWrap: 'anywhere',
        }}
      >
        {message}
      </Typography>

      <Typography variant="caption" sx={{ color: 'text.secondary', mb: 0.5 }}>
        Trimming and export still work.
      </Typography>

      <Button
        variant="outlined"
        startIcon={<Refresh />}
        onClick={() => (engine ? location.reload() : onRetry())}
      >
        {engine ? 'Reload app' : 'Try again'}
      </Button>
    </Box>
  );
}

export function PreviewSeeking() {
  const seeking = useStore((s) => s.seeking);
  const progress = useStore((s) => s.seekProgress);

  if (!seeking) {
    return null;
  }

  const known = progress > 0 && progress < 1;

  return (
    <Box
      role="status"
      sx={{
        position: 'absolute',
        zIndex: 2,
        left: '50%',
        top: '50%',
        transform: 'translate(-50%,-50%)',
        width: 200,
        p: 1.25,
        bgcolor: 'background.paper',
        border: 1,
        borderColor: 'divider',
        textAlign: 'center',
        pointerEvents: 'none',
      }}
    >
      <Typography variant="h2" component="p" sx={{ mb: 0.75 }}>
        {known ? `Seeking ${Math.round(progress * 100)}%` : 'Seeking'}
      </Typography>

      <LinearProgress
        variant={known ? 'determinate' : 'indeterminate'}
        value={known ? progress * 100 : undefined}
        aria-label="Seeking"
        sx={{ ...progressBar, height: 8 }}
      />
    </Box>
  );
}
