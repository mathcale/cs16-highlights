import { setDrawer, useStore } from "../store";

export function TopBar() {
  const drawerOpen = useStore((s) => s.drawerOpen);
  const path = useStore((s) => s.selectedPath);
  const name = path ? path.split("/").pop() : "No demo open";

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
    </header>
  );
}
