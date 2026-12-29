import ContentCut from '@mui/icons-material/ContentCut';
import Gradient from '@mui/icons-material/Gradient';
import Grain from '@mui/icons-material/Grain';
import KeyboardDoubleArrowLeft from '@mui/icons-material/KeyboardDoubleArrowLeft';
import VerticalSplit from '@mui/icons-material/VerticalSplit';
import ZoomIn from '@mui/icons-material/ZoomIn';

import { TRANSITIONS } from '../../store';

const ICONS: Record<string, typeof ContentCut> = {
  none: ContentCut,
  fade: Gradient,
  wipeleft: VerticalSplit,
  slideleft: KeyboardDoubleArrowLeft,
  zoomin: ZoomIn,
  dissolve: Grain,
};

export function transitionMark(id: string): { label: string; Icon: typeof ContentCut } {
  const label = id === 'none' ? 'Cut' : (TRANSITIONS.find((t) => t.id === id)?.label ?? id);

  return { label, Icon: ICONS[id] ?? ContentCut };
}
