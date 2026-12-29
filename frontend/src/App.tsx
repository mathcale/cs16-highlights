import { useEffect } from 'react';

import { Editor } from './screens/editor';
import { Tooltips } from './components/Tooltips';
import { HomeScreen } from './screens/home/HomeScreen';
import { RenderScreen } from './screens/render/RenderScreen';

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
      {view === 'home' && <HomeScreen />}
      {view === 'editor' && <Editor />}
      {view === 'render' && <RenderScreen />}

      <Tooltips />
    </div>
  );
}
