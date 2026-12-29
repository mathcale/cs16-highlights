import type { HighlightDTO } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { highlightClipId, type Clip } from '../../../store';

export const DISC = 10;

/** A control on the course: a highlight, or a clip that belongs to no highlight listed. */
export type Node = {
  id: string;
  highlight: HighlightDTO | null;
  clip: Clip | null;
  /** The clip's number in the video, 0 when the highlight is not in it. */
  n: number;
  start: number;
  end: number;
  kills: number;
};

export type Placed = Node & { r: number; mid: number; cx: number; cy: number };

export function courseNodes(highlights: HighlightDTO[], clips: Clip[]): Node[] {
  const listed = new Set<string>();

  const nodes: Node[] = highlights.map((h) => {
    const index = clips.findIndex((c) => c.id === highlightClipId(h));
    const clip = index >= 0 ? clips[index] : null;

    if (clip) {
      listed.add(clip.id);
    }

    const { id, start, end, kills } = h;

    return { id, highlight: h, clip, n: index + 1, start, end, kills };
  });

  clips.forEach((clip, i) => {
    if (!listed.has(clip.id)) {
      const { id, start, end } = clip;
      nodes.push({ id, highlight: null, clip, n: i + 1, start, end, kills: 0 });
    }
  });

  return nodes.sort((a, b) => a.start - b.start);
}

// Controls closer than their rings step down a lane; a crowded third one is pushed sideways.
export function placeNodes(nodes: Node[], width: number, duration: number): Placed[] {
  const lanes = [-99, -99];

  return nodes.map((node) => {
    const r = node.n > 0 ? DISC : 5 + Math.min(node.kills, 4);
    const mid = (((node.start + node.end) / 2) * width) / duration;
    let cx = Math.max(r + 3, Math.min(width - r - 3, mid));
    let lane = lanes.findIndex((right) => cx - r - 2 >= right);

    if (lane < 0) {
      lane = lanes[0] <= lanes[1] ? 0 : 1;
      cx = lanes[lane] + r + 2;
    }

    lanes[lane] = cx + r;

    return { ...node, r, mid, cx, cy: 14 + lane * 21 };
  });
}
