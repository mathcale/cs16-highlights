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
} as const;

/** Height of the section under the picture, the same while trimming and choosing a transition. */
export const TRIM_HEIGHT = 104;
