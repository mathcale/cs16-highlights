import { lazy, memo, Suspense, useMemo, useRef, useState } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import InputAdornment from '@mui/material/InputAdornment';
import OutlinedInput from '@mui/material/OutlinedInput';
import Typography from '@mui/material/Typography';
import useMediaQuery from '@mui/material/useMediaQuery';
import FolderOpen from '@mui/icons-material/FolderOpen';
import InsertDriveFile from '@mui/icons-material/InsertDriveFile';
import Refresh from '@mui/icons-material/Refresh';
import Search from '@mui/icons-material/Search';

import type { ProjectDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import type { DemoRow } from './DemoGrid';
import { Empty } from './Empty';
import { GridSkeleton } from './GridSkeleton';

import { chooseDemo, chooseFolder, scan, useStore } from '../../store';
import { well } from './well';

const DemoGrid = lazy(() => import('./DemoGrid'));

type DemoSectionProps = {
  projects: ProjectDTO[];
  selected: string | null;
  onSelect: (path: string) => void;
};

export const DemoSection = memo(function DemoSection({
  projects,
  selected,
  onSelect,
}: DemoSectionProps) {
  const dir = useStore((s) => s.dir);
  const demos = useStore((s) => s.demos);
  const scanning = useStore((s) => s.scanning);
  const scanError = useStore((s) => s.scanError);
  const starting = useStore((s) => s.projectsStatus === 'loading');
  const narrow = useMediaQuery('(max-width: 1279px)', { noSsr: true });
  const [query, setQuery] = useState('');
  const gridRef = useRef<HTMLDivElement>(null);

  const rows = useMemo<DemoRow[]>(() => {
    const clips = new Map(projects.map((p) => [p.demoPath, p.clips]));

    return demos.map((d) => ({ ...d, id: d.path, clips: clips.get(d.path) }));
  }, [demos, projects]);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();

    return q
      ? rows.filter((r) => `${r.map} ${r.server} ${r.name}`.toLowerCase().includes(q))
      : rows;
  }, [rows, query]);

  const loading = demos.length === 0 && (scanning || starting);
  const listed = demos.length > 0 && !scanError;

  let body;
  if (scanError) {
    body = (
      <Box role="alert" sx={well}>
        <Empty
          title="The folder could not be scanned"
          actions={
            <>
              <Button
                variant="contained"
                color="primary"
                startIcon={<FolderOpen />}
                onClick={() => void chooseFolder()}
              >
                Choose another folder
              </Button>

              <Button variant="outlined" startIcon={<Refresh />} onClick={() => void scan()}>
                Rescan
              </Button>
            </>
          }
        >
          <Box component="span" sx={{ color: 'error.main', userSelect: 'text' }}>
            {scanError}
          </Box>
        </Empty>
      </Box>
    );
  } else if (loading) {
    body = <GridSkeleton />;
  } else if (demos.length === 0) {
    body = (
      <Box sx={well}>
        <Empty
          title={dir ? 'No demos in this folder' : 'No demo folder chosen'}
          actions={
            <>
              <Button
                variant="contained"
                color="primary"
                startIcon={<FolderOpen />}
                onClick={() => void chooseFolder()}
              >
                Choose folder
              </Button>

              <Button
                variant="outlined"
                startIcon={<InsertDriveFile />}
                onClick={() => void chooseDemo()}
              >
                Open file
              </Button>
            </>
          }
        >
          {dir || 'Choose the folder where your .dem files are.'}
        </Empty>
      </Box>
    );
  } else {
    body = (
      <Suspense fallback={<GridSkeleton />}>
        <DemoGrid
          rows={shown}
          selected={selected}
          query={query}
          onSelect={onSelect}
          onClear={() => setQuery('')}
        />
      </Suspense>
    );
  }

  return (
    <Box
      component="section"
      aria-label="Demos"
      sx={{ display: 'flex', flexDirection: 'column', minWidth: 0, minHeight: 0 }}
    >
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 1,
          flex: 'none',
          height: 28,
          whiteSpace: 'nowrap',
        }}
      >
        <Typography variant="h1" component="h2" sx={{ m: 0 }}>
          Demos
        </Typography>

        <Typography variant="caption" noWrap sx={{ minWidth: 0, color: 'text.secondary' }}>
          {listed &&
            (shown.length === rows.length ? rows.length : `${shown.length} of ${rows.length}`)}
        </Typography>

        <OutlinedInput
          value={query}
          disabled={!listed}
          placeholder="Filter demos"
          inputProps={{ 'aria-label': 'Filter demos' }}
          startAdornment={
            <InputAdornment position="start">
              <Search fontSize="small" />
            </InputAdornment>
          }
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'ArrowDown') {
              e.preventDefault();
              gridRef.current?.querySelector<HTMLElement>('[role="gridcell"]')?.focus();
            } else if (e.key === 'Escape') {
              setQuery('');
            }
          }}
          sx={{ ml: 'auto', width: { xs: 160, lg: 240 }, minWidth: 0 }}
        />

        <Button
          variant="outlined"
          startIcon={<FolderOpen />}
          disabled={scanning}
          title={dir ? `${dir}\nChange the demo folder` : 'Choose the demo folder'}
          onClick={() => void chooseFolder()}
        >
          {narrow ? 'Folder' : 'Choose folder'}
        </Button>

        <Button
          variant="outlined"
          startIcon={<Refresh />}
          disabled={scanning || !dir}
          onClick={() => void scan()}
        >
          {scanning ? 'Scanning' : 'Rescan'}
        </Button>
      </Box>

      <Box
        ref={gridRef}
        sx={{ flex: 1, minHeight: 0, mt: 1, display: 'flex', flexDirection: 'column' }}
      >
        {body}
      </Box>
    </Box>
  );
});
