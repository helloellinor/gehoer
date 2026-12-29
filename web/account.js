// Progress kept away from the browser (cmd/server). The game saves its
// files in localStorage (internal/files/saved_tinyweb.go); this sends
// them all, as one document, to the server whenever they have changed,
// once the player has an account there. The account is a passkey: the
// phone's or computer's keychain keeps it and brings it to the player's
// other devices itself. A device without passkeys gets a code to write
// down instead.
//
// The keys in localStorage, the server's routes and the names in the
// JSON it takes and gives are Norwegian. They are data: browsers and
// the server already hold them by those names (docs/ARCHITECTURE.md).

// the site the passkeys belong to: the one the page is served from,
// with cmd/server beside it under /gehoer-lagring/ (its -domain)
const SITE = location.hostname;
const SERVER = "/gehoer-lagring/";
const SAVED_PREFIX = "/gehoer-lagra/";
const SESSION = "gehoer-okt"; // the session with the server
const CODE = "gehoer-kode"; // the code, for an account made with one
// this browser has had an account; stays after signing out
const KNOWN = "gehoer-kjend-konto";
// set from signing in until what the server holds has been read: while it
// is there nothing is uploaded, for an upload takes the place of it all
const UNREAD = "gehoer-ulesen";
const PROGRESS = SAVED_PREFIX + "gehoer/framgang.json";
const CARDS = SAVED_PREFIX + "gehoer/kort.json";
const ANSWERS = SAVED_PREFIX + "gehoer/svar.jsonl";
// a teacher's repair of the streak, for the game (drill.RepairOrdered)
const REPAIR = SAVED_PREFIX + "gehoer/bot.txt";
const SAVED_AT = "gehoer-lagra-tid"; // when the server last took the progress
const FAILING = "gehoer-lagra-feil"; // set while sending fails
const ACCOUNT = "gehoer-konto"; // what the server last said about the account
// a checksum of the play here that the server last said it has
const HELD = "gehoer-held";
// set while the server has newer progress than this browser, that could
// not be put in place: the game waits for it as it starts (index.html)
const BEHIND = "gehoer-behind";
// where this browser was last in step with the account (pointOf): what is
// played since then is all that the account may lack
const STEP = "gehoer-in-step";
// the last STEP, when the account went its own way without some of what
// is here. The two are not in step, but whose points are whose is as true
// as before: without it they would be sent with no name (named), and
// count twice when they are met again under their own
const LAST_STEP = "gehoer-last-in-step";
// what FAILING says when the server has what was sent, but laid it beside
// the account's progress, which has play that is not here
const APART = "apart";
// play that no account has, put away when another progress takes its
// place: one entry each time, a document as the server takes them. One
// with a "konto" is that account's, and is taken back when it is back
const ASIDE = "gehoer-aside/";
// set, beside UNREAD, when the game began at nothing: all there is here is
// then played by the one who is signed in. It holds what play began at
const OWN = "gehoer-own-play";
// the id of the account that is, or last was, signed in
const WHO = "gehoer-account";
// which entry of ASIDE holds the play that was put in place with the
// account's progress, until the server has taken it
const PLACED = "gehoer-own-placed";
// ends the name of a file that the game joins with the one it lies beside,
// as it next reads them: points on points (internal/drill/twogames.go)
const BESIDE = ".apart";

const read = (k) => { try { return localStorage.getItem(k); } catch { return null; } };
const write = (k, v) => { try { localStorage.setItem(k, v); } catch {} };
const forget = (...k) => k.forEach((n) => {
  try { localStorage.removeItem(n); } catch {}
});
const b64 = (buf) => btoa(String.fromCharCode(...new Uint8Array(buf)))
  .replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
const fromB64 = (s) => Uint8Array.from(
  atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));

export const hasProgress = () => read(PROGRESS) !== null;
export const hasAccount = () => read(SESSION) !== null;
export const unread = () => hasAccount() && read(UNREAD) !== null;
export const knownAccount =() => read(KNOWN) !== null;
export const accountCode = () => read(CODE);
export const savedAt = () => read(SAVED_AT);
export const failing = () => read(FAILING) !== null;
export const lastAccountInfo = () => {
  try { return JSON.parse(read(ACCOUNT)); } catch { return null; }
};
// passkeys and the server need the page over HTTPS: served plain (a
// test on localhost, or an http address) the page keeps to itself
export const onOwnSite = () => location.protocol === "https:";
export const canPasskey = () =>
  !!window.PublicKeyCredential && !!navigator.credentials?.create;

// Every request has a time limit: one for the progress, that a slow net
// has time for, and a short one for all else.
const LONG = 120000, SHORT = 20000;
function ask(path, init, ms = SHORT) {
  let signal = AbortSignal.timeout?.(ms);
  if (!signal) { // an older browser
    const stop = new AbortController();
    setTimeout(() => stop.abort(), ms);
    signal = stop.signal;
  }
  return fetch(SERVER + path, { ...init, signal });
}

// A server that fails is left alone for longer and longer, and never as
// long by two browsers: else all would be back at once, and bring it down
// again as it comes up. What it asks for itself (Retry-After) is kept to.
const SOONEST = 20000, LATEST = 30 * 60000;
let failures = 0, notBefore = 0, asked = 0;
function answered() { failures = notBefore = asked = 0; }
function failed(res) {
  const after = Math.min(retryAfter(res), 2 * LATEST);
  const gap = Math.min(LATEST, SOONEST * 2 ** Math.min(failures++, 9));
  asked = Date.now() + after;
  notBefore = asked + gap * (0.5 + Math.random());
}
// how long the server asks for, in ms: it says seconds, or a date
function retryAfter(res) {
  const text = res?.headers.get("Retry-After") ?? "";
  const ms = /^\d+$/.test(text) ? text * 1000 :
    Date.parse(text) - Date.now();
  return Math.max(0, ms || 0);
}

async function post(path, body) {
  const res = await ask(path, { method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body ?? {}) });
  if (!res.ok) { // the page tells an unknown account (404) from the rest
    throw Object.assign(new Error(path + ": " + res.status),
      { status: res.status });
  }
  return res.json();
}
const challenge = async () => fromB64((await post("utfordring")).utfordring);

// savedKeys is every entry the game has saved, parts too
function savedKeys() {
  const keys = [];
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k?.startsWith(SAVED_PREFIX)) keys.push(k);
    }
  } catch {}
  return keys.sort(); // the same play is then always the same text
}

// savedFiles gathers every file the game has saved. A log grows in
// parts, "k", "k#1", "k#2" … (internal/files/parts.go): they are joined
// here, in order, so the server keeps each file whole.
function savedFiles() {
  const files = {}, parts = {};
  for (const k of savedKeys()) {
    const m = /^(.*)#(\d+)$/.exec(k);
    if (m) (parts[m[1]] ??= [])[+m[2]] = read(k) ?? "";
    else files[k] = read(k);
  }
  for (const [k, list] of Object.entries(parts)) {
    files[k] = (files[k] ?? "") + list.join("");
  }
  return files;
}
// what lies beside is this browser's to join. Sent, another would join it
// too, and it would count twice: nothing goes until the game has done it
const toBeJoined = () => savedKeys().some((k) => k.endsWith(BESIDE));

// May the game pack its logs (internal/files/packparts.go)? Only when all
// who read them on the server can: it answers with the version it reads
// (cmd/server/packed.go), and the game packs when that is its own. Asked
// on each visit and kept nowhere. None, or no net: no. An older server
// says "ok" at this address, which is no version, and no error either.
async function askPackedLogs() {
  if (!onOwnSite()) return;
  try {
    const res = await ask("?pakka", { cache: "no-store" });
    const version = res.ok ? (await res.text()).trim() : "";
    // something else may answer here, with a page
    if (/^\d{1,4}$/.test(version)) globalThis.gehoerPackedLogs = +version;
  } catch {}
}
askPackedLogs();

let lastSent = ""; // what was last sent, so the same is not sent again

// The name the player chose on the front page (index.html), sent with the
// progress so the teacher and Gehørsanalyse show it in place of the id.
const NAME = "gehoer-namn";
export const playerName = () => read(NAME) ?? "";
export function setPlayerName(v) {
  v = v.trim().slice(0, 40);
  if (v) write(NAME, v); else forget(NAME);
}
const documentOf = (files) => ({ versjon: 1, lagra: new Date().toISOString(),
  ...(playerName() && { namn: playerName() }), filer: files });
// a new name is sent too
const contentOf = (files) => playerName() + "\n" + JSON.stringify(files);

// A player without an account is a guest: the same files go to the server
// under a random id this browser makes once, so Gehørsanalyse sees what
// guests play too. A guest can not get them back; that takes an account.
const GUEST = "gehoer-gjest";
function guestID() {
  let id = read(GUEST);
  if (!id) {
    id = b64(crypto.getRandomValues(new Uint8Array(16)));
    write(GUEST, id);
  }
  return id;
}

async function sendAsGuest() {
  if (!onOwnSite() || !hasProgress()) return;
  const files = savedFiles();
  const content = contentOf(files);
  if (content === lastSent) return;
  try {
    const res = await ask("gjest/" + guestID(), {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(documentOf(files)),
    }, LONG);
    if (!res.ok) return failed(res);
    answered();
    // an account made meanwhile has not got it
    if (!hasAccount()) lastSent = content;
  } catch { failed(); } // no net: the next time
}

// played is what has been played here, as one text: the files, but not
// the teacher's repair, which comes from the server
function played() {
  const files = savedFiles();
  delete files[REPAIR];
  return JSON.stringify(files);
}
const sum = async (text) => b64(await crypto.subtle.digest("SHA-256",
  new TextEncoder().encode(text)));

// send keeps the progress on the server when it has changed since last:
// one upload at a time, in the order they were asked for
let sending = stepIfHeld().catch(() => {});
export const send = () =>
  sending = sending.then(sendOnce).catch(() => {});
// and by itself, but not before a server that failed has had its time. It
// is asked when its turn comes: the one before may have failed meanwhile
const sendInTime = () => sending = sending.then(
  () => Date.now() >= notBefore ? sendOnce() : null).catch(() => {});
// as the page is put away, or the net is back, it may be the last chance
// for long: then only what the server itself has asked for is waited out
let lastHaste = 0;
function sendInHaste() {
  if (Date.now() < asked || Date.now() - lastHaste < SOONEST) return;
  lastHaste = Date.now();
  send();
}

async function sendOnce() {
  if (coming || toBeJoined()) return; // the game has it to put in place
  if (unread()) await readProgress();
  if (unread() || toBeJoined()) return; // not read yet: the next time
  const session = read(SESSION);
  if (!session) return sendAsGuest();
  // (with only a name there is still that to keep: a pupil new in a
  // class is seen by the teacher before the first game, Sak 218)
  if (!hasProgress() && !playerName()) return;
  // sent as it is, it would only be laid beside: the account's comes first
  const behind = read(BEHIND) !== null;
  if (behind && read(STEP) !== null) {
    const done = await takeNewer(session);
    dispatchEvent(new Event("gehoer-lagra"));
    if (done || coming || !elsewhere && read(STEP) !== null) return;
  }
  const files = savedFiles();
  const content = contentOf(files), mine = played();
  if (content === lastSent) return;
  const same = () => read(SESSION) === session;
  try {
    const sent = named(files);
    // in step once, it can lay what is new on top of what is there
    const onTop = read(STEP) !== null ? "?on-top" : "";
    const res = await ask("framgang" + onTop, {
      method: "PUT",
      headers: { "Content-Type": "application/json",
        Authorization: "Bearer " + session },
      body: JSON.stringify(documentOf(sent)),
    }, LONG);
    const reply = res.status === 200 ? await res.json() : null;
    const held = await sum(mine), byServer = await pagePart(session);
    if (!same()) return; // signed out meanwhile, or in to another
    if (res.ok) {
      answered();
      lastSent = content;
      write(HELD, held);
      // the server has it, and the account can't show it: an older server
      // does not say so, but one that is behind is never in step by this
      const apart = reply?.apart || behind && !reply?.newer;
      if (apart) write(FAILING, APART);
      else {
        // with a step, what the server has of this browser's is looked
        // for by name: that it has all, it can say of the answers only
        if (!reply?.newer || read(STEP) === null) {
          inStep(pointOf(sent, byServer));
        }
        write(SAVED_AT, new Date().toISOString());
        forget(FAILING);
        if (read(PLACED)) forget(read(PLACED), PLACED);
      }
      // the server has more, from another device (cmd/server/guard.go)
      if (apart || reply?.newer) {
        write(BEHIND, "1");
        if (read(STEP) !== null && !await takeNewer(session) && !coming &&
          !elsewhere && read(STEP) !== null) {
          lastSent = ""; // the net, or no room here: tried again
          failed();
        }
      } else forget(BEHIND);
      if (!same()) return;
      // play of this account's that lies here still: it is read anew, and
      // that is laid on top
      if (!apart && !reply?.newer && waiting()) {
        await whenNoGame(() => write(UNREAD, "1"));
      }
      // a teacher's repair of the streak: kept beside the progress for
      // the game, as long as the server still has it (repair.go)
      if (reply?.bot) write(REPAIR, reply.bot);
      else forget(REPAIR);
    } else {
      write(FAILING, String(res.status));
      failed(res);
    }
    if (res.status === 401) forget(SESSION, BEHIND);
  } catch { // no net: the next time
    failed();
    if (same()) write(FAILING, "nett");
  }
  dispatchEvent(new Event("gehoer-lagra")); // the page shows how it went
}

// every little while, and when the page is put away
setInterval(sendInTime, 20000);
document.addEventListener("visibilitychange", () => {
  if (document.hidden) sendInHaste();
});
addEventListener("online", sendInHaste);
// a device that is behind should know before the game is opened, and one
// that knows has the more haste
setTimeout(sendInTime,
  !hasAccount() ? 3000 : read(BEHIND) !== null ? 0 : 300);

// what a new passkey is asked to be
const passkeyOptions = async (userID) => ({ publicKey: {
  challenge: await challenge(),
  rp: { id: SITE, name: "Gehør" },
  user: { id: userID, name: "Gehør", displayName: "Gehør" },
  pubKeyCredParams: [{ type: "public-key", alg: -7 },
    { type: "public-key", alg: -8 }, { type: "public-key", alg: -257 }],
  authenticatorSelection: { residentKey: "required",
    requireResidentKey: true, userVerification: "preferred" },
  timeout: 120000,
} });

// makePasskey makes an account with a new passkey and keeps the progress
// under it; false when the browser could not
export async function makePasskey() {
  const account = crypto.getRandomValues(new Uint8Array(18));
  const cred = await navigator.credentials.create(await passkeyOptions(account));
  const r = cred?.response;
  if (!r?.getPublicKey || !r.getPublicKey()) return false; // too old to hand over the key
  const { okt } = await post("registrer", {
    konto: b64(account), id: cred.id, key: b64(r.getPublicKey()),
    alg: r.getPublicKeyAlgorithm(), clientDataJSON: b64(r.clientDataJSON),
  });
  await keepOwn();
  // a new account: the server has nothing for it
  forget(UNREAD, BEHIND, PART);
  inStep(START);
  write(WHO, b64(account));
  write(SESSION, okt);
  write(KNOWN, "1");
  lastSent = "";
  await send();
  return true;
}

// makeCode makes an account with a code, for a device without passkeys,
// and gives the code
export async function makeCode() {
  const { kode, okt } = await post("ny-kode");
  await keepOwn();
  forget(UNREAD, BEHIND, PART); // as in makePasskey
  inStep(START);
  write(WHO, await codeMark(kode));
  write(SESSION, okt);
  write(KNOWN, "1");
  write(CODE, kode);
  lastSent = "";
  await send();
  return kode;
}

// A game that is open has its progress in memory, and saves it over
// whatever is put in localStorage meanwhile. So a tab with the game says
// so, with a lock every tab of the site can see, and the server's
// progress is put in place only when no tab has it.
const GAME = "gehoer-spel";
let playing = false;    // the game is open in this tab
let elsewhere = false;  // the last read stopped at one open in another
export const gameElsewhere = () => unread() && elsewhere;
let opened = Promise.resolve(); // when the other tabs can see that it is
function gameOpened() {
  if (playing) return;
  playing = true;
  if (!navigator.locks) return;
  opened = new Promise((seen) => {
    // kept as long as the page is
    navigator.locks.request(GAME, { mode: "shared" }, () => {
      seen();
      return new Promise(() => {});
    }).catch(seen);
  });
}
addEventListener(GAME, gameOpened); // the game reads what is saved
if (globalThis.gehoerSpelar) gameOpened(); // it did before this was read

// The game never waits for the server. It asks this as it is to read what
// is saved (start.js). When the account's progress has not come yet, what
// is here may be another's: it is laid aside, and the game begins at
// nothing. All that is played is then this account's, and is joined with
// its progress when that comes.
async function begin() {
  await keepOwn();
  await startOwn(waiting());
  gameOpened();
  await opened;
  // another tab's game may be putting progress in place this very moment
  // (mayPlace): what is saved is read after that. It takes a frame
  if (navigator.locks) {
    await Promise.race([navigator.locks.request(PLACING, () => {}),
      new Promise((done) => setTimeout(done, 2 * PERMIT))]);
  }
}
globalThis.gehoerBegin = () => begin().catch(gameOpened);

// startOwn makes what is here the account's own play, from nothing or
// from what waits in an entry of ASIDE, and lays aside what was here
async function startOwn(entry, only = false) {
  if (!unread() || read(OWN) !== null || only && !entry) return;
  const text = played();
  const aside = hasProgress() && read(HELD) !== await sum(text) && text;
  await whenNoGame(() => {
    if (!unread() || read(OWN) !== null || played() !== text) return;
    const lang = parsed(read(PROGRESS)).lang;
    const { filer, part } = parsed(entry ? read(entry) : "");
    const files = entry ? filesOf(filer ?? {}) :
      lang ? [[PROGRESS, JSON.stringify({ lang })]] : [];
    if (!putInPlace(files, aside)) return; // no room: as it is
    write(OWN, JSON.stringify(entry && part || 1));
    if (entry && part?.name) write(PART, part.name); // it may be sent
    if (entry) forget(entry);
  });
}

// waiting is an entry with play of the account that is signed in, which
// the server has not got
function waiting() {
  const who = (read(WHO) ?? "").split(" ").filter(Boolean);
  if (!who.length || !hasAccount()) return undefined;
  const entries = [];
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k?.startsWith(ASIDE) && k !== read(PLACED)) entries.push(k);
    }
  } catch {}
  return entries.sort().find((k) => (parsed(read(k)).konto ?? "")
    .split(" ").some((name) => who.includes(name)));
}

// Whose the play is, WHO tells by the account's id, and by a mark of the
// code it was signed in with: the server may not have told the id yet.
// Nobody can find the code from the mark
const codeMark = async (code) =>
  "code-" + await sum(code.toLowerCase().replace(/[- ]/g, ""));

// keepOwn lays aside, in the account's name, the play that the account
// can't show yet, once it is no longer signed in: whoever plays on here
// may be another. What is here stays, and counts as held, as far as
// nothing is added to it.
async function keepOwn(leaving = false) {
  if (hasAccount() && !leaving) return;
  const from = ownFrom() ?? stepHere();
  const text = played(), who = read(WHO);
  forget(OWN, STEP, LAST_STEP);
  const more = from && !toBeJoined() ? since(from) : null;
  if (who && more && isSome(more) && putAside(JSON.stringify(
    asFiles(more, "")), who, partOf(more))) {
    // what was put in place and not sent is in this too
    if (read(PLACED)) forget(read(PLACED), PLACED);
    write(HELD, await sum(text));
  }
}

// whenNoGame does act unless a game is open somewhere, and gives what
// act gives, or else false
async function whenNoGame(act) {
  if (playing) return false;
  if (!navigator.locks) return act();
  return navigator.locks.request(GAME, { ifAvailable: true }, (lock) => {
    elsewhere = !lock;
    return !!lock && !playing && act();
  });
}

// inStep notes that this browser and the account are in step at the point
function inStep(point) {
  write(STEP, point);
  forget(LAST_STEP);
}

// stepIfHeld is for a browser that was in step before there were steps
async function stepIfHeld() {
  if (!hasAccount() || unread() || read(STEP) !== null) return;
  const text = played(), byServer = await pagePart(read(SESSION));
  if (read(HELD) === await sum(text) && played() === text &&
    hasAccount() && !unread()) {
    inStep(pointOf(named(JSON.parse(text)), byServer));
  }
}

// pagePart is what the server calls the play that a page before this one
// sent with no name (partName in cmd/server/mergeuploads.go). Called
// anything else here, the same points would be in two parts.
async function pagePart(session) {
  const hash = async (text) => [...new Uint8Array(await crypto.subtle
    .digest("SHA-256", new TextEncoder().encode(text)))]
    .map((n) => n.toString(16).padStart(2, "0")).join("");
  return "page-" + (await hash("part " + await hash(session))).slice(0, 16);
}

// putAside keeps play that no account has beside what took its place. It
// takes the room of the logs, so without them when there is none; but
// all or nothing of what is an account's. It gives the entry's name.
function putAside(text, konto, part) {
  const files = JSON.parse(text);
  const small = Object.fromEntries(Object.entries(files).filter(
    ([name]) => !name.endsWith(".jsonl")));
  const key = ASIDE + new Date().toISOString() + (konto ? "-own" : "");
  return (konto ? [files] : [files, small]).some((filer) => {
    const entry = JSON.stringify({ versjon: 1, konto, part, filer });
    write(key, entry);
    return read(key) === entry;
  }) && key;
}

// putInPlace puts the server's files in place of the browser's, and keeps
// aside, the play here that no account has, if there is any. false when
// it did not all fit, and then the browser's are put back
function putInPlace(files, aside) {
  const before = savedKeys().map((k) => [k, read(k)]);
  // with the room the game keeps for its small files (parts.go); it takes
  // it again when it next saves
  forget(...savedKeys(), "gehoer-reserve");
  for (const [name, content] of files) write(name, content);
  if (files.every(([name, content]) => read(name) === content) &&
    (!aside || putAside(aside))) return true;
  forget(...savedKeys());
  for (const [name, content] of before) write(name, content);
  write(FAILING, "room");
  return false;
}

const parsed = (text) => {
  try { return JSON.parse(text) ?? {}; } catch { return {}; }
};

// Who has won what (drill.Earned, cmd/server/mergeearned.go). From two
// sums nobody can tell what two devices have in common, and an answer
// does not say what it gave. So each browser sends what is won in it
// under a name of its own, and the sum is all the parts.
const EARNED = SAVED_PREFIX + "gehoer/earned.json";
// A name is for as long as the browser is signed in: after that it may
// begin again with less, and a part only grows (enter).
const PART = "gehoer-part"; // this browser's name there
const NONE = { xp: 0, stars: 0 };
function partHere() {
  if (read(PART) === null) {
    write(PART, "web-" + b64(crypto.getRandomValues(new Uint8Array(12))));
  }
  return read(PART) ?? "web";
}
const partsIn = (files) => parsed(files[EARNED]).parts ?? {};
// partOf is what play that is laid aside goes on from, and by which name
const partOf = (more) => more.part && { ...more.part, name: partHere() };

// pastName is the part of what was won before anyone had a name. It is
// called after the first answer, so that it is called the same by all who
// have the same past (pastName in mergeearned.go). null: it can't be read
function pastName(files) {
  for (const log of ["svar.jsonl", "bonus.jsonl"]) {
    const text = files[SAVED_PREFIX + "gehoer/" + log] ?? "";
    const line = text.split("\n", 50).find((l) => l);
    if (!line) continue;
    if (line[0] !== "{") return null; // packed
    let h = 0x811c9dc5; // FNV-1a, for place can't wait for a better one
    for (const byte of new TextEncoder().encode(line)) {
      h = Math.imul(h ^ byte, 0x01000193) >>> 0;
    }
    return "before-" + h.toString(16).padStart(8, "0");
  }
  return "before";
}

// A point is how far the files had come: the points and stars, whose they
// were, and how long each log was, with how it ended there. It is small,
// and what has been played since can be told from it. part is what this
// browser had won by then; null when that is not known.
//
// What no part tells of was won before there were any (pastName); or,
// where some are, by a page that knew nothing of them. That is byServer,
// when the files are this browser's own.
const NOTHING = { xp: 0, stars: 0, logs: {}, part: null, parts: {} };
const END = 200;
function pointOf(files, byServer) {
  const { xp = 0, stars = 0, resetAt } = parsed(files[PROGRESS]);
  const logs = Object.fromEntries(Object.entries(files)
    .filter(([name]) => name.endsWith(".jsonl"))
    .map(([name, text]) => [name, [text.length, text.slice(-END)]]));
  const parts = { ...partsIn(files) }, rest = { xp, stars };
  for (const part of Object.values(parts)) {
    rest.xp -= part.xp;
    rest.stars -= part.stars;
  }
  if (rest.xp > 0 || rest.stars > 0) {
    const some = Object.keys(parts).length > 0;
    const name = some && byServer || (pastName(files) ?? "");
    const old = parts[name] ?? NONE;
    parts[name] = { xp: old.xp + Math.max(0, rest.xp),
      stars: old.stars + Math.max(0, rest.stars) };
  }
  return JSON.stringify({ xp, stars, resetAt, logs, parts,
    part: parts[partHere()] ?? NONE });
}
function stepHere(key = STEP) {
  const point = parsed(read(key));
  return point.logs ? point : null;
}
// START is the step of an account that has nothing yet
const START = JSON.stringify({ ...NOTHING, part: NONE });
// ownFrom is where play that began at nothing began, when that is what is
// here
function ownFrom() {
  const own = read(OWN);
  if (own === null) return null;
  const part = parsed(own);
  return { ...NOTHING, part: part.xp === undefined ? null : part };
}
const hasCome = (text, [length, end]) => text.length >= length &&
  text.slice(Math.max(0, length - END), length) === end;

// since is what has been played after the point from: the new lines of
// the logs, and the new points and stars. null when it can't be told.
function since(from) {
  const files = savedFiles(), now = parsed(files[PROGRESS]), logs = {};
  if ((from.logs[ANSWERS] || from.whole) &&
    now.resetAt !== from.resetAt) return null;
  for (const [name, log] of Object.entries(from.logs)) {
    if (!hasCome(files[name] ?? "", log)) return null;
  }
  for (const [name, text] of Object.entries(files)) {
    if (!name.endsWith(".jsonl")) continue;
    const length = from.logs[name]?.[0] ?? 0;
    if (text.length > length) logs[name] = text.slice(length);
  }
  const xp = (now.xp ?? 0) - from.xp, stars = (now.stars ?? 0) - from.stars;
  if (xp < 0 || stars < 0) return null;
  return { xp, stars, logs, part: from.part, now, cards: files[CARDS] };
}
const isSome = (more) => more.xp > 0 || more.stars > 0 ||
  Object.keys(more.logs).length > 0;

// lacking is what files, from the server, lack of more. It may have been
// taken there, all or some of it, and the answer lost.
function lacking(files, more) {
  const all = Object.fromEntries(files), logs = {};
  for (const [name, text] of Object.entries(more.logs)) {
    const there = new Set((all[name] ?? "").split("\n"));
    const left = text.split("\n").filter((l) => l && !there.has(l));
    if (left.length) logs[name] = left.join("\n") + "\n";
  }
  const parts = partsIn(all); // with others' names and not ours: none yet
  const theirs = parts[partHere()] ??
    (Object.keys(parts).length ? NONE : undefined);
  let { xp, stars } = more;
  if (theirs && more.part) {
    xp = Math.max(0, more.part.xp + xp - theirs.xp);
    stars = Math.max(0, more.part.stars + stars - theirs.stars);
  } else if (!theirs && Object.keys(more.logs).length &&
    !Object.keys(logs).length) {
    xp = stars = 0; // taken there before play had names
  }
  return { ...more, xp, stars, logs, part: theirs ?? NONE };
}

// asFiles is play as files, with the end beside on those that the game is
// to join with its own
function asFiles({ xp, stars, logs, now, cards }, beside) {
  const files = { ...logs };
  files[PROGRESS + beside] = JSON.stringify({ ...now, xp, stars });
  if (cards) files[CARDS + beside] = cards;
  return files;
}

// named is files as they are sent: with what each has won
function named(files) {
  const from = stepHere() ?? stepHere(LAST_STEP), more = from && since(from);
  if (from && !more) forget(STEP, LAST_STEP); // begun anew: nobody can tell
  if (!more || !more.part || from.parts[""]) return files;
  const parts = { ...from.parts }, { xp, stars } = more.part;
  if (isSome(more)) {
    parts[partHere()] = { xp: xp + more.xp, stars: stars + more.stars };
  }
  return Object.keys(parts).length ?
    { ...files, [EARNED]: JSON.stringify({ parts }) } : files;
}

// hasAll tells whether files, from the server, have all that was here at
// the point: else the account has gone its own way without it
function hasAll(files, point) {
  const theirs = Object.fromEntries(files), here = savedFiles();
  const { xp = 0, stars = 0 } = parsed(theirs[PROGRESS]);
  const logs = Object.entries(point.logs).filter(([, [length]]) => length)
    .map(([name, [length]]) => [name, (here[name] ?? "").slice(0, length)]);
  return xp >= point.xp && stars >= point.stars &&
    (!logs.length || hasLines(files, Object.fromEntries(logs)));
}

// withoutOwn is for an account that lacks only what this browser has won.
// An older server may have laid that beside and not said so, and it looked
// as if the two were in step. The point is then the same, but every line
// is looked for. null when the account lacks more than that. So it is when
// the pasts are not the same: two browsers have then played on from one,
// each before it had a name, and the server is to count that by the logs.
function withoutOwn(files, point) {
  const theirs = partsIn(Object.fromEntries(files));
  const others = Object.entries(point.parts ?? {})
    // (what only the logs told of may have its names now: FromLogs)
    .filter(([name]) => name !== partHere() && !/^joined(\/|$)/.test(name));
  return point.part && others.length && others.every(([name, part]) =>
    theirs[name]?.xp >= part.xp && theirs[name].stars >= part.stars &&
    (!name.startsWith("before") || theirs[name].xp === part.xp)) ?
    { ...point, logs: {}, whole: true } : null;
}

// hasLines tells whether files has every answer in played, and there are
// any
function hasLines(files, played) {
  const all = Object.fromEntries(files);
  const logs = Object.entries(played).filter(([k]) => k.endsWith(".jsonl"));
  return logs.length > 0 && logs.every(([name, text]) => {
    const there = new Set((all[name] ?? "").split("\n"));
    return text.split("\n").every((line) => !line || there.has(line));
  });
}

// laidOn is files with what was played meanwhile on top
function laidOn(files, played) {
  const all = Object.fromEntries(files);
  for (const [name, text] of Object.entries(played)) {
    const old = all[name] ?? "";
    all[name] = old + (old && !old.endsWith("\n") ? "\n" : "") + text;
  }
  return Object.entries(all);
}

// An open game takes what has come only where it rests, between two
// rounds: it is told that there is something (glue.c), and asks for it to
// be put in place (place) when it is ready to read it all again. coming is
// what it is to take: { session, files, from, aside, name }.
let coming = null;
const gameTakes = () => playing && !!globalThis.Module?._gehoer_saved_came;
function tellGame(what) {
  coming = what;
  globalThis.Module._gehoer_saved_came();
}

// aloneInGame tells whether no other tab has the game open
async function aloneInGame() {
  if (!navigator.locks) return true;
  const { held } = await navigator.locks.query();
  return held.filter((l) => l.name === GAME).length <= 1;
}

// place puts what has come in place of what is saved, all in one go, with
// what was played since on top; true when the game is to read it. from is
// null when what is here is not the account's: it is then aside.
function place() {
  const it = coming;
  coming = null;
  const again = () => { // asked for once more
    failed();
    lastSent = "";
    return false;
  };
  if (!it || read(SESSION) !== it.session) return false;
  let more = null, some = false;
  if (it.from) {
    more = since(it.from);
    // begun anew: as if it never was in step
    if (!more) forget(STEP, LAST_STEP);
    else more = lacking(it.files, more);
    some = !!more && isSome(more);
  }
  if (it.from ? !more : played() !== it.mine) return again();
  if (!putInPlace(some ? laidOn(it.files, asFiles(more, BESIDE)) :
    it.files, it.aside)) return again();
  // signed out before the server has it, it would be nobody's
  const entry = some && read(WHO) &&
    putAside(JSON.stringify(asFiles(more, "")), read(WHO), partOf(more));
  if (entry) {
    // what was put in place before and not sent is in this too
    if (it.from.part && read(PLACED)) forget(read(PLACED));
    write(PLACED, entry);
  }
  inPlace(it, some);
  return true;
}

// The game asks, where it rests. That no other tab has the game open can't
// be told on the spot. So the first time it is found out, and the game is
// told to ask once more: the permit lasts for a moment, and a game that
// opens in another tab meanwhile waits for that to be over (begin).
const PLACING = "gehoer-placing", PERMIT = 1000;
let permit = 0, asking = false, used = () => {};
globalThis.gehoerPlace = () => {
  if (!coming) return false;
  if (!navigator.locks || Date.now() < permit) {
    permit = 0;
    try { return place(); } finally { used(); }
  }
  if (!asking) {
    asking = true;
    mayPlace().catch(() => {}).then(() => { asking = false; });
  }
  return false;
};
async function mayPlace() {
  await navigator.locks.request(PLACING, async () => {
    if (!await aloneInGame()) {
      coming = null; // asked for anew when the other is closed
      elsewhere = true;
      return;
    }
    if (!coming) return;
    permit = Date.now() + PERMIT;
    const done = new Promise((r) => { used = r; });
    globalThis.Module._gehoer_saved_came();
    await Promise.race([done, new Promise((r) => setTimeout(r, PERMIT))]);
    permit = 0;
  });
  // not asked in time: the game had begun a round. It is told again
  if (coming) globalThis.Module._gehoer_saved_came();
}

// inPlace notes that the account's progress is here, and whether there is
// more here than the server has
function inPlace(it, more) {
  answered(); // and not before: what there is no room for is large
  if (it.name !== undefined) setPlayerName(it.name);
  forget(UNREAD, BEHIND, OWN, HELD, FAILING);
  inStep(pointOf(Object.fromEntries(it.files)));
  lastSent = more ? "" : contentOf(savedFiles());
  if (!more) sum(played()).then((held) => write(HELD, held));
  dispatchEvent(new Event("gehoer-lagra"));
}

// filesOf are the game's files in a document from the server
const filesOf = (filer) => Object.entries(filer).filter(([name, content]) =>
  name.startsWith(SAVED_PREFIX) && typeof content === "string");

// takeNewer puts the server's progress in place of what is here, with
// what was played since the two were in step on top; true when that is
// done. With the game open in this tab, the game is to do it. Not with one
// open in another.
async function takeNewer(session) {
  const mayTake = async () => {
    if (!gameTakes()) return whenNoGame(() => true);
    elsewhere = !await aloneInGame();
    return !elsewhere;
  };
  if (!await mayTake()) {
    if (playing && !gameTakes()) elsewhere = true; // an older game
    return false;
  }
  const res = await ask("framgang", { cache: "no-store",
    headers: { Authorization: "Bearer " + session } }, LONG)
    .catch(() => null);
  const { filer, namn } = res?.ok ? await res.json().catch(() => ({})) : {};
  const files = filesOf(filer ?? {});
  if (!files.length) failed(res);
  let from = stepHere();
  if (!files.length || !from || read(SESSION) !== session) return false;
  if (!hasAll(files, from)) from = withoutOwn(files, from);
  if (!from) {
    // the account went on without some of this: only the server can join
    // the two (merge.go)
    write(LAST_STEP, read(STEP));
    forget(STEP);
    write(FAILING, APART);
    return false;
  }
  const it = { session, files, from, name: namn || undefined };
  if (gameTakes()) {
    if (await mayTake()) tellGame(it);
    return false; // not yet
  }
  return whenNoGame(() => {
    coming = it;
    return place();
  });
}

// readOnce reads what the server holds for the session, and puts it in
// place of what this browser has. true when there was any. Only when it
// is in place, or the server says that it holds nothing, is UNREAD gone.
async function readOnce() {
  const session = read(SESSION);
  elsewhere = false;
  if (coming) return false; // the game has it to put in place
  const same = () => read(SESSION) === session;
  // signed in with a code, or by an older page
  if (!knowsID()) await accountInfo();
  if (!same()) return false;
  await startOwn(waiting(), true);
  const get = async (path) => {
    // a server that never answers is given up; a slow net has time
    const res = await ask(path, { cache: "no-store",
      headers: { Authorization: "Bearer " + session } }, LONG);
    if (res.status === 401 && same()) forget(SESSION, UNREAD);
    if (!res.ok && res.status !== 404) failed(res);
    return res;
  };
  try {
    // with a game open that can't take it, nothing can be put in place,
    // so the progress is not fetched, only asked for
    const res = await (gameTakes() ? aloneInGame() :
      whenNoGame(() => true)) && await get("framgang");
    let filer = {}, namn;
    if (res.ok) ({ filer, namn } = await res.json());
    else if (res && res.status !== 404) return false;
    else {
      // a 404 may come from something in front of the server too: that
      // nothing is kept, the account itself must say
      const info = await (await get("konto")).json();
      if (!info.konto || info.lagra) {
        failed();
        return false;
      }
    }
    if (!filer || typeof filer !== "object") throw new Error("no files");
    if (!same()) return false;
    const files = filesOf(filer);
    // play here that the server never took is not thrown away: what this
    // account has played is laid on top, and all else aside
    const mine = played(), own = read(OWN) !== null;
    const aside = !own && hasProgress() && read(HELD) !== await sum(mine) &&
      mine;
    const it = { session, files, from: ownFrom(), aside, mine,
      // whoever had this browser before may have left another name
      name: typeof namn === "string" && namn ? namn : own ? undefined : "" };
    if (files.length && gameTakes()) {
      if (same() && await aloneInGame()) tellGame(it);
      return false; // when the game rests
    }
    if (files.length && own) {
      return await whenNoGame(() => {
        coming = it;
        return same() && place();
      });
    }
    if (files.length && !await whenNoGame(() => same() &&
      played() === mine && putInPlace(files, aside))) {
      if (!elsewhere) failed();
      return false;
    }
    // an account with nothing takes what this browser has
    inStep(files.length ? pointOf(Object.fromEntries(files)) : START);
    if (files.length) write(HELD, await sum(played()));
    if (!same()) return false;
    answered();
    // the name goes with the files: whoever had this browser before may
    // have left another. An account with neither takes the browser's
    const held = typeof namn === "string" ? namn : "";
    if (files.length || held) setPlayerName(held);
    forget(UNREAD, BEHIND, OWN, FAILING);
    lastSent = files.length ? JSON.stringify(savedFiles()) : "";
    return files.length > 0;
  } catch { failed(); return false; } // no net, or half an answer
}

// readProgress is readOnce, once at a time, and tells the page
let reading = null;
export function readProgress() {
  if (!unread()) return Promise.resolve(false);
  const mine = reading ??= readOnce().finally(() => {
    if (reading === mine) reading = null;
    dispatchEvent(new Event("gehoer-lagra"));
  });
  return mine;
}
// not read the last time the page was open: at once, before the game
if (!playing) keepOwn().catch(() => {}).then(readProgress);
export const readNewer = () => unread() ? readProgress() : send();

// enter is signing in: the session is kept, and what the server holds
// for the account is read. true when there was any; when it can't be
// read now, send tries again.
async function enter(session, who) {
  await keepOwn(true); // what is here was played before
  forget(OWN, STEP, LAST_STEP, BEHIND, PLACED, FAILING, PART);
  write(WHO, who);
  write(UNREAD, "1"); // before the session: another tab may be sending
  if (read(UNREAD) === null) throw new Error("localStorage");
  coming = null;
  write(SESSION, session);
  write(KNOWN, "1");
  reading = null; // one for an earlier session
  return readProgress();
}

// signIn signs in with a passkey the keychain offers, and has the
// progress back
export async function signIn() {
  const cred = await navigator.credentials.get({ publicKey: {
    challenge: await challenge(), rpId: SITE,
    userVerification: "preferred", timeout: 120000 } });
  const r = cred.response;
  const { okt } = await post("logg-inn", {
    id: cred.id, konto: b64(r.userHandle),
    clientDataJSON: b64(r.clientDataJSON),
    authenticatorData: b64(r.authenticatorData), signature: b64(r.signature),
  });
  return enter(okt, b64(r.userHandle));
}

// signInWithCode signs in with a code, and has the progress back
export async function signInWithCode(code) {
  const { okt } = await post("kode", { kode: code.trim() });
  write(CODE, code.trim().toLowerCase());
  return enter(okt, await codeMark(code));
}

// with the session: a POST, its answer when it has one
async function postSigned(path, body) {
  const res = await ask(path, { method: "POST",
    headers: { "Content-Type": "application/json",
      Authorization: "Bearer " + read(SESSION) },
    body: JSON.stringify(body ?? {}) });
  if (res.status === 401) forget(SESSION);
  if (!res.ok) {
    throw Object.assign(new Error(path + ": " + res.status),
      { status: res.status });
  }
  return res.status === 204 ? null : res.json();
}

// accountInfo asks the server about the session's account: its passkeys,
// whether it has a code, when progress was last kept. null when the
// session is no longer known there (it is then forgotten here);
// undefined without net.
export async function accountInfo() {
  const session = read(SESSION);
  if (!session) return null;
  try {
    const res = await ask("konto",
      { headers: { Authorization: "Bearer " + session }, cache: "no-store" });
    if (res.status === 401) { forget(SESSION, ACCOUNT); return null; }
    if (!res.ok) return undefined;
    const info = await res.json();
    if (read(SESSION) === session) isAccount(info.konto);
    if (info.lagra) write(SAVED_AT, info.lagra);
    write(ACCOUNT, JSON.stringify(info));
    return info;
  } catch { return undefined; }
}

const knowsID = () => (read(WHO) ?? "").split(" ").some((name) =>
  name && !name.startsWith("code-"));

// isAccount notes the account's id, beside a mark of its code
function isAccount(id) {
  const who = (read(WHO) ?? "").split(" ").filter(Boolean);
  if (id && !who.includes(id)) write(WHO, [id, ...who].join(" "));
}

// addPasskey makes a passkey for the account the session belongs to,
// so it can be signed in to without the code
export async function addPasskey() {
  const info = await accountInfo();
  if (!info) return false;
  const cred = await navigator.credentials.create(
    await passkeyOptions(fromB64(info.konto)));
  const r = cred?.response;
  if (!r?.getPublicKey || !r.getPublicKey()) return false;
  await postSigned("passkey", { id: cred.id, key: b64(r.getPublicKey()),
    alg: r.getPublicKeyAlgorithm(), clientDataJSON: b64(r.clientDataJSON) });
  return true;
}

// replaceCode gives the account a new code, in place of any old one
// The old one ends as the server makes it. When the answer does not come,
// nobody knows which holds: then none is shown, and one more can be made.
export async function replaceCode() {
  try {
    const { kode } = await postSigned("byt-kode");
    write(CODE, kode);
    return kode;
  } catch (e) {
    if (e?.status === undefined) forget(CODE);
    throw e;
  }
}

// ended asks the server to end the session; true only when it says 204,
// that the session is over
async function ended() {
  try {
    const res = await ask("logg-ut", { method: "POST",
      headers: { Authorization: "Bearer " + read(SESSION) } });
    return res.status === 204;
  } catch { return false; } // no net
}

// signOut ends the session; the progress stays, here and on the server.
// The name stays only there: the next to use this browser may be another
// pupil, and an account made here would take it along.
// false when the server could not end it, asked twice: a session never
// runs out by itself, so it is then kept here, and the page says so
export async function signOut() {
  if (!knowsID()) await accountInfo();
  if (!await ended() && !await ended()) return false;
  forget(SESSION, UNREAD, BEHIND, CODE, SAVED_AT, FAILING, ACCOUNT, NAME);
  await keepOwn();
  forget(PLACED);
  coming = null;
  write(KNOWN, "1"); // the next time: sign in, not a new account
  lastSent = "";
  return true;
}

// --- classes (Sak 218; cmd/server/classes.go) ---
// A teacher makes a class and gets a short code; a pupil who types the
// code in is in the class, and the teacher then sees that pupil's
// progress, by the name the pupil wrote.

// with the session: any request, its answer when it has one
async function signed(path, method = "GET") {
  // a class's progress is much to send
  const res = await ask(path, { method, cache: "no-store",
    headers: { Authorization: "Bearer " + read(SESSION) } }, LONG);
  if (res.status === 401) forget(SESSION);
  if (!res.ok) throw new Error(path + ": " + res.status);
  return res.status === 204 ? null : res.json();
}

// classes are the session's classes: { laerar: those it teaches (with
// their codes), elev: those it is in }
export const classes = () => signed("klassar");
// joinClass joins the class with the code. A player without an account
// gets one first, with a code of their own to come back by: the class
// is the account's, not the browser's.
export async function joinClass(code) {
  if (!hasAccount()) await makeCode();
  const joined = await postSigned("bli-med", { kode: code });
  lastSent = "";
  send(); // the name at once, so the teacher sees who came
  return joined;
}
export const leaveClass = (id) => postSigned("forlat", { id });
export const newClass = (name) => postSigned("klasse", { namn: name });
// classView is a class the session teaches, with its pupils' progress
export const classView = (id) => signed("klasse/" + id);
export const deleteClass = (id) => signed("klasse/" + id, "DELETE");
export const removePupil = (id, pupil) =>
  postSigned("klasse/" + id + "/ut", { elev: pupil });
// repairStreak has a pupil's broken streak repaired (cmd/server/repair.go)
export const repairStreak = (id, pupil) =>
  postSigned("klasse/" + id + "/bot", { elev: pupil });
