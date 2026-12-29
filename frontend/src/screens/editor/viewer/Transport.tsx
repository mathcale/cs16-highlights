import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import Slider from '@mui/material/Slider';
import Tooltip from '@mui/material/Tooltip';
import Pause from '@mui/icons-material/Pause';
import PlayArrow from '@mui/icons-material/PlayArrow';
import VolumeUp from '@mui/icons-material/VolumeUp';

import { raised } from '../../../theme';
import { setVolume, useStore } from '../../../store';
import { togglePlay, usePlayback } from './playback';

const percentText = (v: number) => `${Math.round(v * 100)}%`;

export function Transport() {
  const ready = usePlayback((s) => s.ready);
  const playing = usePlayback((s) => s.playing);
  const volume = useStore((s) => s.volume);

  return (
    <>
      <Tooltip title={playing ? 'Pause (Space)' : 'Play (Space)'}>
        <span>
          <IconButton
            aria-label={playing ? 'Pause' : 'Play'}
            disabled={!ready}
            onClick={togglePlay}
            sx={{ bgcolor: 'background.paper', boxShadow: raised }}
          >
            {playing ? <Pause fontSize="small" /> : <PlayArrow fontSize="small" />}
          </IconButton>
        </span>
      </Tooltip>

      <Box
        title={`Volume ${percentText(volume)}`}
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 1,
          width: { xs: 74, lg: 96 },
          flex: 'none',
          mr: 0.5,
        }}
      >
        <VolumeUp fontSize="small" />

        <Slider
          size="small"
          aria-label="Volume"
          min={0}
          max={1}
          step={0.01}
          value={volume}
          getAriaValueText={percentText}
          onChange={(_, v) => setVolume(v as number)}
        />
      </Box>
    </>
  );
}
