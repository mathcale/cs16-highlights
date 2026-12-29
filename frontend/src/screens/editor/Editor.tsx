import Box from '@mui/material/Box';
import Button from '@mui/material/Button';

import { Highlights } from './highlights/Highlights';
import { Notices } from './Notices';
import { Sequence } from './Sequence';
import { DeadEnd, LoadingEditor } from './Status';
import { Timeline } from './timeline/Timeline';
import { TopBar } from './TopBar';
import { Viewer } from './viewer/Viewer';

import { reloadClips, useStore } from '../../store';
import { frame, split } from './layout';
import { useEditorShortcuts } from './shortcuts';

export function Editor() {
  const analysis = useStore((s) => s.analysis);
  const matchIndex = useStore((s) => s.matchIndex);
  const clipsError = useStore((s) => s.clipsError);
  const starting = useStore((s) => s.render.starting);

  if (analysis.status === 'loading' || analysis.status === 'idle') {
    return <LoadingEditor />;
  }

  if (analysis.status === 'error') {
    return (
      <DeadEnd title="This demo could not be analyzed" tone="error" detail={analysis.message} />
    );
  }

  const matches = analysis.result.matches ?? [];
  const match = matches[Math.min(matchIndex, matches.length - 1)];

  if (!match) {
    return (
      <DeadEnd title="No match found in this demo" tone="empty">
        The demo was read, but it has no match to take highlights from. This happens with recordings
        of a warmup or of a few seconds.
      </DeadEnd>
    );
  }

  if (clipsError) {
    return (
      <DeadEnd
        title="The saved clips could not be read"
        tone="error"
        detail={clipsError}
        action={
          <Button variant="outlined" onClick={() => void reloadClips()}>
            Try again
          </Button>
        }
      >
        Editing is off so the saved list is not overwritten.
      </DeadEnd>
    );
  }

  return (
    <Box sx={frame} inert={starting}>
      <Shortcuts />
      <TopBar matches={matches} match={match} />
      <Notices warnings={analysis.result.warnings} matchWarnings={match.warnings} />
      <Timeline match={match} />

      <Box sx={split}>
        <Highlights match={match} />
        <Viewer match={match} />
      </Box>

      <Sequence match={match} />
    </Box>
  );
}

function Shortcuts() {
  useEditorShortcuts();

  return null;
}
