// Starts Gehør built with TinyGo and Emscripten (package-tinyweb.sh),
// from the same page as the other web build (web/index.html, made into
// this build's page by cmd/tinyside): the program and its files are
// fetched with the loading picture's scale following (lasting.js), and
// the picture goes when the game has drawn its first frame.

import { start } from "./lasting.js";

const V = "__V__"; // the build's name, so a browser never runs an old one
const canvas = document.getElementById("canvas");

// the scale climbs with the bytes of both downloads together
let show = null, share = 0;
// begun as the page opened (index.html); here, if it was not
const lasting = globalThis.gehoerLasting ??
  start(document.getElementById("skala"));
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

// fetched reads a file whole, counting the bytes as they come.
async function fetched(url, name, guess) {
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
  return new Response(counted).arrayBuffer();
}

// fingers get the phone's layout, as on Android; mouse and keys the Mac's
const dir = matchMedia("(pointer: coarse)").matches ? "finger/" : "mus/";
const [wasm, data] = await Promise.all([
  fetched(dir + "index.wasm?v=" + V, "spel", 2e6),
  // the fonts, the pictures and the recordings: the same for both
  fetched("index.data?v=" + V, "filer", 17e6),
]);

// Ask the browser to keep the saved progress (localStorage) even when it
// clears space; Safari otherwise drops it after a week without a visit.
navigator.storage?.persist?.();

globalThis.Module = {
  canvas,
  wasmBinary: new Uint8Array(wasm),
  getPreloadedPackage: () => data,
  // the sound's thread fetches the program's own files by this too:
  // by the build's name, as they are kept on the device (sw.js)
  locateFile: (f) => dir + f + (/\.(js|wasm)$/.test(f) ? "?v=" + V : ""),
  // the game calls this after its first frame (tinyweb.c)
  gehoerKlar: async () => {
    show?.(1);
    await (await lasting).logo(); // the staff turns into the name
    globalThis.gehoerVisSpel(); // the button on a phone, else straight in
  },
};
const s = document.createElement("script");
s.src = dir + "index.js?v=" + V;
document.body.appendChild(s);
