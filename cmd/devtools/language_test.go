package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gehoer/internal/localization"
)

// The pages' own rule for the language (web/language.js) is the game's:
// one shown in another language than the game after it would be the fault.
func TestPageLanguage(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	for _, c := range []struct{ device, save, want string }{
		{"en-US", "", ""}, {"en-NO", "", ""}, {"en-NO nb-NO", "", ""},
		{"fr-FR", "", ""}, {"fr-CA", "", ""}, {"fr-BE en", "", ""},
		{"nn-NO", "", ""}, {"nb-NO", "", ""}, {"no", "", ""},
		{"de-DE", "", ""}, {"de-DE fr-FR", "", ""}, {"fy-NL", "", ""},
		{"zh-Hans-CN", "", ""}, {"nds-DE", "", ""},
		{"de-DE", `{"langAtStart":"device"}`, ""},
		{"en-US", `{"xp":5}`, ""},
		// from before the rule, with a language the game has not
		{"de-DE", `{"xp":5}`, "nynorsk"},
		{"de-DE", `{"best":{"a/0":0}}`, "nynorsk"},
		{"de-DE", `{"future":1}`, "nynorsk"},
		{"de-DE", `{"goalDone":4}`, "nynorsk"},
		// who only opened it
		{"de-DE", `{"best":{},"xp":0,"goalDay":"2026-12-21",` +
			`"goalDone":3,"voiceOff":false,"scoreScale":2}`, "english"},
		{"en-US", `{"langAtStart":"nynorsk"}`, "nynorsk"},
		{"en-US", `{"lang":"français","langAtStart":"device"}`,
			"français"},
	} {
		tags := strings.Fields(c.device)
		if c.want == "" { // as the game has it
			l := localization.DeviceLanguage(tags)
			if l == nil {
				l = localization.English
			}
			c.want = l.Name
		}
		list, err := json.Marshal(tags)
		if err != nil {
			t.Fatal(err)
		}
		var got string
		v.ask(t, fmt.Sprintf(`(() => {
			const key = "/gehoer-lagra/gehoer/framgang.json";
			if (%[1]q) localStorage.setItem(key, %[1]q);
			else localStorage.removeItem(key);
			Object.defineProperty(navigator, "languages",
				{ configurable: true, get: () => %[2]s });
			return gehoerSpraak();
		})()`, c.save, list), &got)
		if got != c.want {
			t.Errorf("%s, save %s: %s, want %s", c.device, c.save, got,
				c.want)
		}
	}
	// what else the browser holds of a player, seen as the page comes
	for key, want := range map[string]bool{
		"gehoer-gjest":                    false, // it makes this itself
		"gehoer-copies/list.json":         false,
		"gehoer-namn":                     true,
		"gehoer-konto":                    true,
		"gehoer-aside/1":                  true,
		"/gehoer-lagra/gehoer/svar.jsonl": true,
	} {
		var got bool
		v.ask(t, fmt.Sprintf(`(() => {
			localStorage.clear();
			localStorage["/gehoer-lagra/gehoer/framgang.json"] = "{}";
			localStorage[%q] = "x";
			return true;
		})()`, key), &got)
		v.enter()
		if v.ask(t, "gehoerTouched", &got); got != want {
			t.Errorf("with %s touched is %v, want %v", key, got, want)
		}
	}
}
