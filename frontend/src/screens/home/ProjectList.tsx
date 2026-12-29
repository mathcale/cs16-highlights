import { memo, type KeyboardEvent } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import ButtonBase from '@mui/material/ButtonBase';
import Skeleton from '@mui/material/Skeleton';
import Typography from '@mui/material/Typography';
import WarningAmber from '@mui/icons-material/WarningAmber';

import type {
  DemoSummary,
  ProjectDTO,
} from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Empty } from './Empty';

import { clock } from '../../format';
import { fileName, refreshProjects, useStore } from '../../store';
import { picked } from '../../theme';
import { clipsText, mapName, open } from './open';
import { well } from './well';

// The list is narrow: the day is enough here, the details pane has the time.
const day = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short' });

type ProjectItemProps = {
  project: ProjectDTO;
  demo: DemoSummary | undefined;
  selected: boolean;
  onSelect: (path: string) => void;
};

const ProjectItem = memo(function ProjectItem({
  project,
  demo,
  selected,
  onSelect,
}: ProjectItemProps) {
  const file = fileName(project.demoPath);

  return (
    <Box component="li" sx={{ borderBottom: 1, borderColor: 'divider' }}>
      <ButtonBase
        data-path={project.demoPath}
        aria-current={selected}
        onClick={() => onSelect(project.demoPath)}
        onDoubleClick={(e) => {
          if (!project.missing) {
            open(project.demoPath, e.timeStamp);
          }
        }}
        sx={{
          display: 'block',
          width: '100%',
          px: 1.25,
          py: 0.75,
          textAlign: 'left',
          bgcolor: selected ? 'well.row' : 'transparent',
          boxShadow: selected ? picked : 'none',
          '&:hover': { bgcolor: selected ? 'well.row' : 'action.hover' },
        }}
      >
        <Box component="span" sx={{ display: 'flex', alignItems: 'baseline', gap: 1 }}>
          <Typography variant="h2" component="span" noWrap>
            {mapName(demo, project.demoPath)}
          </Typography>

          {project.savedAt > 0 && (
            <Typography
              variant="caption"
              component="span"
              sx={{ ml: 'auto', flex: 'none', color: 'text.secondary' }}
            >
              {day.format(project.savedAt * 1000)}
            </Typography>
          )}
        </Box>

        <Typography
          variant="caption"
          component="span"
          noWrap
          title={file}
          sx={{ display: 'block', color: 'text.secondary' }}
        >
          {file}
        </Typography>

        <Box
          component="span"
          sx={{ display: 'flex', gap: 1, typography: 'caption', whiteSpace: 'nowrap' }}
        >
          <Box component="span" sx={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
            {clipsText(project.clips)}
            {project.totalSeconds > 0 && `, ${clock(project.totalSeconds)} video`}
          </Box>

          {project.missing && (
            <Box
              component="span"
              title="The demo file is missing"
              sx={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: 0.5,
                flex: 'none',
                ml: 'auto',
                color: 'warning.main',
                fontWeight: 600,
              }}
            >
              <WarningAmber sx={{ fontSize: 15 }} />
              Missing
            </Box>
          )}
        </Box>
      </ButtonBase>
    </Box>
  );
});

type ProjectListProps = {
  /** Latest first. */
  projects: ProjectDTO[];
  demos: Map<string, DemoSummary>;
  selected: string | null;
  onSelect: (path: string) => void;
  onRemove: (project: ProjectDTO) => void;
};

export const ProjectList = memo(function ProjectList({
  projects,
  demos,
  selected,
  onSelect,
  onRemove,
}: ProjectListProps) {
  const status = useStore((s) => s.projectsStatus);
  const error = useStore((s) => s.projectsError);

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const button = (e.target as HTMLElement).closest<HTMLElement>('[data-path]');
    const index = projects.findIndex((p) => p.demoPath === button?.dataset.path);
    const project = projects[index];

    if (!project || e.altKey || e.ctrlKey || e.metaKey) {
      return;
    }

    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const to = index + (e.key === 'ArrowDown' ? 1 : -1);
      const next = e.currentTarget.querySelectorAll<HTMLElement>('[data-path]')[to];

      if (next) {
        next.focus();
        onSelect(projects[to].demoPath);
      }
    } else if (e.key === 'Enter') {
      e.preventDefault();

      if (!project.missing) {
        open(project.demoPath, e.timeStamp);
      }
    } else if (e.key === 'Delete') {
      e.preventDefault();
      onRemove(project);
    }
  };

  let body;
  if (status === 'loading' && projects.length === 0) {
    body = Array.from({ length: 6 }, (_, i) => (
      <Box key={i} sx={{ px: 1.25, py: 0.75, borderBottom: 1, borderColor: 'divider' }}>
        <Skeleton width="50%" />
        <Skeleton width="85%" />
        <Skeleton width="40%" />
      </Box>
    ));
  } else if (status === 'error') {
    body = (
      <Empty
        title="The projects could not be read"
        actions={
          <Button variant="outlined" onClick={() => void refreshProjects()}>
            Try again
          </Button>
        }
      >
        <Box component="span" role="alert" sx={{ color: 'error.main', userSelect: 'text' }}>
          {error}
        </Box>
      </Empty>
    );
  } else if (projects.length === 0) {
    body = <Empty title="No projects yet">A project is created when you open a demo.</Empty>;
  } else {
    body = (
      <Box component="ul" sx={{ listStyle: 'none', m: 0, p: 0 }}>
        {projects.map((p) => (
          <ProjectItem
            key={p.demoPath}
            project={p}
            demo={demos.get(p.demoPath)}
            selected={p.demoPath === selected}
            onSelect={onSelect}
          />
        ))}
      </Box>
    );
  }

  return (
    <Box
      component="section"
      aria-label="Projects"
      sx={{ display: 'flex', flexDirection: 'column', minHeight: 0 }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flex: 'none', height: 28 }}>
        <Typography variant="h1" component="h2" sx={{ m: 0 }}>
          Projects
        </Typography>

        {projects.length > 0 && (
          <Typography variant="caption" sx={{ color: 'text.secondary' }}>
            {projects.length}
          </Typography>
        )}
      </Box>

      <Box onKeyDown={onKeyDown} sx={{ ...well, mt: 1, overflowY: 'auto' }}>
        {body}
      </Box>
    </Box>
  );
});
