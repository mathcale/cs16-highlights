import { useEffect, useMemo, useState } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import ButtonBase from '@mui/material/ButtonBase';
import IconButton from '@mui/material/IconButton';
import LinearProgress from '@mui/material/LinearProgress';
import Slider from '@mui/material/Slider';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import Close from '@mui/icons-material/Close';
import PlayArrow from '@mui/icons-material/PlayArrow';
import Refresh from '@mui/icons-material/Refresh';
import Stop from '@mui/icons-material/Stop';

import { previewEngine } from '../../../preview/engine';

import { Disc } from '../../../ui/marks';
import { setLoop, usePlayback } from '../viewer/playback';
import { progressBar } from '../viewer/PreviewOverlays';
import { thumbFrames } from './frames';
import { Thumb } from './Thumb';
import { useCapture } from './useCapture';
import { useEdges } from './useEdges';

import { picked, raised, sunken } from '../../../theme';
import { length } from '../../../format';
import {
  TRANSITIONS,
  TRANSITION_MAX,
  TRANSITION_MIN,
  selectClip,
  setTransition,
} from '../../../store';
import type { Clip } from '../../../store';

type StripProps = { clip: Clip; next: Clip; number: number };

function Gallery({ clip, next, number }: StripProps) {
  const { edges } = useEdges(clip, next);
  const frames = useMemo(() => thumbFrames(edges), [edges]);
  const [hot, setHot] = useState<string | null>(null);

  const onKeyDown = (e: React.KeyboardEvent<HTMLDivElement>) => {
    const count = TRANSITIONS.length;
    const current = TRANSITIONS.findIndex((t) => t.id === clip.transition);
    const to: Record<string, number> = {
      ArrowRight: (current + 1) % count,
      ArrowDown: (current + 1) % count,
      ArrowLeft: (current + count - 1) % count,
      ArrowUp: (current + count - 1) % count,
      Home: 0,
      End: count - 1,
    };

    if (e.key in to) {
      e.preventDefault();
      setTransition(clip.id, { name: TRANSITIONS[to[e.key]].id });
      e.currentTarget.querySelectorAll<HTMLElement>('[role="radio"]')[to[e.key]].focus();
    }
  };

  return (
    <Box
      role="radiogroup"
      aria-label={`Transition from clip ${number} to clip ${number + 1}`}
      onKeyDown={onKeyDown}
      sx={{
        flex: 1,
        minHeight: 0,
        display: 'grid',
        gridTemplateColumns: 'repeat(6, minmax(0,1fr))',
        gridTemplateRows: 'minmax(0,1fr)',
        gap: 0.5,
        p: '0 6px 4px',
      }}
    >
      {TRANSITIONS.map((t) => {
        const on = clip.transition === t.id;

        return (
          <ButtonBase
            key={t.id}
            role="radio"
            aria-checked={on}
            tabIndex={on ? 0 : -1}
            onClick={() => setTransition(clip.id, { name: t.id })}
            onPointerEnter={() => setHot(t.id)}
            onPointerLeave={() => setHot(null)}
            onFocus={() => setHot(t.id)}
            onBlur={() => setHot(null)}
            sx={{
              display: 'flex',
              flexDirection: { xs: 'column', lg: 'row' },
              gap: { xs: 0, lg: 0.75 },
              minHeight: 0,
              minWidth: 0,
              p: '3px',
              pr: { lg: '8px' },
              borderRadius: '2px',
              bgcolor: on ? 'well.row' : 'transparent',
              boxShadow: on ? picked : raised,
              '&:active': { boxShadow: sunken },
            }}
          >
            <Box
              component="span"
              sx={{
                display: 'block',
                flex: { xs: 1, lg: 'none' },
                height: { lg: '100%' },
                width: { xs: '100%', lg: 'calc(100% - 62px)' },
                minHeight: 0,
              }}
            >
              <Thumb kind={t.id} frames={frames} animate={hot === t.id || (on && hot === null)} />
            </Box>

            <Box
              component="span"
              sx={{
                flex: { xs: 'none', lg: 1 },
                minWidth: 0,
                fontSize: '0.75rem',
                lineHeight: '15px',
                fontWeight: on ? 600 : 400,
                textAlign: { xs: 'center', lg: 'left' },
              }}
            >
              {t.label}
            </Box>
          </ButtonBase>
        );
      })}
    </Box>
  );
}

function Duration({ clip }: { clip: Clip }) {
  const value = Math.min(TRANSITION_MAX, Math.max(TRANSITION_MIN, clip.transitionDuration));

  return (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.25, ml: { xs: 0, lg: 1 } }}>
      <Typography variant="caption" sx={{ color: 'text.secondary' }}>
        Duration
      </Typography>

      <Slider
        size="small"
        aria-label="Transition duration"
        min={TRANSITION_MIN}
        max={TRANSITION_MAX}
        step={0.1}
        value={value}
        getAriaValueText={length}
        onChange={(_, v) =>
          setTransition(clip.id, { duration: Math.round((v as number) * 10) / 10 })
        }
        sx={{ width: { xs: 90, lg: 180 } }}
      />

      <Typography sx={{ fontWeight: 600, width: 32 }}>{length(value)}</Typography>
    </Box>
  );
}

/** The trim section's other face: the six transitions of one cut, at the same height. */
export function CutStrip({ clip, next, number }: StripProps) {
  const { path, key, edges } = useEdges(clip, next);
  const { status, start, cancel } = useCapture(path, key, clip, next);
  const ready = usePlayback((s) => s.ready);
  const looping = usePlayback((s) => s.loop);
  const capturing = status.name === 'capturing';

  useEffect(() => previewEngine.pause(), []);

  return (
    <Box
      data-testid="cut-strip"
      sx={{ position: 'relative', height: '100%', display: 'flex', flexDirection: 'column' }}
    >
      <Box
        sx={{
          flex: 'none',
          height: 32,
          display: 'flex',
          alignItems: 'center',
          gap: { xs: 1, lg: 1.5 },
          px: 1,
          whiteSpace: 'nowrap',
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.75 }}>
          <Typography variant="h2" component="h2">
            Cut from
          </Typography>

          <Disc n={number} />

          <Typography variant="h2" component="span">
            to
          </Typography>

          <Disc n={number + 1} />
        </Box>

        {clip.transition !== 'none' && <Duration clip={clip} />}

        {status.name === 'error' && (
          <Typography
            role="alert"
            noWrap
            title={status.message}
            sx={{ color: 'error.main', minWidth: 0 }}
          >
            {status.message}
          </Typography>
        )}

        <Box sx={{ ml: 'auto', display: 'flex', alignItems: 'center', gap: 1 }}>
          {capturing && (
            <>
              <Box role="status">Capturing {status.progress.step} of 2</Box>

              <LinearProgress
                variant="determinate"
                value={status.progress.fraction * 100}
                aria-label="Capture progress"
                sx={{ ...progressBar, width: { xs: 70, lg: 140 }, height: 8 }}
              />

              <Button variant="outlined" onClick={cancel}>
                Cancel
              </Button>
            </>
          )}

          {!capturing && looping && edges && (
            <>
              <Tooltip title="Recapture">
                <IconButton aria-label="Recapture" onClick={start}>
                  <Refresh fontSize="small" />
                </IconButton>
              </Tooltip>

              <Button variant="outlined" startIcon={<Stop />} onClick={() => setLoop(false)}>
                Stop preview
              </Button>
            </>
          )}

          {!capturing && !(looping && edges) && (
            <Button
              variant="outlined"
              startIcon={<PlayArrow />}
              disabled={!edges && !ready}
              onClick={() => (edges ? setLoop(true) : start())}
            >
              Preview with my clips
            </Button>
          )}

          <Tooltip title="Back to trimming">
            <IconButton aria-label="Back to trimming" onClick={() => selectClip(clip.id)}>
              <Close fontSize="small" />
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      <Gallery clip={clip} next={next} number={number} />
    </Box>
  );
}
