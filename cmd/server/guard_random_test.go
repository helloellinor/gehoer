package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Four devices play, send, lie still, and sign in again, in any order.
// After each upload every answer that was ever sent is on the server,
// and what stands has never gone down.
func TestNothingIsEverLost(t *testing.T) {
	for seed := range uint64(12) {
		x := newTester(t)
		session := x.codeAccount()
		r := rand.New(rand.NewPCG(seed, 1))
		devices := make([]map[string]string, 4)
		for i := range devices {
			devices[i] = played(3, 0, "")
		}
		sent := map[string]bool{}
		xp, level, best := 0, 0, 0
		for step := range 45 {
			who := r.IntN(len(devices))
			d := devices[who]
			switch r.IntN(4) {
			case 0: // signs in again: what stands takes its place
				w := x.do("GET", "/gehoer-lagring/framgang",
					session, nil)
				if w.Code == http.StatusOK {
					devices[who] = x.held(session)
				}
				continue
			case 1: // only opens the page
			default:
				devices[who] = playOn(t, r, d, step, who)
			}
			x.s.hits = map[string][]time.Time{}
			x.keep(session, devices[who])
			ours, _ := linesOf(devices[who][answersKey])
			for line := range ours {
				sent[line] = true
			}

			main := x.held(session)
			var p struct {
				XP    int            `json:"xp"`
				Level int            `json:"bestLevel"`
				Best  map[string]int `json:"best"`
			}
			_ = json.Unmarshal([]byte(main[progressKey]), &p)
			if p.XP < xp || p.Level < level || p.Best["a"] < best {
				t.Fatalf("seed %d, step %d: went down: %+v, "+
					"from %d, %d, %d", seed, step, p, xp,
					level, best)
			}
			xp, level, best = p.XP, p.Level, p.Best["a"]
			all := main[answersKey]
			for _, c := range x.apart(session) {
				all += c[answersKey]
			}
			for line := range sent {
				if !strings.Contains(all, line) {
					t.Fatalf("seed %d, step %d: lost %s",
						seed, step, line)
				}
			}
		}
	}
}

// playOn is a device's files after one more answer.
func playOn(t *testing.T, r *rand.Rand, d map[string]string,
	step, who int) map[string]string {
	t.Helper()
	var p map[string]any
	if err := json.Unmarshal([]byte(d[progressKey]), &p); err != nil {
		t.Fatal(err)
	}
	p["xp"] = p["xp"].(float64) + 10 + float64(r.IntN(30))
	level, _ := p["bestLevel"].(float64)
	p["bestLevel"] = max(level, float64(r.IntN(12)))
	best, _ := p["best"].(map[string]any)
	old, _ := best["a"].(float64)
	p["best"] = map[string]any{"a": max(old, float64(r.IntN(100)))}
	text, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{progressKey: string(text),
		cardsKey: d[cardsKey],
		answersKey: d[answersKey] + fmt.Sprintf(
			`{"time":"2026-12-05T10:00:%02dZ","who":%d}`+"\n",
			step, who)}
}
