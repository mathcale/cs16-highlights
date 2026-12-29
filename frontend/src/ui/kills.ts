// A clip boundary can fall on a kill and lose it to rounding.
const EDGE = 0.05;

export function killsIn<T extends { time: number }>(kills: T[], start: number, end: number): T[] {
  return kills.filter((k) => k.time >= start - EDGE && k.time <= end + EDGE);
}

/** Pixel offsets that keep kills of the same instant apart. `times` must be sorted. */
export function collisionOffsets(times: number[], within = 0.15, step = 6): number[] {
  const offsets: number[] = [];

  let first = 0;
  while (first < times.length) {
    let after = first + 1;
    while (after < times.length && times[after] - times[after - 1] < within) {
      after++;
    }

    const middle = (after - first - 1) / 2;
    for (let i = first; i < after; i++) {
      offsets.push((i - first - middle) * step);
    }

    first = after;
  }

  return offsets;
}
