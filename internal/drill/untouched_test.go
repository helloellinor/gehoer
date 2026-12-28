package drill

import (
	"os"
	"path/filepath"
	"testing"
)

// opened is what the game had saved when it was opened and left, on a
// phone, in the version of 2026-12-21.
const opened = `{"best":{},"stars":0,"xp":0,"bestLevel":0,"streakDays":0,
	"streakLast":"","goalDay":"2026-12-21","goalDone":3,"voiceOff":false,
	"buzzOff":false,"remindOff":false,"keyNamesOff":false,"scoreScale":2`

// Only a save with nothing at all in it is untouched.
func TestUntouched(t *testing.T) {
	const list = `{"build":"1","copies":[{"id":"a","xp":0,` +
		`"files":["framgang.json"]}]}`
	for _, c := range []struct {
		what, save string
		beside     map[string]string
		want       bool
	}{
		{"opened and left", opened + "}", nil, true},
		{"the first version's", `{"best":{},"stars":0}`, nil, true},
		{"with its safety copy", opened + "}",
			map[string]string{"copies/list.json": list}, true},
		{"none", "", nil, false},

		{"points", opened + `,"xp":10}`, nil, false},
		{"a star", opened + `,"stars":1}`, nil, false},
		{"a level", opened + `,"bestLevel":1}`, nil, false},
		{"a lesson tried", opened + `,"best":{"intervall/0":0}}`, nil,
			false},
		{"a record", opened + `,"scores":{"fri":1}}`, nil, false},
		{"a medal", opened + `,"medals":{"0/7":1}}`, nil, false},
		{"a right answer today", opened + `,"goalDone":4}`, nil, false},
		{"one, before the head start", `{"goalDone":1}`, nil, false},
		{"a streak", opened + `,"streakLast":"2026-12-20"}`, nil, false},
		{"a broken streak", opened + `,"brokenDays":2}`, nil, false},
		{"a rhythm tempo", opened + `,"rhythmBpm":{"fri":80}}`, nil,
			false},
		{"a Vekeprøve", opened + `,"weeklyTests":[{"day":"x"}]}`, nil,
			false},
		{"scale steps", opened + `,"scaleSteps":{"a":1}}`, nil, false},
		{"a language chosen", opened + `,"lang":"nynorsk"}`, nil, false},
		{"a setting", opened + `,"voiceOff":true}`, nil, false},
		{"a name", opened + `,"namn":"Kari"}`, nil, false},
		{"a field not known", opened + `,"future":7}`, nil, false},
		{"damaged", `{"best":{},`, nil, false},
		{"no object", `null`, nil, false},

		{"answers", opened + "}",
			map[string]string{"svar.jsonl": "{}\n"}, false},
		{"hidden tones", opened + "}",
			map[string]string{"bonus.jsonl": "{}\n"}, false},
		{"cards", opened + "}",
			map[string]string{"kort.json": `{"cards":{}}`}, false},
		{"play saved apart", opened + "}",
			map[string]string{"framgang.json.apart": "{}"}, false},
		{"a damaged one kept", opened + "}",
			map[string]string{"framgang.json.bak": "{"}, false},
		{"a copy with points", opened + "}",
			map[string]string{"copies/list.json": `{"copies":[{"xp":5}]}`},
			false},
	} {
		dir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", dir)
		t.Setenv("HOME", dir)
		saved, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for name, content := range c.beside {
			files[name] = content
		}
		if c.save != "" {
			files["framgang.json"] = c.save
		}
		for name, content := range files {
			path := filepath.Join(saved, "gehoer", name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := LoadProgress().Untouched(); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
}
