import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import IconButton from '@mui/material/IconButton';
import OutlinedInput from '@mui/material/OutlinedInput';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import Add from '@mui/icons-material/Add';
import ArrowBack from '@mui/icons-material/ArrowBack';
import ArrowForward from '@mui/icons-material/ArrowForward';
import DeleteOutlined from '@mui/icons-material/DeleteOutlined';

import type { HighlightDTO } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Disc } from '../../../ui/marks';
import { Transport } from '../viewer/Transport';
import { TimeField } from './TimeField';

import { length } from '../../../format';
import {
  addHighlightClip,
  addManualClip,
  moveClip,
  removeClip,
  setClipLabel,
  setClipRange,
  toggleHighlight,
} from '../../../store';
import type { Clip } from '../../../store';

export const headerSx = {
  flex: 'none',
  display: 'flex',
  alignItems: 'center',
  gap: { xs: 0.75, lg: 1.25 },
  px: 1,
  height: 32,
  whiteSpace: 'nowrap',
} as const;

export function AddClip({ duration, primary }: { duration: number; primary?: boolean }) {
  return (
    <Tooltip title="Add a clip of 10 seconds at the playhead">
      <Button
        variant={primary ? 'contained' : 'outlined'}
        color={primary ? 'primary' : 'inherit'}
        aria-label="Add clip"
        onClick={(e) => addManualClip(duration, e.timeStamp)}
        sx={{ minWidth: 0, flex: 'none' }}
      >
        <Add sx={{ fontSize: 18 }} />

        <Box
          component="span"
          sx={{ display: { xs: primary ? 'inline' : 'none', lg: 'inline' }, ml: 0.5 }}
        >
          Add clip
        </Box>
      </Button>
    </Tooltip>
  );
}

function ClipActions({ clip, number, count }: { clip: Clip; number: number; count: number }) {
  return (
    <Box sx={{ display: 'flex' }}>
      <Tooltip title="Move earlier">
        <span>
          <IconButton
            aria-label="Move earlier"
            disabled={number === 1}
            onClick={() => moveClip(clip.id, -1)}
          >
            <ArrowBack fontSize="small" />
          </IconButton>
        </span>
      </Tooltip>

      <Tooltip title="Move later">
        <span>
          <IconButton
            aria-label="Move later"
            disabled={number === count}
            onClick={() => moveClip(clip.id, 1)}
          >
            <ArrowForward fontSize="small" />
          </IconButton>
        </span>
      </Tooltip>

      <Tooltip title="Remove from the video (Delete)">
        <IconButton
          aria-label="Remove from video"
          onClick={() => removeClip(clip.id)}
          sx={{ color: 'error.main' }}
        >
          <DeleteOutlined fontSize="small" />
        </IconButton>
      </Tooltip>
    </Box>
  );
}

type HeaderProps = {
  clip: Clip | null;
  highlight: HighlightDTO | null;
  number: number;
  count: number;
  duration: number;
};

export function TrimHeader({ clip, highlight, number, count, duration }: HeaderProps) {
  const range = (clip ?? highlight)!;

  const commit = (edge: 'start' | 'end') => (seconds: number) => {
    const id = clip?.id ?? addHighlightClip(highlight!);
    setClipRange(id, { [edge]: seconds }, duration);
  };

  return (
    <Box sx={headerSx}>
      <Transport />

      {clip ? (
        <>
          <Disc n={number} />

          <OutlinedInput
            value={clip.label}
            inputProps={{ 'aria-label': 'Clip name' }}
            onChange={(e) => setClipLabel(clip.id, e.target.value)}
            sx={{ flex: '1 1 0', minWidth: 90, maxWidth: 240 }}
          />
        </>
      ) : (
        <Typography variant="h2" component="p" noWrap sx={{ flex: '1 1 0', minWidth: 60 }}>
          {highlight?.title}
        </Typography>
      )}

      <Box sx={{ ml: 'auto', display: 'flex', alignItems: 'center', gap: { xs: 0.75, lg: 1.25 } }}>
        <TimeField label="In" value={range.start} onCommit={commit('start')} />
        <TimeField label="Out" value={range.end} onCommit={commit('end')} />

        <Typography sx={{ fontWeight: 600, width: 38 }}>
          {length(range.end - range.start)}
        </Typography>

        {clip ? (
          <ClipActions clip={clip} number={number} count={count} />
        ) : (
          <Button
            variant="contained"
            color="primary"
            onClick={(e) => toggleHighlight(highlight!, e.timeStamp)}
          >
            Add to video
          </Button>
        )}

        <AddClip duration={duration} />
      </Box>
    </Box>
  );
}
