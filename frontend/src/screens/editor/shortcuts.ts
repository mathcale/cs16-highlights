import { useEffect } from 'react';

import { getState, removeClip, selectHighlight } from '../../store';

/** True where a key press belongs to the focused control and not to the editor. */
export function ownsKeys(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) {
    return false;
  }

  return (
    target.matches('input, textarea, select, [contenteditable="true"]') ||
    target.closest('[role="menu"], [role="listbox"], [role="dialog"]') !== null
  );
}

// Space and the arrows belong to the preview, which only listens once the engine is ready.
export function useEditorShortcuts() {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const blocked = getState().render.starting;
      if (blocked || e.defaultPrevented || ownsKeys(e.target)) {
        return;
      }

      if (e.ctrlKey || e.metaKey || e.altKey) {
        return;
      }

      if (e.key === 'Delete' || e.key === 'Backspace') {
        const id = getState().selectedClipId;

        if (id) {
          e.preventDefault();
          removeClip(id);
        }
      } else if (e.key === 'Escape') {
        selectHighlight(null);
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, []);
}
