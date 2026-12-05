import { useEffect } from "react";
import { Library } from "./components/Library";
import { DemoView } from "./components/DemoView";
import { TopBar } from "./components/TopBar";
import { Tooltips } from "./components/Tooltips";
import { init, setDrawer, useStore } from "./store";

// Dev only: a small link to the layout playground (src/playground), and ?playground to jump there
// from any build. The production UI shows nothing.
function PlaygroundLink() {
  useEffect(() => {
    if (new URLSearchParams(window.location.search).has("playground")) {
      window.location.replace("/playground.html");
    }
  }, []);
  if (!import.meta.env.DEV) return null;
  return (
    <a
      href="/playground.html"
      style={{
        position: "fixed",
        right: 6,
        bottom: 4,
        zIndex: 5,
        color: "var(--ink-3)",
        fontSize: 11,
        opacity: 0.5,
      }}
    >
      layout playground
    </a>
  );
}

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
      <PlaygroundLink />
    </div>
  );
}
