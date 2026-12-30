// The loading picture: a puffy staff with a G clef, and G harmonic minor
// climbing up it as the game loads; when the game is ready, the notes still
// to come run to the top, and the staff turns into the name. Each part is rounded like a
// cushion from its edges, in metal, as the puffy name in the game
// (internal/kit/puffylogo.go); the work is done in a thread of its own
// (puff-worker.js), and every movement is a transform or a fade, which the
// browser draws smoothly however busy the page is.

// The metal follows the system's theme, as the game does: satin, as the
// name in the game (Sak 165), dark on the light paper, steel in the dark
// (F0, internal/material/metal.go)
const DARK = matchMedia("(prefers-color-scheme: dark)").matches;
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
// ms from one note to the next: at least STEP while the game loads, and just
// RUN_STEP when it is ready and the scale runs to the top. That one is
// RunStep in internal/splash/tempo.go, put in here by package-web.sh.
const STEP = 160;
const RUN_STEP = __RUN_STEP__ * 1000;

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
// page, long before as a rule), never for a sound that is shut, and never
// once the game is ready
async function soundReady(up) {
  await Promise.race([sound.resume().catch(() => {}), sleep(300)]); // the press may still be opening it
  if (sound.state === "running") await Promise.race([decoded, up, sleep(4000)]);
}
// play sounds a note now, or at a time of the sound's own clock, or not at
// all: never late, out of step with it
function play(midi, at = 0) {
  const o = ready.get(midi);
  if (!o || sound.state !== "running") return;
  const src = sound.createBufferSource(), g = sound.createGain();
  src.buffer = o.buf;
  g.gain.value = o.gain;
  src.connect(g).connect(sound.destination);
  src.start(at);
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
async function puff(draw, w, h, scale, puffiness = 0.35) {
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
      id, alpha, w, h, f0: METAL,
      depth: SPACE * scale * puffiness,
      r: Math.max(1, Math.round(scale * 0.6)),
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
// notes for a share of the loading, from 0 to 1, filesHere, which makes the
// name ready, logo, which has the scale run to its top and turns the staff
// into the name: the game is ready, and decoded, when the tones are.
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

  // The notes come in order, each with its tone, when its share is reached,
  // STEP apart at least; the last of them rings and stands for as long as
  // the loading takes. When the game is ready the rest run to the top.
  const notes = [];
  let want = 0, last = -Infinity; // the notes due, and when the last one came
  let ready = false, wake = () => {}, gameReady;
  const up = new Promise((r) => { gameReady = () => { ready = true; r(); wake(); }; });
  let climbing = null;
  async function climb() {
    await soundReady(up);
    while (!ready && notes.length < NOTES.length) {
      const wait = notes.length < want ? last + STEP - performance.now() : Infinity;
      if (wait > 0) {
        // woken by a new share, or by the game
        await new Promise((r) => {
          wake = r;
          if (wait < Infinity) setTimeout(r, wait);
        });
        continue;
      }
      const el = part(box, await tones[notes.length], "in tone");
      last = performance.now();
      play(NOTES[notes.length].midi);
      notes.push(el);
      fadeIn(el);
    }
    if (notes.length < NOTES.length) await run();
  }
  // run plays the notes still to come, RUN_STEP apart. The sound's own clock
  // keeps the tones even, however busy the page is; the notes follow it.
  async function run() {
    const from = notes.length;
    const pictures = await Promise.all(tones.slice(from));
    for (const picture of pictures) notes.push(part(box, picture, "in tone"));
    await frame(); // laid out, so that they fade in
    const now = performance.now();
    const start = Math.max(now + 10, last + RUN_STEP);
    const clock = sound.currentTime + (start - now) / 1000;
    for (let i = from; i < NOTES.length; i++)
      play(NOTES[i].midi, clock + (i - from) * RUN_STEP / 1000);
    for (let i = from; i < NOTES.length; i++) {
      last = start + (i - from) * RUN_STEP;
      const wait = last - performance.now();
      if (wait > 0) await sleep(wait);
      notes[i].classList.add("shown");
    }
  }
  function show(share) {
    want = Math.max(want, 1, Math.floor(share * NOTES.length + 1e-9));
    climbing ??= climb();
    wake();
  }

  // logo: one sweep turns the staff into the name. An edge runs from the
  // right end of the staff to the left: ahead of it the staff and the notes
  // still stand, behind it «ehør» already does; at the same time, with the
  // same timing, the name slides to the middle, so all of it arrives there
  // together (below; the name is made ready first).
  //
  // nameAndTag puffs the name and its tag. «ehør» is laid as the game lays
  // it (internal/kit/fonts.go, gehorParts): a staff space is half the height
  // of the «e», the G line a space above the letters' baseline (here the
  // bottom line), and the clef as far from the «e» as one letter from the
  // next.
  async function nameAndTag() {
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
    // the tag after the name, as the app's loading picture has it
    // (internal/splash, tagCover): a bubble centred on the top line with
    // the word cut out of it, the whole puffed in the staff's metal as the
    // name is, a cushion 0.35 of a staff space deep. The word is kit.Stage
    // (internal/kit/cuttag.go), and a test keeps the two alike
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
    const picture = await name;
    picture.getContext("2d").drawImage(await tagPic, 0, 0);
    return { picture, centre: (clefLeft + textRight) / 2 };
  }
  let named = null;
  // its fonts come when the line is free: they are not in the scale's share
  function filesHere() {
    named ??= nameAndTag();
    named.catch(() => {}); // logo tells of it
  }

  // logo runs the scale to its top, and then turns the staff into the name.
  // It resolves when done.
  async function logo() {
    filesHere();
    gameReady();
    show(0);
    await climbing;
    const { picture, centre } = await named;
    const namePart = part(box, picture, "name");
    await frame();
    await sleep(last + RUN_STEP - performance.now()); // the last note's time
    for (const el of [linesPart, ...notes]) el.classList.add("away");
    namePart.classList.add("forward");
    const middle = VIEW.x + VIEW.w / 2;
    box.style.transform = `translateX(${((middle - centre) / VIEW.w) * 100}%)`;
    await sleep(560);
  }
  return { show, filesHere, logo, decoded };
}
