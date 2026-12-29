import type { Components, Theme } from '@mui/material/styles';

import { focusRing, ink, olive } from '../tokens';

export const baseline: Components<Theme> = {
  MuiCssBaseline: {
    styleOverrides: {
      'html, body, #root': { height: '100%' },
      body: { fontVariantNumeric: 'tabular-nums', fontSize: '0.8125rem' },
      '::selection': { background: ink.primary, color: olive.ink },
      '*': { scrollbarWidth: 'thin', scrollbarColor: `${olive.scrollThumb} ${olive.well}` },
      ':focus-visible': { outline: `2px solid ${focusRing}`, outlineOffset: 1 },
    },
  },
};
