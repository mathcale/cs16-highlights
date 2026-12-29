import type { EdgeFrames, Frame } from '../../../preview/capture';
import { FRAME_H, FRAME_W } from '../../../preview/transitions';

export const THUMB_W = 160;
export const THUMB_H = 90;

export type Pair = { a: Uint8ClampedArray; b: Uint8ClampedArray };

export function nearest(frames: Frame[], at: number): Frame {
  let best = frames[0];

  for (const frame of frames) {
    if (Math.abs(frame.at - at) < Math.abs(best.at - at)) {
      best = frame;
    }
  }

  return best;
}

function canvas(w: number, h: number) {
  const el = document.createElement('canvas');
  el.width = w;
  el.height = h;

  return [el, el.getContext('2d', { willReadFrequently: true })!] as const;
}

/** A drawn stand-in for a clip that has not been captured. */
function drawn(letter: string, fill: string): Uint8ClampedArray {
  const [, ctx] = canvas(THUMB_W, THUMB_H);

  ctx.fillStyle = fill;
  ctx.fillRect(0, 0, THUMB_W, THUMB_H);
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.35)';
  ctx.lineWidth = THUMB_W / 80;
  ctx.strokeRect(THUMB_W * 0.08, THUMB_H * 0.12, THUMB_W * 0.84, THUMB_H * 0.76);
  ctx.fillStyle = 'rgba(255, 255, 255, 0.85)';
  ctx.font = `600 ${Math.round(THUMB_H * 0.55)}px 'Open Sans Variable', sans-serif`;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(letter, THUMB_W / 2, THUMB_H * 0.53);

  return ctx.getImageData(0, 0, THUMB_W, THUMB_H).data;
}

let placeholder: Pair | null = null;

function shrink(data: Uint8ClampedArray): Uint8ClampedArray {
  const [full, fullCtx] = canvas(FRAME_W, FRAME_H);
  fullCtx.putImageData(
    new ImageData(data as Uint8ClampedArray<ArrayBuffer>, FRAME_W, FRAME_H),
    0,
    0,
  );

  const [, small] = canvas(THUMB_W, THUMB_H);
  small.drawImage(full, 0, 0, THUMB_W, THUMB_H);

  return small.getImageData(0, 0, THUMB_W, THUMB_H).data;
}

/** The two still frames at the cut, at thumbnail size. */
export function thumbFrames(edges: EdgeFrames | null): Pair {
  if (!edges) {
    placeholder ??= { a: drawn('A', '#6f7f3c'), b: drawn('B', '#9c4523') };

    return placeholder;
  }

  return { a: shrink(nearest(edges.a, 0).data), b: shrink(nearest(edges.b, 0).data) };
}
