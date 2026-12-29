package main

// Uploads merged as they come (-merge). All the progress here is made up.

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// newMerger is a server that merges, with an account.
func newMerger(t *testing.T) (x tester, session string) {
	x = newTester(t)
	x.s.merge = true
	return x, x.codeAccount()
}

// oneMore is one more session of the account that session is for: another
// browser.
func (x tester) oneMore(session string) string {
	x.t.Helper()
	made := answer[map[string]any](x, x.do("POST",
		"/gehoer-lagring/byt-kode", session, nil))
	return answer[map[string]any](x, x.do("POST", "/gehoer-lagring/kode",
		"", map[string]any{"kode": made["kode"]}))["okt"].(string)
}

func (x tester) accountOf(session string) string {
	x.t.Helper()
	return answer[map[string]any](x, x.do("GET", "/gehoer-lagring/konto",
		session, nil))["konto"].(string)
}

func progressOf(t *testing.T, files map[string]string) drill.Progress {
	t.Helper()
	f, err := readProgress(files[progressKey])
	if err != nil {
		t.Fatal(err)
	}
	return f.progress
}

func answersIn(files map[string]string) map[string]bool {
	all, _ := linesOf(files[answersKey])
	return all
}

// A phone and a laptop that never met: both are kept in one, the phone is
// told, and neither has anything more to send.
func TestUploadsAreMerged(t *testing.T) {
	x, phone := newMerger(t)
	laptop := x.oneMore(phone)
	a, b := played(0, 100, "phone"), played(0, 30, "laptop")
	if got := x.keep(laptop, b); got != nil {
		t.Errorf("the first upload is answered %v", got)
	}
	if !maps.Equal(x.held(laptop), b) {
		t.Error("the first upload is not kept as it was sent")
	}
	if got := x.keep(phone, a); got["newer"] != true {
		t.Errorf("the merged is answered %v, want newer", got)
	}
	both := x.held(phone)
	p, n := progressOf(t, both), len(answersIn(both))
	// no line tells of the stars here, and the pages are from before
	// they named what they win: then it is the most that either has
	if p.XP != 1300 || p.Stars != 20 || n != 130 {
		t.Errorf("%d points, %d stars, %d answers; want 1300, 20, 130",
			p.XP, p.Stars, n)
	}
	if n := len(x.apart(phone)); n != 0 {
		t.Errorf("%d copies beside", n)
	}
	for range 2 { // each takes it, and sends it again
		for _, session := range []string{phone, laptop} {
			if got := x.keep(session, both); got != nil {
				t.Errorf("answered %v, want nothing", got)
			}
			if !maps.Equal(x.held(session), both) {
				t.Fatal("the merged changed")
			}
		}
	}
	// one that did not hear the answer sends its own again
	x.keep(phone, a)
	if !maps.Equal(x.held(phone), both) {
		t.Error("sent again, it counted again")
	}
}

// What a browser earns after it took the merged is its own part, however
// often it is sent, and the browser need not fetch anything for that.
func TestEarnedAfterAMerge(t *testing.T) {
	x, phone := newMerger(t)
	laptop := x.oneMore(phone)
	x.keep(laptop, played(0, 30, "laptop"))
	x.keep(phone, played(0, 100, "phone"))
	both := x.held(phone) // 1300 points

	more := func(xp, n int, who string) map[string]string {
		files := with(both, progressKey, `"xp": 1300`,
			fmt.Sprintf(`"xp": %d`, xp))
		for i := range n {
			files[answersKey] += fmt.Sprintf(`{"time":`+
				`"2026-12-20T10:00:%02dZ","shape":7,`+
				`"chosen":7,"who":"%s"}`+"\n", i, who)
		}
		return files
	}
	for _, c := range []struct{ xp, n int }{{1350, 1}, {1350, 1},
		{1400, 2}} {
		if got := x.keep(phone, more(c.xp, c.n, "p")); got != nil {
			t.Errorf("playing on is answered %v", got)
		}
		if p := progressOf(t, x.held(phone)); p.XP != c.xp {
			t.Errorf("%d points, want %d", p.XP, c.xp)
		}
	}
	for range 2 {
		x.keep(laptop, more(1330, 1, "l"))
		if p := progressOf(t, x.held(phone)); p.XP != 1430 {
			t.Errorf("%d points, want 1430", p.XP)
		}
	}
}

// Two browsers have begun one account, and it is merged while both have
// old pages: the logs tell of the points of the second. Then devices come
// with names for what they have. Each point is there, once, whoever comes
// first: the browser itself, a phone, or a Mac with years behind it.
//
// (The first is what happened to the made-up player 91, who got 1,199
// points too many.)
func TestNamedAfterTheLogsToldOfIt(t *testing.T) {
	at := func(hour, n int) string {
		return rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	a, b := at(0, 40), at(1, 20)
	files := func(xp int, answers string,
		parts map[string]int) map[string]string {
		f := map[string]string{answersKey: answers,
			progressKey: fmt.Sprintf(`{"xp":%d}`, xp)}
		if parts != nil {
			e := drill.Earned{Parts: map[string]drill.EarnedPart{}}
			for name, xp := range parts {
				e.Parts[name] = drill.EarnedPart{XP: xp}
			}
			f[earnedKey] = asJSON(t, e)
		}
		return f
	}
	past := func(answers string) string {
		return drill.PastName(firstLine(answers))
	}
	type coming struct {
		who    string
		files  map[string]string
		points int // that nobody else has
	}
	browser := coming{"browser", files(1500+90, b+at(5, 2),
		map[string]int{past(b): 1500, "web-b": 90}), 1500 + 90}
	phone := coming{"phone", files(700, at(2, 9),
		map[string]int{past(at(2, 9)): 700}), 700}
	mac := coming{"mac", files(103_034, at(-9000, 300),
		map[string]int{past(at(-9000, 1)): 103_034}), 103_034}
	for _, order := range [][]coming{{browser, phone, mac},
		{phone, browser, mac}, {mac, phone, browser},
		{mac, browser, phone}, {phone, mac}, {mac}} {
		x := newTester(t)
		first := x.codeAccount()
		second := x.oneMore(first)
		sessions := map[string]string{"browser": second}
		for _, who := range []string{"phone", "mac"} {
			sessions[who] = x.oneMore(first)
		}
		x.keep(first, files(4000, a, nil))
		x.keep(second, files(1500, b, nil)) // laid beside
		x.s.merge = true
		x.keep(first, files(4000+80, a+at(4, 2), nil))
		told := progressOf(t, x.held(first)).XP - 4080
		if told <= 0 || told >= 1500 {
			t.Fatalf("the logs tell of %d points", told)
		}
		want, names := 4080+told, ""
		for _, c := range order {
			want += c.points
			if c.who == "browser" {
				want -= told // they have a name now
			}
			names += " " + c.who
			for range 2 { // it did not hear the answer
				x.keep(sessions[c.who], c.files)
				got := progressOf(t, x.held(first)).XP
				if got != want {
					t.Errorf("%s: %d points, want %d", names,
						got, want)
				}
			}
		}
	}
}

// The server from before this has run in between, and kept what the phone
// sent just as it was, with points in no part. They are the phone's, and
// are counted once when it sends them again.
func TestAnOlderServerBetween(t *testing.T) {
	x, phone := newMerger(t)
	x.keep(phone, played(0, 30, "laptop"))
	x.keep(phone, played(0, 100, "phone"))
	more := with(x.held(phone), progressKey, `"xp": 1300`, `"xp": 1350`)
	if err := os.WriteFile(x.s.progressFile(x.accountOf(phone)),
		[]byte(asJSON(t, map[string]any{"versjon": 1,
			"filer": more})), 0o600); err != nil {
		t.Fatal(err)
	}
	x.keep(phone, more)
	x.keep(phone, played(0, 35, "laptop")) // 5 answers more
	if p := progressOf(t, x.held(phone)); p.XP != 1400 {
		t.Errorf("%d points, want 1400", p.XP)
	}
}

// All that goes into the first merge is kept as it was, and a later merge
// leaves it alone.
func TestKeptBeforeTheFirstMerge(t *testing.T) {
	x, phone := newMerger(t)
	account := x.accountOf(phone)
	x.keep(phone, played(0, 100, "phone"))
	first, err := os.ReadFile(x.s.progressFile(account))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(x.filesIn("before-merge")); n != 0 {
		t.Errorf("%d kept before there was a merge", n)
	}
	for i := range 3 {
		x.keep(phone, played(0, 10, fmt.Sprint("device ", i)))
		kept := x.filesIn("before-merge", account)
		if len(kept) != 2 || kept[0] != string(first) ||
			!strings.Contains(kept[1], "device 0") {
			t.Fatalf("merge %d: %d files, want the two of the "+
				"first merge", i, len(kept))
		}
	}
}

// With nowhere to lay them aside nothing is merged, and nothing changes.
func TestNoMergeWithoutACopy(t *testing.T) {
	x, phone := newMerger(t)
	logged(t)
	mine := played(0, 100, "phone")
	x.keep(phone, mine)
	unlock := x.lockFolder("before-merge")
	w := x.do("PUT", "/gehoer-lagring/framgang", phone,
		map[string]any{"filer": played(0, 10, "laptop")})
	x.wantStatus("PUT", w, 500)
	unlock()
	if !maps.Equal(x.held(phone), mine) {
		t.Error("the progress changed")
	}
}

// The first merge could not be saved, and months pass before there is
// another. What is laid aside is what stood before that one.
func TestKeptBeforeAMergeThatFailed(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		x, phone := newMerger(t)
		logged(t)
		account := x.accountOf(phone)
		x.keep(phone, played(0, 20, "phone"))
		unlock := x.lockFolder("framgang")
		w := x.do("PUT", "/gehoer-lagring/framgang", phone,
			map[string]any{"filer": played(0, 5, "laptop")})
		x.wantStatus("PUT", w, 500)
		unlock()
		x.keep(phone, played(0, 90, "phone"))
		now, err := os.ReadFile(x.s.progressFile(account))
		if err != nil {
			t.Fatal(err)
		}
		x.keep(phone, played(0, 5, "laptop"))
		if stopped { // before it was said that the merge is saved
			folder := x.s.beforeMerge(account)
			err := os.Rename(folder, folder+notSaved)
			if err != nil {
				t.Fatal(err)
			}
			x.keep(phone, played(0, 6, "tablet"))
		}
		kept := x.filesIn("before-merge", account)
		if len(kept) != 2 || kept[0] != string(now) {
			t.Errorf("stopped %v: %d kept, or not what stood "+
				"before the merge", stopped, len(kept))
		}
	}
}

// Two pages from before there were names, with 500 points in common that
// no answer tells of. How many are in common nobody can tell, so the sum
// is not above the truth, nor below what either had.
func TestPastThatNoAnswerTellsOf(t *testing.T) {
	x, phone := newMerger(t)
	past := func(xp int, who string) map[string]string {
		files := map[string]string{progressKey: fmt.Sprintf(
			`{"xp":%d,"stars":0,"scoreScale":2}`, xp)}
		if who != "" {
			files[answersKey] = `{"time":"2026-12-05T10:00:00Z",` +
				`"shape":7,"chosen":7,"who":"` + who + "\"}\n"
		}
		return files
	}
	x.keep(phone, past(500, ""))
	x.keep(phone, past(520, "phone"))
	x.keep(x.oneMore(phone), past(530, "laptop"))
	both := x.held(phone)
	p, n := progressOf(t, both), len(answersIn(both))
	if p.XP < 530 || p.XP > 550 || n != 2 {
		t.Errorf("%d points and %d answers, want 530 to 550, and 2",
			p.XP, n)
	}
}

// The server that knows nothing of parts has run in between, and each of
// two old pages has won something in that time. Nothing counts twice,
// however often they send.
func TestAnOlderServerAndTwoPages(t *testing.T) {
	x, phone := newMerger(t)
	laptop := x.oneMore(phone)
	x.keep(phone, played(0, 100, "phone"))
	x.keep(laptop, played(0, 30, "laptop"))
	both := x.held(phone) // 1300 points
	more := func(xp, n int, who string) map[string]string {
		files := with(both, progressKey, `"xp": 1300`,
			fmt.Sprintf(`"xp": %d`, xp))
		for i := range n {
			files[answersKey] += fmt.Sprintf(`{"time":`+
				`"2026-12-20T10:00:%02dZ","shape":7,`+
				`"chosen":7,"who":"%s"}`+"\n", i, who)
		}
		return files
	}
	a, b := more(2300, 50, "phone"), more(1900, 30, "laptop")
	for range 3 {
		if err := os.WriteFile(x.s.progressFile(x.accountOf(phone)),
			[]byte(asJSON(t, map[string]any{"versjon": 1,
				"filer": a})), 0o600); err != nil {
			t.Fatal(err)
		}
		x.keep(laptop, b)
		x.keep(phone, a)
		held := x.held(phone)
		p, n := progressOf(t, held), len(answersIn(held))
		if p.XP < 2300 || p.XP > 2900 || n != 210 {
			t.Errorf("%d points and %d answers, want 2300 to "+
				"2900, and 210", p.XP, n)
		}
	}
}

// A new page has told the older server whose its points are, and that
// keeps the file beside what an old page goes on to send without it. What
// the old page won then is in its next total too, and counts once, with
// the merging begun at once or later.
func TestAnOldPageOnAfterNames(t *testing.T) {
	for _, merge := range []bool{true, false} {
		x, old := newMerger(t)
		past := played(0, 10, "both") // 100 points
		wins := func(files map[string]string, from, n,
			xp int) map[string]string {
			files = maps.Clone(files)
			p := gameProgress(t, files)
			for i := range n {
				p.XP += xp
				files[answersKey] += fmt.Sprintf(`{"time":`+
					`"2026-12-20T10:00:%02dZ","shape":7,`+
					`"chosen":7,"who":"old"}`+"\n", from+i)
			}
			files[progressKey] = asJSON(t, p)
			return files
		}
		played := wins(past, 0, 10, 30)
		kept := maps.Clone(played)
		kept[earnedKey] = fmt.Sprintf(`{"parts":{"%s":{"xp":%d}}}`,
			pastName(past), progressOf(t, past).XP)
		if err := os.WriteFile(x.s.progressFile(x.accountOf(old)),
			[]byte(asJSON(t, map[string]any{"versjon": 1,
				"filer": kept})), 0o600); err != nil {
			t.Fatal(err)
		}
		x.s.merge = merge
		want := progressOf(t, played).XP + 60
		played = wins(played, 10, 2, 30)
		x.keep(old, played)
		x.s.merge = true
		for range 2 {
			x.keep(old, played)
			held := x.held(old)
			if p := progressOf(t, held); p.XP != want ||
				len(answersIn(held)) != len(answersIn(played)) {
				t.Errorf("merging at once %v: %d points, want %d",
					merge, p.XP, want)
			}
		}
	}
}

// The page of today, on a server that merges, or is started with and
// without in turn. It names what it wins, so the sum is exact.
func TestMergingBrowsersAtRandom(t *testing.T) {
	t.Run("always", func(t *testing.T) {
		browsersAtRandom(t, func(x tester, _ int) { x.s.merge = true })
	})
	t.Run("in turn", func(t *testing.T) {
		browsersAtRandom(t, func(x tester, visit int) {
			x.s.merge = visit/2%2 == 0
		})
	})
}

// What a browser has won lies beside, without its knowing it, when it is
// signed out and in again. What it wins then is not taken for the same.
func TestMergedAfterSigningInAgain(t *testing.T) {
	session, a, b := inStep(t)
	code := a.x.code(session)
	a.visit("none", "game play:300 sent")
	b.visit("older", "game play:200 points:7 sent signout")
	b.visit("older", "signin:"+code+" game play:20 sent")
	a.x.s.merge = true
	for range 2 {
		a.visit("none", "sent game home sent")
		b.visit("none", "sent game home sent")
	}
	b.wants("merged", session, b.visit("none", "game"), []int{1227},
		1227, 0, 73)
}

// Copies that lie beside from before are merged in at the next upload,
// and the damaged stay where they are.
func TestCopiesBesideAreJoined(t *testing.T) {
	x, phone := newMerger(t)
	x.s.merge = false
	mine := played(20, 80, "phone")
	x.keep(phone, mine)
	x.keep(phone, played(20, 5, "laptop"))
	x.keep(phone, played(20, 6, "tablet"))
	x.keep(phone, with(played(20, 7, "torn"), progressKey, `}`, ``))
	if n := len(x.apart(phone)); n != 3 {
		t.Fatalf("%d copies to begin with, want 3", n)
	}
	x.s.merge = true
	if got := x.keep(phone, mine); got["newer"] != true {
		t.Errorf("answered %v, want newer", got)
	}
	both := x.held(phone)
	if n := len(answersIn(both)); n != 111 {
		t.Errorf("%d answers, want 111", n)
	}
	if n := len(x.apart(phone)); n != 1 {
		t.Errorf("%d copies beside, want the damaged one", n)
	}
	if n := len(x.filesIn("before-merge", x.accountOf(phone))); n != 4 {
		t.Errorf("%d kept from before, want 4", n)
	}
	if got := x.keep(phone, both); got != nil {
		t.Errorf("then answered %v", got)
	}
}

// What can't be merged goes the guard's way.
func TestUnmergeableIsKeptBeside(t *testing.T) {
	x, phone := newMerger(t)
	logged(t)
	mine := played(20, 80, "phone")
	x.keep(phone, mine)
	x.keep(phone, with(played(20, 7, "torn"), progressKey, `}`, ``))
	x.keep(phone, with(played(20, 7, "cards"), cardsKey, `}`, ``))
	if !maps.Equal(x.held(phone), mine) || len(x.apart(phone)) != 2 {
		t.Errorf("%d copies beside, want 2", len(x.apart(phone)))
	}
}

// A setting changed in play stands; one from a browser that is behind
// does not come back.
func TestSettingsOfAMerge(t *testing.T) {
	x, phone := newMerger(t)
	x.keep(phone, with(played(20, 80, "phone"), progressKey, `{`,
		`{"theme":"dark",`))
	x.keep(phone, with(played(20, 5, "laptop"), progressKey, `{`,
		`{"theme":"light",`))
	both := x.held(phone)
	if !strings.Contains(both[progressKey], `"theme": "dark"`) {
		t.Error("the setting of one that was behind came back")
	}
	light := with(both, progressKey, `"dark"`, `"light"`)
	if got := x.keep(phone, light); got != nil {
		t.Errorf("a changed setting is answered %v", got)
	}
	if !maps.Equal(x.held(phone), light) {
		t.Error("a changed setting was not kept")
	}
}

// The page that browsers have today, on a device with play of its own,
// ends up with both, or with its own while the game is open.
func TestPageTakesTheMerged(t *testing.T) {
	for _, game := range []string{"", "open"} {
		x, phone := newMerger(t)
		x.keep(phone, played(40, 60, "phone"))
		laptop := played(40, 5, "laptop")
		got := runPage[behindResult](t, behindScript, x.faulty().URL,
			x.oneMore(phone), asJSON(t, laptop), game)
		want := x.held(phone)
		if n := len(answersIn(want)); n != 105 {
			t.Errorf("game %q: %d answers, want 105", game, n)
		}
		if game != "" {
			want = laptop
		}
		if !maps.Equal(got.Files, want) {
			t.Errorf("game %q: the wrong progress there", game)
		}
		if got.Behind != (game != "") || got.Aside != 0 {
			t.Errorf("game %q: behind %v, %d aside", game,
				got.Behind, got.Aside)
		}
	}
}

// browsers are some browsers on one account, each with its files, and
// what is known of all they have done.
type browsers struct {
	x        tester
	sessions []string
	files    []map[string]string
	sent     map[string]bool // every answer the server has been sent
	earned   int             // all the points there are
	top      int             // the most that has stood
}

// play gives a browser one more answer. It leaves alone the files that
// the game does not know, as the game does.
func (b *browsers) play(who, step, xp int) {
	b.x.t.Helper()
	var p map[string]any
	d := maps.Clone(b.files[who])
	if err := json.Unmarshal([]byte(d[progressKey]), &p); err != nil {
		b.x.t.Fatal(err)
	}
	p["xp"] = p["xp"].(float64) + float64(xp)
	d[progressKey] = asJSON(b.x.t, p)
	d[answersKey] += fmt.Sprintf(`{"time":"2026-12-05T10:00:%02dZ",`+
		`"shape":7,"chosen":7,"who":%d}`+"\n", step, who)
	b.files[who] = d
	b.earned += xp
}

// send uploads what a browser has, and takes what is newer, unless the
// game is open there.
func (b *browsers) send(who int, open bool) {
	x, t := b.x, b.x.t
	t.Helper()
	got := x.keep(b.sessions[who], b.files[who])
	maps.Copy(b.sent, answersIn(b.files[who]))
	main := x.held(b.sessions[who])
	if got["newer"] == true && !open {
		b.files[who] = main
	}
	all := answersIn(main)
	for _, c := range x.apart(b.sessions[who]) {
		maps.Copy(all, answersIn(c))
	}
	for line := range b.sent {
		if !all[line] {
			t.Fatalf("lost %s", line)
		}
	}
	xp := progressOf(t, main).XP
	if xp < b.top || xp > b.earned {
		t.Fatalf("%d points; had %d, earned %d", xp, b.top, b.earned)
	}
	b.top = xp
}

// Four browsers play, send and take what they are told to, in any order,
// and in some runs with merging turned off now and then: the way back,
// and forth again. No answer is lost, nothing goes down, and no point is
// counted twice. When all have sent, all have all of it.
func TestMergingLosesNothing(t *testing.T) {
	for seed := range uint64(30) {
		wayBack := seed%3 == 0
		t.Run(fmt.Sprintf("%d, way back %v", seed, wayBack),
			func(t *testing.T) { mergeAtRandom(t, seed, wayBack) })
	}
}

func mergeAtRandom(t *testing.T, seed uint64, wayBack bool) {
	x, session := newMerger(t)
	r := rand.New(rand.NewPCG(seed, 2))
	b := &browsers{x: x, sent: map[string]bool{}}
	for i := range 4 {
		if i > 0 {
			session = x.oneMore(session)
		}
		b.sessions = append(b.sessions, session)
		b.files = append(b.files, played(0, 3, fmt.Sprint("d", i)))
		b.earned += 30
	}
	for step := range 40 {
		who := r.IntN(4)
		if r.IntN(3) > 0 {
			b.play(who, step, 10+r.IntN(30))
		}
		x.s.merge = !wayBack || r.IntN(4) > 0
		b.send(who, r.IntN(3) == 0)
	}
	x.s.merge = true
	for i := range 8 {
		b.send(i%4, false)
	}
	if n := len(x.apart(session)); n != 0 {
		t.Errorf("%d copies beside at last", n)
	}
	for who, files := range b.files {
		if n := len(answersIn(files)); n != len(b.sent) {
			t.Errorf("browser %d has %d answers of %d", who, n,
				len(b.sent))
		}
	}
	t.Logf("%d points of %d", b.top, b.earned)
}
