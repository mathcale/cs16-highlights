// Runs before the page scripts (Page.addScriptToEvaluateOnNewDocument). It makes the engine
// deterministic by taking over its three clocks:
//  1. WebGL contexts keep their drawing buffer so the canvas can be read at any time.
//  2. requestAnimationFrame and performance.now()/Date.now() can be switched to manual
//     stepping: one __step() call is one engine frame on a virtual clock.
//  3. The engine mixes audio inside a ScriptProcessorNode callback on the real audio clock, so
//     the node is replaced by one whose onaudioprocess is called from __audioTake().
(() => {
  const getContext = HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.getContext = function (type, attrs) {
    if (type === 'webgl2' || type === 'webgl') {
      attrs = { ...(attrs || {}), preserveDrawingBuffer: true };
    }

    return getContext.call(this, type, attrs);
  };

  const realNow = performance.now.bind(performance);
  const realDate = Date.now.bind(Date);
  let virtual = false,
    vnow = 0,
    vdate = 0;
  performance.now = () => (virtual ? vnow : realNow());
  Date.now = () => (virtual ? vdate : realDate());
  window.__setVirtual = (on) => {
    if (on) {
      vnow = realNow();
      vdate = realDate();
    }

    virtual = on;
  };

  const realRaf = window.requestAnimationFrame.bind(window);
  const queue = [];
  let id = 0,
    fake = 0,
    manual = false;
  window.__setManual = (on) => {
    manual = on;
  };

  window.requestAnimationFrame = (cb) => {
    if (!manual) {
      return realRaf(cb);
    }

    queue.push([++id, cb]);

    return id;
  };

  window.cancelAnimationFrame = () => {};
  window.__queued = () => queue.length;
  window.__step = (dtMs) => {
    fake += dtMs;
    vnow += dtMs;
    vdate += dtMs;
    const cur = queue.splice(0);
    for (const [, cb] of cur) {
      cb(fake);
    }
  };

  const nodes = [];
  const rate = 48000;
  AudioContext.prototype.createScriptProcessor = function (bufferSize, inCh, outCh) {
    const node = {
      onaudioprocess: null,
      bufferSize,
      channelCount: outCh,
      connect() {
        return node;
      },
      disconnect() {},
      addEventListener() {},
      removeEventListener() {},
    };

    nodes.push(node);

    return node;
  };

  let pending = [];
  let have = 0;
  const pump = () => {
    for (const node of nodes) {
      if (!node.onaudioprocess) {
        continue;
      }

      const len = node.bufferSize;
      const chans = [new Float32Array(len), new Float32Array(len)];
      const outputBuffer = {
        numberOfChannels: 2,
        length: len,
        sampleRate: rate,
        duration: len / rate,
        getChannelData: (c) => chans[c],
        copyToChannel() {},
        copyFromChannel() {},
      };

      node.onaudioprocess({
        outputBuffer,
        inputBuffer: outputBuffer,
        playbackTime: 0,
        type: 'audioprocess',
      });

      pending.push(chans);
      have += len;
    }
  };

  window.__audioTake = (n) => {
    let guard = 0;
    while (have < n && guard++ < 64) {
      pump();
    }

    const out = new Float32Array(n * 2);
    let w = 0;
    while (w < n && pending.length) {
      const c = pending[0];
      const len = c[0].length;
      const take = Math.min(n - w, len);
      for (let i = 0; i < take; i++) {
        out[(w + i) * 2] = c[0][i];
        out[(w + i) * 2 + 1] = c[1][i];
      }

      w += take;

      if (take === len) {
        pending.shift();
      } else {
        pending[0] = [c[0].subarray(take), c[1].subarray(take)];
      }

      have -= take;
    }

    return out;
  };

  window.__audioFlush = () => {
    pending = [];
    have = 0;
  };
})();
