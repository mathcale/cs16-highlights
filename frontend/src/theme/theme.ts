import { createTheme } from '@mui/material/styles';

import './augmentation';
import { baseline } from './components/baseline';
import { buttons } from './components/buttons';
import { dataGrid } from './components/dataGrid';
import { inputs } from './components/inputs';
import { surfaces } from './components/surfaces';
import { fontFamily, gold, ink, olive } from './tokens';

import './fonts.css';

export const theme = createTheme({
  cssVariables: { cssVarPrefix: 'cs' },
  palette: {
    mode: 'dark',
    primary: {
      main: ink.primary,
      light: ink.primaryLight,
      dark: ink.primaryDark,
      contrastText: olive.ink,
    },
    error: { main: '#ffc2aa' },
    warning: { main: '#ffc978' },
    background: { default: olive.ground, paper: olive.raised },
    text: { primary: ink.primary, secondary: ink.secondary, disabled: ink.disabled },
    divider: 'rgba(230,234,217,0.16)',
    action: { hover: 'rgba(230,234,217,0.07)', selected: 'rgba(230,234,217,0.14)' },
    well: { main: olive.well, row: olive.lit },
    team: { ct: '#a9cbe6', t: '#f2885c' },
    kill: { hs: '#fff6cc' },
    video: { main: gold, ink: olive.ink, tint: 'rgba(196,181,80,0.2)' },
    DataGrid: { bg: olive.well, headerBg: olive.raised, pinnedBg: olive.raised },
  },
  shape: { borderRadius: 2 },
  typography: {
    fontFamily,
    fontSize: 13,
    body1: { fontSize: '0.8125rem', lineHeight: 1.45 },
    body2: { fontSize: '0.8125rem', lineHeight: 1.45 },
    caption: { fontSize: '0.75rem', lineHeight: 1.4 },
    h1: { fontSize: '0.9375rem', fontWeight: 600, lineHeight: 1.4 },
    h2: { fontSize: '0.8125rem', fontWeight: 600, lineHeight: 1.45 },
    button: { textTransform: 'none', fontWeight: 600, fontSize: '0.8125rem' },
    fontWeightMedium: 600,
    fontWeightBold: 600,
  },
  components: {
    ...baseline,
    ...buttons,
    ...inputs,
    ...surfaces,
    ...dataGrid,
  },
});
