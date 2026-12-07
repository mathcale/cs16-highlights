import { useEffect, useRef, useState } from 'react';

import type { ProjectDTO } from '../../bindings/github.com/mathcale/cs16-highlights/cmd/cs16hl-app/models';

import { clock } from '../format';
import { removeProject } from '../store';

type Row = { project: ProjectDTO; name: string; file: string };

export function ConfirmRemove({ row, onClose }: { row: Row | null; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) {
      return;
    }

    if (row && !dialog.open) {
      setError('');
      dialog.showModal();
    } else if (!row && dialog.open) {
      dialog.close();
    }
  }, [row]);

  const remove = async () => {
    if (!row) {
      return;
    }

    setBusy(true);

    try {
      await removeProject(row.project.demoPath);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const clips = row?.project.clips ?? 0;

  return (
    <dialog ref={ref} className="dialog" aria-labelledby="remove-title" onClose={onClose}>
      <h2 id="remove-title" className="dialog-title">
        Remove the project for {row?.name}?
      </h2>

      <p className="dialog-text">
        Its clip list is deleted ({clips} {clips === 1 ? 'clip' : 'clips'},{' '}
        {clock(row?.project.totalSeconds ?? 0)} of video). The demo file {row?.file} is not touched,
        and you can start a new project from it later.
      </p>

      {error && (
        <p className="dialog-text error" role="alert">
          {error}
        </p>
      )}

      <div className="dialog-actions">
        <button type="button" className="btn" autoFocus onClick={onClose}>
          Cancel
        </button>

        <button
          type="button"
          className="btn btn-danger"
          disabled={busy}
          onClick={() => void remove()}
        >
          Remove project
        </button>
      </div>
    </dialog>
  );
}
