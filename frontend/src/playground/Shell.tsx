import { useEffect } from 'react';

import { Dashboard } from './concepts/Dashboard';
import { Editor } from './concepts/Editor';
import { Focus } from './concepts/Focus';
import { Reel } from './concepts/Reel';
import { Rounds } from './concepts/Rounds';
import { Palette } from './parts';

import { CONCEPTS, useShell } from './state';

export function Shell() {
  const { concept, setConcept, palette, setPalette } = useShell();

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setPalette(!palette);

        return;
      }

      const el = e.target as HTMLElement;
      if (el.closest('input, textarea, select') || e.ctrlKey || e.metaKey || e.altKey) {
        return;
      }

      const i = Number(e.key) - 1;
      if (i >= 0 && i < CONCEPTS.length) {
        setConcept(CONCEPTS[i].id);
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, [palette, setConcept, setPalette]);

  return (
    <div className="pg-root">
      <header className="pg-tabs">
        <a className="pg-back" href="/" title="Back to the app">
          App
        </a>

        <nav role="tablist" aria-label="Layout concepts">
          {CONCEPTS.map((c, i) => (
            <button
              key={c.id}
              type="button"
              role="tab"
              aria-selected={concept === c.id}
              className="pg-tab"
              title={c.hint}
              onClick={() => setConcept(c.id)}
            >
              <kbd>{i + 1}</kbd>
              <span>{c.label}</span>
            </button>
          ))}
        </nav>

        <span className="pg-tabs-note">Layout playground &middot; mock data</span>
      </header>

      <main className="pg-stage" data-concept={concept}>
        {concept === 'editor' && <Editor />}
        {concept === 'reel' && <Reel />}
        {concept === 'rounds' && <Rounds />}
        {concept === 'focus' && <Focus />}
        {concept === 'dashboard' && <Dashboard />}
      </main>

      <Palette />
    </div>
  );
}
