import type { ReactNode } from 'react';

import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';

type EmptyProps = {
  title: string;
  children?: ReactNode;
  actions?: ReactNode;
};

export function Empty({ title, children, actions }: EmptyProps) {
  return (
    <Box
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 0.75,
        p: 2,
        textAlign: 'center',
      }}
    >
      <Typography variant="h1" component="p" sx={{ m: 0, overflowWrap: 'anywhere' }}>
        {title}
      </Typography>

      {children && (
        <Typography
          component="div"
          sx={{ maxWidth: 440, color: 'text.secondary', overflowWrap: 'anywhere' }}
        >
          {children}
        </Typography>
      )}

      {actions && <Box sx={{ display: 'flex', gap: 1, mt: 1 }}>{actions}</Box>}
    </Box>
  );
}
