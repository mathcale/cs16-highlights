import { useEffect, useMemo, useRef, useState } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Typography from '@mui/material/Typography';
import PlayArrow from '@mui/icons-material/PlayArrow';
import Stop from '@mui/icons-material/Stop';

import {
  FPS,
  FRAME_H,
  FRAME_W,
  blendFrame,
  planLoop,
  type Step,
} from '../../../preview/transitions';
import type { EdgeFrames } from '../../../preview/capture';

import { transitionMark } from '../../../ui/transitions';
import { setLoop, usePlayback } from '../viewer/playback';
import { nearest } from './frames';
import { reducedMotion } from './Thumb';
import { useEdges } from './useEdges';

import { raised } from '../../../theme';
import type { Clip } from '../../../store';

function posterStep(steps: Step[]): Step | undefined {
  const run = steps.filter((s) => s.part === 'x');

  if (run.length > 0) {
    return run[Math.floor(run.length / 2)];
  }

  return steps.filter((s) => s.part === 'a').pop() ?? steps[0];
}

type LoopProps = { clip: Clip; next: Clip; number: number };

function Loop({ edges, clip, number }: { edges: EdgeFrames; clip: Clip; number: number }) {
  const kind = clip.transition;
  const duration = clip.transitionDuration;
  const [playing, setPlaying] = useState(() => !reducedMotion());
  const ref = useRef<HTMLCanvasElement>(null);
  const loop = useMemo(
    () => planLoop({ kind, duration, spanA: edges.spanA, spanB: edges.spanB }),
    [kind, duration, edges],
  );

  useEffect(() => {
    const ctx = ref.current?.getContext('2d');
    if (!ctx || loop.steps.length === 0) {
      return;
    }

    const image = ctx.createImageData(FRAME_W, FRAME_H);
    const size = { w: FRAME_W, h: FRAME_H };
    const draw = (step: Step) => {
      if (step.part === 'a') {
        image.data.set(nearest(edges.a, step.a).data);
      } else if (step.part === 'b') {
        image.data.set(nearest(edges.b, step.b).data);
      } else {
        const a = nearest(edges.a, step.a).data;
        const b = nearest(edges.b, step.b).data;
        blendFrame(kind, a, b, image.data, size, step.progress);
      }

      ctx.putImageData(image, 0, 0);
    };

    if (!playing) {
      const still = posterStep(loop.steps);

      if (still) {
        draw(still);
      }

      return;
    }

    const start = performance.now();
    let shown = -1;
    let raf = requestAnimationFrame(function tick(now) {
      const index = Math.floor((Math.max(0, now - start) / 1000) * FPS) % loop.steps.length;

      if (index !== shown) {
        shown = index;
        draw(loop.steps[index]);
      }

      raf = requestAnimationFrame(tick);
    });

    return () => cancelAnimationFrame(raf);
  }, [edges, kind, loop, playing]);

  return (
    <Box sx={{ position: 'absolute', inset: 0, zIndex: 3, bgcolor: 'common.black' }}>
      <Box
        component="canvas"
        ref={ref}
        data-testid="cut-preview"
        role="img"
        aria-label={`${transitionMark(kind).label} between clip ${number} and clip ${number + 1}`}
        width={FRAME_W}
        height={FRAME_H}
        sx={{ display: 'block', width: '100%', height: '100%' }}
      />

      <Box
        sx={{
          position: 'absolute',
          left: 8,
          top: 8,
          display: 'flex',
          alignItems: 'center',
          gap: 1,
          pl: 1.25,
          pr: 0.5,
          py: 0.5,
          bgcolor: 'background.paper',
          boxShadow: raised,
        }}
      >
        <Typography variant="h2" component="p">
          Previewing the cut from {number} to {number + 1}
        </Typography>

        {reducedMotion() && (
          <Button
            variant="outlined"
            startIcon={playing ? <Stop /> : <PlayArrow />}
            onClick={() => setPlaying((p) => !p)}
          >
            {playing ? 'Stop' : 'Play'}
          </Button>
        )}

        <Button variant="outlined" onClick={() => setLoop(false)}>
          Back to the game
        </Button>
      </Box>
    </Box>
  );
}

/** The cut looping over the picture at its real transition and duration. */
export function CutLoop({ clip, next, number }: LoopProps) {
  const { edges } = useEdges(clip, next);
  const shown = usePlayback((s) => s.loop);

  if (!shown || !edges) {
    return null;
  }

  return <Loop edges={edges} clip={clip} number={number} />;
}
