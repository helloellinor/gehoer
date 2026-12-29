// runs before the page's own scripts: its language is the first word of the
// window's name, and the sign-in page's server answers by the second
{
  const [lang, state] = window.name.split(" ");
  Object.defineProperty(navigator, "languages", { get: () => [lang] });
  localStorage.clear();
  window.confirm = () => true;
  const answer = (body, status = 200) =>
    ({ ok: status < 400, status, json: async () => body });
  const used = "2026-12-28T12:00:00Z";
  const real = window.fetch;
  window.fetch = async (url, how) => {
    if (!location.pathname.startsWith("/app/")) return real(url, how);
    const refused = { wrong: 404, many: 429, again: 500 }[state];
    if (refused) return answer({}, refused);
    if (String(url).endsWith("app/proof")) return answer({ proof: "p" });
    if (String(url).endsWith("devices")) return answer({ devices: [
      { id: 1, app: "mac", used, here: true,
        device: "Ein Mac med eit langt namn" },
      { id: 2, app: "android", used, device: "Kjellerstovemaskinen" },
      { id: 3, app: "mac", used,
        device: "KjellerstovemaskinenmedrettutgangFGH123" },
      { id: 4, app: "", used, device: "" }] });
    return answer({ back: "#" });
  };
}
