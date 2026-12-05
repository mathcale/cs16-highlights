import { mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { extname, join, normalize, resolve, sep } from "node:path";
import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";

// frontend/embed.go embeds dist, which must hold a file for `go build` to work before the
// first frontend build. Vite empties dist on every build, so put the placeholder back.
function keepDist(): Plugin {
  return {
    name: "keep-dist",
    closeBundle() {
      mkdirSync("dist", { recursive: true });
      writeFileSync("dist/.gitkeep", "");
    },
  };
}

// The preview engine (xash-cs-demo: patched Xash3D FWGS built to WebAssembly, GPL-3.0) is not
// bundled. Its wasm and data files are copied from node_modules to /xash/ in the build output
// and served from there by the dev server, so the engine stays a separate, replaceable file.
const XASH_PACKAGE = resolve("node_modules/xash-cs-demo");
const XASH_DIRS = ["engine", "assets"];
const XASH_FILES = ["LICENSE", "THIRD_PARTY_NOTICES.md"];
// The headless render (internal/modules/render) loads the library itself, without a bundler, so
// its ES modules are copied as they are to xash/lib/, next to xash/engine/ where their
// new URL("../engine/...") lookups land.
const XASH_LIB_DIR = join(XASH_PACKAGE, "dist");
const MIME: Record<string, string> = {
  ".wasm": "application/wasm",
  ".js": "text/javascript",
  ".txt": "text/plain",
};

function listFiles(dir: string, prefix: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const full = join(dir, name);
    const rel = `${prefix}/${name}`;
    return statSync(full).isDirectory() ? listFiles(full, rel) : [rel];
  });
}

// The library locates its files with new URL("../engine/x", import.meta.url), which makes Vite
// emit a second copy of every wasm under assets/. Point those at /xash/ instead.
const PACKAGE_URL = /new URL\(\s*"\.\.\/((?:engine|assets)\/[^"]+)",\s*import\.meta\.url\s*\)\.href/g;

function xashEngine(): Plugin {
  const files = [...XASH_DIRS.flatMap((d) => listFiles(join(XASH_PACKAGE, d), d)), ...XASH_FILES];
  return {
    name: "xash-engine",
    enforce: "pre",
    transform(code, id) {
      if (!id.includes("node_modules/xash-cs-demo/dist/")) return null;
      const out = code.replace(PACKAGE_URL, (_m, rel: string) => JSON.stringify(`/xash/${rel}`));
      return out === code ? null : { code: out, map: null };
    },
    configureServer(server) {
      server.middlewares.use("/xash/", (req, res, next) => {
        const rel = normalize(decodeURIComponent((req.url ?? "").split("?")[0])).replace(/^[\\/]+/, "");
        const file = resolve(XASH_PACKAGE, "." + sep + rel);
        if (!file.startsWith(XASH_PACKAGE + sep) || !files.includes(rel.split(sep).join("/"))) {
          next();
          return;
        }
        res.setHeader("Content-Type", MIME[extname(file)] ?? "application/octet-stream");
        res.end(readFileSync(file));
      });
    },
    generateBundle() {
      for (const rel of files) {
        this.emitFile({
          type: "asset",
          fileName: `xash/${rel}`,
          source: readFileSync(join(XASH_PACKAGE, rel)),
        });
      }
      for (const name of readdirSync(XASH_LIB_DIR).filter((n) => n.endsWith(".js"))) {
        this.emitFile({
          type: "asset",
          fileName: `xash/lib/${name}`,
          source: readFileSync(join(XASH_LIB_DIR, name)),
        });
      }
    },
  };
}

export default defineConfig({
  optimizeDeps: { exclude: ["xash-cs-demo"] },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  // The layout playground (src/playground) is a second page next to the app.
  build: {
    rollupOptions: {
      input: {
        main: resolve("index.html"),
        playground: resolve("playground.html"),
      },
    },
  },
  plugins: [react(), wails("./bindings"), xashEngine(), keepDist()],
});
