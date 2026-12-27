// Keeps the game on the device: the game's code, raylib, the fonts and the
// recordings are fetched once and then read from the browser's own store,
// with no trip to the server, until a new build is out.
//
// VERSION is the build's fingerprint (package-web.sh writes it here, and
// into index.html by way of cmd/webpage). The page itself is always fetched
// from the net first: when its fingerprint is not this one, a newer game is
// out, and until the new worker takes over every file comes straight from
// the net, so an old file is never mixed into a new game. Without net the
// page comes from the store too, and the game plays as it was.
// The page fills the store while its game runs (keep.js).

const VERSION = "__VERSION__";
const PAGE = new URL("./", self.location).href;
const HOME = new URL(PAGE).pathname;
// the test version (…/gehoer/prøv/, publish-test.sh) keeps its files
// under a name of its own, so the two never clear each other's store
const PREFIX = decodeURI(HOME).includes("/prøv/") ? "gprov-" : "gehoer-";
const STORE = PREFIX + VERSION;
// the build each open page is of, by the page's id. One of a newer build may
// still ask for files while this build's is opened without net: what one
// page asks for says nothing of another.
const builds = new Map();
const isOf = (id, build) => { if (id) builds.set(id, build); };

// a page asks whether this is a worker that would hang it (index.html,
// oldWorkerDone): one that answers is not
self.addEventListener("message", (e) => e.ports[0]?.postMessage(true));

// This worker takes over only when the page has filled its store, so the
// game opens without net after a new build too, and until then the old
// worker and its store stay (Sak 108). It fetches nothing itself: a
// browser stops an install after a minute (Sak 400).
self.addEventListener("install", (e) => e.waitUntil((async () => {
  if (!await whole()) throw new Error("the copy is not whole yet");
  self.skipWaiting();
})()));

// whole tells whether every file that the page has listed is in the store.
async function whole() {
  if (!await caches.has(STORE)) return false;
  const store = await caches.open(STORE);
  const list = await store.match(PAGE + "whole");
  if (!list) return false;
  const have = new Set((await store.keys()).map((r) => r.url));
  return (await list.json()).every((url) => have.has(url));
}

// versionOf reads the build's fingerprint in a page; the teacher's has none
const versionOf = async (res) => (await res.clone().text())
  .match(/name="gehoer-versjon" content="([^"]+)"/)?.[1];

// No clients.claim(): with a game running it hung for good (Sak 396).
self.addEventListener("activate", (e) => e.waitUntil((async () => {
  // the old builds' files go
  // (gehoer-topp is the top page's, web/sw-topp.js: it stays)
  for (const k of await caches.keys())
    if (k.startsWith(PREFIX) && k !== STORE && k !== "gehoer-topp")
      await caches.delete(k);
})()));

self.addEventListener("fetch", (e) => {
  const req = e.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  // the progress server, and the rest of the site
  if (url.origin !== self.location.origin ||
    !url.pathname.startsWith(HOME)) return;
  if (req.mode === "navigate")
    return e.respondWith(page(req, e.resultingClientId));
  // a worker woken again has forgotten the newer page it gave (Sak 108)
  const v = url.searchParams.get("v");
  if (v) isOf(e.clientId, v);
  // for a page of a newer build: straight from the net
  if ((v ?? builds.get(e.clientId) ?? VERSION) !== VERSION) return;
  e.respondWith(stored(req));
});

// page fetches the page from the net, and from the store without net.
// quickFetch fetches, but gives up after a few seconds, or at once when the
// device says it has no net: behind a VPN (Tailscale on the phone) a dead
// net never answers, and Chrome waited on a white page (Sak 39)
function quickFetch(req, opt, ms = 3500) {
  // «no net» from the browser only shortens the wait: Firefox on Android
  // kept saying it after the net was back, and the page never updated
  // (Sak 114)
  if (self.navigator?.onLine === false) ms = 1000;
  return new Promise((ok, feil) => {
    const t = setTimeout(() => feil(new Error("tidsavbrot")), ms);
    fetch(req, opt).then((s) => { clearTimeout(t); ok(s); }, (e) => { clearTimeout(t); feil(e); });
  });
}

async function page(req, id) {
  try {
    const res = await quickFetch(req, { cache: "no-cache" });
    const v = res.ok && await versionOf(res);
    if (v) {
      isOf(id, v); // of another build: keepGame has its worker come
      if (v === VERSION)
        await (await caches.open(STORE)).put(PAGE, res.clone());
    }
    return res;
  } catch {
    isOf(id, VERSION); // the page below
    const store = await caches.open(STORE);
    return (await store.match(PAGE)) ?? Response.error();
  }
}

// stored answers from the store, else from the net. Only the page puts
// files there, each of them proven to be of this build (keep.js).
const stored = async (req) =>
  await (await caches.open(STORE)).match(req) ?? fetch(req);
