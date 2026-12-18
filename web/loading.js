// The loading picture: a puffy staff with a G clef, and G harmonic minor
// climbing up it, a note for every eighth of the download; when the game is
// ready, the staff turns into the name. Each part is blown up like a
// cushion from its edges and lit from the top left, as the puffy name in
// the game (internal/game/puffylogo.go); the work is done in a thread of its own
// (puff-worker.js), and every movement is a transform or a fade, which
// the browser draws smoothly however busy the page is.

// The ink follows the system's theme, as the game does (internal/game/theme.go):
// black on paper, or a warm grey in the dark (colMuted there).
const DARK = matchMedia("(prefers-color-scheme: dark)").matches;
const INK = DARK ? [152, 148, 140] : [3, 3, 3];
// every part in satin metal, as the name in the game (Sak 165): dark
// metal on the light paper, steel in the dark (F0, internal/material/metal.go)
const METAL = DARK ? [0.56, 0.57, 0.58] : [0.14, 0.15, 0.17];
const SPACE = 12; // one staff space, in layout units
// the layout: x from -4 to 376, y from -46 to 74; y 0 is the top line
const VIEW = { x: -4, y: -46, w: 380, h: 120 };
const END = 370; // where the staff ends, at the final barline's outer edge
const CLEF_X = 4;

// the scale: G A B♭ C D E♭ F♯ G, at x, with an accidental before some, and
// the tone each sounds
const NOTES = [
  { x: 60, y: 36, midi: 67 }, { x: 94, y: 30, midi: 69 }, { x: 138, y: 24, acc: "\uE260", ax: 124, midi: 70 },
  { x: 172, y: 18, midi: 72 }, { x: 206, y: 12, midi: 74 }, { x: 250, y: 6, acc: "\uE260", ax: 236, midi: 75 },
  { x: 294, y: 0, acc: "\uE262", ax: 279, midi: 78 }, { x: 328, y: -6, midi: 79 },
];
const STEP = 160; // ms from one note to the next, as the app plays them (internal/game/loading.go)

// The scale sounds as it climbs, on the game's own piano: the recordings
// it needs, fetched as the page opens, each as loud as the game plays it
// (internal/sound/sound.go, decode).
// A browser lets a page sound only after a press on it: the press of «Spel
// i nettlesaren» opens this sound (index.html), or a later press does.
const sound = (globalThis.gehoerLyd ??= new (window.AudioContext || window.webkitAudioContext)({ latencyHint: globalThis.gehoerLatens ?? "playback" }));
sound.resume().catch(() => {});
for (const t of ["pointerdown", "keydown"]) addEventListener(t, () => sound.resume().catch(() => {}), { capture: true, once: true });
// a recording for each note, tuned when the game was built (piano/,
// bake-assets.sh): played as it is, never tuned while it sounds
const KEYS = NOTES.map((n) => n.midi);
const ready = new Map(); // key → { buf, gain }, once decoded
const decoded = Promise.all(KEYS.map((k) => fetch(`piano/${k}.mp3`).then((r) => r.arrayBuffer())
  .then((b) => new Promise((ok, feil) => sound.decodeAudioData(b, ok, feil)))
  .then((buf) => {
    let peak = 1e-6;
    for (let c = 0; c < buf.numberOfChannels; c++)
      for (const v of buf.getChannelData(c)) peak = Math.max(peak, Math.abs(v));
    ready.set(k, { buf, gain: 0.3 / peak });
  })
  .catch(() => {})));
// while the sound is open the scale waits for its tones (they come with the
// page, long before as a rule), never for a sound that is shut
async function soundReady() {
  await Promise.race([sound.resume().catch(() => {}), sleep(300)]); // the press may still be opening it
  if (sound.state === "running") await Promise.race([decoded, sleep(4000)]);
}
const tone = (midi) => (KEYS.includes(midi) ? { key: midi, rate: 1 } : null);
// play sounds a note now, or not at all: never late, out of step with it
function play(midi) {
  const t = tone(midi);
  const o = t && ready.get(t.key);
  if (!o || sound.state !== "running") return;
  const src = sound.createBufferSource(), g = sound.createGain();
  src.buffer = o.buf;
  src.playbackRate.value = t.rate;
  g.gain.value = o.gain;
  src.connect(g).connect(sound.destination);
  src.start();
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const frame = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));

// the thread that puffs
const worker = new Worker(new URL("./puff-worker.js", import.meta.url));
const waiting = new Map();
let nextId = 0;
worker.onmessage = ({ data: { id, px } }) => { waiting.get(id)(px); waiting.delete(id); };

// puff draws a shape with draw (in layout units) on a w × h mask at scale
// pixels a unit, has it puffed, and gives a canvas with the result.
async function puff(draw, w, h, scale, puffiness = 0.35, ink = INK) {
  const mc = document.createElement("canvas");
  mc.width = w; mc.height = h;
  const m = mc.getContext("2d", { willReadFrequently: true });
  m.setTransform(scale, 0, 0, scale, -VIEW.x * scale, -VIEW.y * scale);
  draw(m);
  const rgba = m.getImageData(0, 0, w, h).data;
  const alpha = new Uint8Array(w * h);
  for (let i = 0; i < alpha.length; i++) alpha[i] = rgba[4 * i + 3];
  const id = nextId++;
  const px = await new Promise((resolve) => {
    waiting.set(id, resolve);
    worker.postMessage({
      // the shading goes by the ink, as in the game (puffPixels): a light
      // ink is shaded both ways, a dark one lifted
      id, alpha, w, h, ink, darkTheme: ink[0] + ink[1] + ink[2] > 3 * 127,
      f0: METAL,
      depth: SPACE * scale * puffiness, r: Math.max(1, Math.round(scale * 0.6)),
    }, [alpha.buffer]);
  });
  const c = document.createElement("canvas");
  c.width = w; c.height = h;
  c.getContext("2d").putImageData(new ImageData(px, w, h), 0, 0);
  return c;
}

const glyph = (ctx, text, x, y) => {
  ctx.font = `${4 * SPACE}px Leland`; // one em is four staff spaces
  ctx.fillText(text, x, y);
};

// A part of the picture sits in a frame that can be wiped from one page:
// the frame slides one way and the picture the other way just as far, so
// the picture stays put and the frame's edge sweeps across it. Both are
// transforms, which the browser moves on its own, smoothly.
function part(box, canvas, cls) {
  const wrap = document.createElement("div"),
    counter = document.createElement("div");
  wrap.className = "frame " + (cls || "");
  counter.className = "counter";
  counter.appendChild(canvas);
  wrap.appendChild(counter);
  box.appendChild(wrap);
  return wrap;
}

// start draws the staff and clef into box. It gives show, which shows the
// notes for a share of the download, from 0 to 1, and logo, which turns the
// staff into the name once the game is ready.
export async function start(box) {
  const leland = new FontFace("Leland", "url(Leland.otf)");
  document.fonts.add(await leland.load());
  const scale = box.clientWidth * devicePixelRatio / VIEW.w;
  const w = Math.round(VIEW.w * scale), h = Math.round(VIEW.h * scale);

  // all the parts are puffed at once, the staff first; each note is ready
  // long before its turn comes
  const staff = puff((ctx) => {
    ctx.lineWidth = SPACE * 0.16;
    for (let i = 0; i < 5; i++) {
      ctx.beginPath(); ctx.moveTo(0, i * SPACE); ctx.lineTo(END, i * SPACE); ctx.stroke();
    }
    // the final barline, in Leland's own measures (engravingDefaults):
    // thin 0.18, thick 0.55, 0.37 apart, in staff spaces
    const thick = 0.55 * SPACE, thin = 0.18 * SPACE, apart = 0.37 * SPACE;
    const top = -ctx.lineWidth / 2, height = 4 * SPACE + ctx.lineWidth;
    ctx.fillRect(END - thick, top, thick, height);
    ctx.fillRect(END - thick - apart - thin, top, thin, height);
  }, w, h, scale);
  // on the G line, made bolder as the game makes it (gehorParts: five
  // times, \u00B10.07 of a space across; Sak 168)
  const clef = puff((ctx) => {
    for (const d of [-0.07, -0.035, 0, 0.035, 0.07])
      glyph(ctx, "\uE050", CLEF_X + d * SPACE, 3 * SPACE);
  }, w, h, scale);
  const tones = NOTES.map((note) => puff((ctx) => {
    if (note.acc) glyph(ctx, note.acc, note.ax, note.y);
    glyph(ctx, "\uE0A2", note.x, note.y);
  }, w, h, scale));

  const [lines, key] = await Promise.all([staff, clef]);
  const fadeIn = async (el) => { await frame(); el.classList.add("shown"); };
  const linesPart = part(box, lines, "in"), keyPart = part(box, key, "in");
  fadeIn(linesPart); fadeIn(keyPart);

  // the notes come in order, each when its share is reached and it is
  // ready, in time, each with its tone
  const notes = [];
  let want = 0, shown = 0, busy = false;
  async function more() {
    if (busy) return;
    busy = true;
    if (shown == 0) await soundReady();
    while (shown < Math.min(want, NOTES.length)) {
      const el = part(box, await tones[shown], "in tone");
      // the note and its tone together, the next one in time
      const at = performance.now();
      play(NOTES[shown].midi);
      notes.push(el);
      shown++;
      await fadeIn(el);
      await sleep(Math.max(0, STEP - (performance.now() - at)));
    }
    busy = false;
  }
  function show(share) {
    want = Math.max(want, Math.max(1, Math.floor(share * NOTES.length + 1e-9)));
    more();
  }

  // logo: one sweep turns the staff into the name. An edge runs from the
  // right end of the staff to the left: ahead of it the staff and the notes
  // still stand, behind it «ehør» already does; at the same time, with the
  // same timing, the name slides to the middle, so all of it arrives there
  // together. «ehør» is laid as the game lays its name (internal/game/fonts.go,
  // gehorParts): a staff space is half the height of the «e», the G line a
  // space above the letters' baseline (here the bottom line), and the clef
  // as far from the «e» as one letter from the next. It resolves when done.
  async function logo() {
    // Ubuntu when Union Gothic, which is licensed, is not in the build
    const union = new FontFace("Gehør Logo",
      "url(UnionGothic-Logo.ttf), url(Ubuntu-M.ttf)");
    document.fonts.add(await union.load());
    const m = document.createElement("canvas").getContext("2d");
    m.font = `${4 * SPACE}px Leland`;
    const clefMetrics = m.measureText("\uE050");
    const clefLeft = CLEF_X - clefMetrics.actualBoundingBoxLeft;
    const clefRight = CLEF_X + clefMetrics.actualBoundingBoxRight;
    m.font = `100px "Gehør Logo"`;
    const e = m.measureText("e"), hh = m.measureText("h");
    const size = 100 * (2 * SPACE / 0.97) / (e.actualBoundingBoxAscent + e.actualBoundingBoxDescent);
    const k = size / 100;
    const gap = (e.width - e.actualBoundingBoxRight - hh.actualBoundingBoxLeft) * k;
    const textX = clefRight + gap + e.actualBoundingBoxLeft * k;
    m.font = `${size}px "Gehør Logo"`;
    const textRight = textX + m.measureText("ehør").actualBoundingBoxRight;
    const name = puff((ctx) => {
      ctx.font = `${size}px "Gehør Logo"`;
      ctx.fillText("ehør", textX, 4 * SPACE); // on the bottom line
    }, w, h, scale, 0.6);
    // the tag after the name, as the game draws it (internal/game/beta.go,
    // drawCutTag): a bubble centred on the top line with the word cut out
    // of it, the whole puffed in the staff's ink as the name is, a cushion
    // 0.35 of a staff space deep
    const STAGE = "alfa";
    // its own font, loaded here: else a page without it falls back to a
    // serif (Sak 167)
    const ubuntu = new FontFace("Ubuntu M", "url(Ubuntu-M.ttf)");
    document.fonts.add(await ubuntu.load());
    m.font = `${1.1 * SPACE}px "Ubuntu M"`;
    const tagW = m.measureText(STAGE).width + 1.2 * SPACE, tagH = 1.6 * SPACE;
    const tagX = textRight + 0.6 * SPACE, tagY = -tagH / 2;
    const tagPic = puff((ctx) => {
      ctx.beginPath(); ctx.roundRect(tagX, tagY, tagW, tagH, tagH / 2); ctx.fill();
      ctx.globalCompositeOperation = "destination-out"; // the word cut out
      ctx.font = `${1.1 * SPACE}px "Ubuntu M"`;
      ctx.textAlign = "center"; ctx.textBaseline = "middle";
      ctx.fillText(STAGE, tagX + tagW / 2, 0);
    }, w, h, scale, 0.35);
    const tag = (c, pic) => {
      c.getContext("2d").drawImage(pic, 0, 0);
      return c;
    };

    // the whole scale, a moment; the notes still to come come first
    show(1);
    while (busy || shown < NOTES.length) await sleep(30);
    const namePart = part(box, tag(await name, await tagPic), "name");
    await sleep(300);
    await frame();
    for (const el of [linesPart, ...notes]) el.classList.add("away");
    namePart.classList.add("forward");
    const middle = VIEW.x + VIEW.w / 2, centre = (clefLeft + textRight) / 2;
    box.style.transform = `translateX(${((middle - centre) / VIEW.w) * 100}%)`;
    await sleep(560);
  }
  return { show, logo };
}
