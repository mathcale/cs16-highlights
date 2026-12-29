import type { Components, Theme } from '@mui/material/styles';

import { ink, olive, picked } from '../tokens';

export const surfaces: Components<Theme> = {
  MuiPaper: {
    styleOverrides: { root: { backgroundImage: 'none' } },
  },
  MuiMenu: {
    styleOverrides: { paper: { border: '1px solid rgba(230,234,217,0.24)' } },
  },
  MuiMenuItem: {
    defaultProps: { dense: true },
    styleOverrides: {
      root: {
        minHeight: 28,
        '&.Mui-selected, &.Mui-selected:hover, &.Mui-selected.Mui-focusVisible': {
          background: olive.lit,
          boxShadow: picked,
        },
      },
    },
  },
  MuiTooltip: {
    styleOverrides: {
      tooltip: { background: olive.ink, color: ink.primary, fontSize: '0.75rem' },
    },
  },
  MuiTabs: {
    styleOverrides: { root: { minHeight: 32 }, indicator: { height: 2 } },
  },
  MuiTab: {
    styleOverrides: {
      root: {
        textTransform: 'none',
        minHeight: 32,
        padding: '4px 14px',
        fontSize: '0.8125rem',
        color: ink.secondary,
      },
    },
  },
};
