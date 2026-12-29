import { memo, useState } from 'react';

import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import useMediaQuery from '@mui/material/useMediaQuery';
import { DataGrid, type GridColDef } from '@mui/x-data-grid';

import type { DemoSummary } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { Empty } from './Empty';

import { clock, date, size } from '../../format';
import { clipsText, open } from './open';

export type DemoRow = DemoSummary & { id: string; clips?: number };

const PAGE_SIZE = 100;

const tag = {
  flex: 'none',
  fontSize: '0.75rem',
  fontWeight: 600,
  color: 'text.secondary',
} as const;

const numeric = { type: 'number', align: 'right', headerAlign: 'right' } as const;

const columns: GridColDef<DemoRow>[] = [
  { field: 'map', headerName: 'Map', width: 116, valueFormatter: (v: string) => v || 'unknown' },
  {
    field: 'name',
    headerName: 'Demo',
    flex: 1,
    minWidth: 160,
    renderCell: ({ row }) => (
      <Box component="span" sx={{ display: 'flex', alignItems: 'center', gap: 1, height: '100%' }}>
        <Box
          component="span"
          title={row.name}
          sx={{ overflow: 'hidden', textOverflow: 'ellipsis', mr: 'auto' }}
        >
          {row.name}
        </Box>

        {row.truncated && (
          <Box component="span" sx={tag}>
            Truncated
          </Box>
        )}

        {row.error && (
          <Box component="span" title={row.error} sx={{ ...tag, color: 'error.main' }}>
            Unreadable
          </Box>
        )}

        {row.clips !== undefined && (
          <Box component="span" title="This demo has a project" sx={tag}>
            {clipsText(row.clips)}
          </Box>
        )}
      </Box>
    ),
  },
  {
    field: 'durationSeconds',
    headerName: 'Length',
    width: 76,
    ...numeric,
    valueFormatter: (v: number) => (v > 0 ? clock(v) : '-'),
  },
  {
    field: 'size',
    headerName: 'Size',
    width: 92,
    ...numeric,
    valueFormatter: (v: number) => size(v),
  },
  { field: 'modTime', headerName: 'Date', width: 140, valueFormatter: (v: number) => date(v) },
];

type DemoGridProps = {
  rows: DemoRow[];
  selected: string | null;
  query: string;
  onSelect: (path: string) => void;
  onClear: () => void;
};

export default memo(function DemoGrid({ rows, selected, query, onSelect, onClear }: DemoGridProps) {
  const narrow = useMediaQuery('(max-width: 1279px)', { noSsr: true });
  const [page, setPage] = useState(0);
  const [filtered, setFiltered] = useState(query);

  if (filtered !== query) {
    setFiltered(query);
    setPage(0);
  }

  return (
    <Box
      sx={{ position: 'relative', flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}
    >
      <DataGrid
        rows={rows}
        columns={columns}
        aria-label="Demos"
        hideFooterSelectedRowCount
        pageSizeOptions={[PAGE_SIZE]}
        paginationModel={{ page, pageSize: PAGE_SIZE }}
        onPaginationModelChange={(model) => setPage(model.page)}
        initialState={{ sorting: { sortModel: [{ field: 'modTime', sort: 'desc' }] } }}
        columnVisibilityModel={{ size: !narrow }}
        rowSelectionModel={{ type: 'include', ids: new Set(selected ? [selected] : []) }}
        onRowSelectionModelChange={(model) => {
          const [id] = model.ids;

          if (id !== undefined) {
            onSelect(String(id));
          }
        }}
        onRowClick={(params) => onSelect(params.row.path)}
        onRowDoubleClick={(params, event) => open(params.row.path, event.timeStamp)}
        onCellKeyDown={(params, event) => {
          if (event.key === 'Enter') {
            event.defaultMuiPrevented = true;
            event.preventDefault();
            open(params.row.path, event.timeStamp);
          }
        }}
        slotProps={{
          // The selection follows the keyboard, as in a file list.
          cell: {
            onFocus: (event) => {
              const id = event.currentTarget.closest('[data-id]')?.getAttribute('data-id');

              if (id) {
                onSelect(id);
              }
            },
          },
        }}
        localeText={{ noRowsLabel: '' }}
        sx={{
          '& .MuiDataGrid-footerContainer, & .MuiTablePagination-toolbar': {
            minHeight: 34,
            height: 34,
          },
        }}
      />

      {rows.length === 0 && (
        <Box sx={{ position: 'absolute', inset: '30px 0 34px' }}>
          <Empty
            title={`No demo matches "${query.trim()}"`}
            actions={
              <Button variant="outlined" onClick={onClear}>
                Clear filter
              </Button>
            }
          >
            The filter looks at map, server and demo names.
          </Empty>
        </Box>
      )}
    </Box>
  );
});
