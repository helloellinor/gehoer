// Fills the device's copy of the game, so that it opens without net. The
// page does it while the game runs: a browser stops a worker's install
// after a minute, and on a slow line the copy was never whole (Sak 400).
//
// Cut off, by a closed page or a lost net, it goes on where it was. Each
// file is known by its sum, so one of another build is never kept, and one
// that an older copy has is taken from there. The copy is whole when every
// file is in it; only then does the new worker (sw.js) take over, and the
// old copy goes. package-web.sh writes the build and its files in here.

const V = "__V__";
// every file of the build but the page itself, and the start of its SHA-256
const FILES = __FILES__;
const HERE = new URL("./", import.meta.url).href;
// as sw.js names them
const STORE = (decodeURI(HERE).includes("/prøv/") ? "gprov-" : "gehoer-") + V;
const NO_ANSWER = 180000; // ms, then a file is asked for again
const WHOLE = HERE + "whole"; // in the copy: what a whole one has

const sleep = (ms) => new Promise((done) => setTimeout(done, ms));
const url = (file) => new URL(file, HERE).href;

// wanted are the files to play in a language: its voice, and no other's
const wanted = (lang) => Object.keys(FILES).filter((f) => {
  const voice = f.match(/^\.\/stemme\/(.*\.mp3)$/);
  return !voice || gehoerVoiceOf(voice[1], lang);
});

// lacking are those of the files that the copy does not have.
async function lacking(files) {
  const store = await caches.open(STORE);
  const have = new Set((await store.keys()).map((r) => r.url));
  return files.filter((f) => !have.has(url(f)));
}

// right tells whether an answer is the file of this very build.
async function right(file, res) {
  if (res?.status !== 200) return false;
  const sum = await crypto.subtle.digest("SHA-256",
    await res.clone().arrayBuffer());
  return [...new Uint8Array(sum)].map((b) => b.toString(16)
    .padStart(2, "0")).join("").startsWith(FILES[file]);
}

// fromOlder finds a file that has not changed since an older copy.
async function fromOlder(file) {
  for (const name of await caches.keys()) {
    if (name === STORE) continue;
    const res = await (await caches.open(name))
      .match(url(file), { ignoreSearch: true });
    if (res && await right(file, res)) return res;
  }
}

// fromNet fetches a file, after all the game itself asks for. What the
// browser has already will do; else past every store, an old worker's too.
async function fromNet(file) {
  const begun = performance.now();
  const ask = (address, cache) => fetch(address, { cache, priority: "low",
    signal: AbortSignal.timeout?.(NO_ANSWER) });
  try {
    let res = await ask(url(file), "force-cache");
    if (await right(file, res)) return res;
    res = await ask(url(file.split("?")[0]) + "?v=" + V, "reload");
    if (await right(file, res)) return res;
  } finally {
    // the line is free at least half the time
    await sleep(Math.min(performance.now() - begun, 3000));
  }
}

// page is the page itself, when the server still has this build.
async function page() {
  const res = await fetch(HERE + "?v=" + V, { cache: "no-cache" });
  const text = await res.clone().text();
  return res.ok && text.includes(`name="gehoer-versjon" content="${V}"`) &&
    res;
}

// fill keeps what the copy lacks, one file at a time, and tells whether it
// is whole; not when another language is chosen, or a newer build is out.
async function fill() {
  const lang = gehoerSpraak(), files = wanted(lang);
  let wait = 5000;
  for (let left; (left = await lacking(files)).length;)
    for (const file of left) {
      await globalThis.gehoerVoice; // the game's own are fetched first
      if (gehoerSpraak() !== lang) return false;
      try {
        const res = await fromOlder(file) ?? await fromNet(file);
        if (!res) throw new Error(file + " is of another build");
        await (await caches.open(STORE)).put(url(file), res);
        wait = 5000;
      } catch (e) {
        if (e.name === "QuotaExceededError") return false;
        await sleep(wait); // no net: longer each time, a minute at most
        wait = Math.min(2 * wait, 60000);
        if (await page().catch(() => true) === false) return false;
        break;
      }
    }
  const now = await page();
  if (!now) return false;
  const store = await caches.open(STORE);
  await store.put(HERE, now);
  if ((await lacking(files)).length) return fill(); // an old worker cleared it
  await store.put(WHOLE, Response.json([HERE, ...files.map(url)]));
  return true;
}

// takeOver has the worker of this build come: it takes only a whole copy.
async function takeOver() {
  const workers = navigator.serviceWorker;
  const kept = await workers.register("./sw.js");
  // refused while a quick install is under way: then none is needed
  if (!kept.installing) await kept.update().catch(() => {});
  // the top page above (the link people share) without net too (Sak 34)
  if (location.pathname.endsWith("/spel/"))
    await workers.register("../sw-topp.js", { scope: "../" });
}

// keep fills the copy, once more when the language is changed meanwhile.
// Of two pages open one does it; the next game tries again after a fault.
let busy = false, again = false;
export async function keep() {
  again = true;
  if (busy) return;
  busy = true;
  const work = async (mine) => {
    while (mine && again) {
      again = false;
      if (!await fill()) continue;
      await takeOver().catch(() => sleep(5000).then(takeOver));
    }
  };
  try {
    if (navigator.locks)
      await navigator.locks.request(STORE, { ifAvailable: true }, work);
    else await work(true);
  } catch {} finally { busy = false; }
}
addEventListener("gehoer-voice", keep); // another language (platform.js)
