package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"gehoer/internal/localization"
)

const progressKey = "/gehoer-lagra/gehoer/framgang.json"

// The pages' rule for the language (web/language.js) goes by the same
// list as the game's, and a browser that was in use before the rule keeps
// what it showed, at every later start.
func TestPageLanguage(t *testing.T) {
	v := newVisitor(t, buildOf(t, "one"))
	v.enter()
	// the page as it is made has the rule, and has remembered its answer
	var start string
	v.ask(t, `localStorage["gehoer-start-language"] + " " +
		(gehoerSpraak() === gehoerStartLanguage())`, &start)
	if start != "device true" {
		t.Errorf("a new browser remembers %q", start)
	}
	rule, err := os.ReadFile("../../web/language.js")
	if err != nil {
		t.Fatal(err)
	}
	const nynorsk, device = "nynorsk", "device"
	type stored = map[string]string
	save := func(s string) stored { return stored{progressKey: s} }
	with := func(key string) stored {
		return stored{progressKey: "{}", key: "x"}
	}
	for _, c := range []struct {
		device string
		has    stored
		want   string // "": as the game has it
		kept   string
	}{
		{"en-US", nil, "", device}, {"en-NO nb-NO", nil, "", device},
		{"fr-CA", nil, "", device}, {"fr-BE en", nil, "", device},
		{"nn-NO", nil, "", device}, {"nb-NO", nil, "", device},
		{"no", nil, "", device}, {"de-DE", nil, "", device},
		{"de-DE fr-FR", nil, "", device}, {"fy-NL", nil, "", device},
		{"zh-Hans-CN", nil, "", device}, {"nds-DE", nil, "", device},
		{"en-US", save(`{"xp":5}`), "", device},
		// in use before the rule, with none of the game's languages
		{"de-DE", save(`{"xp":5}`), nynorsk, nynorsk},
		{"de-DE", save(`{"best":{"a/0":0}}`), nynorsk, nynorsk},
		{"de-DE", save(`{"future":1}`), nynorsk, nynorsk},
		{"de-DE", save(`{"goalDone":4}`), nynorsk, nynorsk},
		{"de-DE", save(`{damaged`), nynorsk, nynorsk},
		{"de-DE", with("gehoer-namn"), nynorsk, nynorsk},
		{"de-DE", with("gehoer-konto"), nynorsk, nynorsk},
		{"de-DE", with("gehoer-aside/1"), nynorsk, nynorsk},
		{"de-DE", with("/gehoer-lagra/gehoer/svar.jsonl"), nynorsk,
			nynorsk},
		// signed in, with nothing read yet
		{"de-DE", stored{"gehoer-okt": "x"}, nynorsk, nynorsk},
		// who only opened it; the page itself makes the last two
		{"de-DE", save(`{"best":{},"xp":0,"goalDay":"2026-12-21",` +
			`"goalDone":3,"voiceOff":false,"scoreScale":2}`), "", device},
		{"de-DE", with("gehoer-gjest"), "", device},
		{"de-DE", with("gehoer-copies/list.json"), "", device},
		// a test build's field in the save steers nothing
		{"en-US", save(`{"xp":5,"langAtStart":"nynorsk"}`), "", device},
		{"de-DE", save(`{"xp":5,"langAtStart":"device"}`), nynorsk,
			nynorsk},
		{"de-DE", save(`{"langAtStart":"nynorsk"}`), "", device},
		// what the browser remembers wins over what the save looks like
		{"de-DE", stored{progressKey: `{"xp":5}`,
			"gehoer-start-language": device}, "", device},
		{"en-US", stored{"gehoer-start-language": nynorsk}, nynorsk,
			nynorsk},
		{"en-US", stored{"gehoer-start-language": "?"}, "", "?"},
		// and a choice over all
		{"en-US", stored{progressKey: `{"lang":"français"}`,
			"gehoer-start-language": nynorsk}, "français", nynorsk},
	} {
		tags := strings.Fields(c.device)
		if c.want == "" {
			l := localization.DeviceLanguage(tags)
			if l == nil {
				l = localization.English
			}
			c.want = l.Name
		}
		args, err := json.Marshal([]any{tags, c.has, string(rule)})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		v.ask(t, fmt.Sprintf(`(([tags, has, rule]) => {
			localStorage.clear();
			for (const k in has) localStorage.setItem(k, has[k]);
			Object.defineProperty(navigator, "languages",
				{ configurable: true, get: () => tags });
			const said = [1, 2].map(() => {
				(0, eval)(rule); // a start of the page
				return gehoerSpraak();
			});
			return [...said, localStorage["gehoer-start-language"]];
		})(%s)`, args), &got)
		want := []string{c.want, c.want, c.kept}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s with %s: %q, want %q", c.device, c.has, got, want)
		}
	}
}
