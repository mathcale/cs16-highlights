import type { Components, Theme } from '@mui/material/styles';

import { focusRing, ink, olive, raised, sunken } from '../tokens';

export const buttons: Components<Theme> = {
  MuiButtonBase: {
    defaultProps: { disableRipple: true },
    styleOverrides: {
      root: {
        fontFamily: 'inherit',
        '&.Mui-focusVisible': { outline: `2px solid ${focusRing}`, outlineOffset: 1 },
      },
    },
  },
  MuiButton: {
    defaultProps: { size: 'small', disableElevation: true, color: 'inherit' },
    styleOverrides: {
      root: {
        minHeight: 28,
        paddingBlock: 2,
        whiteSpace: 'nowrap',
        variants: [
          {
            props: { variant: 'outlined' },
            style: {
              border: 0,
              paddingInline: 10,
              background: olive.raised,
              boxShadow: raised,
              '&:hover': { border: 0, background: olive.lit },
              '&:active': { boxShadow: sunken },
              '&.Mui-disabled': { border: 0 },
            },
          },
          {
            props: { variant: 'contained' },
            style: {
              boxShadow: raised,
              '&:hover': { boxShadow: raised },
              '&:active': { boxShadow: sunken },
            },
          },
        ],
      },
    },
  },
  MuiIconButton: {
    defaultProps: { size: 'small' },
    styleOverrides: {
      root: {
        borderRadius: 2,
        '&:hover': { boxShadow: raised },
        '&:active': { boxShadow: sunken },
      },
    },
  },
  MuiToggleButtonGroup: {
    defaultProps: { size: 'small' },
  },
  MuiToggleButton: {
    styleOverrides: {
      root: {
        textTransform: 'none',
        fontWeight: 400,
        fontSize: '0.75rem',
        lineHeight: 1.4,
        padding: '3px 10px',
        color: ink.primary,
        border: '0 !important',
        borderRadius: '2px !important',
        background: olive.raised,
        boxShadow: raised,
        '&.Mui-selected, &.Mui-selected:hover': {
          background: olive.lit,
          color: ink.primary,
          fontWeight: 600,
          boxShadow: sunken,
        },
      },
    },
  },
};
