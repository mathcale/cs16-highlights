// Forwards the webview console to the Go process when the app runs with CS16_DEBUG_LOG set,
// so the preview can be diagnosed in the real window. The endpoint does not exist otherwise.
const ROUTE = "/debug/log";
const MAX_LINE = 1500;

let enabled = false;

export function debugLog(...parts: unknown[]) {
  if (!enabled) return;
  const line = parts.map((p) => (typeof p === "string" ? p : safeJson(p))).join(" ");
  void fetch(`${ROUTE}?m=${encodeURIComponent(line.slice(0, MAX_LINE))}`).catch(() => {});
}

function safeJson(value: unknown): string {
  if (value instanceof Error) return `${value.name}: ${value.message}\n${value.stack ?? ""}`;
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

export async function installDebugLog() {
  try {
    const res = await fetch(`${ROUTE}?m=debug+log+on`);
    enabled = res.status === 204;
  } catch {
    enabled = false;
  }
  if (!enabled) return;
  for (const level of ["log", "info", "warn", "error"] as const) {
    const original = console[level].bind(console);
    console[level] = (...args: unknown[]) => {
      original(...args);
      debugLog(`console.${level}`, ...args);
    };
  }
  window.addEventListener("error", (e) => debugLog("window.error", e.message, e.filename, e.lineno));
  window.addEventListener("unhandledrejection", (e) => debugLog("unhandledrejection", e.reason));
}

// Runs scripts handed out by the Go side (CS16_DEBUG_EVAL) and reports their results through
// the log. Development aid for driving the real window; the endpoint does not exist otherwise.
export async function installDebugEval(api: Record<string, unknown>) {
  if (!enabled) return;
  const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor as new (
    ...args: string[]
  ) => (api: Record<string, unknown>) => Promise<unknown>;
  let busy = false;
  setInterval(async () => {
    if (busy) return;
    busy = true;
    try {
      const res = await fetch("/debug/eval");
      if (res.status !== 200) return;
      const script = await res.text();
      const result = await new AsyncFunction("api", script)(api);
      debugLog("eval result", result);
    } catch (err) {
      debugLog("eval error", err);
    } finally {
      busy = false;
    }
  }, 500);
}
