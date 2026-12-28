// The page where a player lets an app in, and sees where they are signed
// in (appsignin.go, devices.go). What an app asks with stands after the #
// in the address, which no server and no log is told. All that comes from
// there is shown as text, and never as a part of the page.

const TEXTS = {
  nn: { ask: "Logg inn Gehør?", yes: "Ja", no: "Nei", code: "Kode",
    done: "Innlogga", open: "Opne Gehør", refused: "Ikkje innlogga",
    devices: "Innlogga einingar", show: "Vis", browser: "Nettlesar",
    here: "Denne", out: "Logg ut", others: "Logg ut alle dei andre",
    wrongCode: "Ukjend kode", again: "Prøv på nytt",
    many: "Vent eitt minutt" },
  nb: { ask: "Logge inn Gehør?", yes: "Ja", no: "Nei", code: "Kode",
    done: "Innlogget", open: "Åpne Gehør", refused: "Ikke innlogget",
    devices: "Innloggede enheter", show: "Vis", browser: "Nettleser",
    here: "Denne", out: "Logg ut", others: "Logg ut alle de andre",
    wrongCode: "Ukjent kode", again: "Prøv på nytt",
    many: "Vent ett minutt" },
  en: { ask: "Sign in Gehør?", yes: "Yes", no: "No", code: "Code",
    done: "Signed in", open: "Open Gehør", refused: "Not signed in",
    devices: "Signed-in devices", show: "Show", browser: "Browser",
    here: "This one", out: "Sign out", others: "Sign out all others",
    wrongCode: "Unknown code", again: "Try again",
    many: "Wait a minute" },
  fr: { ask: "Connecter Gehør ?", yes: "Oui", no: "Non", code: "Code",
    done: "Connecté", open: "Ouvrir Gehør", refused: "Non connecté",
    devices: "Appareils connectés", show: "Afficher",
    browser: "Navigateur", here: "Celui-ci", out: "Se déconnecter",
    others: "Déconnecter tous les autres", wrongCode: "Code inconnu",
    again: "Réessayer", many: "Attends une minute" },
};
const KINDS = { mac: "Mac", android: "Android" };
const SESSION = "gehoer-okt"; // the browser's own (web/account.js)
// deviceName is the name as the server keeps it (appsignin.go): one line,
// and nothing in it that can turn the text round or hide a part. Anyone
// can make a link here, with any name in it
const deviceName = (name) => [...name
  .replace(/[^\p{L}\p{M}\p{N}\p{P}\p{S}\s\x85]|\uFEFF/gu, "")
  .replace(/[\s\x85]+/gu, " ").trim()].slice(0, 40).join("");

const asked = new URLSearchParams(location.hash.slice(1));
// the address keeps nothing of it, nor does the browser's history
if (location.hash) history.replaceState(null, "", location.pathname);

const tag = [asked.get("lang"), ...(navigator.languages ?? [])]
  .map((l) => (l ?? "").slice(0, 2).replace("no", "nb"))
  .find((l) => Object.hasOwn(TEXTS, l)) ?? "nn";
const T = TEXTS[tag];
document.documentElement.lang = tag;

const page = document.getElementById("page");
// el makes an element; a text child is always text
function el(name, of = {}, ...children) {
  const e = Object.assign(document.createElement(name), of);
  e.append(...children);
  return e;
}
const b64 = (buf) => btoa(String.fromCharCode(...new Uint8Array(buf)))
  .replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
const fromB64 = (s) => Uint8Array.from(
  atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));

async function ask(method, path, body, proof) {
  const headers = { "Content-Type": "application/json" };
  if (proof) headers["Gehoer-Proof"] = proof;
  let session = null;
  try { session = localStorage.getItem(SESSION); } catch {}
  // only so that the list knows which browser this is
  if (session && path.startsWith("devices")) {
    headers.Authorization = "Bearer " + session;
  }
  const res = await fetch("../" + path, { method, headers,
    cache: "no-store", body: body && JSON.stringify(body) });
  if (!res.ok) throw Object.assign(new Error(path), { status: res.status });
  return res.status === 204 ? null : res.json();
}

const canPasskey = () =>
  !!window.PublicKeyCredential && !!navigator.credentials?.get;

// prove uses the code when one is typed in, and else the passkey
async function prove(code) {
  if (code) return (await ask("POST", "app/proof", { kode: code })).proof;
  const { utfordring } = await ask("POST", "utfordring");
  const cred = await navigator.credentials.get({ publicKey: {
    challenge: fromB64(utfordring), rpId: location.hostname,
    userVerification: "preferred", timeout: 120000 } });
  const r = cred.response;
  return (await ask("POST", "app/proof", {
    id: cred.id, konto: b64(r.userHandle),
    clientDataJSON: b64(r.clientDataJSON),
    authenticatorData: b64(r.authenticatorData),
    signature: b64(r.signature) })).proof;
}

// proving is a page with a yes: it proves who it is, and then does next
function proving(title, middle, yes, no, next) {
  const wrong = el("p", { className: "wrong", role: "alert" });
  const code = el("input", { autocomplete: "off", autocapitalize: "none",
    spellcheck: false, maxLength: 40 });
  const go = el("button", { className: "yes" }, yes);
  go.onclick = async () => {
    wrong.textContent = "";
    if (!code.value.trim() && !canPasskey()) { code.focus(); return; }
    go.disabled = true;
    try {
      await next(await prove(code.value.trim()));
    } catch (e) {
      wrong.textContent = e.status === 429 ? T.many
        : e.status === 404 ? T.wrongCode : T.again;
    }
    go.disabled = false;
  };
  code.onkeydown = (e) => { if (e.key === "Enter") go.click(); };
  page.replaceChildren(el("h1", {}, title), ...middle,
    el("label", {}, T.code, code), wrong,
    el("div", { className: "buttons" }, ...no, go));
}

function signIn() {
  const app = asked.get("app");
  const kind = Object.hasOwn(KINDS, app) ? KINDS[app] : null;
  if (!kind || !asked.get("challenge") || !asked.get("state")) {
    page.replaceChildren(el("h1", {}, T.refused));
    return;
  }
  const device = deviceName(asked.get("device") ?? "");
  const no = el("button", {}, T.no);
  no.onclick = () => page.replaceChildren(el("h1", {}, T.refused));
  proving(T.ask, [el("p", { className: "device" }, kind,
    el("b", {}, device))], T.yes, [no], async (proof) => {
    const { back } = await ask("POST", "app/allow", { app, device,
      port: Number(asked.get("port") ?? 0),
      challenge: asked.get("challenge"), state: asked.get("state") },
    proof);
    if (app === "android") {
      // a browser may want a press before it opens an app
      page.replaceChildren(el("h1", {}, T.done), el("div",
        { className: "buttons" }, el("a", { className: "button yes",
          href: back }, T.open)));
    }
    location.href = back;
  });
}

function devices() {
  proving(T.devices, [], T.show, [], showDevices);
}

async function showDevices(proof) {
  const wrong = el("p", { className: "wrong", role: "alert" });
  const button = (text, path, body) => {
    const b = el("button", {}, text);
    b.onclick = async () => {
      b.disabled = true;
      try {
        await ask("POST", path, body, proof);
        await showDevices(proof);
      } catch (e) {
        if (e.status === 401) devices(); // too long since the passkey
        else wrong.textContent = T.again;
        b.disabled = false;
      }
    };
    return b;
  };
  const day = (d) => new Date(d).toLocaleDateString(tag);
  const { devices: all } = await ask("GET", "devices", undefined, proof);
  const rows = all.map((d) => el("div", { className: "device row" },
    el("div", {}, el("b", {}, d.device || KINDS[d.app] || T.browser),
      d.device ? KINDS[d.app] + " · " : "", day(d.used ?? d.made)),
    d.here ? T.here : button(T.out, "devices/end", { id: d.id })));
  const others = all.some((d) => !d.here)
    ? [el("div", { className: "buttons" },
      button(T.others, "devices/end-others", {}))] : [];
  page.replaceChildren(el("h1", {}, T.devices), ...rows, wrong, ...others);
}

if (location.pathname.endsWith("/app/devices")) devices();
else if (location.pathname.endsWith("/app/done")) {
  page.replaceChildren(el("h1", {},
    location.search === "?no" ? T.refused : T.done));
} else signIn();
