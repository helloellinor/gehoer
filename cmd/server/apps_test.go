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

// play is one right answer for so many points.
func (a *installed) play(xp int) {
	a.x.t.Helper()
	p := map[string]any{"xp": 0.0}
	if text := a.file("framgang.json"); text != "" {
		if err := json.Unmarshal([]byte(text), &p); err != nil {
			a.x.t.Fatal(err)
		}
	}
	p["xp"] = p["xp"].(float64) + float64(xp)
	a.step++
	log := a.file("svar.jsonl") + fmt.Sprintf(`{"time":`+
		`"2026-12-05T10:%02d:%02dZ","shape":7,"chosen":7,"who":"%s"}`,
		a.step/60, a.step%60, a.device) + "\n"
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

// A Mac and a phone with progress from before they signed in, and a
// browser that has been signed in all along, play in any order. Now and
// then an app is killed on the way, before the answer comes or with half
// of it put in place, and plays on after a new start; the server is now
// and then the one from before, and some uploads come twice. At last all
// three have it all, to the point.
func TestAppsAndABrowser(t *testing.T) {
	for seed := range uint64(12) {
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
		a.play(xp)
		b.earned += xp
	}
	for _, a := range apps { // before they signed in
		for range 1 + r.IntN(5) {
			win(a)
		}
	}
	for step := range 30 {
		for _, a := range apps { // started anew, as after a kill
			if err := a.sync.Finish(); err != nil {
				t.Fatal(err)
			}
		}
		switch who := r.IntN(3); who {
		case 2:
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
	all := []map[string]string{b.files[0], apps[0].files(),
		apps[1].files()}
	for i, files := range all {
		n, xp := len(answersIn(files)), progressOf(t, files).XP
		if n != len(answersIn(all[0])) || xp != b.earned {
			t.Errorf("seed %d, device %d: %d answers, %d points "+
				"of %d", seed, i, n, xp, b.earned)
		}
	}
}
