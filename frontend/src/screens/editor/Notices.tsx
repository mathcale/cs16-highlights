import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import ErrorOutline from '@mui/icons-material/ErrorOutlined';
import WarningAmber from '@mui/icons-material/WarningAmber';

import { dismissNotice, useStore } from '../../store';

function Notice({
  error = false,
  children,
  action,
}: {
  error?: boolean;
  children: string;
  action?: React.ReactNode;
}) {
  const Icon = error ? ErrorOutline : WarningAmber;

  return (
    <Box
      role={error ? 'alert' : 'status'}
      sx={{
        flex: 'none',
        display: 'flex',
        alignItems: 'center',
        gap: 1,
        minHeight: 30,
        py: '1px',
        px: 1.5,
        borderBottom: 1,
        borderColor: 'divider',
        bgcolor: 'well.main',
        color: error ? 'error.main' : 'warning.main',
      }}
    >
      <Icon sx={{ fontSize: 16 }} />

      <Box component="span" sx={{ flex: 1, minWidth: 0, fontWeight: 600, userSelect: 'text' }}>
        {children}
      </Box>

      {action}
    </Box>
  );
}

export function Notices({
  warnings,
  matchWarnings,
}: {
  warnings: string[] | null;
  matchWarnings: string[] | null;
}) {
  const notice = useStore((s) => s.render.notice);
  const all = [...(warnings ?? []), ...(matchWarnings ?? [])];

  return (
    <>
      {all.length > 0 && <Notice>{all.join(' / ')}</Notice>}

      {notice && (
        <Notice
          error
          action={
            <Button
              variant="outlined"
              onClick={dismissNotice}
              sx={{ color: 'text.primary', minHeight: 24 }}
            >
              Dismiss
            </Button>
          }
        >
          {notice}
        </Notice>
      )}
    </>
  );
}
