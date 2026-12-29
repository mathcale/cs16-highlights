import type {} from '@mui/material/themeCssVarsAugmentation';
import type {} from '@mui/x-data-grid/themeAugmentation';

declare module '@mui/material/styles' {
  interface Palette {
    well: { main: string; row: string };
    team: { ct: string; t: string };
    kill: { hs: string };
    video: { main: string; ink: string; tint: string };
  }

  interface PaletteOptions {
    well?: Palette['well'];
    team?: Palette['team'];
    kill?: Palette['kill'];
    video?: Palette['video'];
  }
}
