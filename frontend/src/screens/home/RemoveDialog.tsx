import { useState } from 'react';

import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Typography from '@mui/material/Typography';

import type { ProjectDTO } from '../../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { clock } from '../../format';
import { fileName, removeProject } from '../../store';
import { clipsText } from './open';

type RemoveDialogProps = {
  project: ProjectDTO;
  name: string;
  open: boolean;
  onClose: () => void;
  onClosed: () => void;
};

export function RemoveDialog({ project, name, open, onClose, onClosed }: RemoveDialogProps) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const remove = async () => {
    setBusy(true);

    try {
      await removeProject(project.demoPath);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Dialog
      open={open}
      onClose={onClose}
      maxWidth="xs"
      fullWidth
      slotProps={{
        paper: { sx: { border: 1, borderColor: 'divider' } },
        transition: { onExited: onClosed },
      }}
    >
      <DialogTitle variant="h1" sx={{ p: '14px 16px 8px', overflowWrap: 'anywhere' }}>
        Remove the project for {name}?
      </DialogTitle>

      <DialogContent sx={{ px: 2, pb: 1, overflowWrap: 'anywhere' }}>
        <Typography>
          Its clip list is deleted ({clipsText(project.clips)}, {clock(project.totalSeconds)} of
          video).
        </Typography>

        <Typography sx={{ mt: 1 }}>
          The demo file {fileName(project.demoPath)} is not touched, and you can start a new project
          from it later.
        </Typography>

        {error && (
          <Typography role="alert" sx={{ mt: 1, color: 'error.main', userSelect: 'text' }}>
            {error}
          </Typography>
        )}
      </DialogContent>

      <DialogActions sx={{ px: 2, pb: 2 }}>
        <Button variant="outlined" autoFocus onClick={onClose}>
          Cancel
        </Button>

        <Button
          variant="outlined"
          disabled={busy}
          sx={{ color: 'error.main' }}
          onClick={() => void remove()}
        >
          Remove project
        </Button>
      </DialogActions>
    </Dialog>
  );
}
