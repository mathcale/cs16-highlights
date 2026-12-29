import { memo, type ReactNode } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import DeleteOutlined from '@mui/icons-material/DeleteOutlined';
import PlayArrow from '@mui/icons-material/PlayArrow';
import WarningAmber from '@mui/icons-material/WarningAmber';

import type {
  DemoSummary,
  ProjectDTO,
} from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { clock, date, size } from '../../format';
import { fileName, useStore } from '../../store';
import { sunken } from '../../theme';
import { mapName, open } from './open';

type DetailsProps = {
  path: string | null;
  demo: DemoSummary | undefined;
  project: ProjectDTO | undefined;
  onRemove: (project: ProjectDTO) => void;
};

export const Details = memo(function Details({ path, demo, project, onRemove }: DetailsProps) {
  const scanning = useStore((s) => s.scanning);
  let body;

  if (!path) {
    body = (
      <Typography sx={{ color: 'text.secondary' }}>
        {scanning
          ? 'The demo list is being read.'
          : 'Nothing selected. Open file works without a demo folder.'}
      </Typography>
    );
  } else {
    const facts: [string, ReactNode][] = [];

    if (project) {
      facts.push(['Clips', project.clips]);
      facts.push(['Video', project.totalSeconds > 0 ? clock(project.totalSeconds) : '-']);
      facts.push(['Saved', project.savedAt > 0 ? date(project.savedAt) : '-']);
    }

    if (demo) {
      if (demo.server) {
        facts.push(['Server', demo.server]);
      }

      facts.push(['Demo length', demo.durationSeconds > 0 ? clock(demo.durationSeconds) : '-']);
      facts.push(['Size', size(demo.size)]);
      facts.push(['Recorded', date(demo.modTime)]);

      if (demo.truncated) {
        facts.push(['Note', 'The recording is cut short']);
      }

      if (demo.error) {
        facts.push(['Error', demo.error]);
      }
    }

    facts.push(['Path', path]);

    body = (
      <>
        <Typography variant="h1" sx={{ m: 0, overflowWrap: 'anywhere' }}>
          {mapName(demo, path)}
        </Typography>

        <Typography sx={{ mb: 1.5, color: 'text.secondary', overflowWrap: 'anywhere' }}>
          {fileName(path)}
        </Typography>

        {project?.missing && (
          <Box
            sx={{
              display: 'flex',
              gap: 1,
              mb: 1.5,
              p: 1,
              bgcolor: 'well.main',
              boxShadow: sunken,
              color: 'warning.main',
            }}
          >
            <WarningAmber fontSize="small" />
            <span>The demo file is missing, so the project cannot be opened.</span>
          </Box>
        )}

        <Button
          fullWidth
          variant="contained"
          color="primary"
          startIcon={<PlayArrow />}
          disabled={project?.missing}
          onClick={(e) => open(path, e.timeStamp)}
        >
          {project ? 'Open project' : 'Find highlights'}
        </Button>

        <Box component="dl" sx={{ my: 1.5, mx: 0 }}>
          {facts.map(([term, value]) => (
            <Box
              key={term}
              sx={{ display: 'flex', gap: 1, py: '5px', borderBottom: 1, borderColor: 'divider' }}
            >
              <Box component="dt" sx={{ flex: 'none', width: 88, color: 'text.secondary' }}>
                {term}
              </Box>

              <Box
                component="dd"
                sx={{ m: 0, minWidth: 0, overflowWrap: 'anywhere', userSelect: 'text' }}
              >
                {value}
              </Box>
            </Box>
          ))}
        </Box>

        {project && (
          <Button
            variant="outlined"
            startIcon={<DeleteOutlined />}
            onClick={() => onRemove(project)}
          >
            Remove project
          </Button>
        )}
      </>
    );
  }

  return (
    <Box
      component="aside"
      aria-label="Details"
      sx={{
        minHeight: 0,
        overflowY: 'auto',
        p: 1.5,
        bgcolor: 'background.paper',
        border: 1,
        borderColor: 'divider',
      }}
    >
      {body}
    </Box>
  );
});
