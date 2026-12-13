// Progress kept away from the browser (cmd/server on heim). The game saves
// its files in localStorage (internal/files/saved_js.go); this sends them all, as one
// document, to the server whenever they have changed, once the player has
// an account there. The account is a passkey: the phone's or computer's
// keychain keeps it and brings it to the player's other devices itself.
// A device without passkeys gets a code to write down instead.

const RP = "matrix.tail3b07b9.ts.net"; // the site the passkeys belong to
const STAD = "https://" + RP + "/gehoer-lagring/";
const PREFIKS = "/gehoer-lagra/";
const OKT = "gehoer-okt"; // the session with the server
const KODE = "gehoer-kode"; // the code, for an account made with one
const KJEND = "gehoer-kjend-konto"; // this browser has had an account; stays after logging out
const FRAMGANG = PREFIKS + "gehoer/framgang.json";
const TID = "gehoer-lagra-tid"; // when the server last took the progress
const FEIL = "gehoer-lagra-feil"; // set while sending fails
const KONTO = "gehoer-konto"; // what the server last said about the account

const les = (k) => { try { return localStorage.getItem(k); } catch { return null; } };
const skriv = (k, v) => { try { localStorage.setItem(k, v); } catch {} };
const b64 = (buf) => btoa(String.fromCharCode(...new Uint8Array(buf))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
const fraB64 = (s) => Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));

export const harFramgang = () => les(FRAMGANG) !== null;
export const harKonto = () => les(OKT) !== null;
export const kjendKonto = () => les(KJEND) !== null;
export const kode = () => les(KODE);
export const lagraTid = () => les(TID);
export const feilar = () => les(FEIL) !== null;
export const sistKonto = () => { try { return JSON.parse(les(KONTO)); } catch { return null; } };
const gløym = (...k) => k.forEach((n) => { try { localStorage.removeItem(n); } catch {} });
// passkeys need the very site they belong to, over HTTPS
export const her = () => location.host === RP;
export const kanPasskey = () => !!window.PublicKeyCredential && !!navigator.credentials?.create;

async function post(sti, kropp) {
  const svar = await fetch(STAD + sti, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(kropp ?? {}) });
  if (!svar.ok) throw new Error(sti + ": " + svar.status);
  return svar.json();
}
const utfordring = async () => fraB64((await post("utfordring")).utfordring);

// samle gathers every file the game has saved
function samle() {
  const filer = {};
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k?.startsWith(PREFIKS)) filer[k] = localStorage.getItem(k);
    }
  } catch {}
  return filer;
}

let sist = ""; // what was last sent, so the same is not sent again

// The name the player chose on the front page (index.html), sent with the
// progress so Gehørsanalyse shows it in place of the id.
const NAMN = "gehoer-namn";
export const namn = () => les(NAMN) ?? "";
export function setNamn(v) {
  v = v.trim().slice(0, 40);
  if (v) skriv(NAMN, v); else gløym(NAMN);
}
const dokument = (filer) => ({ versjon: 1, lagra: new Date().toISOString(), ...(namn() && { namn: namn() }), filer });
const innhaldet = (filer) => namn() + "\n" + JSON.stringify(filer); // a new name is sent too

// A player without an account is a guest: the same files go to the server
// under a random id this browser makes once, so Gehørsanalyse sees what
// guests play too. A guest can not get them back; that takes an account.
const GJEST = "gehoer-gjest";
function gjestID() {
  let id = les(GJEST);
  if (!id) { id = b64(crypto.getRandomValues(new Uint8Array(16))); skriv(GJEST, id); }
  return id;
}

async function sendGjest() {
  if (!her() || !harFramgang()) return;
  const filer = samle();
  const innhald = innhaldet(filer);
  if (innhald === sist) return;
  try {
    const svar = await fetch(STAD + "gjest/" + gjestID(), {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(dokument(filer)),
    });
    if (svar.ok) sist = innhald;
  } catch {} // no net: the next time
}

// send keeps the progress on the server when it has changed since last
export async function send() {
  const okt = les(OKT);
  if (!okt) return sendGjest();
  // (with only a name there is still that to keep: a pupil new in a
  // class is seen by the teacher before the first game, Sak 218)
  if (!harFramgang() && !namn()) return;
  const filer = samle();
  const innhald = innhaldet(filer);
  if (innhald === sist) return;
  try {
    const svar = await fetch(STAD + "framgang", {
      method: "PUT",
      headers: { "Content-Type": "application/json", Authorization: "Bearer " + okt },
      body: JSON.stringify(dokument(filer)),
    });
    if (svar.ok) { sist = innhald; skriv(TID, new Date().toISOString()); gløym(FEIL); }
    else skriv(FEIL, String(svar.status));
    if (svar.status === 401) gløym(OKT);
  } catch { skriv(FEIL, "nett"); } // no net: the next time
  dispatchEvent(new Event("gehoer-lagra")); // the page shows how it went
}

// every little while, and when the page is put away
setInterval(send, 20000);
document.addEventListener("visibilitychange", () => { if (document.hidden) send(); });
setTimeout(send, 3000);

// lagPasskey makes an account with a new passkey and keeps the progress
// under it; false when the browser could not
export async function lagPasskey() {
  const konto = crypto.getRandomValues(new Uint8Array(18));
  const cred = await navigator.credentials.create({ publicKey: {
    challenge: await utfordring(),
    rp: { id: RP, name: "Gehør" },
    user: { id: konto, name: "Gehør", displayName: "Gehør" },
    pubKeyCredParams: [{ type: "public-key", alg: -7 }, { type: "public-key", alg: -8 }, { type: "public-key", alg: -257 }],
    authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "preferred" },
    timeout: 120000,
  } });
  const svar = cred?.response;
  if (!svar?.getPublicKey || !svar.getPublicKey()) return false; // too old to hand over the key
  const { okt } = await post("registrer", {
    konto: b64(konto), id: cred.id, key: b64(svar.getPublicKey()), alg: svar.getPublicKeyAlgorithm(),
    clientDataJSON: b64(svar.clientDataJSON),
  });
  skriv(OKT, okt);
  skriv(KJEND, "1");
  sist = "";
  await send();
  return true;
}

// lagKode makes an account with a code, for a device without passkeys,
// and gives the code
export async function lagKode() {
  const { kode, okt } = await post("ny-kode");
  skriv(OKT, okt);
  skriv(KJEND, "1");
  skriv(KODE, kode);
  sist = "";
  await send();
  return kode;
}

// hent puts the progress kept under the session in place of what this
// browser has; true when there was any
async function hent(okt) {
  const svar = await fetch(STAD + "framgang", { headers: { Authorization: "Bearer " + okt }, cache: "no-store" });
  skriv(OKT, okt);
  skriv(KJEND, "1");
  if (!svar.ok) return false;
  const { filer } = await svar.json();
  if (!filer || typeof filer !== "object") return false;
  for (const k of Object.keys(samle())) try { localStorage.removeItem(k); } catch {}
  for (const [namn, innhald] of Object.entries(filer)) {
    if (namn.startsWith(PREFIKS) && typeof innhald === "string") skriv(namn, innhald);
  }
  sist = JSON.stringify(samle());
  return true;
}

// loggInn signs in with a passkey the keychain offers, and has the progress back
export async function loggInn() {
  const cred = await navigator.credentials.get({ publicKey: { challenge: await utfordring(), rpId: RP, userVerification: "preferred", timeout: 120000 } });
  const svar = cred.response;
  const { okt } = await post("logg-inn", {
    id: cred.id, konto: b64(svar.userHandle), clientDataJSON: b64(svar.clientDataJSON),
    authenticatorData: b64(svar.authenticatorData), signature: b64(svar.signature),
  });
  return hent(okt);
}

// kodeInn signs in with a code, and has the progress back
export async function kodeInn(k) {
  const { okt } = await post("kode", { kode: k.trim() });
  skriv(KODE, k.trim().toLowerCase());
  return hent(okt);
}

// with the session: a POST, its answer when it has one
async function postOkt(sti, kropp) {
  const svar = await fetch(STAD + sti, { method: "POST", headers: { "Content-Type": "application/json", Authorization: "Bearer " + les(OKT) }, body: JSON.stringify(kropp ?? {}) });
  if (svar.status === 401) gløym(OKT);
  if (!svar.ok) throw new Error(sti + ": " + svar.status);
  return svar.status === 204 ? null : svar.json();
}

// konto asks the server about the session's account: its passkeys, whether
// it has a code, when progress was last kept. null when the session is no
// longer known there (it is then forgotten here); undefined without net.
export async function konto() {
  const okt = les(OKT);
  if (!okt) return null;
  try {
    const svar = await fetch(STAD + "konto", { headers: { Authorization: "Bearer " + okt }, cache: "no-store" });
    if (svar.status === 401) { gløym(OKT, KONTO); return null; }
    if (!svar.ok) return undefined;
    const k = await svar.json();
    if (k.lagra) skriv(TID, k.lagra);
    skriv(KONTO, JSON.stringify(k));
    return k;
  } catch { return undefined; }
}

// leggTilPasskey makes a passkey for the account the session belongs to,
// so it can be signed in to without the code
export async function leggTilPasskey() {
  const k = await konto();
  if (!k) return false;
  const cred = await navigator.credentials.create({ publicKey: {
    challenge: await utfordring(),
    rp: { id: RP, name: "Gehør" },
    user: { id: fraB64(k.konto), name: "Gehør", displayName: "Gehør" },
    pubKeyCredParams: [{ type: "public-key", alg: -7 }, { type: "public-key", alg: -8 }, { type: "public-key", alg: -257 }],
    authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "preferred" },
    timeout: 120000,
  } });
  const svar = cred?.response;
  if (!svar?.getPublicKey || !svar.getPublicKey()) return false;
  await postOkt("passkey", { id: cred.id, key: b64(svar.getPublicKey()), alg: svar.getPublicKeyAlgorithm(), clientDataJSON: b64(svar.clientDataJSON) });
  return true;
}

// bytKode gives the account a new code, in place of any old one
export async function bytKode() {
  const { kode } = await postOkt("byt-kode");
  skriv(KODE, kode);
  return kode;
}

// loggUt ends the session; the progress stays, here and on the server
export async function loggUt() {
  await postOkt("logg-ut").catch(() => {});
  gløym(OKT, KODE, TID, FEIL, KONTO);
  skriv(KJEND, "1"); // the next time: log in, not a new account
  sist = "";
}

// --- classes (Sak 218; cmd/server/classes.go) ---
// A teacher makes a class and gets a short code; a pupil who types the
// code in is in the class, and the teacher then sees that pupil's
// progress, by the name the pupil wrote.

// with the session: any request, its answer when it has one
async function medOkt(sti, method = "GET") {
  const svar = await fetch(STAD + sti, { method, cache: "no-store",
    headers: { Authorization: "Bearer " + les(OKT) } });
  if (svar.status === 401) gløym(OKT);
  if (!svar.ok) throw new Error(sti + ": " + svar.status);
  return svar.status === 204 ? null : svar.json();
}

// klassar are the session's classes: { laerar: those it teaches (with
// their codes), elev: those it is in }
export const klassar = () => medOkt("klassar");
// bliMed joins the class with the code. A player without an account
// gets one first, with a code of their own to come back by: the class
// is the account's, not the browser's.
export async function bliMed(kode) {
  if (!harKonto()) await lagKode();
  const k = await postOkt("bli-med", { kode });
  sist = "";
  send(); // the name at once, so the teacher sees who came
  return k;
}
export const forlat = (id) => postOkt("forlat", { id });
export const nyKlasse = (namn) => postOkt("klasse", { namn });
// klasse is a class the session teaches, with its pupils' progress
export const klasse = (id) => medOkt("klasse/" + id);
export const slettKlasse = (id) => medOkt("klasse/" + id, "DELETE");
export const taUt = (id, elev) => postOkt("klasse/" + id + "/ut", { elev });
