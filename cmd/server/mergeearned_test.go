package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/praise"
)

// The points and the stars of devices played on apart. Everything here
// is made up.

// app is a device that keeps count of its own.
type app struct {
	name    string
	p       drill.Progress
	earned  drill.Earned
	answers string
	bonus   string
}

// starred is the least a right answer (answerLine) with a star gives.
var starred = praise.LeastPoints(2310, true) + praise.StarPoints

// win is n right answers from at on, of xp points each with the star's.
func (a *app) win(at time.Time, n, xp int) {
	a.answers += rights(at, n)
	a.bonus += stars(at, n)
	a.p.XP += n * xp
	a.p.Stars += n
}

func (a *app) files(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{answersKey: a.answers,
		bonusKey: a.bonus, progressKey: asJSON(t, &a.p)}
	if a.name != "" { // not a page
		a.settle()
	}
	if len(a.earned.Parts) > 0 {
		files[earnedKey] = asJSON(t, a.earned)
	}
	return files
}

func (a *app) document(t *testing.T) []byte {
	return doc(t, "Ola", a.files(t))
}

// take puts what the account has in place of what the device had.
func (a *app) take(t *testing.T, document []byte) {
	t.Helper()
	files := filesOf(t, document)
	a.p, a.earned = *gameProgress(t, files), drill.Earned{}
	a.answers, a.bonus = files[answersKey], files[bonusKey]
	if parts := files[earnedKey]; parts != "" { // none yet, if not
		err := json.Unmarshal([]byte(parts), &a.earned)
		if err != nil {
			t.Fatal(err)
		}
	}
	if a.earned.Here != "" {
		t.Errorf("the account's parts are of %q", a.earned.Here)
	}
	if a.name != "" {
		a.earned = a.earned.NamePast(&a.p, firstLine(a.answers))
		a.settle()
	}
}

// settle is what an app does before it sends.
func (a *app) settle() { a.earned = a.earned.Settle(&a.p, a.name) }

// begin is the first start of a game that keeps parts.
func (a *app) begin() {
	a.earned = a.earned.NamePast(&a.p, firstLine(a.answers))
	a.settle()
}

func firstLine(log string) string {
	line, _, _ := strings.Cut(log, "\n")
	return line
}

func wantSums(t *testing.T, when string, document []byte, xp, stars int) {
	t.Helper()
	p := gameProgress(t, filesOf(t, document))
	if p.XP != xp || p.Stars != stars {
		t.Errorf("%s: %d points and %d stars, want %d and %d",
			when, p.XP, p.Stars, xp, stars)
	}
}

func mergeSent(t *testing.T, stored, sent []byte, by string) []byte {
	t.Helper()
	data, err := mergeDocuments(stored, sent, nil, by)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The first sign-in: a browser's account, a phone and a Mac, each with
// real progress of its own. In any order all of it is there, once.
func TestFirstSignIn(t *testing.T) {
	hour := func(n int) time.Time {
		return morning.Add(time.Duration(n) * time.Hour)
	}
	web, phone, mac := &app{}, &app{name: "phone"}, &app{name: "mac"}
	web.win(hour(0), 5, 71)
	phone.win(hour(1), 7, 87)
	mac.win(hour(2), 11, 83)
	xp, n := 5*71+7*87+11*83, 5+7+11
	docs := [][]byte{web.document(t), phone.document(t), mac.document(t)}
	for _, o := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2},
		{1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		var account []byte
		for _, i := range o {
			account = mergeSent(t, account, docs[i], "")
			// the answer never came: sent once more
			account = mergeSent(t, account, docs[i], "")
		}
		wantSums(t, fmt.Sprint("order ", o), account, xp, n)
		for i, d := range docs {
			again := mergeSent(t, account, d, "")
			wantSums(t, fmt.Sprintf("%v, then %d", o, i),
				again, xp, n)
		}
	}
}

// Many days of play on three devices, that send and take now and then:
// an answer may be lost on the way, and a device be long without net.
// Browsers are pages from before the parts, named by their session.
func TestEarnedIsExact(t *testing.T) {
	for seed := range uint64(200) {
		r := rand.New(rand.NewPCG(seed, 7))
		phone, mac := &app{name: "phone"}, &app{name: "mac"}
		web := &app{}
		devices := []*app{phone, mac, web}
		by := map[*app]string{web: "session"}
		at, xp, n := morning, 0, 0
		for _, d := range []*app{phone, mac} {
			at = at.Add(time.Hour)
			wins, each := r.IntN(9), starred+r.IntN(90)
			d.win(at, wins, each)
			xp, n = xp+wins*each, n+wins
		}
		// the browser signs in to an account that is there
		account := mergeSent(t, nil, phone.document(t), "")
		web.take(t, account)
		for range 25 {
			d := devices[r.IntN(3)]
			if r.IntN(3) > 0 {
				at = at.Add(time.Hour)
				wins, each := 1+r.IntN(5), starred+r.IntN(90)
				d.win(at, wins, each)
				xp, n = xp+wins*each, n+wins
				continue
			}
			account = mergeSent(t, account, d.document(t), by[d])
			if r.IntN(3) > 0 {
				d.take(t, account)
			}
		}
		for _, d := range devices {
			account = mergeSent(t, account, d.document(t), by[d])
		}
		wantSums(t, fmt.Sprint("seed ", seed), account, xp, n)
	}
}

// A phone set up from another's backup, with the parts in it: what they
// had in common counts once, and what each has won since is there.
func TestEarnedOfABackup(t *testing.T) {
	old := &app{name: "old"}
	old.win(morning, 5, 80)
	old.files(t) // the game was open, so there are parts
	copied := *old
	copied.name = "new"
	copied.earned.Parts = maps.Clone(old.earned.Parts)
	old.win(morning.Add(time.Hour), 2, 80)
	copied.earned = copied.earned.Settle(&copied.p, "new")
	copied.win(morning.Add(2*time.Hour), 3, 80)
	account := mergeSent(t, old.document(t), copied.document(t), "")
	wantSums(t, "a backup", account, 10*80, 10)
}

// The same, from before there were parts: nobody can tell all of it. No
// point counts twice, and none is gone that either had.
func TestEarnedBeforeTheParts(t *testing.T) {
	old := &app{name: "old"}
	old.win(morning, 5, 80)
	copied := *old
	copied.name = "new"
	old.win(morning.Add(time.Hour), 2, 80)
	copied.win(morning.Add(2*time.Hour), 3, 80)
	old.begin()
	copied.begin()
	a, b := old.document(t), copied.document(t)
	account := mergeSent(t, a, b, "")
	least, most := 8*80+2*starred, 10*80
	xp := gameProgress(t, filesOf(t, account)).XP
	if xp < least || xp > most {
		t.Errorf("%d points, want %d to %d", xp, least, most)
	}
	wantSums(t, "sent again", mergeSent(t, account, b, ""), xp, 10)
	wantSums(t, "the other way", mergeSent(t, b, a, ""), xp, 10)
}

func TestDamagedParts(t *testing.T) {
	for _, damaged := range []string{"{", "null", `{"parts":3}`,
		`{"parts":{"x":{"xp":-5,"stars":-9}}}`} {
		phone := &app{name: "phone"}
		phone.win(morning, 5, 80)
		files := phone.files(t)
		good := doc(t, "", files)
		files[earnedKey] = damaged
		got := mergeSent(t, good, doc(t, "", files), "")
		p := gameProgress(t, filesOf(t, got))
		if p.XP != 400 || p.Stars != 5 {
			t.Errorf("%s: %d points, %d stars", damaged, p.XP,
				p.Stars)
		}
	}
}

// The language a device starts in stays there (Sak 403).
func TestStartLanguageIsNotShared(t *testing.T) {
	german := doc(t, "", map[string]string{
		progressKey: `{"xp":1,"langAtStart":"nynorsk"}`})
	plain := doc(t, "", map[string]string{progressKey: `{"xp":1}`})
	for what, c := range map[string]struct {
		stored, sent []byte
		want         string
	}{
		"to an empty account": {nil, german, ""},
		"to an account":       {plain, german, ""},
		"one it had":          {german, plain, "nynorsk"},
	} {
		got := gameProgress(t, filesOf(t, mergeSent(t, c.stored,
			c.sent, ""))).LangAtStart
		if got != c.want {
			t.Errorf("%s: %q, want %q", what, got, c.want)
		}
	}
}

// A line tells how long was thought, and that is worth points. What is
// not told is counted as the least.
func TestWhatALineProves(t *testing.T) {
	answer := func(chosen, millis, replays int, source string) string {
		return fmt.Sprintf(`{"time":"2026-12-20T10:00:00Z","shape":7,`+
			`"chosen":%d,"millis":%d,"replays":%d,"source":%q}`,
			chosen, millis, replays, source)
	}
	tone := func(day int, result string) string {
		return fmt.Sprintf(`{"time":"2026-12-%02dT10:00:00Z",`+
			`"shape":7,"result":%q}`, day, result)
	}
	for _, c := range []struct {
		what, line string
		want       int
	}{
		{"quick", answer(7, 1000, 0, "fri"), 39},
		{"in Spel", answer(7, 1000, 0, "spel"), 39},
		{"slow", answer(7, 9000, 0, "fri"), 10},
		{"a lesson, quick", answer(7, 100, 0, "leksjon"), 10},
		{"a lesson, slow", answer(7, 9000, 0, "leksjon"), 50},
		{"heard again", answer(7, 1000, 1, "fri"), 10},
		{"no time told", answer(7, 0, 0, "fri"), 10},
		{"a time in words", strings.Replace(answer(7, 1, 0, "fri"),
			`"millis":1`, `"millis":"long"`, 1), 10},
		{"wrong", answer(5, 1000, 0, "fri"), 0},
		{"a test", answer(7, 1000, 0, "weeklyTest"), 0},
		{"a star", tone(20, "stjerne"), 40},
		{"a tone named late", tone(20, "sein"), 10},
		{"a tone missed", tone(20, "feil"), 0},
		{"a star of an older scale", tone(5, "stjerne"), 0},
	} {
		if n := readLog(c.line)[0].points; n != c.want {
			t.Errorf("%s: %d points, want %d", c.what, n, c.want)
		}
	}
}

// The points of a Vekeprøve come at its end, and its lines give none. The
// test itself tells of them.
func TestPointsOfATest(t *testing.T) {
	test := func(day string) map[string]any {
		return map[string]any{"day": day, "right": 9, "total": 12}
	}
	phone := device{file: fields{"xp": 1000,
		"weeklyTests": []any{test("2026-12-18")}}.file(t)}
	laptop := device{file: fields{"xp": 990, "weeklyTests": []any{
		test("2026-12-18"), test("2026-12-25")}}.file(t)}
	if n := bothWays(t, phone, laptop).progress.XP; n != 1090 {
		t.Errorf("%d points, want 1090", n)
	}
}

// What the logs told of counts once when whoever won it gives it a name,
// and however often it is sent. What is new counts beside it.
func TestToldOfAndThenNamed(t *testing.T) {
	past, own := rights(morning, 5), rights(morning.Add(time.Hour), 3)
	line := praise.LeastPoints(2310, true)
	send := func(xp int, answers string, parts string) []byte {
		files := map[string]string{answersKey: answers,
			progressKey: fmt.Sprintf(`{"xp":%d}`, xp)}
		if parts != "" {
			files[earnedKey] = `{"parts":` + parts + `}`
		}
		return doc(t, "", files)
	}
	name := drill.PastName(firstLine(past))
	// the account has the browser's three answers, and no name for them
	told := 3 * line
	account := send(900+told, past+own, fmt.Sprintf(
		`{%q:{"xp":900},"joined":{"xp":%d}}`, name, told))
	browser := send(800+200, past+own, fmt.Sprintf(
		`{%q:{"xp":800},"web-a":{"xp":200}}`, name))
	merged := mergeSent(t, account, browser, "")
	wantSums(t, "named", merged, 900+200, 0)
	wantSums(t, "sent again", mergeSent(t, merged, browser, ""), 1100, 0)

	// a phone took the account as it was, and has played on
	phone := send(900+told+70, past+own+
		rights(morning.Add(2*time.Hour), 1), fmt.Sprintf(
		`{%q:{"xp":900},"joined":{"xp":%d},"phone":{"xp":70}}`,
		name, told))
	wantSums(t, "an old copy", mergeSent(t, merged, phone, ""), 1170, 0)
	// and when nothing was named, it is still there
	wantSums(t, "unnamed", mergeSent(t, account, phone, ""),
		900+told+70, 0)

	// one that has seen what the logs told of names only what is new
	// (a test's sum has no line)
	parts := `{%q:{"xp":900},"joined":{"xp":%d},%q:{"xp":100}}`
	seen := send(1000+told, past+own,
		fmt.Sprintf(parts, name, told, "phone"))
	other := send(1000+told, past+own,
		fmt.Sprintf(parts, name, told, "web-b"))
	wantSums(t, "seen", mergeSent(t, other, seen, ""), 1100+told, 0)
}

// Two browsers that each began the account, with an old page. The second
// gets a new page, which names its past, and plays before it has sent.
func TestToldOfAndThenPlayedOn(t *testing.T) {
	first, own := rights(morning, 5), rights(morning.Add(time.Hour), 3)
	line := praise.LeastPoints(2310, true)
	send := func(xp int, answers, parts string) []byte {
		return doc(t, "", map[string]string{answersKey: answers,
			progressKey: fmt.Sprintf(`{"xp":%d}`, xp),
			earnedKey:   `{"parts":` + parts + `}`})
	}
	told := 3 * line
	account := send(900+told, first+own, fmt.Sprintf(
		`{%q:{"xp":900},%q:{"xp":%d}}`,
		drill.PastName(firstLine(first)), drill.FromLogsOf(
			drill.PastName(firstLine(own)), ""), told))
	played := rights(morning.Add(2*time.Hour), 1)
	browser := send(400+70, own+played, fmt.Sprintf(
		`{%q:{"xp":400},"web-a":{"xp":70}}`,
		drill.PastName(firstLine(own))))
	merged := mergeSent(t, account, browser, "")
	wantSums(t, "played on", merged, 900+400+70, 0)
	wantSums(t, "sent again", mergeSent(t, merged, browser, ""),
		900+400+70, 0)
}

// tellings sends what devices have, one after the other, to an account
// that has nothing.
type tellings struct {
	t       *testing.T
	account []byte
}

// send is a device with answers and xp points, and its parts if it has
// them, that is by to the server. It gives the account's points after it.
func (s *tellings) send(by string, xp int, answers string,
	parts map[string]int) int {
	s.t.Helper()
	files := map[string]string{answersKey: answers,
		progressKey: fmt.Sprintf(`{"xp":%d}`, xp)}
	if parts != nil {
		e := drill.Earned{Parts: map[string]drill.EarnedPart{}}
		for name, xp := range parts {
			e.Parts[name] = drill.EarnedPart{XP: xp}
		}
		files[earnedKey] = asJSON(s.t, e)
	}
	s.account = mergeSent(s.t, s.account, doc(s.t, "", files), by)
	return gameProgress(s.t, filesOf(s.t, s.account)).XP
}

// What the logs told of is somebody's. Another who names a past, or plays
// on, takes none of it.
func TestToldOfIsSomebodys(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	at := func(hour, n int) string {
		return rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	past := func(answers string) string {
		return drill.PastName(firstLine(answers))
	}
	a, b, c := at(0, 5), at(1, 3), at(2, 4)
	more := at(3, 1)
	for _, by := range []bool{true, false} { // known by its session, or not
		name := func(session string) string {
			if by {
				return session
			}
			return ""
		}
		// both began the account with an old page and an old server
		begin := func() *tellings {
			s := &tellings{t: t, account: doc(t, "",
				map[string]string{answersKey: a,
					progressKey: `{"xp":900}`})}
			s.send(name("page-b"), 400, b, nil)
			return s
		}
		want := func(what string, got, want int) {
			t.Helper()
			if got != want {
				t.Errorf("sessions %v, %s: %d points, want %d",
					by, what, got, want)
			}
		}
		told := 3 * line

		// a phone that the account has never met
		s := begin()
		phone := map[string]int{past(c): 500}
		want("a stranger", s.send("page-p", 500, c, phone),
			900+told+500)
		want("a stranger again", s.send("page-p", 500, c, phone),
			900+told+500)
		// and then the browser names what is its own
		browser := map[string]int{past(b): 400, "web-b": 70}
		want("its own, after a stranger",
			s.send(name("page-b"), 470, b+more, browser),
			900+500+470)

		// two are told of by the logs, for one has played on from the
		// account's past, and the other gives its past a name
		for _, played := range []bool{false, true} {
			s = begin()
			s.send(name("page-c"), 900+4*line, a+c, nil)
			s.send(name("page-d"), 900+2*line, a+at(4, 2), nil)
			xp, answers, parts := 400, b, map[string]int{past(b): 400}
			if played {
				xp, answers = xp+70, b+more
				parts["web-b"] = 70
			}
			want(fmt.Sprint("one of two, played on ", played),
				s.send(name("page-b"), xp, answers, parts),
				900+xp+6*line)
		}
	}
}

// Browsers have played on from one past, with old pages. When one of them
// gives its play a name, the others' is still there.
func TestToldOfFromOnePast(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	a := rights(morning, 5)
	at := func(hour, n int) string {
		return a + rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	s := &tellings{t: t}
	s.send("page-a", 900, a, nil)
	s.send("page-b", 900+5*line, at(1, 5), nil)
	s.send("page-c", 900+4*line, at(2, 4), nil)
	was := s.send("page-d", 900+3*line, at(3, 3), nil)
	if want := 900 + 12*line; was != want {
		t.Fatalf("%d points, want %d", was, want)
	}
	// its three answers gave more than the logs tell
	got := s.send("page-d", 900+3*line+200, at(3, 3), map[string]int{
		drill.PastName(firstLine(a)): 900, "web-d": 3*line + 200})
	if got != was+200 {
		t.Errorf("%d points, want %d", got, was+200)
	}
}

// The same with two: one is told of by the logs, and the other, that no
// line told of, comes with more in the past they share. The server knows
// that they are not the same browser.
func TestToldOfAnotherWithThePast(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	a := rights(morning, 5)
	at := func(hour, n int) string {
		return a + rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	past := drill.PastName(firstLine(a))
	s := &tellings{t: t}
	s.send("page-a", 900, a, map[string]int{past: 900})
	was := s.send("page-c", 900+4*line, at(2, 4), map[string]int{
		past: 900 + 4*line})
	was = max(was, s.send("page-d", 900+3*line, at(3, 3), nil))
	if want := 900 + 7*line; was != want {
		t.Fatalf("%d points, want %d", was, want)
	}
	// the first plays on, by its name, with luck that no line tells of
	was = s.send("page-a", 900+500, at(1, 1), map[string]int{past: 900,
		"web-a": 500})
	// 150 more in the past, for one more answer
	got := s.send("page-e", 900+4*line+150, at(4, 1), map[string]int{
		past: 900 + 4*line + 150})
	if got != was+150 {
		t.Errorf("%d points, want %d", got, was+150)
	}
}

// Two old pages have played on from one past, and the one with less of it
// goes past the other. Its past then stands for both, and hides what the
// other won. What the logs told of is not to go as well.
func TestToldOfAndThenAhead(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	a := rights(morning, 5)
	at := func(hour, n int) string {
		return rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	past := drill.PastName(firstLine(a))
	s := &tellings{t: t}
	s.send("page-b", 900+500, a+at(1, 5), map[string]int{past: 900 + 500})
	s.send("page-b", 900+500+600, a+at(1, 5)+at(2, 1), map[string]int{
		past: 900 + 500, "web-b": 600})
	was := s.send("page-c", 900+10*line, a+at(3, 10), nil)
	if want := 900 + 500 + 600 + 10*line; was != want {
		t.Fatalf("%d points, want %d", was, want)
	}
	// 250 more than the other has, and one more answer
	got := s.send("page-c", 900+500+250, a+at(3, 10)+at(4, 1), nil)
	if got != was+250 {
		t.Errorf("%d points, want %d", got, was+250)
	}
}

// A copy from beside went by another past than the browser it is from does
// now. The browser has no new answer: what it names is there already.
func TestToldOfByAnotherPast(t *testing.T) {
	a, b := rights(morning, 5), rights(morning.Add(time.Hour), 5)
	past := func(answers string) string {
		return drill.PastName(firstLine(answers))
	}
	account := doc(t, "", map[string]string{answersKey: a + b,
		progressKey: `{"xp":1500}`, earnedKey: asJSON(t, drill.Earned{
			Parts: map[string]drill.EarnedPart{past(a): {XP: 1300},
				drill.FromLogsOf(past(a), ""): {XP: 200}}})})
	s := &tellings{t: t, account: account}
	if got := s.send("page-b", 700, b, map[string]int{
		past(b): 700}); got != 1300+700 {
		t.Errorf("%d points, want %d", got, 1300+700)
	}
}

// A copy from beside has no browser that the server knows. When it has the
// account's own past, what the logs told of it is not another's who plays
// on from that past.
func TestToldOfACopyWithThePast(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	a := rights(morning, 5)
	at := func(hour, n int) string {
		return a + rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	past := drill.PastName(firstLine(a))
	s := &tellings{t: t}
	s.send("page-a", 900, a, map[string]int{past: 900})
	s.send("page-a", 900+500, at(1, 1), map[string]int{past: 900,
		"web-a": 500})
	was := s.send("", 900+3*line, at(3, 3), nil)
	was = max(was, s.send("", 900+2*line, at(5, 2), nil))
	if want := 900 + 500 + 5*line; was != want {
		t.Fatalf("%d points, want %d", was, want)
	}
	got := s.send("page-e", 900+3*line+100, at(4, 1), map[string]int{
		past: 900 + 3*line + 100})
	if got != was+100 {
		t.Errorf("%d points, want %d", got, was+100)
	}
}

// What a page won, and gave no name, is taken for what another has more of
// in its past (drill.Earned.Join). The logs raise the sum for it. That is
// then the page's, and stays when the other plays on.
func TestToldOfWhatJoinTook(t *testing.T) {
	line := praise.LeastPoints(2310, true)
	at := func(hour, n int) string {
		return rights(morning.Add(time.Duration(hour)*time.Hour), n)
	}
	a, c := at(0, 5), at(2, 4)
	past := drill.PastName(firstLine(a))
	s := &tellings{t: t}
	s.send("page-a", 900, a, nil)
	s.send("page-c", 900+500+600, a+c, map[string]int{past: 900,
		"web-b": 500})
	// the first has not heard of the other, and plays on by its old page
	was := s.send("page-a", 900+700, a+at(3, 5), nil)
	if want := 900 + 500 + 600 + 5*line; was != want {
		t.Fatalf("%d points, want %d", was, want)
	}
	got := s.send("page-a", 900+700+200, a+at(3, 5)+at(4, 2), nil)
	if got != was+200 {
		t.Errorf("%d points, want %d", got, was+200)
	}
}

// The answers of a test may be sent before it is over. What it gives at
// the end is new then, and no line tells of it.
func TestToldOfAndThenATest(t *testing.T) {
	answers := rights(morning, 5)
	name := drill.PastName(firstLine(answers))
	send := func(xp int, tests, more string) []byte {
		return doc(t, "", map[string]string{answersKey: answers,
			progressKey: fmt.Sprintf(`{"xp":%d,"weeklyTests":[%s]}`,
				xp, tests),
			earnedKey: fmt.Sprintf(`{"parts":{%q:{"xp":900},`+
				`"joined":{"xp":60}%s}}`, name, more)})
	}
	account := send(960, "", "")
	phone := send(1060, `{"day":"2026-12-25","right":10,"total":12}`,
		`,"phone":{"xp":100}`)
	merged := mergeSent(t, account, phone, "")
	wantSums(t, "the test", merged, 1060, 0)
	wantSums(t, "sent again", mergeSent(t, merged, phone, ""), 1060, 0)
}
