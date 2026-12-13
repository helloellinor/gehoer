// Starts Gehør: fetches raylib and the game (both gzipped, with the loading
// bar following), then the voice in the background once the game runs.

import Module from "./rl/raylib.js";
import { Runtime } from "./runtime.js";
import { start } from "./loading.js";
import "./ljod.js";

// what the build measured of every recording (cmd/measureaudio), which the
// game reads as it starts (internal/sound/clip_js.go)
const measured = fetch("./ljodmaal.json").then((r) => r.json()).catch(() => ({})); // without it, no sound

// the game has no use for a game controller, and raylib asks the browser
// for them every frame
navigator.getGamepads = () => [];

const canvas = document.getElementById("canvas");
// A right click, or a click with Ctrl, is the game's: counted as the button
// goes down, for the game to take each frame (cmd/gehoer/main_web_mouse.go); Safari does
// not hand raylib the right button. The browser's menu is stopped where the
// page is let: an extension can take the menu's event before the page has
// it (Proton Pass in Safari does), and then the menu comes all the same.
globalThis.gehoerHogreklikk = 0;

// The back gesture, and the browser's back button: while the game is past
// its home screen, one step of the history is its own (game.WantBack);
// going back takes that step, and the game goes back a screen (game.Back,
// cmd/gehoer/main_web.go). Home again by its own button, the game takes the step back
// itself, so the next back leaves the page.
let historyStep = false, ownBack = false;
globalThis.gehoerTilbake = 0;
globalThis.gehoerVilTilbake = (want) => {
  if (want && !historyStep) {
    history.pushState({ gehoer: true }, "");
    historyStep = true;
  } else if (!want && historyStep) {
    historyStep = false;
    ownBack = true;
    history.back();
  }
};
addEventListener("popstate", () => {
  if (ownBack) { ownBack = false; return; }
  if (historyStep) { historyStep = false; globalThis.gehoerTilbake++; }
});

// A back in full screen also takes the page out of it (Android's browsers
// do that first), and a page may go into full screen only on a touch. So
// when full screen ends (on a phone only a back, or going to another app,
// does that) the next touch takes the game back into it. The page answers
// no when raylib asks about full screen (index.html); the browser's own
// answer is asked here.
const fullscreenElement = Object.getOwnPropertyDescriptor(Document.prototype, "fullscreenElement")?.get
  ?? Object.getOwnPropertyDescriptor(Document.prototype, "webkitFullscreenElement")?.get;
const isFull = () => !!fullscreenElement?.call(document);
let full = isFull(), refull = false;
addEventListener("resize", () => {
  const now = isFull();
  if (full && !now) refull = true;
  full = now;
});
for (const t of ["touchend", "click"])
  addEventListener(t, () => {
    if (!refull) return;
    refull = false;
    if (!isFull()) document.documentElement.requestFullscreen?.({ navigationUI: "hide" }).catch(() => {});
  }, { capture: true });
addEventListener("mousedown", (e) => {
  if (e.button === 2 || (e.button === 0 && e.ctrlKey)) globalThis.gehoerHogreklikk++;
}, { capture: true });
addEventListener("contextmenu", (e) => e.preventDefault(), { capture: true });
// every press, key, move and resize: the game draws every frame for a
// while after one (internal/game/loop_js.go)
globalThis.gehoerInndata = 0;
for (const t of ["pointerdown", "pointerup", "pointermove", "keydown",
  "keyup", "wheel", "touchstart", "touchmove", "touchend", "resize",
  "focus", "blur", "visibilitychange"])
  addEventListener(t, () => { globalThis.gehoerInndata++; vekk(); },
    { capture: true });

// Sleep: a resting game (gehoerSov, internal/game/loop_js.go) asks for its next
// frame only after SJEKK ms, or at once on a press, a key or a new size.
// Each frame crosses into Go; 90 a second cost the phone's main thread
// a third of its work while nothing moved (Sak 95).
const SJEKK = 100;
let ventar = null, sovTid = 0;
globalThis.gehoerNesteRamme = (cb) => {
  if (!globalThis.gehoerSov) return requestAnimationFrame(cb);
  ventar = cb;
  sovTid = setTimeout(vekk, SJEKK);
};
function vekk() {
  if (!ventar) return;
  clearTimeout(sovTid);
  const cb = ventar;
  ventar = null;
  requestAnimationFrame(cb);
}

// the scale climbs with the bytes of both downloads together (loading.js)
let show = null, share = 0;
// begun as the page opened (index.html); here, if it was not
const lasting = globalThis.gehoerLasting ?? start(document.getElementById("scale"));
lasting.then((l) => { show = l.show; show(share); });
const sizes = {}, loaded = {};
function progress(name, got, total) {
  loaded[name] = got;
  sizes[name] = total;
  const all = Object.values(sizes).reduce((a, b) => a + b, 0);
  const done = Object.values(loaded).reduce((a, b) => a + b, 0);
  if (all > 0) share = Math.min(1, done / all);
  show?.(share);
}

// fetchGz fetches a gzipped file and unpacks it, reporting progress.
async function fetchGz(url, name, guess) {
  return (await streamGz(url, name, guess)).arrayBuffer();
}

// compileGz compiles a gzipped wasm file while it is still coming in:
// Firefox compiles each part as it arrives, not all of it at the end
async function compileGz(url, name, guess) {
  const res = await streamGz(url, name, guess);
  if (!WebAssembly.compileStreaming) {
    return WebAssembly.compile(await res.arrayBuffer());
  }
  return WebAssembly.compileStreaming(new Response(res.body,
    { headers: { "Content-Type": "application/wasm" } }));
}

// streamGz fetches a gzipped file as an unpacked Response, counting the
// bytes as they come.
async function streamGz(url, name, guess) {
  const res = await fetch(url);
  const total = +res.headers.get("Content-Length") || guess;
  progress(name, 0, total);
  let got = 0;
  const counted = res.body.pipeThrough(new TransformStream({
    transform(chunk, ctl) {
      got += chunk.length;
      progress(name, got, total);
      ctl.enqueue(chunk);
    },
  }));
  // a server that marks it gzip-encoded has the browser unpack it already
  const packed = !/gzip/.test(res.headers.get("Content-Encoding") || "");
  return new Response(packed
    ? counted.pipeThrough(new DecompressionStream("gzip")) : counted);
}

const [raylibWasm, gameWasm] = await Promise.all([
  fetchGz("./rl/raylib.wasm.gz", "raylib", 450e3),
  // fingers get the phone's layout, as on Android; mouse and keys the Mac's
  matchMedia("(pointer: coarse)").matches
    ? compileGz("./main-touch.wasm.gz", "spel", 3e6)
    : compileGz("./main.wasm.gz", "spel", 3e6),
]);

const raylib = await Module({ canvas, wasmBinary: new Uint8Array(raylibWasm) });

const go = new Go();
go.importObject.raylib = raylib;
go.importObject.globalThis = globalThis;
globalThis.raylib = raylib;
globalThis.mod = raylib; // the name the bindings look for

const runtime = new Runtime();
Object.assign(go.importObject.gojs, {
  CStringFromGoString: runtime.CStringFromGoString.bind(runtime),
  CStringGetLength: runtime.CStringGetLength.bind(runtime),
  CStringArrayGetLength: runtime.CStringArrayGetLength.bind(runtime),
  CopyToC: runtime.CopyToC.bind(runtime),
  CopyToGo: runtime.CopyToGo.bind(runtime),
  Alert: runtime.Alert.bind(runtime),
});

// The game calls this after its first frame.
globalThis.gehoerKlar = async () => {
  show?.(1);
  await (await lasting).logo(); // the staff turns into the name
  globalThis.gehoerVisSpel(); // the button on a phone, else straight in
  fetchVoice();
};

// fetchVoice fetches the recorded voice ahead (web/ljod.js), so each line
// is here when it is first said.
async function fetchVoice() {
  const names = Object.keys(globalThis.gehoerLjodmaal).filter((n) => n.startsWith("assets/stemme/"));
  await gehoerLjod.hent(names);
}

// Ask the browser to keep the saved progress (localStorage) even when it
// clears space; Safari otherwise drops it after a week without a visit.
navigator.storage?.persist?.();

globalThis.gehoerLjodmaal = await measured;
// a compiled module gives the instance itself, not { instance }
const instance = await WebAssembly.instantiate(gameWasm, go.importObject);
globalThis.goInstance = instance;
go.run(instance);
