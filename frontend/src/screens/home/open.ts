import type { DemoSummary } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { fileName, isDuplicateClick, openDemo } from '../../store';

export function open(path: string, at: number) {
  if (!isDuplicateClick(`open-${path}`, at)) {
    void openDemo(path);
  }
}

export function mapName(demo: DemoSummary | undefined, path: string): string {
  return demo?.map || fileName(path);
}

export function clipsText(n: number): string {
  return `${n} ${n === 1 ? 'clip' : 'clips'}`;
}
