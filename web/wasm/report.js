// For trying the build (build-wasm.sh with TINYWEB_MEASURE=1): every
// line the program writes, and every error, is sent back to the server
// as a request it logs, so it can be read without the page's console.
// The sound's thread reads this file too, and has no window: skipped.
(() => {
  if (typeof window === 'undefined') return;
  const send = (kind, s) => {
    fetch('/report?' + kind + '=' + encodeURIComponent(String(s).slice(0, 1500)))
      .catch(() => {});
  };
  Module.print = (s) => send('out', s);
  Module.printErr = (s) => send('error', s);
  Module.onAbort = (w) => send('abort', w);
  window.addEventListener('error', (e) =>
    send('error', e.message + ' ' + (e.error && e.error.stack)));
  window.addEventListener('unhandledrejection', (e) =>
    send('error', e.reason && (e.reason + ' ' + e.reason.stack)));
})();
// For measuring the pointer (page opened with ?pointer): what the canvas
// is, and a pointer laid at the page's point 300,200 every second; the
// program's own line «pointer now:» then tells where it took it to be.
if (typeof window !== 'undefined' &&
    location.search.includes('pointer')) {
  setInterval(() => {
    const c = Module.canvas, r = c.getBoundingClientRect();
    fetch('/report?out=' + encodeURIComponent('canvas: ' + c.width + 'x' +
      c.height + ' page ' + r.width + 'x' + r.height + ' at ' + r.left +
      ',' + r.top + ' window ' + innerWidth + 'x' + innerHeight +
      ' dpr ' + devicePixelRatio + ' style ' + c.style.cssText));
    c.dispatchEvent(new MouseEvent('mousemove',
      { clientX: 300, clientY: 200, bubbles: true }));
    Module._gehoer_pointer_probe();
  }, 1000);
}
// What the browser gives the page: whether it may share memory between
// threads, and how many cores there are; and whether the sound's own
// thread is running (the sound's clock goes only while it does).
if (typeof window !== 'undefined') {
  const say = (s) => fetch('/report?out=' + encodeURIComponent(s));
  say('browser: isolated ' + self.crossOriginIsolated + ', shared memory ' +
    (typeof SharedArrayBuffer !== 'undefined') + ', cores ' +
    navigator.hardwareConcurrency + ', ' + navigator.userAgent);
  setInterval(() => {
    const m = window.miniaudio, d = m && m.devices && m.devices[0];
    const a = d && d.webaudio;
    if (a) say('sound thread: ' + a.state + ', clock ' +
      a.currentTime.toFixed(2) + ' s, ' + a.sampleRate + ' Hz, ' +
      (a.audioWorklet ? 'AudioWorklet' : 'no AudioWorklet'));
  }, 5000);
}
// How many calls the program makes to the graphics card through the
// page (WebGL), frame by frame: every one is a step out of the program
// and in again. The busiest frame in each five seconds is written out,
// with the calls it made most.
if (typeof window !== 'undefined') {
  const wait = setInterval(() => {
    const gl = Module.ctx;
    if (!gl) return;
    clearInterval(wait);
    let n = 0, by = {}, top = 0, topBy = {};
    for (const k in gl) {
      const f = gl[k];
      if (typeof f !== 'function') continue;
      gl[k] = function () { n++; by[k] = (by[k] || 0) + 1;
        return f.apply(gl, arguments); };
    }
    const frame = () => {
      if (n > top) { top = n; topBy = by; }
      n = 0; by = {};
      requestAnimationFrame(frame);
    };
    requestAnimationFrame(frame);
    setInterval(() => {
      if (!top) return;
      const most = Object.entries(topBy).sort((a, b) => b[1] - a[1])
        .slice(0, 7).map((e) => e[0] + ' ' + e[1]).join(', ');
      fetch('/report?out=' + encodeURIComponent('webgl: ' + top +
        ' calls in the busiest frame: ' + most));
      top = 0;
    }, 5000);
  }, 500);
}
// Taps sent from the Mac, for measuring without a hand on the phone:
// the page asks the server for command.txt twice a second; a new line
// «<nr> tap <x> <y>» is a finger down and up at that canvas pixel.
if (typeof window !== 'undefined') {
  let last = '';
  setInterval(() => {
    fetch('/command.txt', { cache: 'no-store' }).then((r) =>
      r.ok ? r.text() : '').then((t) => {
      t = t.trim();
      if (!t || t === last || !Module._gehoer_tap) return;
      const first = last === '';
      last = t;
      if (first) return; // what lay there when the page came up
      const [, what, x, y] = t.split(' ');
      if (what !== 'tap') return;
      Module._gehoer_tap(+x, +y, 1, performance.now());
      setTimeout(() => Module._gehoer_finger(0, 0, 0), 60);
    }).catch(() => {});
  }, 500);
}
// Holes in the sound, counted: a listener on the sound's way out reads
// the last samples every frame. A stretch of plain noughts with sound
// on both sides is a piece the sound's thread did not deliver in time.
if (typeof window !== 'undefined') {
  const wait = setInterval(() => {
    let node = null, ctx = null;
    try {
      for (const k in EmAudio) {
        const o = EmAudio[k];
        if (o instanceof AudioWorkletNode) node = o;
        if (o instanceof AudioContext) ctx = o;
      }
    } catch (e) { return; }
    if (!node || !ctx) return;
    clearInterval(wait);
    const an = ctx.createAnalyser();
    an.fftSize = 4096;
    node.connect(an);
    const buf = new Float32Array(an.fftSize);
    let holes = 0, loud = 0, frames = 0;
    const look = () => {
      an.getFloatTimeDomainData(buf);
      let run = 0, before = false, peak = 0;
      for (let i = 0; i < buf.length; i++) {
        const v = Math.abs(buf[i]);
        if (v > peak) peak = v;
        if (buf[i] === 0) { run++; continue; }
        if (run >= 64 && before) holes++;
        if (v > 0.002) before = true;
        run = 0;
      }
      if (peak > 0.01) loud++;
      frames++;
      requestAnimationFrame(look);
    };
    requestAnimationFrame(look);
    setInterval(() => {
      if (!loud) { frames = 0; return; }
      fetch('/report?out=' + encodeURIComponent('sound holes: ' + holes +
        ' holes in ' + loud + ' frames with sound (of ' + frames + ')'));
      holes = loud = frames = 0;
    }, 4000);
  }, 1000);
}
