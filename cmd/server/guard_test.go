package main

// Older progress never takes the place of newer (guard.go). All the
// progress here is made up.

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// played is a device's files after so many answers from day one on, the
// answers named by who gave them.
func played(shared, own int, who string) map[string]string {
	var log strings.Builder
	line := func(i int, who string) {
		fmt.Fprintf(&log, `{"time":"2026-12-%02dT10:%02d:00+01:00",`+
			`"shape":7,"chosen":7,"who":"%s"}`+"\n",
			1+i/60, i%60, who)
	}
	for i := range shared {
		line(i, "both")
	}
	for i := range own {
		line(shared+i, who)
	}
	n := shared + own
	return map[string]string{
		answersKey: log.String(),
		progressKey: fmt.Sprintf(`{"xp":%d,"stars":%d,"bestLevel":%d,`+
			`"best":{"intervall/0":%d},"scoreScale":2,`+
			`"goalDay":"2026-12-%02d"}`, 10*n, n/5, 1+n/20,
			min(100, n), 1+n/60),
		cardsKey: fmt.Sprintf(`{"cards":{"0/7/0":{"Due":`+
			`"2026-12-20T10:00:00Z","Reps":%d,"LastReview":`+
			`"2026-12-%02dT10:%02d:00Z"}}}`, n, 1+n/60, n%60),
	}
}

// with is files with one of them changed.
func with(files map[string]string, key, old, new string) map[string]string {
	files = maps.Clone(files)
	files[key] = strings.Replace(files[key], old, new, 1)
	return files
}

// keep uploads files and gives what was answered.
func (x tester) keep(session string, files map[string]string) map[string]any {
	x.t.Helper()
	x.s.hits = map[string][]time.Time{}
	w := x.do("PUT", "/gehoer-lagring/framgang", session,
		map[string]any{"versjon": 1, "filer": files})
	if w.Code == http.StatusNoContent {
		return nil
	}
	return answer[map[string]any](x, w)
}

// held is the files that the server gives back.
func (x tester) held(session string) map[string]string {
	x.t.Helper()
	w := x.do("GET", "/gehoer-lagring/framgang", session, nil)
	x.wantStatus("GET framgang", w, 200)
	return answer[struct {
		Files map[string]string `json:"filer"`
	}](x, w).Files
}

// apart is the files of every copy kept beside the progress.
func (x tester) apart(session string) (all []map[string]string) {
	x.t.Helper()
	account := answer[map[string]any](x, x.do("GET",
		"/gehoer-lagring/konto", session, nil))["konto"].(string)
	for _, text := range x.filesIn("apart", account) {
		var d struct {
			Files map[string]string `json:"filer"`
		}
		if err := json.Unmarshal([]byte(text), &d); err != nil {
			d.Files = map[string]string{"damaged": text}
		}
		all = append(all, d.Files)
	}
	return all
}

// The review's fault: a laptop signed in long ago only opens the page.
func TestOldDeviceReplacesNothing(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	month := played(100, 0, "")
	x.keep(session, month)
	for range 2 { // and again: an old page sends at each visit
		got := x.keep(session, played(40, 0, ""))
		if got["newer"] != true {
			t.Errorf("answered %v, want newer", got)
		}
		if !maps.Equal(x.held(session), month) {
			t.Fatal("the older progress took the newer one's place")
		}
	}
	if n := len(x.apart(session)); n != 0 {
		t.Errorf("%d copies of what the newer has already", n)
	}
	// and the phone plays on as before
	more := played(120, 0, "")
	if got := x.keep(session, more); got != nil {
		t.Errorf("the phone is answered %v", got)
	}
	if !maps.Equal(x.held(session), more) {
		t.Error("the phone's own progress was not kept")
	}
}

// Both have played on since they were in step. The one with the most
// play stands, the other is kept beside it, and each may play on.
func TestBothSidesAreKept(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	x.keep(session, played(40, 60, "phone"))
	laptop := played(40, 5, "laptop")
	if got := x.keep(session, laptop); got["apart"] != true {
		t.Errorf("the laptop is answered %v", got)
	}
	want := func(what string, main map[string]string,
		beside ...map[string]string) {
		t.Helper()
		if got := x.held(session); got[answersKey] != main[answersKey] {
			t.Errorf("%s: the wrong side stands", what)
		}
		all := x.apart(session)
		if len(all) != len(beside) {
			t.Fatalf("%s: %d copies, want %d", what, len(all),
				len(beside))
		}
		for i := range all {
			if all[i][answersKey] != beside[i][answersKey] {
				t.Errorf("%s: the wrong copy", what)
			}
		}
	}
	want("the laptop played a little", played(40, 60, "phone"), laptop)

	// a later upload of the same device takes its own copy's place
	laptop = played(40, 20, "laptop")
	x.keep(session, laptop)
	want("and a little more", played(40, 60, "phone"), laptop)

	// until it has played the most
	laptop = played(40, 90, "laptop")
	x.keep(session, laptop)
	want("the laptop passes", laptop, played(40, 60, "phone"))
	x.keep(session, played(40, 70, "phone"))
	want("the phone plays on", laptop, played(40, 70, "phone"))

	// a device that has joined both leaves nothing to keep beside
	both := played(40, 90, "laptop")
	both[answersKey] += strings.TrimPrefix(
		played(40, 70, "phone")[answersKey], played(40, 0, "")[answersKey])
	x.keep(session, both)
	want("joined", both)
}

// The best level and the records are the highest any device has had,
// whichever stands, and the copy beside is as it was sent.
func TestRecordsNeverGoDown(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	phone := with(played(40, 60, "phone"), progressKey,
		`"best":{"intervall/0":100}`, `"best":{"intervall/0":100,`+
			`"akkord/1":80},"medals":{"0/7":3},"scores":{"spel":900}`)
	x.keep(session, phone)
	laptop := with(played(40, 90, "laptop"), progressKey,
		`"best":{"intervall/0":100},"scoreScale":2`,
		`"best":{"intervall/0":70,"skala/2":90},"medals":{"0/7":1},`+
			`"scores":{"spel":400},"scoreScale":2,"newField":{"a":1}`)
	laptop[progressKey] = strings.Replace(laptop[progressKey],
		`"bestLevel":7`, `"bestLevel":2`, 1)
	for range 2 { // the second time as its own next upload
		x.keep(session, laptop)
		var got struct {
			Best   map[string]int `json:"best"`
			Medals map[string]int `json:"medals"`
			Scores map[string]int `json:"scores"`
			Level  int            `json:"bestLevel"`
			XP     int            `json:"xp"`
			New    map[string]int `json:"newField"`
		}
		_ = json.Unmarshal([]byte(x.held(session)[progressKey]), &got)
		want := `{map[akkord/1:80 intervall/0:100 skala/2:90] ` +
			`map[0/7:3] map[spel:900] 6 1300 map[a:1]}`
		if s := fmt.Sprint(got); s != want {
			t.Errorf("stands\n%s, want\n%s", s, want)
		}
		all := x.apart(session)
		if len(all) != 1 || !maps.Equal(all[0], phone) {
			t.Fatalf("%d copies, want the phone's as sent", len(all))
		}
	}
}

// Only a setting or the day has changed: the later one stands.
func TestSamePlay(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	x.keep(session, played(100, 0, ""))
	quiet := with(played(100, 0, ""), progressKey, `{`, `{"voiceOff":true,`)
	x.keep(session, quiet)
	if !maps.Equal(x.held(session), quiet) {
		t.Error("a changed setting was not kept")
	}
	yesterday := with(played(100, 0, ""), progressKey,
		`2026-12-02`, `2026-12-01`)
	x.keep(session, yesterday)
	if !maps.Equal(x.held(session), quiet) {
		t.Error("yesterday's took today's place")
	}
}

// What the server holds is damaged: sound progress takes its place, and
// the damaged is kept as it was. And the other way round.
func TestDamagedIsKept(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	good := played(50, 0, "")
	x.keep(session, good)
	account := answer[map[string]any](x, x.do("GET",
		"/gehoer-lagring/konto", session, nil))["konto"].(string)
	torn := `{"versjon":1,"filer":{"/gehoer-la`
	if err := os.WriteFile(x.s.progressFile(account), []byte(torn),
		0o600); err != nil {
		t.Fatal(err)
	}
	x.keep(session, good)
	if !maps.Equal(x.held(session), good) {
		t.Error("the damaged document stands")
	}
	if got := x.apart(session); len(got) != 1 ||
		got[0]["damaged"] != torn {
		t.Errorf("kept beside: %v", got)
	}
	cut := with(played(80, 0, ""), progressKey, `}`, ``)
	for range 3 { // sent at each visit: one copy all the same
		x.keep(session, cut)
	}
	if !maps.Equal(x.held(session), good) {
		t.Error("damaged progress took a sound one's place")
	}
	if n := len(x.apart(session)); n != 2 {
		t.Errorf("%d copies, want the two damaged", n)
	}
}

// Progress that can't be read just now is not written over.
func TestUnreadableProgressIsKept(t *testing.T) {
	x := newTester(t)
	logged(t)
	session := x.codeAccount()
	files := played(50, 0, "")
	x.keep(session, files)
	account := answer[map[string]any](x, x.do("GET",
		"/gehoer-lagring/konto", session, nil))["konto"].(string)
	unlock := x.lockFile(x.s.progressFile(account))
	x.wantStatus("PUT", x.do("PUT", "/gehoer-lagring/framgang", session,
		map[string]any{"filer": played(9, 0, "")}), 500)
	unlock()
	if !maps.Equal(x.held(session), files) {
		t.Error("progress that could not be read was written over")
	}
}

// With no room for one more copy the upload is refused, and nothing on
// the server is lost for it. The device still has its own.
func TestCopiesHaveALimit(t *testing.T) {
	x := newTester(t)
	logged(t)
	session := x.codeAccount()
	x.keep(session, played(10, 90, "phone"))
	for i := range maxApart {
		x.keep(session, played(10, 5, fmt.Sprint("device ", i)))
	}
	x.s.hits = map[string][]time.Time{}
	x.wantStatus("one too many", x.do("PUT", "/gehoer-lagring/framgang",
		session, map[string]any{"filer": played(10, 5, "last")}), 507)
	if n := len(x.apart(session)); n != maxApart {
		t.Errorf("%d copies, want %d", n, maxApart)
	}
	if x.held(session)[answersKey] !=
		played(10, 90, "phone")[answersKey] {
		t.Error("the progress changed")
	}
}

// An old device's upload must not end a teacher's repair, which waits
// for the device that has the broken streak.
func TestOldDeviceLeavesTheRepair(t *testing.T) {
	x := newTester(t)
	session := x.codeAccount()
	broken := with(played(100, 0, ""), progressKey, `{`,
		`{"brokenDays":9,"brokenLast":"2026-12-01",`)
	x.keep(session, broken)
	account := answer[map[string]any](x, x.do("GET",
		"/gehoer-lagring/konto", session, nil))["konto"].(string)
	if err := os.WriteFile(x.s.repairFile(account), []byte("2026-12-01"),
		0o600); err != nil {
		t.Fatal(err)
	}
	x.keep(session, played(40, 0, ""))
	if got := x.keep(session, broken); got["bot"] != "2026-12-01" {
		t.Errorf("the order is gone: %v", got)
	}
}

// Steps of a scale practised on either device are kept, whichever
// progress stands, and also where nothing but the steps differs. Those
// from before they had times are taken in as well.
func TestScaleStepsAreGuarded(t *testing.T) {
	steps := func(files map[string]string, text string) map[string]string {
		return with(files, progressKey, `{`, `{`+text+`,`)
	}
	month := played(100, 0, "")
	for _, c := range []struct{ name, first, second, want string }{
		{"each its own",
			`"scaleSteps":{"0/0/u":3,"0/1/u":3},` +
				`"scaleStepsAt":{"0/0/u":10,"0/1/u":10}`,
			`"scaleSteps":{"0/0/u":1,"0/2/u":2},` +
				`"scaleStepsAt":{"0/0/u":20,"0/2/u":5}`,
			`map[0/0/u:1 0/1/u:3 0/2/u:2] ` +
				`map[0/0/u:20 0/1/u:10 0/2/u:5]`},
		{"without times", `"scaleSteps":{"0/0/u":3}`,
			`"scaleSteps":{"0/1/u":1}`, `map[0/0/u:3 0/1/u:1] map[]`},
	} {
		for _, second := range []map[string]string{month,
			played(40, 0, "")} {
			a, b := steps(month, c.first), steps(second, c.second)
			for _, order := range [][2]map[string]string{{a, b}, {b, a}} {
				x := newTester(t)
				session := x.codeAccount()
				x.keep(session, order[0])
				x.keep(session, order[1])
				x.keep(session, order[1])
				text := x.held(session)[progressKey]
				f, err := readProgress(text)
				if err != nil {
					t.Fatal(err)
				}
				p := f.progress
				got := fmt.Sprint(p.ScaleSteps, " ", p.ScaleStepsAt)
				if got != c.want || p.XP != 1000 {
					t.Errorf("%s: %s", c.name, text)
				}
				if n := len(x.apart(session)); n != 0 {
					t.Errorf("%s: %d copies beside", c.name, n)
				}
			}
		}
	}
}
