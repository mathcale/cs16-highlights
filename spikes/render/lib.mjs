import { chromium } from "playwright";
import path from "node:path";
import { fileURLToPath } from "node:url";
const here = path.dirname(fileURLToPath(import.meta.url));

export const MODES = {
  default: [],
  swiftshader: ["--use-angle=swiftshader", "--use-gl=angle", "--enable-unsafe-swiftshader"],
  vulkan: ["--use-angle=vulkan", "--use-gl=angle", "--enable-features=Vulkan", "--ignore-gpu-blocklist", "--enable-gpu-rasterization"],
  egl: ["--use-gl=egl", "--ignore-gpu-blocklist"],
  gles: ["--use-angle=gles", "--use-gl=angle", "--ignore-gpu-blocklist"],
};

export async function open({ mode = "default", w = 1280, h = 720, url = "http://localhost:8123/" } = {}) {
  const browser = await chromium.launch({ headless: true, args: MODES[mode] ?? mode.split(" ") });
  const page = await browser.newPage({ viewport: { width: w, height: h } });
  await page.addInitScript({ path: path.join(here, "init.js") });
  page.on("pageerror", (e) => console.log("[pageerror]", e.message));
  await page.goto(`${url}?w=${w}&h=${h}`);
  await page.waitForFunction(() => spike.ready || spike.error, null, { timeout: 90000 });
  const err = await page.evaluate(() => spike.error);
  if (err) throw new Error(err);
  const gl = await page.evaluate(() => {
    const c = document.createElement("canvas").getContext("webgl2");
    const e = c.getExtension("WEBGL_debug_renderer_info");
    return c.getParameter(e.UNMASKED_RENDERER_WEBGL);
  });
  return { browser, page, gl };
}
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
