import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import Add from '@mui/icons-material/Add';

import type { MatchResult } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Panel } from './Highlights';

import { sunken } from '../../../theme';
import { clockFine } from '../../../format';
import { addManualClip, useStore } from '../../../store';

const STEPS = [
  ['Find the moment', 'Click the Timeline near a kill, then drag the strip under the viewer.'],
  ['Cut it', 'Add clip takes 10 seconds from the playhead.'],
  ['Trim it', 'Drag the In and Out handles. The clip is already in the video.'],
];

function PlayheadTime() {
  const cursor = useStore((s) => s.cursor);

  return clockFine(cursor);
}

export function NoHighlights({ match }: { match: MatchResult }) {
  return (
    <Panel meta="None found">
      <Box
        sx={{ flex: 1, minHeight: 0, overflowY: 'auto', m: '0 6px 4px', p: 2, boxShadow: sunken }}
      >
        <Typography variant="h1" component="p">
          No highlights found for this player
        </Typography>

        <Typography sx={{ color: 'text.secondary', mt: 0.5 }}>
          The match is all here: {match.kills?.length ?? 0} kills over {match.rounds?.length ?? 0}{' '}
          rounds. Cut your own clips from it, or pick another player above.
        </Typography>

        <Box
          component="ol"
          sx={{ listStyle: 'none', my: 2, p: 0, borderTop: 1, borderColor: 'divider' }}
        >
          {STEPS.map(([title, text]) => (
            <Box component="li" key={title} sx={{ py: 1, borderBottom: 1, borderColor: 'divider' }}>
              <Typography variant="h2" component="p">
                {title}
              </Typography>

              <Typography sx={{ color: 'text.secondary' }}>{text}</Typography>
            </Box>
          ))}
        </Box>

        <Button
          fullWidth
          variant="contained"
          color="primary"
          startIcon={<Add />}
          onClick={(e) => addManualClip(match.durationSeconds, e.timeStamp)}
        >
          <span>
            Add clip at <PlayheadTime />
          </span>
        </Button>
      </Box>
    </Panel>
  );
}
