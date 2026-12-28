package game

import (
	"os"
	"path/filepath"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
)

// A new player gets the device's language, at every start; a choice always
// wins; and who played before the rule keeps what they had.
func TestLanguageAtStart(t *testing.T) {
	// an earlier version that gave nynorsk whatever the device had
	none := func([]string) *localization.Language { return nil }
	for _, c := range []struct {
		what, save, device string // save "": there is none
		former             func([]string) *localization.Language
		want               *localization.Language
		kept               string // langAtStart after it
	}{
		{"new, English", "", "en-NO", none, localization.English, "device"},
		{"new, French", "", "fr-CA", none, localization.French, "device"},
		{"new, German", "", "de-DE", none, localization.English, "device"},
		{"new, nothing told", "", "", nil, localization.English, "device"},
		{"new, the next start", `{"langAtStart":"device"}`, "en-US", none,
			localization.English, "device"},
		{"old, had nynorsk", `{"xp":5}`, "en-US", none,
			localization.Nynorsk, "nynorsk"},
		{"old, the next start", `{"langAtStart":"nynorsk"}`, "en-US",
			none, localization.Nynorsk, "nynorsk"},
		{"old, had the device's", `{"xp":5}`, "en-US",
			localization.DeviceLanguage, localization.English, "device"},
		{"old, German", `{"xp":5}`, "de-DE", localization.DeviceLanguage,
			localization.Nynorsk, "nynorsk"},
		{"old, only opened", `{"xp":0,"goalDone":3}`, "en-US", none,
			localization.English, "device"},
		{"old, only opened, German", `{"xp":0}`, "de-DE",
			localization.DeviceLanguage, localization.English, "device"},
		{"chosen", `{"lang":"français"}`, "en-US", none,
			localization.French, ""},
		{"chosen, over the device", `{"lang":"nynorsk",` +
			`"langAtStart":"device"}`, "en-US", none,
			localization.Nynorsk, "device"},
	} {
		dir := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", dir)
		t.Setenv("HOME", dir)
		saved, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(saved, "gehoer", "framgang.json")
		if c.save != "" {
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(c.save), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		p := drill.LoadProgress()
		got := tongueAtStart(p, Platform{FormerLanguage: c.former,
			Languages: func() []string { return []string{c.device} }})
		if got != c.want || p.LangAtStart != c.kept {
			t.Errorf("%s: %s, kept %q; want %s, %q", c.what, got.Name,
				p.LangAtStart, c.want.Name, c.kept)
		}
	}
}

// In a browser the page tells the language, and a LangAtStart that has come
// into the save from elsewhere is not heeded, nor saved again.
func TestLanguageAtStartInBrowser(t *testing.T) {
	page := Platform{StartLanguage: func() *localization.Language {
		return localization.English
	}}
	for lang, want := range map[string]*localization.Language{
		"": localization.English, "français": localization.French,
	} {
		p := &drill.Progress{XP: 5, Lang: lang, LangAtStart: "nynorsk"}
		if got := tongueAtStart(p, page); got != want {
			t.Errorf("chosen %q: %s, want %s", lang, got.Name, want.Name)
		}
		if p.LangAtStart != "" {
			t.Errorf("chosen %q: %q is kept", lang, p.LangAtStart)
		}
	}
}
