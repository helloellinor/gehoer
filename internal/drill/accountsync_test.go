package drill

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/files"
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
	fresh, err := s.SignIn(account)
	if err != nil || (fresh != nil) != changes {
		t.Fatalf("%s signs in: %v, %v", account, fresh, err)
	}
	if fresh != nil {
		if err := fresh.Place(&Progress{}, &CardStore{}); err != nil {
			t.Fatal(err)
		}
	}
}

// takeIn makes an answer ready and puts it in place.
func (s Sync) takeIn(sent Sent, r Reply) (p Progress, c CardStore, err error) {
	fresh, err := s.Prepare(sent, r, "mac")
	if err == nil {
		err = fresh.Place(&p, &c)
	}
	return p, c, err
}

// wantNoneStaged fails when anything is left beside the files.
func (s Sync) wantNoneStaged(t *testing.T) {
	t.Helper()
	left, _ := filepath.Glob(s.path("*" + stagedEnd + "*"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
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

// documentOf is an account's document, with the 10 points that this
// device had when it began to keep parts, and 20 from a phone.
func documentOf(progress, log string) []byte {
	past := PastName(firstAnswer(map[string][]byte{
		"svar.jsonl": []byte(log)}))
	data, _ := json.Marshal(document{Version: 1, Files: map[string]string{
		documentFolder + progressFile: progress,
		documentFolder + "svar.jsonl": log,
		documentFolder + EarnedFile: `{"parts":{"` + past +
			`":{"xp":10},"phone":{"xp":20}}}`}})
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
	s.wantNoneStaged(t)
	if _, err := s.SignIn("../anna"); err == nil {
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
	s.save(t, progressFile+stagedEnd, `{"xp":10}`)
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

// Killed at any point while another's files are put in place: after the
// next start they are all the one's or all the other's.
func TestKilledInASwitch(t *testing.T) {
	for steps := 0; ; steps++ {
		s := syncFolder(t, `{"xp":10}`, "a\n")
		s.save(t, "bonus.jsonl", "a\n")
		s.signIn(t, "anna", false)
		fresh, err := s.SignIn("bo")
		if err != nil {
			t.Fatal(err)
		}
		// what Place does, in its order
		do := []func() error{func() error {
			return os.Rename(s.path(movingFile)+stagedEnd,
				s.path(stateFile))
		}}
		for _, name := range fresh.state.Gone[1:] {
			do = append(do, func() error {
				return os.Remove(s.path(name))
			})
		}
		for _, name := range fresh.staged {
			do = append(do, func() error {
				return os.Rename(s.path(name)+stagedEnd,
					s.path(name))
			})
		}
		if steps > len(do) {
			return
		}
		for _, one := range do[:steps] {
			if err := one(); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Finish(); err != nil {
			t.Fatal(err)
		}
		xp, log, who := 0, "", "bo"
		if steps == 0 {
			xp, log, who = 10, "a\n", "anna"
		}
		if p := s.progress(t); p.XP != xp || s.log() != log {
			t.Errorf("after %d: %d points, log %q", steps, p.XP,
				s.log())
		}
		s.gather(t, who)
		s.wantNoneStaged(t)
	}
}

// The account's is taken in, with the device's settings, and what was
// here is copied the first time.
func TestTakeIn(t *testing.T) {
	s := syncFolder(t, `{"xp":10,"voiceOff":true,"lang":"fransk"}`, "a\n")
	s.signIn(t, "anna", false)
	sent := s.gather(t, "anna")
	if !s.Synced("anna").IsZero() {
		t.Error("in step before anything was sent")
	}
	r := Reply{Newer: documentOf(`{"xp":30,"lang":"bokmål"}`, "a\nb\n"),
		Repair: "2026-12-01"}
	inMemory, _, err := s.takeIn(sent, r)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []Progress{s.progress(t), inMemory} {
		if p.XP != 30 || !p.VoiceOff || p.Lang != "fransk" ||
			s.log() != "a\nb\n" {
			t.Errorf("%+v, log %q", p, s.log())
		}
	}
	s.wantNoneStaged(t)
	if s.Synced("anna").IsZero() {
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
	want := `{"here":"mac","parts":{"` + PastName("a") +
		`":{"xp":10,"stars":0},"mac":{"xp":5,"stars":0},` +
		`"phone":{"xp":20,"stars":0}}}`
	if string(data) != want {
		t.Errorf("the parts are %s", data)
	}
}

// What was measured of the device, as its sound's delay, is the device's:
// it is not sent, copied, laid aside with an account or taken in, also if
// the account has one.
func TestMeasuredStaysHere(t *testing.T) {
	const mine = `{"delay":"of this device"}`
	measured := []string{filepath.Join("measured", "rhythm.json"),
		"rhythm.json"}
	s := syncFolder(t, `{"xp":10}`, "a\n")
	for _, name := range measured {
		s.save(t, name, mine)
	}
	s.signIn(t, "anna", false)
	sent := s.gather(t, "anna")
	if strings.Contains(string(sent.Document), "rhythm.json") ||
		strings.Contains(string(sent.Document), "of this device") {
		t.Errorf("sent: %s", sent.Document)
	}

	var d document
	err := json.Unmarshal(documentOf(`{"xp":30}`, "a\nb\n"), &d)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range measured {
		d.Files[documentFolder+filepath.ToSlash(name)] = `{"delay":"other"}`
	}
	newer, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.takeIn(sent, Reply{Newer: newer}); err != nil {
		t.Fatal(err)
	}
	if p := s.progress(t); p.XP != 30 {
		t.Errorf("not taken in: %d points", p.XP)
	}
	s.signIn(t, "bo", true)

	var found []string
	err = filepath.WalkDir(s.dir, func(path string, e fs.DirEntry,
		err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if strings.Contains(string(data), `"delay"`) ||
			strings.Contains(path, "rhythm") {
			name, _ := filepath.Rel(s.dir, path)
			found = append(found, name)
			if string(data) != mine {
				t.Errorf("%s is now %s", name, data)
			}
		}
		return err
	})
	if err != nil || !slices.Equal(found, measured) {
		t.Errorf("measured lies in %v, %v", found, err)
	}
	if all, err := CopiesIn(s.dir).List(); err != nil || len(all) == 0 {
		t.Errorf("nothing was copied: %v", err)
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
		_, _, err := s.takeIn(sent, Reply{Newer: c.newer})
		if err == nil || c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
		s.wantNoneStaged(t)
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

// Something is saved after the answer was made ready: it is not put in
// place, whatever was saved.
func TestPlayedWhileReady(t *testing.T) {
	// what a kill left, before anything was put in place
	cut := syncFolder(t, `{"xp":10}`, "a\n")
	cut.save(t, "svar.jsonl"+stagedEnd, "b\n")
	cut.save(t, "kort.json"+stagedEnd+".123.tmp", `{"ca`)
	if err := cut.Finish(); err != nil {
		t.Fatal(err)
	}
	cut.wantNoneStaged(t)
	if cut.log() != "a\n" {
		t.Errorf("the log is now %q", cut.log())
	}

	for name, play := range map[string]func(t *testing.T, s Sync){
		"an answer": func(t *testing.T, s Sync) {
			err := files.AppendSaved(s.path("svar.jsonl"),
				[]byte("mine\n"))
			if err != nil {
				t.Fatal(err)
			}
		},
		"as many points": func(t *testing.T, s Sync) {
			// the same length, and maybe in the same moment
			s.save(t, progressFile, `{"xp":11}`)
		},
		"the first card": func(t *testing.T, s Sync) {
			s.save(t, "kort.json", `{"cards":{}}`)
		},
	} {
		s := syncFolder(t, `{"xp":10}`, "a\n")
		s.signIn(t, "anna", false)
		sent := s.gather(t, "anna")
		fresh, err := s.Prepare(sent, Reply{Newer: documentOf(
			`{"xp":30}`, "a\nb\n")}, "mac")
		if err != nil {
			t.Fatal(err)
		}
		play(t, s)
		p := Progress{XP: 5}
		err = fresh.Place(&p, &CardStore{})
		if !errors.Is(err, ErrPlayed) || p.XP != 5 ||
			strings.Contains(s.log(), "b") {
			t.Errorf("%s: %v, %d points, log %q", name, err, p.XP,
				s.log())
		}
		s.wantNoneStaged(t)
	}
}

// An account with points that have no name: from a page before there were
// names, or let in by an older server. None of them is this device's own,
// also when it wins more.
func TestUnnamedIsNotThisDevices(t *testing.T) {
	for parts, want := range map[string]string{
		"": `{"` + PastName("a") + `":{"xp":30,"stars":0},` +
			`"mac":{"xp":5,"stars":0}}`,
		`{"parts":{"phone":{"xp":20}}}`: `{"mac":{"xp":5,"stars":0},` +
			`"old-program":{"xp":10,"stars":0},` +
			`"phone":{"xp":20,"stars":0}}`,
	} {
		s := syncFolder(t, `{"xp":0}`, "")
		s.signIn(t, "anna", false)
		d, err := json.Marshal(document{Version: 1,
			Files: map[string]string{
				documentFolder + progressFile: `{"xp":30}`,
				documentFolder + "svar.jsonl": "a\nb\n",
				documentFolder + EarnedFile:   parts}})
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = s.takeIn(s.gather(t, "anna"), Reply{Newer: d})
		if err != nil {
			t.Fatal(err)
		}
		s.save(t, progressFile, `{"xp":35}`)
		s.gather(t, "anna")
		data, _ := os.ReadFile(s.path(EarnedFile))
		want = `{"here":"mac","parts":` + want + `}`
		if string(data) != want {
			t.Errorf("%q: the parts are %s\nwant %s", parts, data,
				want)
		}
	}
}

// The account has as many points in all, and yet not those won here. It
// is not taken: they would be gone.
func TestOwnPointsAreNotGiven(t *testing.T) {
	s := syncFolder(t, `{"xp":0}`, "")
	s.signIn(t, "anna", false)
	s.gather(t, "anna")
	s.save(t, progressFile, `{"xp":7}`) // won here, in no answer
	_, err := s.Prepare(s.gather(t, "anna"),
		Reply{Newer: documentOf(`{"xp":30}`, "a\nb\n")}, "mac")
	if !errors.Is(err, errLess) {
		t.Errorf("taken: %v", err)
	}
}

// A browser may keep its answers packed. An app gets them plain, for it
// counts them so.
func TestPackedIsUnpacked(t *testing.T) {
	var log strings.Builder
	for i := range 3000 {
		fmt.Fprintf(&log, `{"time":"2026-12-01T10:%02d:%02dZ",`+
			`"kind":0,"shape":3,"chosen":3,"root":30}`+"\n",
			i/60%60, i%60)
	}
	packed := files.PackLines(slices.Values(strings.Split(
		strings.TrimSuffix(log.String(), "\n"), "\n")))
	if !files.HasPacked(packed) {
		t.Fatal("not packed to begin with")
	}
	BuildShapes()
	s := syncFolder(t, `{"xp":0}`, "")
	s.signIn(t, "anna", false)
	_, cards, err := s.takeIn(s.gather(t, "anna"),
		Reply{Newer: documentOf(`{"xp":30000}`, packed)})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(cards.Answers()); n != 3000 || s.log() != log.String() {
		t.Errorf("%d answers of 3000", n)
	}
}
