// measure opens a page in each of its states, in one language, and gives
// what is wrong with its text at every width and text size.
//
// Text at 200 % in a window 320 wide is the same to a page as text at
// 100 % in one 160 wide: that is what a browser's zoom does.
const CODE = "mwqk-7d4h-n8wm-3pzg";
const WIDTHS = [320, 360, 412, 768, 1200], TEXTS = [1, 1.5, 2];
const wait = (ms) => new Promise((done) => setTimeout(done, ms));

async function until(what, is) {
  for (let i = 0; i < 500; i++) {
    if (is()) return;
    await wait(20);
  }
  throw new Error("never seen: " + what);
}

// GAME are the states of the game's page: what is pressed and typed, and
// what must then be seen.
const GAME = {
  new: { sees: ["fetch", "code-signin", "class-join", "ios", "install"],
    do: ($) => { // every way to the home screen, though a device has one
      $("homescreen").classList.add("show");
      for (const id of ["install", "homescreen-title", "ios", "firefox"]) {
        $(id).hidden = false;
      }
    } },
  wrong: { sees: ["no-account", "class-failed"], do: async ($) => {
    $("class-ok").click();
    await until("no class", () => !$("class-failed").hidden);
    await wait(50); // the page is drawn anew after it
    $("code-ok").click();
  } },
  back: { sees: ["signin-failed"], do: ($) => $("fetch").click() },
  kept: { sees: ["kept", "code-shown", "class-leave"],
    do: ($) => $("show-code").click() },
  failing: { sees: ["signout-failed", "add-passkey", "class-leave"],
    do: ($) => $("sign-out").click() },
  elsewhere: { sees: ["game-elsewhere", "code-shown"],
    do: ($) => $("show-code").click() },
};

// APP are those of the page where an app is signed in, and of the devices.
const ASKED = "#challenge=c&state=s&device=Ein%20Mac%20med%20langt%20namn";
const APP = {
  ask: { at: "sign-in" + ASKED + "&app=mac", sees: "input" },
  wrong: { at: "sign-in" + ASKED + "&app=mac", press: true, sees: ".wrong" },
  many: { at: "sign-in" + ASKED + "&app=mac", press: true, sees: ".wrong" },
  again: { at: "devices", press: true, sees: ".wrong" },
  open: { at: "sign-in" + ASKED + "&app=android", press: true, sees: "a" },
  devices: { at: "devices", press: true, sees: ".row" },
  done: { at: "done", sees: "h1" },
  refused: { at: "sign-in", sees: "h1" },
};

async function frame(url, lang, state) {
  const f = document.createElement("iframe");
  f.name = lang + " " + state;
  f.style = "border:0;width:1200px;height:900px";
  f.src = url;
  document.body.append(f);
  await new Promise((done) => { f.onload = done; });
  return f;
}

async function openGame(lang, state) {
  const f = await frame("/game", lang, state);
  const $ = (id) => f.contentDocument.getElementById(id);
  await until("the class", () => $("class-title").textContent);
  await wait(50);
  await GAME[state].do($);
  const seen = () => GAME[state].sees.every((id) => $(id).offsetParent);
  await until(state + ": " + GAME[state].sees, seen);
  return [f, $("entry")];
}

async function openApp(lang, state) {
  const { at, press, sees } = APP[state];
  const f = await frame("/app/" + at, lang, state);
  const d = f.contentDocument;
  await until("the page", () => d.querySelector("h1"));
  if (press) {
    d.querySelector("input").value = CODE;
    d.querySelector("button.yes").click();
  }
  await until(state + ": " + sees, () => d.querySelector(sees)?.offsetParent);
  if (d.querySelector(".wrong:not(:empty)") && !press) throw new Error(state);
  return [f, d.getElementById("page")];
}

// faults are what is wrong in the page as it is now.
function faults(d, root) {
  const win = d.defaultView, out = [], boxes = [];
  const texts = d.createTreeWalker(root, 4 /* text */);
  const rects = (t, from, to) => {
    const r = d.createRange();
    r.setStart(t, from);
    r.setEnd(t, to);
    return [...r.getClientRects()].filter((b) => b.width > 0);
  };
  // inner is how wide a line of text can be there
  const inner = (e) => {
    while (win.getComputedStyle(e).display.startsWith("inline")) {
      e = e.parentElement;
    }
    e = e.closest(".row") ?? e;
    const s = win.getComputedStyle(e);
    return e.clientWidth - parseFloat(s.paddingLeft) -
      parseFloat(s.paddingRight);
  };
  // natural is how wide the word is when it is let be
  const natural = (e, word) => {
    const s = d.createElement("span");
    s.style = "position:absolute;white-space:nowrap";
    s.textContent = word;
    e.append(s);
    const { width } = s.getBoundingClientRect();
    s.remove();
    return width;
  };
  const found = [];
  while (texts.nextNode()) {
    const t = texts.currentNode, e = t.parentElement;
    if (t.data.trim() && e.offsetParent && !e.closest("svg")) found.push(t);
  }
  for (const t of found) {
    const e = t.parentElement;
    for (const b of rects(t, 0, t.length)) {
      boxes.push({ says: t.data.trim().slice(0, 40), e, b });
    }
    for (const m of t.data.matchAll(/[^\s-]+/g)) {
      const lines = new Set(rects(t, m.index, m.index + m[0].length)
        .map((b) => Math.round(b.top)));
      if (lines.size > 1 && natural(e, m[0]) <= inner(e)) {
        out.push(`«${m[0]}» is broken`);
      }
    }
  }
  for (const e of root.querySelectorAll("input")) {
    if (!e.offsetParent) continue;
    boxes.push({ says: "field " + e.id, e, b: e.getBoundingClientRect() });
    const was = e.value;
    const typed = { "name-field": "Kristoffer-Aleksander",
      "class-field": "WMWMWM" }[e.id] ?? CODE;
    for (const v of [typed, e.placeholder]) {
      e.value = v;
      if (e.scrollWidth > e.clientWidth + 1) {
        out.push(`the field ${e.id} cuts «${v}»`);
      }
    }
    e.value = was;
  }
  for (const e of root.querySelectorAll(".icon, .hare, .brace")) {
    if (e.offsetParent) {
      boxes.push({ says: e.className, e, b: e.getBoundingClientRect() });
    }
  }
  const page = d.documentElement;
  for (const e of [page, root]) {
    if (e.scrollWidth > e.clientWidth) {
      out.push(`${e.id || "the page"} scrolls sideways`);
    }
  }
  for (const { says, e, b } of boxes) {
    if (b.right > page.clientWidth + 0.5 || b.left < -0.5) {
      out.push(`«${says}» is past the edge`);
    }
    const box = e.closest("button, a.button, .device, .wrong, .code");
    const r = box?.getBoundingClientRect();
    if (r && (b.right > r.right + 0.5 || b.left < r.left - 0.5 ||
      b.bottom > r.bottom + 1)) {
      out.push(`«${says}» is outside its box`);
    }
  }
  boxes.forEach((x, i) => boxes.slice(0, i).forEach((y) => {
    if (x.e === y.e || x.e.contains(y.e) || y.e.contains(x.e)) return;
    const wide = Math.min(x.b.right, y.b.right) -
      Math.max(x.b.left, y.b.left);
    const high = Math.min(x.b.bottom, y.b.bottom) -
      Math.max(x.b.top, y.b.top);
    if (wide > 1 && high > 5) out.push(`«${x.says}» lies over «${y.says}»`);
  }));
  return { count: boxes.length, out };
}

export async function measure(page, lang) {
  const states = page === "game" ? GAME : APP;
  const open = page === "game" ? openGame : openApp;
  const wrong = {};
  let count = 0;
  for (const state of Object.keys(states)) {
    const [f, root] = await open(lang, state);
    await f.contentDocument.fonts.ready;
    for (const text of TEXTS) {
      for (const width of WIDTHS) {
        f.style.width = width / text + "px";
        const got = faults(f.contentDocument, root);
        count += got.count;
        for (const what of new Set(got.out)) {
          (wrong[`${state}: ${what}`] ??= []).push(
            `${width} at ${text * 100} %`);
        }
      }
    }
    f.remove();
  }
  return { count, wrong: Object.entries(wrong).map(([what, where]) =>
    `${what} (${where.join(", ")})`) };
}
