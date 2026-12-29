import Box from '@mui/material/Box';

import { weaponName } from '../format';
import { Diamond } from './marks';

type WeaponChipProps = {
  weapon: string;
  headshot: boolean;
  tight?: boolean;
};

/** A kill notice: the weapon, with a diamond and HS when it was a headshot. */
export function WeaponChip({ weapon, headshot, tight = false }: WeaponChipProps) {
  const name = weaponName(weapon);

  return (
    <Box
      component="span"
      title={headshot ? `${name}, headshot` : name}
      sx={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: '5px',
        flex: '0 1 auto',
        minWidth: 0,
        overflow: 'hidden',
        height: tight ? 18 : 20,
        px: tight ? '5px' : '6px',
        bgcolor: 'well.main',
        borderRadius: '2px',
        fontSize: '0.75rem',
        fontWeight: 600,
        whiteSpace: 'nowrap',
      }}
    >
      {tight && name === 'HE grenade' ? 'HE' : name}

      {headshot && (
        <>
          <Diamond />

          {!tight && (
            <Box component="span" sx={{ color: 'kill.hs' }}>
              HS
            </Box>
          )}
        </>
      )}
    </Box>
  );
}
