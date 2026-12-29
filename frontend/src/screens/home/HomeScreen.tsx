import { useCallback, useMemo, useState } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import InsertDriveFile from '@mui/icons-material/InsertDriveFile';
import PlayArrow from '@mui/icons-material/PlayArrow';

import type { ProjectDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { DemoSection } from './DemoSection';
import { Details } from './Details';
import { ProjectList } from './ProjectList';
import { RemoveDialog } from './RemoveDialog';

import { chooseDemo, useStore } from '../../store';
import { clipsText, mapName, open } from './open';

export function HomeScreen() {
  const dir = useStore((s) => s.dir);
  const demos = useStore((s) => s.demos);
  const projects = useStore((s) => s.projects);
  const scanning = useStore((s) => s.scanning);
  const [picked, setPicked] = useState<string | null>(null);
  const [removing, setRemoving] = useState<ProjectDTO | null>(null);
  const [confirming, setConfirming] = useState(false);

  const byPath = useMemo(() => new Map(demos.map((d) => [d.path, d])), [demos]);
  const latestFirst = useMemo(
    () => [...projects].sort((a, b) => b.savedAt - a.savedAt),
    [projects],
  );
  const newestDemo = useMemo(
    () => demos.reduce((a, b) => (b.modTime > (a?.modTime ?? -1) ? b : a), demos[0]),
    [demos],
  );

  const exists =
    picked !== null && (byPath.has(picked) || projects.some((p) => p.demoPath === picked));
  const selected = exists ? picked : (latestFirst[0]?.demoPath ?? newestDemo?.path ?? null);
  const resume = latestFirst.find((p) => !p.missing);

  const askRemove = useCallback((project: ProjectDTO) => {
    setRemoving(project);
    setConfirming(true);
  }, []);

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
          gap: 1,
          height: 44,
          px: 1.5,
          bgcolor: 'background.paper',
          borderBottom: 1,
          borderColor: 'divider',
          whiteSpace: 'nowrap',
        }}
      >
        <Typography variant="h1" sx={{ m: 0, mr: 'auto' }}>
          CS 1.6 Highlights
        </Typography>

        <Button
          variant="outlined"
          startIcon={<InsertDriveFile />}
          onClick={() => void chooseDemo()}
        >
          Open file
        </Button>

        {resume && (
          <Button
            variant="contained"
            color="primary"
            startIcon={<PlayArrow />}
            onClick={(e) => open(resume.demoPath, e.timeStamp)}
          >
            Resume {mapName(byPath.get(resume.demoPath), resume.demoPath)},{' '}
            {clipsText(resume.clips)}
          </Button>
        )}
      </Box>

      <Box
        component="main"
        sx={{
          flex: 1,
          minHeight: 0,
          display: 'grid',
          gridTemplateColumns: {
            xs: '230px minmax(0,1fr) 300px',
            lg: '290px minmax(0,1fr) 350px',
          },
          gridTemplateRows: 'minmax(0,1fr)',
          gap: 1.5,
          p: '8px 12px 0',
        }}
      >
        <ProjectList
          projects={latestFirst}
          demos={byPath}
          selected={selected}
          onSelect={setPicked}
          onRemove={askRemove}
        />

        <DemoSection projects={projects} selected={selected} onSelect={setPicked} />

        <Details
          path={selected}
          demo={selected ? byPath.get(selected) : undefined}
          project={projects.find((p) => p.demoPath === selected)}
          onRemove={askRemove}
        />
      </Box>

      <Box
        component="footer"
        sx={{
          flex: 'none',
          display: 'flex',
          alignItems: 'center',
          height: 28,
          px: 1.5,
          color: 'text.secondary',
          fontSize: '0.75rem',
          whiteSpace: 'nowrap',
          overflow: 'hidden',
        }}
      >
        <Box
          component="span"
          title={dir}
          sx={{ overflow: 'hidden', textOverflow: 'ellipsis', userSelect: 'text' }}
        >
          {dir ? `${scanning ? 'Scanning' : 'Demo folder:'} ${dir}` : 'Demo folder: not chosen'}
        </Box>
      </Box>

      {removing && (
        <RemoveDialog
          project={removing}
          name={mapName(byPath.get(removing.demoPath), removing.demoPath)}
          open={confirming}
          onClose={() => setConfirming(false)}
          onClosed={() => setRemoving(null)}
        />
      )}
    </Box>
  );
}
