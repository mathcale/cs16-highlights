// Injected before the page boots (Playwright addInitScript).
// 1. WebGL contexts keep their drawing buffer so the canvas can be read any time.
// 2. requestAnimationFrame can be switched to manual stepping: the engine runs exactly one
//    frame per __step() call.
(() => {
  const getContext = HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.getContext = function (type, attrs) {
    if (type === "webgl2" || type === "webgl") attrs = { ...(attrs || {}), preserveDrawingBuffer: true };
    return getContext.call(this, type, attrs);
  };
  // Virtual clock: when __vclock is on, performance.now()/Date.now() only move in __step().
  const realNow = performance.now.bind(performance);
  const realDate = Date.now.bind(Date);
  window.__vclock = false;
  let vnow = 0, vdate = 0;
  performance.now = () => (window.__vclock ? vnow : realNow());
  Date.now = () => (window.__vclock ? vdate : realDate());
  window.__setVirtual = (on) => {
    if (on) { vnow = realNow(); vdate = realDate(); }
    window.__vclock = on;
  };
  const realRaf = window.requestAnimationFrame.bind(window);
  const queue = [];
  let id = 0, fake = 0;
  window.__manual = false;
  window.__rafCount = 0;
  window.requestAnimationFrame = (cb) => {
    window.__rafCount++;
    if (!window.__manual) return realRaf(cb);
    queue.push([++id, cb]);
    return id;
  };
  window.cancelAnimationFrame = () => {};
  window.__queued = () => queue.length;
  // Run the callbacks queued so far; each one may queue its successor for the next step.
  window.__step = (dtMs = 1000 / 60) => {
    fake += dtMs;
    vnow += dtMs; vdate += dtMs;
    const cur = queue.splice(0);
    for (const [, cb] of cur) cb(fake);
    return cur.length;
  };
})();

// Audio tap. The engine (SDL emscripten backend) mixes inside a ScriptProcessorNode callback that
// the browser calls on the real audio clock. We replace the node with a fake one and call its
// onaudioprocess ourselves, so the mix advances in lockstep with the stepped frames.
(() => {
  const nodes = [];
  const rate = () => 48000;
  AudioContext.prototype.createScriptProcessor = function (bufferSize, inCh, outCh) {
    const node = { onaudioprocess: null, bufferSize, channelCount: outCh, connect() { return node; }, disconnect() {}, addEventListener() {}, removeEventListener() {} };
    nodes.push(node);
    window.__audioInfo = { bufferSize, inCh, outCh, rate: this.sampleRate };
    return node;
  };
  let pending = []; // arrays of [L, R] Float32Array chunks not yet consumed
  let have = 0;
  const pump = () => {
    for (const node of nodes) {
      if (!node.onaudioprocess) continue;
      const len = node.bufferSize, chans = [new Float32Array(len), new Float32Array(len)];
      const outputBuffer = { numberOfChannels: 2, length: len, sampleRate: rate(), duration: len / rate(), getChannelData: (c) => chans[c], copyToChannel() {}, copyFromChannel() {} };
      node.onaudioprocess({ outputBuffer, inputBuffer: outputBuffer, playbackTime: 0, type: "audioprocess" });
      pending.push(chans); have += len;
    }
  };
  // Returns exactly n stereo samples as interleaved s16le, base64.
  window.__audioTake = (n) => {
    let guard = 0;
    while (have < n && guard++ < 16) pump();
    const out = new Int16Array(n * 2); let w = 0;
    while (w < n && pending.length) {
      const c = pending[0]; const len = c[0].length; const take = Math.min(n - w, len);
      for (let i = 0; i < take; i++) {
        out[(w + i) * 2] = Math.max(-1, Math.min(1, c[0][i])) * 32767;
        out[(w + i) * 2 + 1] = Math.max(-1, Math.min(1, c[1][i])) * 32767;
      }
      w += take;
      if (take === len) pending.shift(); else pending[0] = [c[0].subarray(take), c[1].subarray(take)];
      have -= take;
    }
    let s = ""; const u8 = new Uint8Array(out.buffer);
    for (let i = 0; i < u8.length; i += 0x8000) s += String.fromCharCode.apply(null, u8.subarray(i, i + 0x8000));
    return btoa(s);
  };
  window.__audioFlush = () => { pending = []; have = 0; };
  window.__audioSamples = () => have;
})();
