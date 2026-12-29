import type { Components, Theme } from '@mui/material/styles';

import { focusRing, olive, picked, sunken } from '../tokens';

export const dataGrid: Components<Theme> = {
  MuiDataGrid: {
    defaultProps: { rowHeight: 28, columnHeaderHeight: 30, disableColumnMenu: true },
    styleOverrides: {
      root: {
        border: 0,
        boxShadow: sunken,
        fontSize: '0.8125rem',
        '--DataGrid-rowBorderColor': 'rgba(230,234,217,0.08)',
        '& .MuiDataGrid-row': { cursor: 'default' },
        '& .MuiDataGrid-row.Mui-selected, & .MuiDataGrid-row.Mui-selected:hover': {
          background: olive.lit,
          boxShadow: picked,
        },
        '& .MuiDataGrid-cell:focus, & .MuiDataGrid-cell:focus-within': { outline: 'none' },
        '& .MuiDataGrid-cell:focus-visible': {
          outline: `2px solid ${focusRing}`,
          outlineOffset: -2,
        },
        '& .MuiDataGrid-columnHeaderTitle': { fontWeight: 600 },
      },
    },
  },
};
