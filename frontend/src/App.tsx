import { Suspense, useEffect } from 'react';

import { HomeScreen } from './screens/home/HomeScreen';
import { lazyScreen } from './ui/lazyScreen';

import { init, useStore } from './store';

const editor = lazyScreen(() => import('./screens/editor').then((m) => m.Editor));
const render = lazyScreen(() =>
  import('./screens/render/RenderScreen').then((m) => m.RenderScreen),
);
const PRELOAD_DELAY_MS = 200;

export function App() {
  const view = useStore((s) => s.view);

  useEffect(() => {
    void init();

    // WebKit has no requestIdleCallback, so the home screen is given a moment to paint.
    const timer = setTimeout(() => {
      void editor.preload();
      void render.preload();
    }, PRELOAD_DELAY_MS);

    return () => clearTimeout(timer);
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
    <Suspense fallback={null}>
      {view === 'home' && <HomeScreen />}
      {view === 'editor' && <editor.Screen />}
      {view === 'render' && <render.Screen />}
    </Suspense>
  );
}
