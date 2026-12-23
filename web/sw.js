// Keeps the game on the device: the game's code, raylib, the fonts and the
// recordings are fetched once and then read from the browser's own store,
// with no trip to the server, until a new build is out.
//
// VERSION is the build's fingerprint (package-web.sh writes it here, and
// into index.html by way of cmd/webpage). The page itself is always fetched from the net first: when
// its fingerprint is not this one, a newer game is out, and until the new
// worker takes over every file comes straight from the net, so an old file
// is never mixed into a new game. Without net the page comes from the store
// too, and the game plays as it was.

const VERSION = "__VERSION__";
// every file of the build (package-web.sh writes the list here)
const FILES = __FILES__;
const HOME = new URL("./", self.location).pathname;
// the test version (…/gehoer/prøv/, publish-test.sh) keeps its files
// under a name of its own, so the two never clear each other's store
const PREFIX = decodeURI(HOME).includes("/prøv/") ? "gprov-" : "gehoer-";
const STORE = PREFIX + VERSION;
let outdated = false;

// the whole build is kept before this worker takes over, so it opens
// without net after the very first visit (Sak 37), and after a new build
// too: the files a page fetched while the new worker took over went to no
// store, and the old store was gone (Sak 108). If one file fails, the
// install fails, and the old worker and its store stay.
self.addEventListener("install", (e) => {
  self.skipWaiting();
  e.waitUntil(caches.open(STORE).then((l) => l.addAll(["./", ...FILES]
    .map((f) => new Request(f, { cache: "reload" })))));
});

self.addEventListener("activate", (e) => e.waitUntil((async () => {
  // the old builds' files go
  // (gehoer-topp is the top page's, web/sw-topp.js: it stays)
  for (const k of await caches.keys())
    if (k.startsWith(PREFIX) && k !== STORE && k !== "gehoer-topp")
      await caches.delete(k);
  await self.clients.claim();
})()));

self.addEventListener("fetch", (e) => {
  const req = e.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin || !url.pathname.startsWith(HOME)) return; // the progress server, and the rest of the site
  if (req.mode === "navigate") return e.respondWith(page(req));
  if (outdated) return; // a newer game is out: straight from the net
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

async function page(req) {
  try {
    const res = await quickFetch(req, { cache: "no-cache" });
    if (res.ok) {
      const m = (await res.clone().text()).match(/name="gehoer-versjon" content="([^"]+)"/);
      outdated = !!m && m[1] !== VERSION;
      if (outdated) self.registration.update();
      else await (await caches.open(STORE)).put(new URL("./", self.location).href, res.clone());
    }
    return res;
  } catch {
    return (await caches.match(new URL("./", self.location).href)) ?? Response.error();
  }
}

// stored answers from the store, and fetches and keeps what it lacks.
async function stored(req) {
  const store = await caches.open(STORE);
  // the whole address, ?v= too: an old worker woken again has forgotten
  // that a newer game is out, and must not give its files to the new
  // page (Sak 108)
  const have = await store.match(req);
  if (have) return have;
  const res = await fetch(req);
  if (res.status === 200) store.put(req, res.clone()).catch(() => {}); // a full store: then from the net next time too
  return res;
}
