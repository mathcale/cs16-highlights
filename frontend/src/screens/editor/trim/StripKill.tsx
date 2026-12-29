import Box from '@mui/material/Box';

import type { KillDTO } from '../../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { percent } from '../../../ui/scale';

import { clockFine, weaponName } from '../../../format';

export function StripKill({
  kill,
  from,
  to,
  offset = 0,
}: {
  kill: KillDTO;
  from: number;
  to: number;
  offset?: number;
}) {
  const size = kill.headshot ? 9 : 8;
  const weapon = weaponName(kill.weapon) + (kill.headshot ? ', headshot' : '');

  return (
    <Box
      component="span"
      title={`${weapon}, ${kill.victim || 'unknown'}, ${clockFine(kill.time)}`}
      style={{ left: `calc(${percent(kill.time, from, to)} + ${offset}px)` }}
      sx={{
        position: 'absolute',
        top: 17,
        zIndex: 1,
        width: size,
        height: size,
        borderRadius: kill.headshot ? 0 : '50%',
        bgcolor: kill.headshot ? 'kill.hs' : 'text.primary',
        transform: kill.headshot ? 'translate(-50%,-50%) rotate(45deg)' : 'translate(-50%,-50%)',
      }}
    />
  );
}

export const stripSx = {
  position: 'relative',
  height: 48,
  bgcolor: 'well.main',
  cursor: 'pointer',
  touchAction: 'none',
} as const;
