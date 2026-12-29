import Box from '@mui/material/Box';
import { useTheme } from '@mui/material/styles';

import { SvgDisc, SvgHeadshot, SvgKill, SvgRing } from '../../../ui/svgMarks';

function Key({
  label,
  width = 12,
  children,
}: {
  label: string;
  width?: number;
  children: React.ReactNode;
}) {
  return (
    <Box component="span" sx={{ display: 'inline-flex', alignItems: 'center', gap: 0.75 }}>
      <svg width={width} height={14} aria-hidden>
        {children}
      </svg>

      {label}
    </Box>
  );
}

export function Legend() {
  const { palette } = useTheme().vars;

  return (
    <Box sx={{ ml: 'auto', display: 'flex', gap: 2 }}>
      <Key label="CT won">
        <rect y={2} width={12} height={10} style={{ fill: palette.team.ct }} />
      </Key>

      <Key label="T won">
        <rect y={2} width={12} height={10} style={{ fill: palette.team.t }} />
      </Key>

      <Key label="Kill" width={5}>
        <SvgKill x={2.5} y={7} />
      </Key>

      <Key label="Headshot" width={10}>
        <SvgHeadshot x={5} y={7} />
      </Key>

      <Key label="Highlight" width={14}>
        <SvgRing x={7} y={7} r={6} />
      </Key>

      <Key label="In video" width={14}>
        <SvgDisc x={7} y={7} r={6.5} />
      </Key>
    </Box>
  );
}
