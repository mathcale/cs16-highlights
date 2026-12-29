/** The seconds scale a list of highlights shares: the length of the longest one. */
export function secondsScale(highlights: { start: number; end: number }[]): number {
  return Math.max(1, ...highlights.map((h) => h.end - h.start));
}

/** Where a time falls between `from` and `to`, as a CSS percentage. */
export function percent(time: number, from: number, to: number): string {
  return `${((time - from) / (to - from)) * 100}%`;
}

/** Seconds between the major ticks of a ruler spanning `span` seconds. */
export function tickStep(span: number): number {
  if (span > 26) {
    return 5;
  }

  return span > 14 ? 2 : 1;
}

export function rulerTicks(from: number, to: number): number[] {
  const ticks: number[] = [];

  for (let t = Math.ceil(from); t <= to; t++) {
    ticks.push(t);
  }

  return ticks;
}
