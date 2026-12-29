import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import ArrowBack from '@mui/icons-material/ArrowBack';
import ErrorOutline from '@mui/icons-material/ErrorOutlined';
import FolderOpen from '@mui/icons-material/FolderOpen';
import PlayArrow from '@mui/icons-material/PlayArrow';
import Refresh from '@mui/icons-material/Refresh';

import type { KillDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Sequence } from './Sequence';

import { clock, eta } from '../../format';
import {
  backToEditor,
  cancelRender,
  fileName,
  goHome,
  openRenderFolder,
  openVideo,
  PRESETS,
  retryRender,
  totalSeconds,
  useStore,
} from '../../store';
import { sunken } from '../../theme';
import { clipProgress, failureTitle, isRunning, statusLine } from './progress';

const NO_KILLS: KillDTO[] = [];

const HEADINGS = { done: 'Video ready', failed: 'The export failed' } as const;

export function RenderScreen() {
  const job = useStore((s) => s.job);
  const notice = useStore((s) => s.render.notice);
  const kills = useStore((s) => {
    if (s.analysis.status !== 'ready') {
      return NO_KILLS;
    }

    return s.analysis.result.matches?.[s.matchIndex]?.kills ?? NO_KILLS;
  });

  if (!job) {
    return null;
  }

  const running = isRunning(job);
  const done = job.state === 'done';
  const failed = job.state === 'failed';
  const percent = done ? 100 : Math.round(Math.max(0, Math.min(100, job.progress?.percent ?? 0)));
  const capturing = running && !job.cancelling && job.progress?.stage === 'capture';
  const preset = PRESETS.find((p) => p.id === job.preset)?.label ?? job.preset;

  return (
    <Box
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        minWidth: 0,
        bgcolor: 'background.default',
        color: 'text.primary',
        typography: 'body2',
      }}
    >
      <Box
        component="header"
        sx={{
          flex: 'none',
          display: 'flex',
          alignItems: 'center',
          gap: 2,
          height: 44,
          px: 1.5,
          bgcolor: 'background.paper',
          borderBottom: 1,
          borderColor: 'divider',
        }}
      >
        <Typography variant="h1" sx={{ m: 0 }}>
          CS 1.6 Highlights
        </Typography>

        <Typography sx={{ color: 'text.secondary' }}>
          {done || failed ? HEADINGS[job.state as 'done' | 'failed'] : 'Exporting'}
        </Typography>
      </Box>

      <Box component="main" sx={{ flex: 1, minHeight: 0, overflow: 'auto', display: 'flex', p: 3 }}>
        <Box sx={{ m: 'auto', width: '100%', maxWidth: 1600, minWidth: 0 }}>
          <Box sx={{ display: 'flex', alignItems: 'flex-end', gap: 3, mb: 2 }}>
            <Box sx={{ flex: 1, minWidth: 0, pb: 0.5 }}>
              <Typography
                component="h2"
                noWrap
                title={job.output}
                sx={{ m: 0, fontSize: '1.5rem', fontWeight: 600 }}
              >
                {fileName(job.output)}
              </Typography>

              <Typography sx={{ color: 'text.secondary', fontSize: '0.9375rem' }}>
                {job.map}, {job.clips.length} {job.clips.length === 1 ? 'clip' : 'clips'},{' '}
                {clock(totalSeconds(job.clips))}, {preset}
              </Typography>
            </Box>

            {!failed && (
              <Typography aria-hidden sx={{ fontSize: '5rem', lineHeight: 0.95, fontWeight: 600 }}>
                {percent}%
              </Typography>
            )}
          </Box>

          <Box
            role="progressbar"
            aria-label="Export progress"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent}
          >
            <Sequence job={job} progress={clipProgress(job)} kills={kills} />
          </Box>

          <Box sx={{ display: 'flex', alignItems: 'baseline', gap: 2, mt: 2 }}>
            <Typography role="status" sx={{ fontSize: '1.125rem', fontWeight: 600 }}>
              {statusLine(job)}
            </Typography>

            <Typography sx={{ ml: 'auto', color: 'text.secondary', fontSize: '0.9375rem' }}>
              {capturing && eta(job.progress?.etaSeconds ?? -1)}
              {running && job.progress?.stage === 'join' && 'All clips rendered'}
            </Typography>
          </Box>

          {failed && (
            <Box
              role="alert"
              sx={{
                display: 'flex',
                gap: 1,
                p: 1.5,
                bgcolor: 'well.main',
                boxShadow: sunken,
                color: 'error.main',
                userSelect: 'text',
              }}
            >
              <ErrorOutline fontSize="small" />

              <Box sx={{ minWidth: 0 }}>
                <Typography variant="h2" sx={{ m: 0 }}>
                  {failureTitle(job)}
                </Typography>

                <Typography sx={{ overflowWrap: 'anywhere', whiteSpace: 'pre-wrap' }}>
                  {job.message || 'No details were reported.'}
                </Typography>
              </Box>
            </Box>
          )}

          {done && (
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mt: 1 }}>
              <Box
                sx={{
                  flex: 1,
                  minWidth: 0,
                  px: 1.25,
                  py: 0.5,
                  bgcolor: 'well.main',
                  boxShadow: sunken,
                  userSelect: 'text',
                  overflowWrap: 'anywhere',
                }}
              >
                {job.output}
              </Box>

              <Button
                variant="outlined"
                startIcon={<FolderOpen />}
                onClick={() => openRenderFolder(job.output)}
              >
                Show in folder
              </Button>
            </Box>
          )}

          {done && notice && (
            <Typography role="alert" sx={{ mt: 1, color: 'error.main', userSelect: 'text' }}>
              {notice}
            </Typography>
          )}

          <Box sx={{ display: 'flex', gap: 1, mt: 3 }}>
            {running && (
              <Button
                variant="outlined"
                disabled={job.cancelling || job.id === ''}
                onClick={cancelRender}
              >
                Cancel render
              </Button>
            )}

            {done && (
              <Button
                variant="contained"
                color="primary"
                startIcon={<PlayArrow />}
                onClick={() => openVideo(job.output)}
              >
                Open video
              </Button>
            )}

            {failed && (
              <Button
                variant="contained"
                color="primary"
                startIcon={<Refresh />}
                onClick={() => void retryRender()}
              >
                Try again
              </Button>
            )}

            {(done || failed) && (
              <Button variant="outlined" startIcon={<ArrowBack />} onClick={backToEditor}>
                Back to editor
              </Button>
            )}

            {done && (
              <Button variant="outlined" onClick={() => void goHome()}>
                New project
              </Button>
            )}
          </Box>
        </Box>
      </Box>
    </Box>
  );
}
