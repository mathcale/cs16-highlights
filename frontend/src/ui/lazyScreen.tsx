import { lazy, useState, type ComponentType } from 'react';

/** A screen loaded as its own chunk, ahead of time when `preload` is called. */
export function lazyScreen(load: () => Promise<ComponentType>) {
  let loaded: ComponentType | undefined;

  const preload = async () => {
    loaded = await load();

    return { default: loaded };
  };

  const Deferred = lazy(preload);

  // React.lazy suspends on its first render even when the module has arrived, which would blank
  // the window for a frame, so a preloaded screen is rendered directly.
  function Screen() {
    const [Ready] = useState(() => loaded ?? Deferred);

    return <Ready />;
  }

  return { Screen, preload };
}
