import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Skeleton from '@mui/material/Skeleton';
import Typography from '@mui/material/Typography';
import ArrowBack from '@mui/icons-material/ArrowBack';
import ErrorOutline from '@mui/icons-material/ErrorOutlined';
import SearchOff from '@mui/icons-material/SearchOff';

import { Bar, DemoName } from './TopBar';

import { sunken } from '../../theme';
import { size } from '../../format';
import { goHome, useStore } from '../../store';
import { TRIM_HEIGHT, frame, split } from './layout';

function Bone({ w, h = 12 }: { w: number | string; h?: number }) {
  return (
    <Skeleton
      variant="rectangular"
      width={w}
      height={h}
      sx={{
        flex: 'none',
        borderRadius: '2px',
        '@media (prefers-reduced-motion: reduce)': { animation: 'none' },
      }}
    />
  );
}

const ROWS = 16;

/** The editor's own shape while the demo is read: only the words and the way back are real. */
export function LoadingEditor() {
  const bytes = useStore((s) => s.demos.find((d) => d.path === s.selectedPath)?.size);

  return (
    <Box sx={frame} aria-busy>
      <Bar>
        <DemoName />
        <Box sx={{ flex: 1 }} />
        <Bone w={220} h={28} />
        <Bone w={90} />
        <Bone w={110} h={28} />
      </Bar>

      <Box
        sx={{ flex: 'none', px: 1.5, pt: 0.25, pb: 0.5, borderBottom: 1, borderColor: 'divider' }}
      >
        <Box sx={{ height: 20, display: 'flex', alignItems: 'center', gap: 1 }}>
          <Typography variant="h2">Timeline</Typography>
          <Bone w={110} h={10} />
        </Box>

        <Box sx={{ height: 82, bgcolor: 'well.main', boxShadow: sunken, pt: '49px', px: '1px' }}>
          <Bone w="100%" h={16} />
        </Box>
      </Box>

      <Box sx={split}>
        <Box
          sx={{
            display: 'flex',
            flexDirection: 'column',
            minHeight: 0,
            borderRight: 1,
            borderColor: 'divider',
          }}
        >
          <Box sx={{ height: 30, display: 'flex', alignItems: 'center', px: 1 }}>
            <Typography variant="h1">Highlights</Typography>
          </Box>

          <Box
            sx={{
              flex: 1,
              minHeight: 0,
              overflow: 'hidden',
              m: '0 6px 4px',
              boxShadow: sunken,
            }}
          >
            {Array.from({ length: ROWS }, (_, i) => (
              <Box
                key={i}
                sx={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 1,
                  height: 46,
                  px: 1,
                  borderBottom: 1,
                  borderColor: 'divider',
                }}
              >
                <Bone w={26} h={26} />

                <Box sx={{ flex: 1, display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <Bone w={`${40 + ((i * 17) % 35)}%`} />
                  <Bone w={`${25 + ((i * 29) % 45)}%`} h={14} />
                </Box>
              </Box>
            ))}
          </Box>
        </Box>

        <Box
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
            role="status"
            sx={{
              alignSelf: 'center',
              flex: 'none',
              width: `min(100cqw, (100cqh - ${TRIM_HEIGHT}px) * 16 / 9)`,
              aspectRatio: '16 / 9',
              bgcolor: 'common.black',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 0.5,
            }}
          >
            <Typography variant="h1" component="p">
              Reading the demo
            </Typography>

            <Typography sx={{ color: 'text.secondary' }}>
              Large demos take a few seconds.
            </Typography>

            {bytes !== undefined && (
              <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                {size(bytes)}
              </Typography>
            )}
          </Box>

          <Box sx={{ height: TRIM_HEIGHT, flex: 'none' }}>
            <Box sx={{ height: 32, display: 'flex', alignItems: 'center', gap: 1.5, px: 1 }}>
              <Bone w={28} h={28} />
              <Bone w={200} h={24} />
              <Box sx={{ flex: 1 }} />
              <Bone w={220} h={24} />
            </Box>

            <Box sx={{ px: '22px', pt: '18px' }}>
              <Bone w="100%" h={48} />
            </Box>
          </Box>
        </Box>
      </Box>

      <Box
        sx={{
          flex: 'none',
          height: 70,
          p: '4px 6px 6px',
          display: 'flex',
          gap: 1,
          borderTop: 1,
          borderColor: 'divider',
          bgcolor: 'background.paper',
        }}
      >
        <Box sx={{ width: 92, alignSelf: 'center', pl: 0.5 }}>
          <Typography variant="h2">Video</Typography>
          <Bone w={50} h={10} />
        </Box>

        <Box sx={{ flex: 1, bgcolor: 'well.main', boxShadow: sunken }} />
      </Box>
    </Box>
  );
}

/** The demo cannot be edited at all: say why, and lead back. */
export function DeadEnd({
  title,
  tone,
  detail,
  action,
  children,
}: {
  title: string;
  tone: 'error' | 'empty';
  detail?: string;
  action?: React.ReactNode;
  children?: React.ReactNode;
}) {
  const path = useStore((s) => s.selectedPath);
  const Icon = tone === 'error' ? ErrorOutline : SearchOff;

  return (
    <Box sx={frame}>
      <Bar>
        <DemoName />
      </Bar>

      <Box
        component="main"
        sx={{
          flex: 1,
          minHeight: 0,
          overflow: 'auto',
          display: 'grid',
          placeItems: 'center',
          p: 2,
        }}
      >
        <Box
          role="alert"
          sx={{
            width: 560,
            maxWidth: '100%',
            p: 2.5,
            bgcolor: 'background.paper',
            border: 1,
            borderColor: 'divider',
          }}
        >
          <Box sx={{ display: 'flex', gap: 1, alignItems: 'center', mb: 1.5 }}>
            <Icon sx={{ color: tone === 'error' ? 'error.main' : 'text.secondary' }} />
            <Typography variant="h1">{title}</Typography>
          </Box>

          {detail && (
            <Box
              sx={{
                p: 1.25,
                mb: 1.5,
                bgcolor: 'well.main',
                boxShadow: sunken,
                color: 'error.main',
                userSelect: 'text',
                overflowWrap: 'anywhere',
              }}
            >
              {detail}
            </Box>
          )}

          {children && <Typography sx={{ mb: 1.5 }}>{children}</Typography>}

          <Typography
            variant="caption"
            component="p"
            sx={{ color: 'text.secondary', overflowWrap: 'anywhere', mb: 2, userSelect: 'text' }}
          >
            {path}
          </Typography>

          <Box sx={{ display: 'flex', gap: 1 }}>
            <Button
              variant="contained"
              color="primary"
              startIcon={<ArrowBack />}
              onClick={() => void goHome()}
            >
              Back to projects
            </Button>

            {action}
          </Box>
        </Box>
      </Box>
    </Box>
  );
}
