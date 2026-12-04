import { useEffect } from "react";
import { Library } from "./components/Library";
import { DemoView } from "./components/DemoView";
import { TopBar } from "./components/TopBar";
import { Tooltips } from "./components/Tooltips";
import { init, setDrawer, useStore } from "./store";

export function App() {
  const drawerOpen = useStore((s) => s.drawerOpen);

  useEffect(() => {
    void init();
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setDrawer(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="app" data-drawer={drawerOpen}>
      <TopBar />
      <Library />
      <button
        type="button"
        className="scrim"
        aria-label="Close library"
        tabIndex={-1}
        onClick={() => setDrawer(false)}
      />
      <DemoView />
      <Tooltips />
    </div>
  );
}
