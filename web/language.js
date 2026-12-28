  // The language of the page, for web/index.html and web/teacher.html
  // (cmd/webpage puts this in both): the one chosen in the game; else the
  // first of the browser's that the game has; else English. The game goes
  // by the same rule (internal/localization/device.go, tongueAtStart in
  // internal/game). A save without langAtStart is of a player from before
  // the rule: with none of the browser's languages, they had nynorsk.
  globalThis.gehoerSpraak = () => {
    let save;
    try {
      save = JSON.parse(localStorage["/gehoer-lagra/gehoer/framgang.json"]);
    } catch {}
    if (save?.lang) return save.lang;
    const kept = save?.langAtStart;
    if (kept && kept !== "device") return kept;
    const names = { nn: "nynorsk", nb: "bokmål", no: "bokmål",
      en: "english", fr: "français" };
    for (const tag of navigator.languages || [navigator.language || ""]) {
      const name = names[tag.toLowerCase().split("-")[0]];
      if (name) return name;
    }
    return save && !kept ? "nynorsk" : "english";
  };
