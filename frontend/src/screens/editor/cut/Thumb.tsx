import { memo, useEffect, useRef } from 'react';

import Box from '@mui/material/Box';

import { blendFrame, cycleProgress, posterProgress } from '../../../preview/transitions';

import { THUMB_H, THUMB_W, type Pair } from './frames';

export const reducedMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

export const Thumb = memo(function Thumb({
  kind,
  frames,
  animate,
}: {
  kind: string;
  frames: Pair;
  animate: boolean;
}) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const ctx = ref.current?.getContext('2d');
    if (!ctx) {
      return;
    }

    const image = ctx.createImageData(THUMB_W, THUMB_H);
    const size = { w: THUMB_W, h: THUMB_H };
    const draw = (progress: number) => {
      blendFrame(kind, frames.a, frames.b, image.data, size, progress);
      ctx.putImageData(image, 0, 0);
    };

    if (!animate || reducedMotion()) {
      draw(posterProgress(kind));

      return;
    }

    const start = performance.now();
    let raf = requestAnimationFrame(function tick(now) {
      draw(cycleProgress(kind, Math.max(0, now - start)));
      raf = requestAnimationFrame(tick);
    });

    return () => cancelAnimationFrame(raf);
  }, [kind, frames, animate]);

  return (
    <Box
      component="canvas"
      ref={ref}
      aria-hidden
      width={THUMB_W}
      height={THUMB_H}
      sx={{ display: 'block', width: '100%', height: '100%', objectFit: 'contain' }}
    />
  );
});
