import { useEffect } from 'react';

import { Editor } from './components/Editor';
import { Home } from './components/Home';
import { RenderScreen } from './components/RenderScreen';
import { Tooltips } from './components/Tooltips';

import { getState, init, useStore } from './store';

function PlaygroundLink({ showLink }: { showLink: boolean }) {
  useEffect(() => {
    if (new URLSearchParams(window.location.search).has('playground')) {
      window.location.replace('/playground.html');
    }

    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.shiftKey && e.key.toLowerCase() === 'p' && getState().view !== 'render') {
        e.preventDefault();

        window.location.assign('/playground.html');
      }
    };

    window.addEventListener('keydown', onKey);

    return () => window.removeEventListener('keydown', onKey);
  }, []);

  if (!import.meta.env.DEV || !showLink) {
    return null;
  }

  return (
    <a href="/playground.html" className="playground-link">
      layout playground
    </a>
  );
}

export function App() {
  const view = useStore((s) => s.view);

  useEffect(() => {
    void init();
  }, []);

  useEffect(() => {
    const onMenu = (e: MouseEvent) => {
      if (!(e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement)) {
        e.preventDefault();
      }
    };

    window.addEventListener('contextmenu', onMenu);

    return () => window.removeEventListener('contextmenu', onMenu);
  }, []);

  return (
    <div className="app" data-view={view}>
      {view === 'home' && <Home />}
      {view === 'editor' && <Editor />}
      {view === 'render' && <RenderScreen />}

      <Tooltips />
      {view !== 'render' && <PlaygroundLink showLink={view === 'home'} />}
    </div>
  );
}
