import Cut from '@mui/icons-material/ContentCut';
import Dissolve from '@mui/icons-material/Grain';
import Fade from '@mui/icons-material/Gradient';
import Slide from '@mui/icons-material/KeyboardDoubleArrowLeft';
import Wipe from '@mui/icons-material/VerticalSplit';
import Zoom from '@mui/icons-material/ZoomIn';

import { TRANSITIONS } from '../../store';

const ICONS: Record<string, typeof Cut> = {
  none: Cut,
  fade: Fade,
  wipeleft: Wipe,
  slideleft: Slide,
  zoomin: Zoom,
  dissolve: Dissolve,
};

export const transitionIcon = (id: string) => ICONS[id] ?? Cut;

/** What a cut block is called: a transition by its name, none as a plain cut. */
export function cutName(id: string): string {
  return id === 'none' ? 'Cut' : (TRANSITIONS.find((t) => t.id === id)?.label ?? id);
}
