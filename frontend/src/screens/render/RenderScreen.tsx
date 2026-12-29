import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import ArrowBack from '@mui/icons-material/ArrowBack';
import ErrorOutline from '@mui/icons-material/ErrorOutlined';
import FolderOpen from '@mui/icons-material/FolderOpen';
import PlayArrow from '@mui/icons-material/PlayArrow';
import Refresh from '@mui/icons-material/Refresh';

import { Frame } from './Frame';
import { ResolutionPicker } from './ResolutionPicker';
import { Setup } from './Setup';

import { eta } from '../../format';
import {
  backToEditor,
  cancelRender,
  fileName,
  goHome,
  openRenderFolder,
  openVideo,
  PRESETS,
  retryRender,
  useStore,
  type RenderJob,
} from '../../store';
import { sunken } from '../../theme';
import { clipProgress, failureTitle, isRunning, joinProgress, statusLine } from './progress';

const HEADINGS = { done: 'Video ready', failed: 'The export failed' } as const;

export function RenderScreen() {
  const job = useStore((s) => s.job);

  return job ? <Job job={job} /> : <Setup />;
}

function Job({ job }: { job: RenderJob }) {
  const notice = useStore((s) => s.render.notice);

  const running = isRunning(job);
  const done = job.state === 'done';
  const failed = job.state === 'failed';
  const percent = done ? 100 : Math.floor(Math.max(0, Math.min(100, job.progress?.percent ?? 0)));
  const capturing = running && !job.cancelling && job.progress?.stage === 'capture';
  const preset = PRESETS.find((p) => p.id === job.preset)?.label ?? job.preset;

  return (
    <Frame
      heading={done || failed ? HEADINGS[job.state as 'done' | 'failed'] : 'Exporting'}
      title={fileName(job.output)}
      titleTip={job.output}
      map={job.map}
      clips={job.clips}
      // After a failure the picker below says what the next try will use.
      preset={failed ? undefined : preset}
      percent={failed ? undefined : percent}
      progress={clipProgress(job)}
      join={joinProgress(job)}
    >
      <Box sx={{ display: 'flex', alignItems: 'baseline', gap: 2 }}>
        <Typography role="status" sx={{ fontSize: '1.125rem', fontWeight: 600 }}>
          {statusLine(job)}
        </Typography>

        <Typography sx={{ ml: 'auto', color: 'text.secondary', fontSize: '0.9375rem' }}>
          {capturing && eta(job.progress?.etaSeconds ?? -1)}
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

      <Box sx={{ display: 'flex', flexWrap: 'wrap', alignItems: 'flex-end', gap: 1, mt: 2 }}>
        {failed && (
          <Box sx={{ mr: 'auto' }}>
            <ResolutionPicker />
          </Box>
        )}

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
    </Frame>
  );
}
