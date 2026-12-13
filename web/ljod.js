// The game's sound in the browser (internal/sound/clip_js.go): the browser decodes
// the recordings and mixes them on a thread of its own, and a sound starts
// the moment the game asks for it. It plays on the sound the press of «Spel»
// opened (index.html), which the loading picture plays on too (loading.js).

const lyd = (globalThis.gehoerLyd ??= new (window.AudioContext || window.webkitAudioContext)({ latencyHint: globalThis.gehoerLatens ?? "playback" }));
// a browser may shut the sound while the page is away (Safari also when the
// Mac sleeps: «suspended» or «interrupted»); a press, a key, or the page
// coming back opens it again, and so does each sound asked for
const vekk = () => { if (lyd.state !== "running" && lyd.state !== "closed") lyd.resume().catch(() => {}); };
for (const t of ["pointerdown", "pointerup", "keydown", "touchend"])
  addEventListener(t, vekk, { capture: true });
addEventListener("focus", vekk);
addEventListener("pageshow", vekk);
document.addEventListener("visibilitychange", () => { if (!document.hidden) vekk(); });

// every sound goes through one limiter: four tones and a tail of the last
// add up past full scale, and a clipped sum crackles
const ut = lyd.createDynamicsCompressor();
ut.threshold.value = -3; // dB: one or two tones pass untouched
ut.knee.value = 0;
ut.ratio.value = 20;
ut.attack.value = 0.002;
ut.release.value = 0.1;
ut.connect(lyd.destination); // without it, much worse (tried 2026-12-11)

const fetched = new Map(); // name → its bytes, fetched ahead (hent)
// The piano comes with a recording for every semitone (bake-assets.sh),
// so every tone plays at rate 1: one at another rate is resampled live on
// the sound thread, which Firefox cannot always keep up with, and crackles.
// The piano is decoded one at a time, in a queue: sixty at once, as the
// game starts, took every core while the browser was still compiling the
// game. A tone the game asks for (a question's, spel) goes to the front:
// waiting at the back it came late, nearly on top of the next one.
const kø = []; // { name, b: its bytes' promise, ok: hands its buffer on }
let avkodar = false; // one being decoded now
function nesteAvkoding() {
  if (avkodar || kø.length === 0) return;
  // not while something sounds, unless it is wanted now (fram): decoding
  // beside it starved the sound thread, which crackled (Sak 100)
  if (sounding.size > 0 && !kø[0].no) {
    setTimeout(nesteAvkoding, 250);
    return;
  }
  avkodar = true;
  const j = kø.shift();
  avkod(j.name, j.b).then(j.ok).finally(() => {
    avkodar = false;
    nesteAvkoding();
  });
}
// fram moves the piano recording name to the front of the queue
function fram(name) {
  const i = kø.findIndex((j) => j.name === name);
  if (i < 0) return;
  const [j] = kø.splice(i, 1);
  j.no = true; // wanted now: decoded even while something sounds
  kø.unshift(j);
  nesteAvkoding();
}
// avkod decodes the bytes b of name; null if they would not decode
const avkod = (name, b) => b
  .then((b) => new Promise((ok, feil) => lyd.decodeAudioData(b, ok, feil)))
  .then((buf) => {
    decoded.set(name, buf);
    fetched.delete(name);
    return buf;
  })
  .catch(() => null);
const decoding = new Map(); // name → the promise of its AudioBuffer, null if it would not decode
const decoded = new Map(); // name → its AudioBuffer, once decoded
const sounding = new Map(); // number → { src, gain }, or { waiting: true } until decoded
let next = 1;

// a recording not built into the game is at its path without «assets/»
const fetchBytes = (name) => fetched.get(name)
  ?? fetch("./" + name.replace(/^assets\//, "")).then((r) => r.ok ? r.arrayBuffer() : Promise.reject());

// start sounds a buffer at the sound clock's time when (now if passed):
// planned on the sound's own clock, a tone starts on the sample, not on the
// next frame of the game
function start(id, buf, rate, volume, when, name) {
  const src = lyd.createBufferSource(), gain = lyd.createGain();
  src.buffer = buf;
  src.playbackRate.value = rate;
  gain.gain.value = volume;
  src.connect(gain).connect(ut);
  src.onended = () => sounding.delete(id);
  src.start(Math.max(when, lyd.currentTime));
  sounding.set(id, { src, gain });
}

globalThis.gehoerLjod = {
  // last has the recording decoded: from its bytes, or fetched
  last(name, bytes) {
    if (decoding.has(name)) return fram(name); // wanted now: to the front
    const b = bytes ? Promise.resolve(bytes.buffer) : fetchBytes(name);
    // the voice goes past the piano's queue: a line waiting behind it came
    // late, cut short
    if (!name.startsWith("assets/piano/")) {
      decoding.set(name, avkod(name, b));
      return;
    }
    decoding.set(name, new Promise((ok) => kø.push({ name, b, ok })));
    nesteAvkoding();
  },
  // fram has a recording still queued decoded next (a question's tones,
  // asked for as the question is made: internal/sound/player_js.go, Load)
  fram,
  // spel starts a recording at a rate and volume, delay seconds from now
  // on the sound's clock, and gives its number; one still being decoded
  // starts the moment it is, if that is later
  spel(name, rate, volume, delay = 0) {
    vekk();
    const id = next++;
    const when = lyd.currentTime + delay;
    const buf = decoded.get(name);
    if (buf) {
      start(id, buf, rate, volume, when, name);
    } else if (decoding.has(name)) {
      fram(name); // still queued: next
      const s = { waiting: true };
      sounding.set(id, s);
      decoding.get(name).then((buf) => {
        if (buf && sounding.get(id) === s) start(id, buf, rate, volume, when, name);
        else sounding.delete(id);
      });
    }
    return id;
  },
  // stogg silences a sounding over fade seconds: cut off at once, it pops
  stogg(id, fade) {
    const s = sounding.get(id);
    sounding.delete(id);
    if (!s?.src) return;
    const t = lyd.currentTime, end = t + Math.max(fade, 0.005);
    s.gain.gain.setValueAtTime(s.gain.gain.value, t);
    s.gain.gain.linearRampToValueAtTime(0, end);
    s.src.stop(end);
  },
  // hent fetches recordings ahead, a few at a time, so each is here when
  // it is first said; they are decoded only then
  async hent(names) {
    let i = 0;
    const worker = async () => {
      while (i < names.length) {
        const name = names[i++];
        if (fetched.has(name) || decoding.has(name)) continue;
        const p = fetchBytes(name);
        fetched.set(name, p);
        await p.catch(() => fetched.delete(name));
      }
    };
    await Promise.all([worker(), worker(), worker(), worker()]);
  },
};
