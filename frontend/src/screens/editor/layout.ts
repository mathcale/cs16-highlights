/** The editor's rows and columns, shared with its loading skeleton. */
export const frame = {
  flex: 1,
  height: '100%',
  minHeight: 0,
  minWidth: 0,
  display: 'flex',
  flexDirection: 'column',
  typography: 'body1',
  bgcolor: 'background.default',
  color: 'text.primary',
} as const;

/** Height of the section under the picture, the same while trimming and choosing a transition. */
export const TRIM_HEIGHT = 104;

/** A window too tall for the viewer to fill: the list moves under it. */
export const TALL = '@media (max-aspect-ratio: 11/10)';

export const split = {
  flex: 1,
  minHeight: 0,
  display: 'grid',
  gridTemplateColumns: {
    xs: '340px minmax(0,1fr)',
    lg: '410px minmax(0,1fr)',
    xl: '480px minmax(0,1fr)',
  },
  gridTemplateRows: 'minmax(0,1fr)',
  gridTemplateAreas: '"list view"',
  [TALL]: {
    gridTemplateColumns: 'minmax(0,1fr)',
    gridTemplateRows: `minmax(0, calc(56.25vw + ${TRIM_HEIGHT}px)) minmax(200px,1fr)`,
    gridTemplateAreas: '"view" "list"',
  },
} as const;

/** The list's cell in that grid, and the edge it shares with the viewer. */
export const listCell = {
  gridArea: 'list',
  borderColor: 'divider',
  borderRight: 1,
  [TALL]: { borderRight: 0, borderTop: '1px solid', borderTopColor: 'divider' },
} as const;
