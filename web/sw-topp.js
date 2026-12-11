// Keeps the top page (…/gehoer/, the link people share) on the device, so
// it opens without net too: it only sends on to spel/, which the game's own
// worker (spel/sw.js) keeps. The game page registers this one
// (web/index.html), and publiser-nett.sh puts it beside the top page.
// The page is fetched from the net first, and kept; without net it comes
// from the store (Sak 34).

const LAGER = "gehoer-topp";
const TOPP = new URL("./", self.location).href;

self.addEventListener("install", (e) => {
  self.skipWaiting();
  e.waitUntil(caches.open(LAGER).then((l) => l.add(TOPP)).catch(() => {}));
});
self.addEventListener("activate", (e) => e.waitUntil(self.clients.claim()));

// gives up on the net after a few seconds, or at once without net: behind
// a VPN a dead net never answers (Sak 39; as snøggHent in spel/sw.js)
function snøggHent(req, opt, ms = 3500) {
  // «no net» only shortens the wait: Firefox kept saying it (Sak 114)
  if (self.navigator?.onLine === false) ms = 1000;
  return new Promise((ok, feil) => {
    const t = setTimeout(() => feil(new Error("tidsavbrot")), ms);
    fetch(req, opt).then((s) => { clearTimeout(t); ok(s); }, (e) => { clearTimeout(t); feil(e); });
  });
}

self.addEventListener("fetch", (e) => {
  const req = e.request;
  if (req.method !== "GET" || req.mode !== "navigate") return;
  const url = new URL(req.url);
  if (url.origin + url.pathname !== TOPP && url.origin + url.pathname !== TOPP + "index.html") return;
  e.respondWith((async () => {
    try {
      const svar = await snøggHent(req, { cache: "no-cache" });
      if (svar.ok) await (await caches.open(LAGER)).put(TOPP, svar.clone());
      return svar;
    } catch {
      return (await caches.match(TOPP)) ?? Response.error();
    }
  })());
});
