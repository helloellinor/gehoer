package main

// The apps and the browsers on one account, all through the server: the
// apps with the code they are built of (drill.Sync). All is made up.

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// installed is a phone or a Mac with the game.
type installed struct {
	x               tester
	session, device string
	dir             string
	sync            drill.Sync
	step            int

	before bool // the server is one from before progress/added
	twice  bool // each upload is sent twice
}

func (a *installed) ID() string     { return a.x.accountOf(a.session) }
func (a *installed) Device() string { return a.device }

func (a *installed) Exchange(document []byte) (drill.Reply, error) {
	return drill.Exchange(func(method, path string, body []byte) (int,
		[]byte, error) {
		if a.before && strings.HasPrefix(path, "progress/") {
			return http.StatusNotFound, nil, nil
		}
		a.x.s.hits = map[string][]time.Time{}
		if a.twice && method == "PUT" {
			// the first answer is lost
			a.x.do(method, "/gehoer-lagring/"+path, a.session,
				string(body))
		}
		w := a.x.do(method, "/gehoer-lagring/"+path, a.session,
			string(body))
		return w.Code, w.Body.Bytes(), nil
	}, document)
}

func newApp(x tester, session, device string) *installed {
	dir := x.t.TempDir()
	return &installed{x: x, session: x.oneMore(session), device: device,
		dir: dir, sync: drill.SyncIn(dir)}
}

func (a *installed) file(name string) string {
	data, _ := os.ReadFile(filepath.Join(a.dir, name))
	return string(data)
}

func (a *installed) files() map[string]string {
	return map[string]string{answersKey: a.file("svar.jsonl"),
		progressKey: a.file("framgang.json")}
}

// copyTo is another device, set up from a backup of this one, and the
// game opened there.
func (a *installed) copyTo(device string) *installed {
	b := newApp(a.x, a.session, device)
	if err := os.CopyFS(b.dir, os.DirFS(a.dir)); err != nil {
		a.x.t.Fatal(err)
	}
	p := progressOf(a.x.t, b.files())
	err := b.sync.Begin(device, drill.EarnedPart{XP: p.XP, Stars: p.Stars})
	if err != nil {
		a.x.t.Fatal(err)
	}
	return b
}

// play is one right answer for so many points.
func (a *installed) play(xp int) {
	a.x.t.Helper()
	a.step++
	a.write(xp, a.file("svar.jsonl")+fmt.Sprintf(`{"time":`+
		`"2026-12-05T10:%02d:%02dZ","shape":7,"chosen":7,"who":"%s"}`,
		a.step/60, a.step%60, a.device)+"\n")
}

// points are won where no answer is kept, as in the rhythms.
func (a *installed) points(xp int) { a.write(xp, a.file("svar.jsonl")) }

func (a *installed) write(xp int, log string) {
	a.x.t.Helper()
	p := map[string]any{"xp": 0.0}
	if text := a.file("framgang.json"); text != "" {
		if err := json.Unmarshal([]byte(text), &p); err != nil {
			a.x.t.Fatal(err)
		}
	}
	p["xp"] = p["xp"].(float64) + float64(xp)
	for name, text := range map[string]string{
		"framgang.json": asJSON(a.x.t, p), "svar.jsonl": log} {
		err := os.WriteFile(filepath.Join(a.dir, name), []byte(text), 0o600)
		if err != nil {
			a.x.t.Fatal(err)
		}
	}
}

// never is for an exchange that is not cut off.
const never = -1

// inStep does what the game does after a round. With 0 for killed, the
// app is killed before the answer comes, with 1 when it is made ready,
// with more as it is put in place, before that many files less two are.
func (a *installed) inStep(killed int) {
	a.x.t.Helper()
	must := func(err error) {
		a.x.t.Helper()
		if err != nil {
			a.x.t.Fatal(err)
		}
	}
	must(a.sync.Finish()) // the app starts
	_, err := a.sync.SignIn(a.ID())
	must(err)
	sent, err := a.sync.Gather(a.ID(), a.device)
	must(err)
	reply, err := a.Exchange(sent.Document)
	must(err)
	if killed == 0 {
		return
	}
	fresh, err := a.sync.Prepare(sent, reply, a.device)
	must(err)
	if fresh == nil {
		return
	}
	if killed == never {
		must(fresh.Place(&drill.Progress{}, &drill.CardStore{}))
		return
	}
	if killed == 1 {
		return
	}
	state := filepath.Join(a.dir, "account.json")
	must(os.Rename(filepath.Join(a.dir, "moving.json.staged"), state))
	for _, name := range []string{"svar.jsonl", "bonus.jsonl",
		"kort.json", "earned.json", "framgang.json"}[:killed-2] {
		to := filepath.Join(a.dir, name)
		if _, err := os.Stat(to + ".staged"); err == nil {
			must(os.Rename(to+".staged", to))
		}
	}
}

// wantAll checks that each has all the answers, and the points exactly.
func wantAll(t *testing.T, xp, answers int, all ...map[string]string) {
	t.Helper()
	for i, files := range all {
		p, n := progressOf(t, files), len(answersIn(files))
		if p.XP != xp || n != answers {
			t.Errorf("device %d: %d points and %d answers, want "+
				"%d and %d", i, p.XP, n, xp, answers)
		}
	}
}

// A player with 50 points in the browser signs in on a fresh phone. Both
// play before either has heard of the other, and the browser's page is
// from before there were names. The past that they share counts once, and
// what each has won once.
func TestFreshPhone(t *testing.T) {
	for _, c := range [][2]int{{1, 5}, {5, 1}, {4, 4}} {
		x, web := newMerger(t)
		b := &browsers{x: x, sessions: []string{web},
			files: []map[string]string{played(0, 5, "web")},
			sent:  map[string]bool{}, earned: 50}
		b.send(0, false)
		phone := newApp(x, web, "phone")
		phone.inStep(never)
		for range c[1] {
			phone.play(20)
			b.earned += 20
		}
		phone.inStep(never)
		for i := range c[0] {
			b.play(0, 40+i, 20)
		}
		for range 2 {
			b.send(0, false)
			phone.inStep(never)
		}
		wantAll(t, b.earned, 5+c[0]+c[1], x.held(web), b.files[0],
			phone.files())
	}
}

// Two phones, one of them set up as a copy of the other before the game
// kept parts. They are merged, all the answers are there, and the points
// they share count once. What the one with the fewest won before the
// first sign-in, beyond what its answers tell of, nobody can know.
func TestCopiedPhone(t *testing.T) {
	x, session := newMerger(t)
	first := newApp(x, session, "first")
	second := newApp(x, session, "second")
	for range 5 {
		first.play(20)
	}
	for _, name := range []string{"svar.jsonl", "framgang.json"} {
		err := os.WriteFile(filepath.Join(second.dir, name),
			[]byte(first.file(name)), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}
	first.play(20)
	second.play(20)
	second.play(20)
	known := 5*20 + 2*20 + pointsPerRight
	for i := range 4 {
		first.inStep(never)
		second.inStep(never)
		wantAll(t, known+40*i, 8+2*i, second.files())
		first.play(20) // and from now on all is known
		second.play(20)
	}
	if n := len(x.apart(session)); n != 0 {
		t.Errorf("%d beside", n)
	}
}

// The browser's own settings stay, also when an app is ahead of it and
// its file takes the place of the account's; and one that the player
// changes in the browser is changed.
func TestBrowserKeepsItsSettings(t *testing.T) {
	x, web := newMerger(t)
	mine := with(played(0, 5, "web"), progressKey, `{`, `{"voiceOff":true,`+
		`"buzzOff":true,"remindOff":true,"keyNamesOff":true,"lang":"en",`)
	x.keep(web, mine)
	phone := newApp(x, web, "phone")
	for i := range 3 {
		phone.inStep(never)
		p := progressOf(t, x.held(web))
		if !p.VoiceOff || !p.BuzzOff || !p.RemindOff || !p.KeyNamesOff ||
			p.Lang != "en" || p.XP != 50+20*i {
			t.Fatalf("after %d rounds: %+v", i, p)
		}
		if own := progressOf(t, phone.files()); own.VoiceOff {
			t.Error("the phone is silent, as the browser")
		}
		phone.play(20)
	}
	phone.inStep(never)
	loud := x.held(web)
	loud = with(loud, progressKey, `"voiceOff": true`, `"voiceOff": false`)
	x.keep(web, loud)
	phone.play(20)
	phone.inStep(never)
	if p := progressOf(t, x.held(web)); p.VoiceOff || !p.BuzzOff {
		t.Errorf("changed in the browser, and now %+v", p)
	}
}

// A Mac and a phone with progress from before they signed in, and a
// browser that has been signed in all along, play in any order. Now and
// then an app is killed on the way, before the answer comes or with half
// of it put in place, and plays on after a new start. On the way comes a
// new phone, and one set up from the Mac's backup. Some points are won where
// no answer is kept. At last all have it all, to the point.
func TestAppsAndABrowser(t *testing.T) {
	seeds := uint64(12)
	if n, err := strconv.ParseUint(os.Getenv("SEEDS"), 10,
		64); err == nil {
		seeds = n
	}
	for seed := range seeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel() // most of the time is the disk's
			appsAtRandom(t, seed)
		})
	}
}

func appsAtRandom(t *testing.T, seed uint64) {
	x, session := newMerger(t)
	r := rand.New(rand.NewPCG(seed, 3))
	b := &browsers{x: x, sessions: []string{session},
		files: []map[string]string{played(0, 5, "web")},
		sent:  map[string]bool{}, earned: 50}
	b.send(0, false)
	apps := []*installed{newApp(x, session, "mac"),
		newApp(x, session, "phone")}
	win := func(a *installed) {
		xp := 10 + r.IntN(30)
		if r.IntN(4) == 0 {
			a.points(xp)
		} else {
			a.play(xp)
		}
		b.earned += xp
	}
	for _, a := range apps { // before they signed in
		a.play(10) // else two pasts without an answer look the same
		b.earned += 10
		for range r.IntN(5) {
			win(a)
		}
	}
	newPhone, backup := 5+r.IntN(20), 5+r.IntN(20)
	for step := range 40 {
		if step == newPhone {
			apps = append(apps, newApp(x, session, "new"))
		}
		if step == backup {
			if err := apps[0].sync.Finish(); err != nil {
				t.Fatal(err)
			}
			apps[0].inStep(never) // the parts are begun by then
			for range r.IntN(3) {
				win(apps[0])
			}
			apps = append(apps, apps[0].copyTo("restored"))
		}
		for _, a := range apps { // started anew, as after a kill
			if err := a.sync.Finish(); err != nil {
				t.Fatal(err)
			}
		}
		switch who := r.IntN(len(apps) + 1); who {
		case len(apps):
			b.play(0, step, 10+r.IntN(30))
			b.send(0, r.IntN(3) == 0)
		default:
			win(apps[who])
			if r.IntN(3) > 0 {
				killed := never
				if r.IntN(2) == 0 {
					killed = r.IntN(8)
				}
				apps[who].before = r.IntN(4) == 0
				apps[who].twice = r.IntN(4) == 0
				apps[who].inStep(killed)
			}
		}
	}
	for range 2 {
		for _, a := range apps {
			a.inStep(never)
		}
		b.send(0, false)
	}
	all := []map[string]string{b.files[0]}
	for _, a := range apps {
		all = append(all, a.files())
	}
	for i, files := range all {
		n, xp := len(answersIn(files)), progressOf(t, files).XP
		if n != len(answersIn(all[0])) || xp != b.earned {
			t.Errorf("seed %d, device %d: %d answers, %d points "+
				"of %d", seed, i, n, xp, b.earned)
		}
	}
}
