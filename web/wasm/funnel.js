// The funnel (Sak 240): small events that show where players stop,
// sent to the server (cmd/server/funnel.go), counted on its page
// «Fråfall». The session is a random id kept in this page's memory
// only: nothing is stored on the device, and a new visit is a new
// session.
//
// The page marks the load and the sound here; the game marks screens,
// answers and frames a second through gehoer_funnel (glue.c).

// to cmd/server on the page's own site; from a plain http page
// (a test on localhost) nothing is sent, so tests are never counted
const URL = location.protocol === "https:" ? "/gehoer-lagring/funnel" : "";
const session = crypto.getRandomValues(new Uint32Array(4))
  .reduce((s, n) => s + n.toString(36).padStart(7, "0"), "");
let kind = "mus", build = "", queue = [];

// setup names the build and the layout once they are known.
export function setup(k, b) {
  kind = k;
  build = b;
}

// mark keeps an event; the time is since the page began to load.
export function mark(event, value = 0) {
  const ms = Math.round(performance.now());
  queue.push({ e: event, v: Math.round(value), ms });
  if (queue.length >= 50) send();
}

// send sends what has been kept, as plain text (no CORS preflight).
function send() {
  if (!URL) queue = []; // kept nowhere: let it not grow
  if (queue.length === 0) return;
  const ev = queue.splice(0, 100);
  const body = JSON.stringify({ s: session, b: build, k: kind, ev });
  const blob = new Blob([body], { type: "text/plain" });
  if (!navigator.sendBeacon?.(URL, blob)) {
    fetch(URL, { method: "POST", body, keepalive: true,
      signal: AbortSignal.timeout?.(20000) }).catch(() => {});
  }
}

setInterval(send, 20000);
// a phone may never come back to the page: send as it goes away
addEventListener("pagehide", send);
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "hidden") send();
});

// the game's own marks (glue.c)
globalThis.gehoerFunnel = mark;

// sound: the first audio context that runs, as the browser allows it
// after a tap
const Context = globalThis.AudioContext;
let heard = false;
if (Context) {
  globalThis.AudioContext = class extends Context {
    constructor(...args) {
      super(...args);
      const told = () => {
        if (!heard && this.state === "running") {
          heard = true;
          mark("sound");
        }
      };
      this.addEventListener("statechange", told);
      told();
    }
  };
}

const loadStart = performance.now();
mark("load_start");

// markLoadDone records how long the load took: funnel.js is first
// imported on the press of Play (start.js), so idle time on the way in
// is left out.
export function markLoadDone() {
  mark("load_done", Math.max(1, performance.now() - loadStart));
}
