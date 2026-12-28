  // The language of the page, for web/index.html and web/teacher.html
  // (cmd/webpage puts this in both), its game and its voice: the one
  // chosen in the game; else the first of the browser's that the game has
  // (as internal/localization/device.go); else English.
  //
  // Before 2026-12-28 a browser with none of the game's languages gave
  // nynorsk. Who used it then and never chose a language keeps that. Each
  // browser remembers it by itself, beside the save: an account's save is
  // shared by browsers with other languages (docs/ARCHITECTURE.md).
  {
    const SAVED = "/gehoer-lagra/gehoer/framgang.json";
    // "device", or the name of the language this browser had before
    const START = "gehoer-start-language";
    const names = { nn: "nynorsk", nb: "bokmål", no: "bokmål",
      en: "english", fr: "français" };
    const first = () => {
      for (const tag of navigator.languages || [navigator.language || ""]) {
        const name = names[tag.toLowerCase().split("-")[0]];
        if (name) return name;
      }
    };
    // as emptySave in internal/drill/untouched.go. A langAtStart is of a
    // test build, and tells nothing.
    const empty = (save) => Object.entries(save).every(([name, v]) =>
      name === "goalDay" && typeof v === "string" ||
      name === "scoreScale" && typeof v === "number" ||
      name === "goalDone" && v === 3 || name === "langAtStart" ||
      (v && typeof v === "object" ? !Object.keys(v).length : !v));
    // used tells whether this browser holds anything of a player: play,
    // a name, an account or copies. Who only opened the game left none.
    const used = () => {
      if (Object.keys(localStorage).some((k) => k !== SAVED &&
        (k.startsWith("/gehoer-lagra/") || k.startsWith("gehoer-aside/") ||
        k.startsWith("gehoer-copies/") && !k.endsWith("/list.json") ||
        ["gehoer-namn", "gehoer-konto", "gehoer-okt", "gehoer-kode",
          "gehoer-kjend-konto", "gehoer-ulesen", "gehoer-behind"]
          .includes(k)))) return true;
      const save = localStorage.getItem(SAVED);
      try { return save !== null && !empty(JSON.parse(save)); }
      catch { return true; } // damaged: there was something
    };
    // asked once, before the page and the game add to the storage
    let start = "device";
    try {
      start = localStorage.getItem(START);
      if (start === null) {
        start = !first() && used() ? "nynorsk" : "device";
        localStorage.setItem(START, start);
      }
    } catch { start ??= "device"; } // storage off, or full
    // until one is chosen; the game asks too (Platform.StartLanguage)
    globalThis.gehoerStartLanguage = () =>
      Object.values(names).includes(start) ? start : first() || "english";
    globalThis.gehoerSpraak = () => {
      try {
        const { lang } = JSON.parse(localStorage.getItem(SAVED)) || {};
        if (lang) return lang;
      } catch {}
      return gehoerStartLanguage();
    };
  }
