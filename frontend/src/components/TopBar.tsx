import { isActive, setDrawer, useStore } from '../store';

export function TopBar() {
  const drawerOpen = useStore((s) => s.drawerOpen);
  const path = useStore((s) => s.selectedPath);
  const name = path ? path.split('/').pop() : 'No demo open';
  const active = useStore((s) => s.queue.filter(isActive).length);

  return (
    <header className="topbar">
      <button
        type="button"
        className="btn"
        aria-expanded={drawerOpen}
        aria-controls="library"
        onClick={() => setDrawer(!drawerOpen)}
      >
        Library
      </button>

      <span className="topbar-name">{name}</span>

      {active > 0 && (
        <button
          type="button"
          className="btn topbar-renders"
          onClick={() =>
            document.getElementById('render-queue')?.scrollIntoView({ block: 'center' })
          }
        >
          {active === 1 ? '1 render' : `${active} renders`}
        </button>
      )}
    </header>
  );
}
