package main

// Two browsers of one account, set to different languages: neither
// changes the language the other starts in.

import (
	"os"
	"strings"
	"testing"
)

// languageScript is one visit to the page: it comes, the game is played,
// and what was played is sent. Its arguments: the server, the session,
// what the browser holds, its languages, web/language.js, and "old" for a
// page and a game from before the rule. The last is a langAtStart that a
// test build has put in the save.
const languageScript = `
const [base, session, has, tags, rule, old, field] = args;
for (const [k, v] of Object.entries(JSON.parse(has))) kept.set(k, v);
// a real localStorage gives its entries as an object does too
globalThis.localStorage = new Proxy(localStorage, {
  get: (store, k) => kept.has(k) ? kept.get(k) : store[k],
  ownKeys: () => [...kept.keys()],
  getOwnPropertyDescriptor: (_, k) => kept.has(k) ?
    { value: kept.get(k), enumerable: true, configurable: true } : undefined,
});
const languages = tags.split(" ");
Object.defineProperty(globalThis, "navigator",
  { value: { languages }, configurable: true });
if (old) {
  globalThis.gehoerSpraak = () => JSON.parse(kept.get(PROGRESS) ?? "{}").lang ||
    (languages.includes("en") ? "english" : "nynorsk");
} else (0, eval)(rule);
if (!kept.has("gehoer-okt")) // signs in
  kept.set("gehoer-okt", session).set("gehoer-ulesen", "1");
const page = await import("./account.mjs");
await page.readNewer();
if (field) kept.set(PROGRESS, JSON.stringify({
  ...JSON.parse(kept.get(PROGRESS) ?? "{}"), langAtStart: field }));
const save = JSON.parse(kept.get(PROGRESS) ?? "{}");
const lang = gehoerSpraak();
save.xp = (save.xp ?? 0) + 10;
kept.set(PROGRESS, JSON.stringify(save));
dispatchEvent(new Event("gehoer-spel"));
await page.send();
print({ lang, xp: save.xp, has: Object.fromEntries(kept) });
`

type languageVisit struct {
	Lang string            `json:"lang"`
	XP   int               `json:"xp"`
	Has  map[string]string `json:"has"`
}

func TestPageLanguageOfTwoBrowsers(t *testing.T) {
	rule, err := os.ReadFile("../../web/language.js")
	if err != nil {
		t.Fatal(err)
	}
	const german, english = "de", "en"
	for _, c := range []struct {
		name   string
		a, b   string // the languages of the two
		visits string // whose, in turn: capitals in the new version
		field  string // langAtStart in the save
		want   string // the language of each visit: n or e
	}{
		{"new, then an old version", german, german, "AbAbA", "", "enene"},
		{"both used before, the English first", german, english,
			"abBABA", "", "neenen"},
		{"both used before, the German first", german, english,
			"abAbBAB", "", "neneene"},
		{"a test build's field", german, english, "abBABA", "device",
			"neenen"},
		{"a test build's other field", german, english, "abBABA",
			"nynorsk", "neenen"},
	} {
		x := newTester(t)
		session := x.codeAccount()
		web := x.faulty().URL
		has := map[rune]map[string]string{'a': {}, 'b': {}}
		tags := map[rune]string{'a': c.a, 'b': c.b}
		var got strings.Builder
		for i, who := range c.visits {
			old, who := "old", who
			if who < 'a' {
				old, who = "", who+'a'-'A'
			}
			v := runPage[languageVisit](t, languageScript, web, session,
				asJSON(t, has[who]), tags[who], string(rule), old,
				c.field)
			has[who] = v.Has
			got.WriteString(v.Lang[:1])
			if v.XP != 10*(i+1) {
				t.Errorf("%s, visit %d: %d points", c.name, i+1, v.XP)
			}
		}
		if got.String() != c.want {
			t.Errorf("%s: %s, want %s", c.name, &got, c.want)
		}
		if held := asJSON(t, x.held(session)); strings.Contains(held,
			"start-language") {
			t.Errorf("%s: the account was sent a browser's own: %s",
				c.name, held)
		}
	}
}
