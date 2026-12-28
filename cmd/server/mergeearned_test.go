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

// win is n right answers from at on, of xp points each and a star.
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
	web.win(hour(0), 5, 31)
	phone.win(hour(1), 7, 47)
	mac.win(hour(2), 11, 23)
	xp, n := 5*31+7*47+11*23, 5+7+11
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
			wins, each := r.IntN(9), 10+r.IntN(90)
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
				wins, each := 1+r.IntN(5), 10+r.IntN(90)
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
	old.win(morning, 5, 40)
	old.files(t) // the game was open, so there are parts
	copied := *old
	copied.name = "new"
	copied.earned.Parts = maps.Clone(old.earned.Parts)
	old.win(morning.Add(time.Hour), 2, 40)
	copied.earned = copied.earned.Settle(&copied.p, "new")
	copied.win(morning.Add(2*time.Hour), 3, 40)
	account := mergeSent(t, old.document(t), copied.document(t), "")
	wantSums(t, "a backup", account, 10*40, 10)
}

// The same, from before there were parts: nobody can tell all of it. No
// point counts twice, and none is gone that either had.
func TestEarnedBeforeTheParts(t *testing.T) {
	old := &app{name: "old"}
	old.win(morning, 5, 40)
	copied := *old
	copied.name = "new"
	old.win(morning.Add(time.Hour), 2, 40)
	copied.win(morning.Add(2*time.Hour), 3, 40)
	old.begin()
	copied.begin()
	a, b := old.document(t), copied.document(t)
	account := mergeSent(t, a, b, "")
	const least, most = 8*40 + 2*pointsPerRight, 10 * 40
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
		phone.win(morning, 5, 40)
		files := phone.files(t)
		good := doc(t, "", files)
		files[earnedKey] = damaged
		got := mergeSent(t, good, doc(t, "", files), "")
		p := gameProgress(t, filesOf(t, got))
		if p.XP != 200 || p.Stars != 5 {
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
