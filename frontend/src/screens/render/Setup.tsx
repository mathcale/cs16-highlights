import { useEffect } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import ArrowBack from '@mui/icons-material/ArrowBack';
import FileUpload from '@mui/icons-material/FileUpload';

import { goldButton } from '../../ui/goldButton';
import { Frame } from './Frame';
import { ResolutionPicker } from './ResolutionPicker';

import { backToEditor, currentMap, getState, startRender, useStore } from '../../store';

/** The export before it runs: what goes in the video and how large it will be. */
export function Setup() {
  const clips = useStore((s) => s.clips);
  const map = useStore(currentMap);
  const starting = useStore((s) => s.render.starting);
  const notice = useStore((s) => s.render.notice);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !e.defaultPrevented && !getState().render.starting) {
        backToEditor();
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, []);

  return (
    <Frame heading="Export" title={map} map={map} clips={clips}>
      {notice && (
        <Typography role="alert" sx={{ mb: 1, color: 'error.main', userSelect: 'text' }}>
          {notice}
        </Typography>
      )}

      <Box sx={{ display: 'flex', flexWrap: 'wrap', alignItems: 'flex-end', gap: 1 }}>
        <Box sx={{ mr: 'auto' }}>
          <ResolutionPicker disabled={starting} />
        </Box>

        <Button
          variant="contained"
          color="primary"
          autoFocus
          startIcon={<FileUpload />}
          disabled={starting}
          onClick={() => void startRender()}
          sx={goldButton}
        >
          Render video
        </Button>

        <Button
          variant="outlined"
          startIcon={<ArrowBack />}
          disabled={starting}
          onClick={backToEditor}
        >
          Back to editor
        </Button>
      </Box>
    </Frame>
  );
}
