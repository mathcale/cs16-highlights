import { useEffect } from 'react';

import { Editor } from './components/Editor';
import { Home } from './components/Home';
import { RenderScreen } from './components/RenderScreen';
import { Tooltips } from './components/Tooltips';

import { init, useStore } from './store';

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
    </div>
  );
}
