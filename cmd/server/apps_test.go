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
}

func (a *installed) ID() string     { return a.x.accountOf(a.session) }
func (a *installed) Device() string { return a.device }

func (a *installed) Exchange(document []byte) (r drill.Reply, err error) {
	x := a.x
	x.s.hits = map[string][]time.Time{}
	w := x.do("PUT", "/gehoer-lagring/framgang", a.session,
		json.RawMessage(document))
	if w.Code == http.StatusNoContent {
		return r, nil
	}
	if answer[map[string]any](x, w)["newer"] == true {
		r.Newer = x.do("GET", "/gehoer-lagring/framgang", a.session,
			nil).Body.Bytes()
	}
	return r, nil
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

// inStep does what the game does after a round. lost: the answer never
// came.
func (a *installed) inStep(lost bool) {
	a.x.t.Helper()
	_, err := a.sync.SignedIn(a.ID())
	var sent drill.Sent
	if err == nil {
		sent, err = a.sync.Gather(a.ID(), a.device)
	}
	if err != nil {
		a.x.t.Fatal(err)
	}
	reply, _ := a.Exchange(sent.Document)
	if lost {
		return
	}
	if _, err := a.sync.TakeIn(sent, reply, a.device); err != nil {
		a.x.t.Fatal(err)
	}
}

// A Mac and a phone with progress from before they signed in, and a
// browser that has been signed in all along, play in any order. Now and
// then an answer is lost on the way. At last all three have it all, to
// the point.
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
		switch who := r.IntN(3); who {
		case 2:
			b.play(0, step, 10+r.IntN(30))
			b.send(0, r.IntN(3) == 0)
		default:
			win(apps[who])
			if r.IntN(3) > 0 {
				apps[who].inStep(r.IntN(4) == 0)
			}
		}
	}
	for range 2 {
		for _, a := range apps {
			a.inStep(false)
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
