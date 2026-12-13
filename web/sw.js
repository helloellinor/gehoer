// Keeps the game on the device: the game's code, raylib, the fonts and the
// recordings are fetched once and then read from the browser's own store,
// with no trip to the server, until a new build is out.
//
// VERSJON is the build's fingerprint (package-web.sh writes it here and into
// index.html). The page itself is always fetched from the net first: when
// its fingerprint is not this one, a newer game is out, and until the new
// worker takes over every file comes straight from the net, so an old file
// is never mixed into a new game. Without net the page comes from the store
// too, and the game plays as it was.

const VERSJON = "__VERSJON__";
// every file of the build (package-web.sh writes the list here)
const FILER = __FILER__;
const HEIM = new URL("./", self.location).pathname;
// the test version (…/gehoer/prøv/, publiser-nett.sh) keeps its files
// under a name of its own, so the two never clear each other's store
// and so does the build with TinyGo (…/tinyweb/, publiser-tinyweb.sh)
const FORSTAV = decodeURI(HEIM).includes("/tinyweb/") ? "gtiny-"
  : decodeURI(HEIM).includes("/prøv/") ? "gprov-" : "gehoer-";
const LAGER = FORSTAV + VERSJON;
let utdatert = false;

// the whole build is kept before this worker takes over, so it opens
// without net after the very first visit (Sak 37), and after a new build
// too: the files a page fetched while the new worker took over went to no
// store, and the old store was gone (Sak 108). If one file fails, the
// install fails, and the old worker and its store stay.
self.addEventListener("install", (e) => {
  self.skipWaiting();
  e.waitUntil(caches.open(LAGER).then((l) => l.addAll(["./", ...FILER]
    .map((f) => new Request(f, { cache: "reload" })))));
});

self.addEventListener("activate", (e) => e.waitUntil((async () => {
  // the old builds' files go
  // (gehoer-topp is the top page's, web/sw-topp.js: it stays)
  for (const k of await caches.keys())
    if (k.startsWith(FORSTAV) && k !== LAGER && k !== "gehoer-topp")
      await caches.delete(k);
  await self.clients.claim();
})()));

self.addEventListener("fetch", (e) => {
  const req = e.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin || !url.pathname.startsWith(HEIM)) return; // the progress server, and the rest of the site
  if (req.mode === "navigate") return e.respondWith(side(req));
  if (utdatert) return; // a newer game is out: straight from the net
  e.respondWith(lagra(req));
});

// side fetches the page from the net, and from the store without net.
// snøggHent fetches, but gives up after a few seconds, or at once when the
// device says it has no net: behind a VPN (Tailscale on the phone) a dead
// net never answers, and Chrome waited on a white page (Sak 39)
function snøggHent(req, opt, ms = 3500) {
  // «no net» from the browser only shortens the wait: Firefox on Android
  // kept saying it after the net was back, and the page never updated
  // (Sak 114)
  if (self.navigator?.onLine === false) ms = 1000;
  return new Promise((ok, feil) => {
    const t = setTimeout(() => feil(new Error("tidsavbrot")), ms);
    fetch(req, opt).then((s) => { clearTimeout(t); ok(s); }, (e) => { clearTimeout(t); feil(e); });
  });
}

async function side(req) {
  try {
    const svar = await snøggHent(req, { cache: "no-cache" });
    if (svar.ok) {
      const m = (await svar.clone().text()).match(/name="gehoer-versjon" content="([^"]+)"/);
      utdatert = !!m && m[1] !== VERSJON;
      if (utdatert) self.registration.update();
      else await (await caches.open(LAGER)).put(new URL("./", self.location).href, svar.clone());
    }
    return svar;
  } catch {
    return (await caches.match(new URL("./", self.location).href)) ?? Response.error();
  }
}

// lagra answers from the store, and fetches and keeps what it lacks.
async function lagra(req) {
  const lager = await caches.open(LAGER);
  // the whole address, ?v= too: an old worker woken again has forgotten
  // that a newer game is out, and must not give its files to the new
  // page (Sak 108)
  const har = await lager.match(req);
  if (har) return har;
  const svar = await fetch(req);
  if (svar.status === 200) lager.put(req, svar.clone()).catch(() => {}); // a full store: then from the net next time too
  return svar;
}
