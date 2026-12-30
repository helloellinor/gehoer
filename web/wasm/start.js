// Starts Gehør built with TinyGo and Emscripten (build-wasm.sh),
// from the way in (web/index.html, made into the published page by
// cmd/webpage): the program and its files are
// fetched with the loading picture's scale following (loading.js), and
// the picture goes when the game has drawn its first frame.

import { start } from "./loading.js";
import * as funnel from "./funnel.js"; // where players stop (Sak 240)

const V = "__V__"; // the build's name, so a browser never runs an old one
const canvas = document.getElementById("canvas");

// The scale climbs with the loading: the bytes of both downloads together
// are the first six of its eight notes, the program set up is the seventh,
// and the last one is the game itself, ready.
const FILES = 6 / 8, SET_UP = 7 / 8;
let show = null, share = 0;
// begun as the page opened (index.html); here, if it was not
const lasting = globalThis.gehoerLasting ??
  start(document.getElementById("scale"));
// a picture that cannot be drawn does not hold the game up (gameReady)
lasting.then((l) => { show = l.show; show(share); }).catch(() => {});
const sizes = {}, loaded = {};
function progress(name, got, total) {
  loaded[name] = got;
  sizes[name] = total;
  const all = Object.values(sizes).reduce((a, b) => a + b, 0);
  const done = Object.values(loaded).reduce((a, b) => a + b, 0);
  if (all > 0) share = Math.min(1, done / all) * FILES;
  show?.(share);
}

const LONGEST = 6000; // ms the picture may take when the game is ready

// each file unpacked (package-web.sh): Content-Length tells the packed size
const SIZES = __SIZES__;

// fetched asks for a file, and counts its bytes, unpacked, as they come.
async function fetched(file) {
  progress(file, 0, SIZES[file]);
  const res = await fetch(file + "?v=" + V);
  if (!res.ok) throw new Error(file + ": " + res.status);
  (async () => {
    const reader = res.clone().body.getReader();
    for (let got = 0, r; !(r = await reader.read()).done;)
      progress(file, got += r.value.length, SIZES[file]);
  })().catch(() => {}); // the game's own reading tells of it
  return res;
}

// compiled makes the program ready while it arrives, where that can be done
async function compiled(res) {
  if (!WebAssembly.compileStreaming ||
    res.headers.get("Content-Type") !== "application/wasm")
    return WebAssembly.compile(await res.arrayBuffer());
  return WebAssembly.compileStreaming(res);
}

// fingers get the phone's layout, as on Android; mouse and keys the Mac's
const dir = matchMedia("(pointer: coarse)").matches ? "finger/" : "mus/";
funnel.setup(dir.slice(0, -1), V);
const script = dir + "index.js?v=" + V;
// the page may have asked for it already (index.html, fetchAhead)
if (!document.querySelector(`link[href="${script}"]`)) {
  const ahead = document.createElement("link");
  Object.assign(ahead, { rel: "preload", as: "script", href: script });
  document.head.append(ahead);
}
const [wasm, data] = await Promise.all([
  fetched(dir + "index.wasm").then(compiled),
  // the fonts and the pictures: the same for both (the voice comes
  // after the game has started, web/wasm/platform.js)
  fetched("index.data").then((res) => res.arrayBuffer()),
]);

// the name, while the game starts
lasting.then((l) => l.filesHere()).catch(() => {});
// the game reads what is saved from here on, and nobody else may put
// anything there. Not here yet, account.js finds that out as it comes.
// It asks no server, and is not waited for
await globalThis.gehoerBegin?.();
globalThis.gehoerSpelar = true;
dispatchEvent(new Event("gehoer-spel"));

// Ask the browser to keep the saved progress (localStorage) even when it
// clears space; Safari otherwise drops it after a week without a visit.
navigator.storage?.persist?.();

// the game copies what is saved the first time a build starts
// (internal/game/saved.go)
globalThis.gehoerBuild = parseInt(V.slice(0, 7), 16) || 0;

globalThis.Module = {
  canvas,
  instantiateWasm: (imports, done) => {
    WebAssembly.instantiate(wasm, imports).then((made) => {
      show?.(SET_UP);
      done(made, wasm);
    });
    return {};
  },
  getPreloadedPackage: () => data,
  // the sound's thread fetches the program's own files by this too:
  // by the build's name, as they are kept on the device (sw.js)
  locateFile: (f) => dir + f + (/\.(js|wasm)$/.test(f) ? "?v=" + V : ""),
  // the game calls this after its first frame (glue.c)
  gameReady: async () => {
    funnel.markLoadDone();
    // the rest of the scale, and the staff turns into the name; a font that
    // fails, or never answers, does not hold the game up (Sak 400)
    await Promise.race([lasting.then((l) => l.logo()).catch(() => {}),
      new Promise((done) => setTimeout(done, LONGEST))]);
    globalThis.gehoerVisSpel(); // the button on a phone, else straight in
  },
};
const s = document.createElement("script");
s.src = script;
document.body.appendChild(s);
