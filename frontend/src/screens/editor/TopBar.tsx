import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Typography from '@mui/material/Typography';
import ArrowBack from '@mui/icons-material/ArrowBack';
import Check from '@mui/icons-material/Check';
import FileUpload from '@mui/icons-material/FileUpload';
import WarningAmber from '@mui/icons-material/WarningAmber';

import type { MatchResult } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { goldButton } from '../../ui/goldButton';

import { clock } from '../../format';
import {
  fileName,
  goHome,
  openExport,
  setMatch,
  setPlayer,
  totalSeconds,
  useStore,
} from '../../store';

/** The bar every state of the editor starts with: the way back and what is open. */
export function Bar({ children }: { children?: React.ReactNode }) {
  return (
    <Box
      component="header"
      sx={{
        flex: 'none',
        height: 44,
        display: 'flex',
        alignItems: 'center',
        gap: { xs: 1, lg: 2 },
        px: 1,
        bgcolor: 'background.paper',
        borderBottom: 1,
        borderColor: 'divider',
        minWidth: 0,
        whiteSpace: 'nowrap',
      }}
    >
      <Button startIcon={<ArrowBack />} onClick={() => void goHome()} sx={{ flex: 'none' }}>
        Projects
      </Button>

      {children}
    </Box>
  );
}

export function DemoName() {
  const path = useStore((s) => s.selectedPath);
  const server = useStore((s) => s.demos.find((d) => d.path === s.selectedPath)?.server ?? '');
  const name = path ? fileName(path) : '';

  return (
    <Typography noWrap title={path ?? ''} sx={{ color: 'text.secondary', minWidth: 0 }}>
      {server ? `${name}, ${server}` : name}
    </Typography>
  );
}

function SaveState() {
  const status = useStore((s) => s.saveStatus);

  if (status === 'error') {
    return (
      <Box
        role="alert"
        title="The last change to the clip list was not written to disk"
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 0.5,
          color: 'warning.main',
          fontWeight: 600,
        }}
      >
        <WarningAmber sx={{ fontSize: 16 }} />
        Could not save
      </Box>
    );
  }

  return (
    <Box
      role="status"
      sx={{ display: 'flex', alignItems: 'center', gap: 0.5, color: 'text.secondary' }}
    >
      {status === 'saved' && <Check sx={{ fontSize: 16 }} />}
      {status === 'saved' && 'Saved'}
      {status === 'saving' && 'Saving'}
    </Box>
  );
}

function Export() {
  const empty = useStore((s) => s.clips.length === 0);

  return (
    <Box
      component="span"
      title={empty ? 'Add at least one clip to export' : undefined}
      sx={{ flex: 'none' }}
    >
      <Button
        variant="contained"
        color="primary"
        startIcon={<FileUpload />}
        disabled={empty}
        onClick={openExport}
        sx={goldButton}
      >
        Export
      </Button>
    </Box>
  );
}

function VideoLength() {
  const total = useStore((s) => totalSeconds(s.clips));

  return (
    <Typography sx={{ flex: 'none' }}>
      Video{' '}
      <Box component="strong" sx={{ fontWeight: 600 }}>
        {clock(total)}
      </Box>
    </Typography>
  );
}

export function TopBar({ matches, match }: { matches: MatchResult[]; match: MatchResult }) {
  const matchIndex = useStore((s) => s.matchIndex);
  const player = useStore((s) => s.player);
  const players = match.players ?? [];
  const chosen = players.some((p) => String(p.slot) === player)
    ? player
    : String(match.player.slot);

  return (
    <Bar>
      <Typography variant="h1">{match.map}</Typography>
      <DemoName />

      {!match.roundBased && (
        <Typography variant="caption" sx={{ color: 'text.secondary' }}>
          Not round based
        </Typography>
      )}

      <Box sx={{ flex: 1 }} />

      {matches.length > 1 && (
        <Select
          value={Math.min(matchIndex, matches.length - 1)}
          inputProps={{ 'aria-label': 'Match' }}
          onChange={(e) => void setMatch(Number(e.target.value))}
          sx={{ maxWidth: 180 }}
        >
          {matches.map((m, i) => (
            <MenuItem key={m.index} value={i}>
              {i + 1}. {m.map}
            </MenuItem>
          ))}
        </Select>
      )}

      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, minWidth: 0 }}>
        <Typography aria-hidden sx={{ color: 'text.secondary' }}>
          Player
        </Typography>

        <Select
          value={chosen}
          inputProps={{ 'aria-label': 'Player' }}
          onChange={(e) => void setPlayer(e.target.value)}
          sx={{ maxWidth: 220, minWidth: 0 }}
        >
          {players.map((p) => (
            <MenuItem key={p.slot} value={String(p.slot)}>
              {p.name}
            </MenuItem>
          ))}
        </Select>
      </Box>

      <SaveState />
      <VideoLength />
      <Export />
    </Bar>
  );
}
