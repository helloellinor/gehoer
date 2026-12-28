// The page's side of the game (build-wasm.sh lays it before the
// program). What the page knows and the game asks about (dark or
// light, the screen's edges, fingers, back) is handed to the program
// when it happens, and kept there (web/wasm/glue.c): the game
// reads it from its own memory, and no frame asks the page anything.
// The sound's thread reads this file too, and has no window: skipped.
(() => {
  if (typeof window === 'undefined') return;
  const canvas = Module.canvas;
  let ready = false;

  // the language: the browser's. A phone set to bokmål (nb, or plain
  // no) gets bokmål, to English English, to French French, to anything
  // else nynorsk, as the game is written: 0 nynorsk, 1 bokmål,
  // 2 English, 3 French
  const lang = () => {
    for (const l of navigator.languages || [navigator.language || '']) {
      const s = l.toLowerCase();
      if (s.startsWith('nn')) return 0;
      if (s.startsWith('nb') || s === 'no' || s.startsWith('no-')) return 1;
      if (s === 'en' || s.startsWith('en-')) return 2;
      if (s === 'fr' || s.startsWith('fr-')) return 3;
    }
    return 0;
  };
  // an iPhone 1, an iPad 2 (it calls itself a Mac, with fingers)
  const ua = navigator.userAgent;
  const apple = /iPhone/.test(ua) ? 1 : /iPad/.test(ua) ||
    (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) ? 2 : 0;
  const dark = matchMedia('(prefers-color-scheme: dark)');
  const edge = document.getElementById("safe-area");

  // state hands over all the measures: dark, how far the safe area
  // keeps in from the top, right, bottom and left (the page's points),
  // the screen's size, the pixels to a point, Apple, the language
  const state = () => {
    if (!ready) return;
    const k = getComputedStyle(edge);
    const px = (v) => parseFloat(v) || 0;
    Module._gehoer_state(dark.matches ? 1 : 0, px(k.paddingTop),
      px(k.paddingRight), px(k.paddingBottom), px(k.paddingLeft),
      screen.width, screen.height, devicePixelRatio || 1, apple, lang());
  };
  // The voice comes after the game has started (Sak 257): in hundreds of
  // small files it would hold the loading picture up for long on a phone.
  // Only the chosen language's is fetched, four files at a time, from
  // stemme/ beside the page (build-wasm.sh); another's when it is chosen,
  // which the page sees in the progress the game saves (glue.c). A line
  // whose recording has not come yet is left unsaid, as one with none.
  const voice = async () => {
    let left; // those not fetched
    try {
      const res = await fetch('stemme/liste.txt');
      if (!res.ok) return;
      left = new Set((await res.text()).split('\n').filter(Boolean));
    } catch { return; }
    const now = () => globalThis.gehoerSpraak?.() ??
      ['nynorsk', 'bokmål', 'english', 'français'][lang()];
    const of = globalThis.gehoerVoiceOf ?? (() => true); // index.html
    let want = now();
    try { FS.mkdirTree('/assets/stemme'); } catch {}
    const look = async () => {
      const mine = want, list = [...left].filter((n) => of(n, mine));
      if (!list.length) return;
      const one = async () => {
        for (let n; mine === want && (n = list.shift());)
          try {
            const res = await fetch('stemme/' + n);
            if (!res.ok) continue;
            FS.writeFile('/assets/stemme/' + n,
              new Uint8Array(await res.arrayBuffer()));
            left.delete(n);
          } catch {}
      };
      await Promise.all([one(), one(), one(), one()]);
      Module._gehoer_voice_came(); // the game unpacks them ahead
    };
    Module.saved = (file) => {
      if (!file.endsWith('/framgang.json') || now() === want) return;
      want = now();
      globalThis.gehoerVoice = look();
      dispatchEvent(new Event('gehoer-voice')); // the copy too (keep.js)
    };
    await look();
  };
  // gehoerVoice is done when the voice is here: the copy waits for it
  Module.onRuntimeInitialized = () => {
    ready = true;
    state();
    globalThis.gehoerVoice = voice();
  };
  dark.addEventListener('change', state);
  for (const t of ['resize', 'orientationchange', 'languagechange'])
    addEventListener(t, state);
  for (const t of ['fullscreenchange', 'webkitfullscreenchange'])
    window.addEventListener(t, () => setTimeout(state, 300), true);

  // fingers, in the canvas's own pixels: every one that comes down
  // (none lost between two frames), and where the first one is
  const at = (e) => {
    const r = canvas.getBoundingClientRect(), k = canvas.width / r.width;
    return [(e.clientX - r.left) * k, (e.clientY - r.top) * k];
  };
  let down = false;
  canvas.addEventListener('pointerdown', (e) => {
    if (!ready) return;
    const [x, y] = at(e);
    if (e.isPrimary) down = true;
    Module._gehoer_tap(x, y, e.isPrimary ? 1 : 0, e.timeStamp);
  });
  // the moments of the keys Rytme is struck with, and of the mouse button:
  // raylib only knows in which frame they went down
  const keys = { Space: 32, KeyF: 70, KeyJ: 74 };
  addEventListener('keydown', (e) => {
    if (ready && !e.repeat && keys[e.code])
      Module._gehoer_pressed(keys[e.code], e.timeStamp);
  }, true);
  addEventListener('mousedown', (e) => {
    if (ready && e.button === 0) Module._gehoer_pressed(0, e.timeStamp);
  }, true);
  canvas.addEventListener('pointermove', (e) => {
    if (!ready || !e.isPrimary || !down) return;
    const [x, y] = at(e);
    Module._gehoer_finger(x, y, 1);
  });
  const up = (e) => {
    if (!ready || !e.isPrimary) return;
    down = false;
    Module._gehoer_finger(0, 0, 0);
  };
  canvas.addEventListener('pointerup', up);
  canvas.addEventListener('pointercancel', up);

  // The back gesture, and the browser's back button: while the game
  // is past its home screen
  // one step of the history is its own; going back takes that step,
  // and the game goes back a screen. Home again by its own button, the
  // game takes the step back itself, so the next back leaves the page.
  let step = false, own = false;
  Module.wantBack = (want) => {
    if (want && !step) {
      history.pushState({ gehoer: true }, '');
      step = true;
    } else if (!want && step) {
      step = false;
      own = true;
      history.back();
    }
  };
  addEventListener('popstate', () => {
    if (own) { own = false; return; }
    if (step) { step = false; if (ready) Module._gehoer_back(); }
  });

  // the game has no use for a game controller, and raylib asks the
  // browser for them every frame
  navigator.getGamepads = () => [];
  // on the iPhone the page asks for playback, so the silent switch
  // does not mute the game
  if (navigator.audioSession) navigator.audioSession.type = 'playback';
})();
