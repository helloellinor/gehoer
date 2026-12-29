package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Each number is higher than the last and than every one installed, also
// when two are asked for in the same minute.
func TestNewNumber(t *testing.T) {
	ownCache(t)
	first, err := newNumber(5)
	if err != nil {
		t.Fatal(err)
	}
	second, err := newNumber(5)
	if err != nil || second <= first {
		t.Errorf("%d after %d, %v", second, first, err)
	}
	third, err := newNumber(first+100, 7)
	if err != nil || third != first+101 {
		t.Errorf("%d with %d installed, %v", third, first+100, err)
	}
}

// ownCache gives the test a cache folder of its own.
func ownCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestTriesAreNoReleases(t *testing.T) {
	ownCache(t)
	if isTry(1044433) {
		t.Error("a release was taken for a try")
	}
	if err := noteTry(1044440); err != nil {
		t.Fatal(err)
	}
	if !isTry(1044440) || isTry(104444) || isTry(1044433) {
		t.Error("the tries are not told from the rest")
	}
}

func TestDomain(t *testing.T) {
	t.Setenv("GEHOER_DOMAIN", "")
	none, some := t.TempDir(), t.TempDir()
	if d := domain([]string{none}); d != "" {
		t.Errorf("found %q in nothing", d)
	}
	for env, want := range map[string]string{
		"GEHOER_DOMAIN=a.example\n":                        "a.example",
		"X=1\nexport GEHOER_DOMAIN=\"b.example\"\r\n":      "b.example",
		"#GEHOER_DOMAIN=no.example\nGEHOER_DOMAIN=\nY=2\n": "",
	} {
		err := os.WriteFile(filepath.Join(some, ".env"), []byte(env),
			0o644)
		if err != nil {
			t.Fatal(err)
		}
		if d := domain([]string{none, some}); d != want {
			t.Errorf("%q: %q, want %q", env, d, want)
		}
	}
}

func TestPhonesIn(t *testing.T) {
	got := phonesIn("List of devices attached\n0019\tdevice\n" +
		"emulator-5554\tdevice\n77\tunauthorized\n\n")
	if !slices.Equal(got, []string{"0019"}) {
		t.Errorf("phones: %q", got)
	}
}

// What the phone and the Mac say, as they said it on 2026-12-27.
func TestReadsWhatIsSaid(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{found(inFront, "  topResumedActivity=ActivityRecord{200570849"+
			" u0 no.gehoer/.GehoerActivity t17275}\n"), "no.gehoer"},
		{found(homeApp, "priority=0 preferredOrder=0 match=0x108000"+
			" specificIndex=-1 isDefault=true\neg.svar/.HeimActivity"),
			"eg.svar"},
		{found(volumeLine, "[V] will get volume\n"+
			"[V] volume is 13 in range [0..16]"), "13"},
		{found(versionCode, "  versionCode=1044430 minSdk=30"),
			"1044430"},
		{found(idleLine, `    | |   "HIDIdleTime" = 77324767416`),
			"77324767416"},
		{found(stamped, "-X gehoer/internal/game.Commit="+
			strings.Repeat("a", 40)+"+ -X"), strings.Repeat("a", 40)},
	} {
		if c.got != c.want {
			t.Errorf("read %q, want %q", c.got, c.want)
		}
	}
}

// All the jobs are done, and every fault is told of.
func TestTogether(t *testing.T) {
	one, two := errors.New("one"), errors.New("two")
	done := false
	err := together(func() error { return one },
		func() error { done = true; return nil },
		func() error { return two })
	if !errors.Is(err, one) || !errors.Is(err, two) || !done {
		t.Errorf("done: %v, faults: %v", done, err)
	}
}

// The new app is there whole, with nothing left beside it, whether or not
// there was one before. One that cannot be copied leaves the old as it was.
func TestReplaceApp(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("ditto is the Mac's")
	}
	dir := t.TempDir()
	app := func(name, says string) string {
		t.Helper()
		path := filepath.Join(dir, name, "Gehør.app")
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, says), nil,
			0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	holds := func(to, want string) {
		t.Helper()
		in, _ := os.ReadDir(to)
		beside, _ := os.ReadDir(filepath.Dir(to))
		if len(in) != 1 || in[0].Name() != want || len(beside) != 1 {
			t.Errorf("in it %v, beside it %v; want %s alone", in,
				beside, want)
		}
	}
	to := app("Applications", "old")
	if err := replaceApp(app("build", "new"), to); err != nil {
		t.Fatal(err)
	}
	holds(to, "new")
	if err := replaceApp(filepath.Join(dir, "none"), to); err == nil {
		t.Error("no app was copied, and nothing was said")
	}
	holds(to, "new")
	// cut off between the two renames: the old one comes back first
	if err := os.Rename(to, filepath.Join(dir,
		"Applications/.Gehør.app.old")); err != nil {
		t.Fatal(err)
	}
	if err := replaceApp(filepath.Join(dir, "none"), to); err == nil {
		t.Error("no app was copied, and nothing was said")
	}
	holds(to, "new")
}

// Only what is built from main asks for newer versions, whatever is set
// where the program is run.
func TestTrialsAskNothing(t *testing.T) {
	t.Setenv("GEHOER_TRIAL", "1")
	with, without := []byte("..https://site.no/.."), []byte("....")
	for branch, trial := range map[string]bool{
		"main": false, "helloellinor/trial": true, "": true} {
		b := build{number: 7, branch: branch, domain: "site.no"}
		want := "GEHOER_TRIAL="
		if trial {
			want += "1"
		}
		if b.trial() != trial || !slices.Contains(b.env(), want) {
			t.Errorf("%q: trial %v, built with %v", branch,
				b.trial(), b.env())
		}
		if err := b.asksRight("Mac", with); (err != nil) != trial {
			t.Errorf("%q, an app that asks: %v", branch, err)
		}
		if err := b.asksRight("Mac", without); (err == nil) != trial {
			t.Errorf("%q, one that does not: %v", branch, err)
		}
		signsIn := []byte("..https://site.no/gehoer-lagring/..")
		if err := b.asksRight("Mac", signsIn); (err == nil) != trial {
			t.Errorf("%q, one that only signs in: %v", branch, err)
		}
	}
}
