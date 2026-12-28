  // The language of the page, for web/index.html and web/teacher.html
  // (cmd/webpage puts this in both): the one chosen in the game; else the
  // first of the browser's that the game has; else English. The game goes
  // by the same rule (internal/localization/device.go, tongueAtStart in
  // internal/game). A save without langAtStart is of a player from before
  // the rule: with none of the browser's languages, they had nynorsk, and
  // keep it unless they only opened the game and left.
  {
    const SAVED = "/gehoer-lagra/gehoer/framgang.json";
    // gehoerTouched: this browser holds more than that save: answers, a
    // name, an account or copies. Asked once, before the page and the game
    // add to it; the game asks the page (Platform.Touched).
    globalThis.gehoerTouched = (() => {
      try {
        return Object.keys(localStorage).some((k) => k !== SAVED &&
          (k.startsWith("/gehoer-lagra/") || k.startsWith("gehoer-aside/") ||
          k.startsWith("gehoer-copies/") && !k.endsWith("/list.json") ||
          ["gehoer-namn", "gehoer-konto", "gehoer-okt", "gehoer-kode",
            "gehoer-kjend-konto", "gehoer-ulesen", "gehoer-behind"]
            .includes(k)));
      } catch { return true; }
    })();
    // as emptySave in internal/drill/untouched.go
    const empty = (save) => Object.entries(save).every(([name, v]) =>
      name === "goalDay" && typeof v === "string" ||
      name === "scoreScale" && typeof v === "number" ||
      name === "goalDone" && v === 3 ||
      (v && typeof v === "object" ? !Object.keys(v).length : !v));
    globalThis.gehoerSpraak = () => {
      let save;
      try { save = JSON.parse(localStorage[SAVED]); } catch {}
      if (save?.lang) return save.lang;
      const kept = save?.langAtStart;
      if (kept && kept !== "device") return kept;
      const names = { nn: "nynorsk", nb: "bokmål", no: "bokmål",
        en: "english", fr: "français" };
      for (const tag of navigator.languages || [navigator.language || ""]) {
        const name = names[tag.toLowerCase().split("-")[0]];
        if (name) return name;
      }
      return save && !kept && (gehoerTouched || !empty(save)) ?
        "nynorsk" : "english";
    };
  }
