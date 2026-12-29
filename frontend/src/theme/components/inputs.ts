import type { Components, Theme } from '@mui/material/styles';

import { olive, sunken } from '../tokens';

export const inputs: Components<Theme> = {
  MuiOutlinedInput: {
    defaultProps: { size: 'small' },
    styleOverrides: {
      root: {
        background: olive.well,
        boxShadow: sunken,
        fontSize: '0.8125rem',
        minHeight: 28,
        '& .MuiOutlinedInput-notchedOutline': { borderColor: 'transparent' },
      },
      input: { paddingBlock: 4, height: 20 },
    },
  },
  MuiSelect: {
    styleOverrides: { select: { paddingBlock: 4 } },
  },
};
