import type { Components, Theme } from '@mui/material/styles';

import { focusRing, ink, olive } from '../tokens';

export const baseline: Components<Theme> = {
  MuiCssBaseline: {
    styleOverrides: {
      'html, body, #root': { height: '100%' },
      '#root': {
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
        cursor: 'default',
        userSelect: 'none',
      },
      'input, textarea': { cursor: 'text', userSelect: 'text' },
      'button, select, input, dialog': { font: 'inherit', color: 'inherit' },
      'h1, h2, h3, h4, p, dl, dd, ol, ul': { margin: 0, padding: 0 },
      body: { fontVariantNumeric: 'tabular-nums', fontSize: '0.8125rem' },
      '::selection': { background: ink.primary, color: olive.ink },
      '*': { scrollbarWidth: 'thin', scrollbarColor: `${olive.scrollThumb} ${olive.well}` },
      ':focus-visible': { outline: `2px solid ${focusRing}`, outlineOffset: 1 },
      '@media (prefers-reduced-motion: reduce)': {
        '*': { animation: 'none !important', transition: 'none !important' },
      },
    },
  },
};
