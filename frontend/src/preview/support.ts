export type Support = { ok: true } | { ok: false; reason: string };

// What the engine needs from the webview. WebGL2 renders the game, WebAssembly runs it and
// DecompressionStream unpacks the bundled data archive.
export function checkSupport(): Support {
  if (typeof WebAssembly === "undefined") {
    return { ok: false, reason: "This webview has no WebAssembly support, which the preview engine needs." };
  }
  if (typeof DecompressionStream === "undefined") {
    return { ok: false, reason: "This webview has no DecompressionStream support, which the preview engine needs." };
  }
  try {
    const gl = document.createElement("canvas").getContext("webgl2");
    if (!gl) {
      return { ok: false, reason: "WebGL2 is not available in this webview. Check that hardware acceleration works." };
    }
    gl.getExtension("WEBGL_lose_context")?.loseContext();
  } catch {
    return { ok: false, reason: "WebGL2 could not be initialised in this webview." };
  }
  return { ok: true };
}

export class PreviewError extends Error {
  constructor(
    message: string,
    readonly kind: "unsupported" | "files" | "engine",
  ) {
    super(message);
  }
}
