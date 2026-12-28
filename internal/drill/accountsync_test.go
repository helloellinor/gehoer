package drill

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// All the progress here is made up.

// syncFolder is a player's folder, with some progress in it.
func syncFolder(t *testing.T, progress, log string) Sync {
	t.Helper()
	s := SyncIn(t.TempDir())
	s.save(t, progressFile, progress)
	s.save(t, "svar.jsonl", log)
	return s
}

func (s Sync) save(t *testing.T, name, text string) {
	t.Helper()
	if err := putFile(s.path(name), []byte(text)); err != nil {
		t.Fatal(err)
	}
}

func (s Sync) progress(t *testing.T) (p Progress) {
	t.Helper()
	data, err := os.ReadFile(s.path(progressFile))
	if err == nil {
		err = json.Unmarshal(data, &p)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (s Sync) log() string {
	data, _ := os.ReadFile(s.path("svar.jsonl"))
	return string(data)
}

func (s Sync) signIn(t *testing.T, account string, changes bool) {
	t.Helper()
	changed, err := s.SignedIn(account)
	if err != nil || changed != changes {
		t.Fatalf("%s signs in: changed %v, %v", account, changed, err)
	}
}

func (s Sync) gather(t *testing.T, account string) Sent {
	t.Helper()
	sent, err := s.Gather(account, "mac")
	if err != nil {
		t.Fatal(err)
	}
	return sent
}

// documentOf is an account's document.
func documentOf(progress, log string) []byte {
	data, _ := json.Marshal(document{Version: 1, Files: map[string]string{
		documentFolder + progressFile: progress,
		documentFolder + "svar.jsonl": log,
		documentFolder + EarnedFile: `{"parts":{"mac":{"xp":10},` +
			`"phone":{"xp":20}}}`}})
	return data
}

// Two who share a Mac: each finds their own as it was left, and neither's
// is sent to the other's account. The settings are the Mac's.
func TestAccountsAreKeptApart(t *testing.T) {
	s := syncFolder(t, `{"xp":10,"voiceOff":true}`, "a\n")
	s.signIn(t, "anna", false) // hers from before she signed in
	s.signIn(t, "anna", false)
	s.gather(t, "anna")

	s.signIn(t, "bo", true)
	if p := s.progress(t); p.XP != 0 || !p.VoiceOff || s.log() != "" {
		t.Errorf("a new account begins with %d points, log %q", p.XP,
			s.log())
	}
	if _, err := s.Gather("anna", "mac"); err == nil {
		t.Error("bo's progress was gathered for anna")
	}
	s.save(t, progressFile, `{"xp":7}`)
	s.save(t, "svar.jsonl", "b\n")

	s.signIn(t, "anna", true)
	if p := s.progress(t); p.XP != 10 || p.VoiceOff || s.log() != "a\n" {
		t.Errorf("back: %d points, quiet %v, log %q", p.XP, p.VoiceOff,
			s.log())
	}
	if d := string(s.gather(t, "anna").Document); strings.Contains(d,
		`b\n`) || strings.Contains(d, "voiceOff") {
		t.Errorf("sent for anna: %s", d)
	}
	s.signIn(t, "bo", true)
	if p := s.progress(t); p.XP != 7 || s.log() != "b\n" {
		t.Errorf("bo's: %d points, log %q", p.XP, s.log())
	}
	if _, err := s.SignedIn("../anna"); err == nil {
		t.Error("an account's name leads out of the folder")
	}
}

// Cut off while another's files are put in place: nothing is sent, and
// the next start does the rest.
func TestSwitchCutOff(t *testing.T) {
	s := syncFolder(t, `{"xp":10}`, "a\n")
	s.signIn(t, "anna", false)
	s.signIn(t, "bo", true)
	s.save(t, "svar.jsonl", "b\n")
	s.signIn(t, "anna", true)
	// as it is when only the log has come in place
	s.save(t, progressFile, `{"xp":999}`)
	if err := s.setState(syncState{Account: "anna",
		Moving: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Gather("anna", "mac"); err == nil {
		t.Error("files of two accounts were gathered")
	}
	if err := s.Finish(); err != nil {
		t.Fatal(err)
	}
	if p := s.progress(t); p.XP != 10 || s.log() != "a\n" {
		t.Errorf("%d points, log %q", p.XP, s.log())
	}
	s.gather(t, "anna")
}

// The account's is taken in, with the device's settings, and what was
// here is copied the first time.
func TestTakeIn(t *testing.T) {
	s := syncFolder(t, `{"xp":10,"voiceOff":true,"lang":"fransk"}`, "a\n")
	s.signIn(t, "anna", false)
	sent := s.gather(t, "anna")
	if !s.Synced().IsZero() {
		t.Error("in step before anything was sent")
	}
	r := Reply{Newer: documentOf(`{"xp":30,"lang":"bokmål"}`, "a\nb\n"),
		Repair: "2026-12-01"}
	if changed, err := s.TakeIn(sent, r, "mac"); err != nil || !changed {
		t.Fatalf("changed %v, %v", changed, err)
	}
	p := s.progress(t)
	if p.XP != 30 || !p.VoiceOff || p.Lang != "fransk" ||
		s.log() != "a\nb\n" {
		t.Errorf("%+v, log %q", p, s.log())
	}
	if s.Synced().IsZero() {
		t.Error("not said to be in step")
	}
	all, err := CopiesIn(s.dir).List()
	if err != nil || len(all) != 1 || all[0].XP != 10 {
		t.Errorf("copies: %v, %v", all, err)
	}
	order, _ := os.ReadFile(s.path(repairOrder))
	if string(order) != "2026-12-01" {
		t.Errorf("the teacher's order is %q", order)
	}
	// what is won here now is this device's
	s.save(t, progressFile, `{"xp":35}`)
	s.gather(t, "anna")
	data, _ := os.ReadFile(s.path(EarnedFile))
	want := `{"here":"mac","parts":{"mac":{"xp":15,"stars":0},` +
		`"phone":{"xp":20,"stars":0}}}`
	if string(data) != want {
		t.Errorf("the parts are %s", data)
	}
}

// What must not be taken in leaves every file as it was.
func TestNotTakenIn(t *testing.T) {
	good := documentOf(`{"xp":30}`, "a\nb\nc\n")
	for _, c := range []struct {
		name   string
		newer  []byte
		played bool
		want   error
	}{
		{"played meanwhile", good, true, ErrPlayed},
		{"fewer points", documentOf(`{"xp":9}`, "a\nb\n"), false, errLess},
		{"fewer answers", documentOf(`{"xp":30}`, "a\n"), false, errLess},
		{"no progress", []byte(`{"filer":{}}`), false, errLess},
		{"damaged", documentOf(`{"xp":`, "a\nb\n"), false, errNotSound},
		{"newer", []byte(`{"versjon":2}`), false, errNewFormat},
		{"not a document", []byte(`<html>`), false, nil},
	} {
		s := syncFolder(t, `{"xp":10}`, "a\nb\n")
		s.signIn(t, "anna", false)
		sent := s.gather(t, "anna")
		if c.played {
			s.save(t, "svar.jsonl", "a\nb\nmine\n")
		}
		log := s.log()
		changed, err := s.TakeIn(sent, Reply{Newer: c.newer}, "mac")
		if changed || err == nil || c.want != nil &&
			!errors.Is(err, c.want) {
			t.Errorf("%s: changed %v, %v", c.name, changed, err)
		}
		if s.progress(t).XP != 10 || s.log() != log {
			t.Errorf("%s: the files are changed", c.name)
		}
	}
}

// A save that does not parse is not sent.
func TestDamagedIsNotSent(t *testing.T) {
	s := syncFolder(t, `{"xp":`, "a\n")
	s.signIn(t, "anna", false)
	if _, err := s.Gather("anna", "mac"); !errors.Is(err, errNotSound) {
		t.Errorf("gathered: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.dir, EarnedFile)); err == nil {
		t.Error("parts were made of it")
	}
}
