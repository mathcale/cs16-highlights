import { useState } from 'react';

import Box from '@mui/material/Box';
import OutlinedInput from '@mui/material/OutlinedInput';
import Typography from '@mui/material/Typography';

import { clockFine } from '../../../format';

const NUDGE = 0.1;

/** Seconds from "h:mm:ss.t", "m:ss.t" or plain seconds. */
function parseTime(text: string): number | null {
  const parts = text.trim().split(':');
  if (parts.length > 3 || parts.some((p) => !/^\d+(\.\d*)?$/.test(p))) {
    return null;
  }

  return parts.reduce((total, p) => total * 60 + Number(p), 0);
}

export function TimeField({
  label,
  value,
  onCommit,
}: {
  label: string;
  value: number;
  onCommit: (seconds: number) => void;
}) {
  const [draft, setDraft] = useState<string | null>(null);

  const commit = () => {
    const parsed = draft === null ? null : parseTime(draft);
    if (parsed !== null) {
      onCommit(parsed);
    }

    setDraft(null);
  };

  return (
    <Box component="label" sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
      <Typography variant="caption" sx={{ color: 'text.secondary' }}>
        {label}
      </Typography>

      <OutlinedInput
        value={draft ?? clockFine(value)}
        inputProps={{ 'aria-label': `${label} time`, spellCheck: false }}
        onFocus={(e) => {
          setDraft(clockFine(value));
          (e.target as HTMLInputElement).select();
        }}
        onChange={(e) => setDraft(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => {
          const nudge = e.key === 'ArrowUp' ? NUDGE : e.key === 'ArrowDown' ? -NUDGE : 0;

          if (nudge !== 0) {
            e.preventDefault();
            setDraft(null);
            onCommit(value + nudge);
          } else if (e.key === 'Enter') {
            (e.target as HTMLInputElement).blur();
          } else if (e.key === 'Escape') {
            e.stopPropagation();
            setDraft(null);
            // The blur handler still holds the draft, so it is dropped a frame later.
            const input = e.target as HTMLInputElement;
            requestAnimationFrame(() => input.blur());
          }
        }}
        sx={{ width: 70, '& input': { px: 0.75, height: 18 } }}
      />
    </Box>
  );
}
