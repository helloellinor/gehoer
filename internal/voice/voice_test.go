package voice

import (
	"math"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/sound"
)

// The voice's words. Nothing is said aloud in these tests: the voice is
// off, or has no recording, and then the words are still shown.

// flashed is what a Voice has shown, and when.
type flashed struct {
	text       string
	at, length float64
}

// run lets v go on from one time to another, a hundredth of a second at a
// step, and gives what it showed.
func run(v *Voice, from, to float64) (out []flashed) {
	for i := 0; from+float64(i)/100 <= to; i++ {
		v.Update(from+float64(i)/100, func(text string, _ Style,
			now, length float64) {
			out = append(out, flashed{text, now, length})
		})
	}
	return out
}

func texts(fs []flashed) (out []string) {
	for _, f := range fs {
		out = append(out, f.text)
	}
	return out
}

// noFlash is for a test that does not look at a line's first part.
func noFlash(string, float64) {}

// upTo fits lines of n letters at most.
func upTo(n int) func(string) bool {
	return func(s string) bool { return len([]rune(s)) <= n }
}

// A clause too long for the room is parted between two words, and no part
// is too long but a word that has nowhere to be parted.
func TestInParts(t *testing.T) {
	const long = "Ny dag på rad, ikkje bryt rekkja no."
	for n, want := range map[int][]string{
		40: {long},
		21: {"Ny dag på rad,", "ikkje bryt rekkja no."},
		// «rad,» alone would only flicker past
		12: {"Ny dag", "på rad,", "ikkje bryt", "rekkja no."},
		3: {"Ny", "dag", "på", "rad,", "ikkje", "bryt", "rekkja",
			"no."},
	} {
		if got := Parts(long, upTo(n)); !slices.Equal(got, want) {
			t.Errorf("%d letters: %q, want %q", n, got, want)
		}
	}
}

// No part is so short that it only flickers past, where the parts beside it
// can help it, and not a word is lost.
func TestNoShortParts(t *testing.T) {
	for text, want := range map[string][]string{
		"Leksjonen er greidd. Godt jobba, du.": {"Leksjonen",
			"er greidd.", "Godt jobba, du."},
		"Det var ikkje verst, du.": {"Det var ikkje",
			"verst, du."},
		"Dette var særs bra.": {"Dette var", "særs bra."},
	} {
		got := Parts(text, upTo(15))
		if !slices.Equal(got, want) {
			t.Errorf("%q, want %q", got, want)
		}
		if s := strings.Join(got, " "); s != text {
			t.Errorf("%q has become %q", text, s)
		}
	}
}

// The narrow space before a French «?» is no place to part a line: the sign
// would flash alone.
func TestFrenchSignsStayWithTheirWord(t *testing.T) {
	const long = "On continue encore un peu\u202f?"
	want := []string{"On continue", "encore", "un peu\u202f?"}
	if got := Parts(long, upTo(11)); !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	// nor does any line the game has part there, however little fits
	drill.BuildShapes()
	signs := 0
	for _, text := range Texts(localization.French, praise.RankNames,
		nil) {
		for _, way := range Written(localization.French, text,
			praise.RankNames) {
			for _, part := range Parts(way, upTo(1)) {
				if strings.ContainsAny(part, "?!:") {
					signs++
				}
				if strings.Trim(part, "?!: \u202f\u00a0") == "" {
					t.Errorf("%q alone, of %q", part, way)
				}
			}
		}
	}
	if signs == 0 {
		t.Error("no French line has a sign")
	}
}

// With the voice off a line in parts is still read to the end: the parts
// come one after the other, each with time to be read.
func TestPartsWithoutVoice(t *testing.T) {
	var v Voice
	var got []flashed
	v.FlashSaid("Dagens mål er nådd, litt til?", Style{}, 0, 0, upTo(20),
		func(part string, share float64) {
			got = append(got, flashed{part, 0, share})
		})
	got = append(got, run(&v, 0, 5)...)
	if len(got) != 2 {
		t.Fatalf("shown as %q, want two parts", texts(got))
	}
	if got[0].length < 1 || got[1].at < got[0].length-0.011 {
		t.Errorf("the first stands %.2f s, the second comes at %.2f",
			got[0].length, got[1].at)
	}
}

// With the voice off a line that waits is read to its end before the next
// one comes, and their parts are never mixed.
func TestWaitWithoutVoice(t *testing.T) {
	var v Voice
	st := Style{Wait: true}
	v.queue = []line{{show: "Gratulerer. No er du Kantor.", style: st},
		{show: "Godt forsøk!", style: st},
		{show: "Ein gong til?", style: st}}
	var got []string
	last := -1.0
	for f := range 1000 {
		now := float64(f) / 100
		v.Update(now, func(s string, st Style, now, length float64) {
			if now-last < 0.9 {
				t.Errorf("%q comes after %.2f s", s, now-last)
			}
			last = now
			v.FlashSaid(s, st, now, length, upTo(16),
				func(part string, _ float64) {
					got = append(got, part)
				})
		})
	}
	want := []string{"Gratulerer.", "No er du Kantor.", "Godt forsøk!",
		"Ein gong til?"}
	if !slices.Equal(got, want) {
		t.Errorf("shown as %q, want %q", got, want)
	}
}

// On a phone lying down a clause is shrunk to fit, where a whole line is
// parted. A later clause is no line of its own: it is not parted again, for
// then its last word was gone after half a second (Sak 411).
func TestPartNotPartedAgain(t *testing.T) {
	const long = "Fin kombo, så lenge han varte."
	v := Voice{queue: []line{{show: long, style: Style{Wait: true}}}}
	var got []string
	for f := range 1000 {
		now := float64(f) / 100
		v.Update(now, func(s string, st Style, now, length float64) {
			fits := func(part string) bool {
				return part != s || len([]rune(part)) < 16
			}
			v.FlashSaid(s, st, now, length, fits,
				func(part string, share float64) {
					got = append(got, part)
					if share < readTime(part)-1e-9 {
						t.Errorf("%q stands %.2f s",
							part, share)
					}
				})
		})
	}
	want := []string{"Fin kombo,", "så lenge han varte."}
	if !slices.Equal(got, want) {
		t.Errorf("shown as %q, want %q", got, want)
	}
}

// The list the recordings are made from is the same each time it is
// written, so two of them can be compared line by line.
func TestLinesInOneOrder(t *testing.T) {
	drill.BuildShapes()
	first := Lines(nil, nil)
	for range 20 {
		again := Lines(nil, nil)
		for i, l := range again {
			if l != first[i] {
				t.Fatalf("line %d was %q, and is now %q",
					i, first[i], l)
			}
		}
	}
}

// A line too long for the screen is shown clause by clause. Together the
// parts are the whole line and last as long as it takes to say, and each
// comes when the one before it is done.
func TestLongLineInParts(t *testing.T) {
	const long = "Dagens mål er nådd, men du stoppar vel ikkje no?"
	var v Voice
	var got []flashed
	v.FlashSaid(long, Style{}, 10, 4, upTo(30),
		func(part string, share float64) {
			got = append(got, flashed{part, 10, share})
		})
	got = append(got, run(&v, 10, 15)...)
	if s := strings.Join(texts(got), " "); s != long {
		t.Errorf("the parts are %q", s)
	}
	if len(got) != 2 {
		t.Fatalf("%d parts, want 2: %q", len(got), texts(got))
	}
	if sum := got[0].length + got[1].length; math.Abs(sum-4) > 1e-9 {
		t.Errorf("the parts last %v seconds together, want 4", sum)
	}
	if end := 10 + got[0].length; math.Abs(got[1].at-end) > 0.011 {
		t.Errorf("the second comes at %.2f, the first ends at %.2f",
			got[1].at, end)
	}
}

// A line that fits is shown whole.
func TestShortLineWhole(t *testing.T) {
	var v Voice
	var got []string
	v.FlashSaid("Å, du er god. Klarar du meir?", Style{}, 0, 2, upTo(99),
		func(part string, _ float64) { got = append(got, part) })
	got = append(got, texts(run(&v, 0, 3))...)
	if len(got) != 1 {
		t.Errorf("shown as %q, want one piece", got)
	}
}

// A line is split after a comma or a full stop, but a word or two alone
// at the start of a part, as «Å,», goes with what follows: it would only
// flicker past.
func TestClauses(t *testing.T) {
	for text, want := range map[string][]string{
		"Bra!":              {"Bra!"},
		"Å, du er god":      {"Å, du er god"},
		"Ny rekord. Å, bra": {"Ny rekord.", "Å, bra"},
	} {
		if got := clauses(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// Lines come one after another in the order they were asked for, and a
// line with a gap waits that long first. With the voice off the words are
// shown all the same.
func TestLinesInTurn(t *testing.T) {
	var v Voice
	nn := localization.Nynorsk
	started := 0
	v.Speak(nn, true, nil, "Jackpot!", Style{},
		func() { started++ })
	v.Speak(nn, true, nil, "Rått!", Style{Gap: 0.5})
	v.Speak(nn, true, nil, "Flott!", Style{NoText: true})
	if !v.Busy(1) {
		t.Error("with three lines waiting it says it is done")
	}
	got := run(&v, 1, 3)
	want := []string{"Jackpot!", "Rått!"} // the third has no text
	if !slices.Equal(texts(got), want) {
		t.Fatalf("shown %q, want %q", texts(got), want)
	}
	if wait := got[1].at - got[0].at; wait < 0.5 || wait > 0.55 {
		t.Errorf("the second came after %.2f s, want 0.5", wait)
	}
	if started != 1 {
		t.Errorf("what goes with the first line ran %d times", started)
	}
	if v.Busy(3) {
		t.Error("with every line said it says it is busy")
	}
}

// A line is shown as a sentence, with a capital, unless it is to keep the
// letters it has: a minor key's name is small.
func TestKeepCase(t *testing.T) {
	var v Voice
	for _, keep := range []bool{false, true} {
		v.Speak(localization.Nynorsk, true, nil, "fiss",
			Style{KeepCase: keep})
	}
	got := texts(run(&v, 0, 1))
	if want := []string{"Fiss.", "fiss."}; !slices.Equal(got, want) {
		t.Errorf("shown %q, want %q", got, want)
	}
}

// A line tied to a moment is shown at that moment. CancelTimed drops the
// lines not yet come, but lets a long line that has begun be shown to its
// end.
func TestTimedLines(t *testing.T) {
	nn := localization.Nynorsk
	var v Voice
	v.Speak(nn, true, nil, "Rått!", Style{At: 2})
	got := run(&v, 0, 3)
	if len(got) != 1 || math.Abs(got[0].at-2) > 0.011 {
		t.Errorf("shown %v, want one line at 2", got)
	}

	v = Voice{}
	v.Speak(nn, true, nil, "Rått!", Style{At: 2})
	v.FlashSaid("Dagens mål er nådd, litt til?", Style{}, 0, 2, upTo(20),
		noFlash)
	v.CancelTimed()
	left := texts(run(&v, 0, 3))
	if want := []string{"litt til?"}; !slices.Equal(left, want) {
		t.Errorf("after CancelTimed: %q, want %q", left, want)
	}
}

// Hush leaves nothing to be said: once the player has left, no word comes
// after them.
func TestHush(t *testing.T) {
	was := look.Seconds
	defer func() { look.Seconds = was }()
	look.Seconds = func() float64 { return 0 }
	var v Voice
	v.Speak(localization.Nynorsk, true, nil, "Rått!", Style{})
	v.Speak(localization.Nynorsk, true, nil, "Rått!", Style{At: 1})
	v.FlashSaid("Dagens mål er nådd, litt til?", Style{}, 0, 2, upTo(20),
		noFlash)
	v.Hush()
	if got := run(&v, 0, 3); len(got) != 0 {
		t.Errorf("after Hush it still shows %q", texts(got))
	}
}

// Hush stops the voice in the middle of a word too, also a name tied to
// a moment, which is said outside the queue.
func TestHushStopsTimedWord(t *testing.T) {
	was := look.Seconds
	defer func() { look.Seconds, sound.Silenced = was, nil }()
	look.Seconds = func() float64 { return 1.1 }
	var stopped []*sound.Clip
	sound.Silenced = func(c *sound.Clip) { stopped = append(stopped, c) }

	name := &sound.Clip{Length: 1}
	v := Voice{Timed: []line{{sound: name, at: 1}}}
	run(&v, 0, 1.1) // now it is being said
	v.Hush()
	if !slices.Equal(stopped, []*sound.Clip{name}) {
		t.Errorf("Hush stopped %d clips, want the name", len(stopped))
	}
}

// The recordings are found by these names, made from the words. Two
// tones must not share a name, or C sharp would be said as C.
func TestRecordingNames(t *testing.T) {
	for text, want := range map[string]string{
		"Sånn, ja!": "saann-ja", "Høyr skilnaden": "hoyr-skilnaden",
		"c": "c", "c#": "c-sharp", "rein kvint": "rein-kvint",
	} {
		if got := voiceSlug(text); got != want {
			t.Errorf("%q is in the file %q, want %q",
				text, got, want)
		}
	}
	// a line said in several ways has a file for each
	first, second := variantSlug("Bra!", 0), variantSlug("Bra!", 1)
	if first != "bra" || second != "bra-2" {
		t.Errorf("the ways of Bra! are %q and %q", first, second)
	}
}

// What is said for a line: each rank, new interval and tone in its own
// sentence, and a line with an end mark of its own gets no second one.
func TestSpokenOf(t *testing.T) {
	ranks := []string{"Meister"}
	for key, want := range map[string]string{
		"rein kvint":      "Rein kvint.",
		"Endeleg!":        "Endeleg!",
		"Nivå 3":          "Nivå 3!",
		"Nytt: stor ters": "Nytt intervall. Stor ters. Lytt godt.",
		"rim rein kvint":  "Fint, <| rein kvint.",
		"komma Jackpot!":  "Jackpot, <| rein kvint.",
	} {
		if got := SpokenOf(key, ranks); got[0] != want {
			t.Errorf("%q is said %q, want %q", key, got[0], want)
		}
	}
	rank := SpokenOf("Meister!", ranks)[0]
	if !strings.Contains(rank, "Gratulerer") ||
		!strings.Contains(rank, "Meister") {
		t.Errorf("a new rank is said %q", rank)
	}
	// what follows « <| » is only there for the tune: it is not shown
	if got := ShownAs("Jackpot, <| rein kvint."); got != "Jackpot," {
		t.Errorf("shown as %q, want «Jackpot,»", got)
	}
}

// The file's name, the words said and the words shown come from the same
// entry in localization.txt, also where the word lists have another
// (bokmål had «Nå fekk du en 5-ar», English «Endeleg»).
func TestLineInEachLanguage(t *testing.T) {
	nn, nb := localization.Nynorsk, localization.Bokmal
	en := localization.English
	for _, c := range []struct {
		l                  *localization.Language
		text               string
		said, shown, named string
	}{
		{nn, "komma Endeleg!", "Endeleg, <| rein kvint.",
			"Endeleg,", "komma-endeleg"},
		{nb, "komma Endeleg!", "Endelig, <| ren kvint.",
			"Endelig,", "komma-endelig"},
		{en, "komma Endeleg!", "At last, <| perfect fifth.",
			"At last,", "komma-at-last"},
		{nb, gradeLeads[3], "Nå fikk du en 5-er, <| ren kvint.",
			"Nå fikk du en 5-er,", "komma-naa-fikk-du-en-5-er"},
		{en, gradeLeads[3], "Now you got a 5, <| perfect fifth.",
			"Now you got a 5,", "komma-now-you-got-a-5"},
		{nn, "Ny medalje!", "Nytt heidersteikn!",
			"Nytt heidersteikn!", "nytt-heidersteikn"},
		{nb, "Ny medalje!", "Ny medalje!", "Ny medalje!",
			"ny-medalje"},
		{nn, "komma Sånn, ja!", "Sånnja, <| rein kvint.",
			"Sånn, ja,", "komma-saann-ja"},
		// said in one breath, written as it is meant
		{nb, "komma Sånn, ja!", "Sånnja, <| ren kvint.",
			"Sånn, ja,", "komma-saann-ja"},
	} {
		way := SpokenOf(c.text, nil)[0]
		if got := said(c.l, c.text, way); got != c.said {
			t.Errorf("%s: said %q, want %q", c.l.Name, got, c.said)
		}
		if got := shown(c.l, c.text, way); got != c.shown {
			t.Errorf("%s: shown %q, want %q", c.l.Name, got,
				c.shown)
		}
		if got := variantSlug(c.l.Tr(c.text), 0); got != c.named {
			t.Errorf("%s: the file is %q, want %q", c.l.Name, got,
				c.named)
		}
	}
}

// A grade is given to the speech engine as a word in every language, and
// no line is left with its number.
func TestGradesAreWrittenOut(t *testing.T) {
	want := map[string]string{
		"komma-no-fekk-du-ein-2-ar":    "toar",
		"komma-no-fekk-du-ein-3-ar":    "trear",
		"komma-no-fekk-du-ein-4-ar":    "firar",
		"komma-no-fekk-du-ein-5-ar":    "femmar",
		"komma-no-fekk-du-ein-6-ar":    "seksar",
		"bm-komma-naa-fikk-du-en-2-er": "toer",
		"bm-komma-naa-fikk-du-en-3-er": "treer",
		"bm-komma-naa-fikk-du-en-4-er": "firer",
		"bm-komma-naa-fikk-du-en-5-er": "femmer",
		"bm-komma-naa-fikk-du-en-6-er": "sekser",
		"en-komma-now-you-got-a-2":     "two",
		"en-komma-now-you-got-a-3":     "three",
		"en-komma-now-you-got-a-4":     "four",
		"en-komma-now-you-got-a-5":     "five",
		"en-komma-now-you-got-a-6":     "six",
	}
	for _, l := range Lines(nil, nil) {
		slug, words, _ := strings.Cut(l, "\t")
		grade, ok := want[slug]
		if !ok {
			continue
		}
		delete(want, slug)
		if !strings.Contains(words, " "+grade+", <| ") {
			t.Errorf("%s is said %q, want «%s»", slug, words, grade)
		}
	}
	for slug := range want {
		t.Errorf("%s is not on the list", slug)
	}
	const level = "Level 12, <| perfect fifth."
	if got := saidInEnglish(level); got != level {
		t.Errorf("%q is said %q: it is no grade", level, got)
	}
}

// The two words of luck ×3 are each said one way only, are written as
// they are said, and have a recording of their own in all three languages.
func TestTripleWordsAreRecorded(t *testing.T) {
	t.Chdir("../..") // the recordings lie at the project's root
	for _, c := range []struct {
		l           *localization.Language
		key, shown  string
		file, words string
	}{
		{localization.Nynorsk, "Knallbra!", "Knallbra,",
			"komma-knallbra", "Knallbra, <| rein kvint."},
		{localization.Nynorsk, "Trippel!", "Trippel,",
			"komma-trippel", "Trippel, <| rein kvint."},
		{localization.Bokmal, "Knallbra!", "Knallbra,",
			"bm-komma-knallbra", "Knallbra, <| ren kvint."},
		{localization.Bokmal, "Trippel!", "Trippel,",
			"bm-komma-trippel", "Trippel, <| ren kvint."},
		{localization.English, "Knallbra!", "Awesome,",
			"en-komma-awesome", "Awesome, <| perfect fifth."},
		{localization.English, "Trippel!", "Triple,",
			"en-komma-triple", "Triple, <| perfect fifth."},
	} {
		line := "komma " + c.key
		ways := SpokenOf(line, nil)
		if len(ways) != 1 {
			t.Fatalf("%q is said %d ways", line, len(ways))
		}
		if got := c.l.Tr(ways[0]); got != c.words {
			t.Errorf("%s is recorded as %q, want %q", c.file, got,
				c.words)
		}
		if got := c.l.Tr(ShownAs(ways[0])); got != c.shown {
			t.Errorf("%q is written %q, want %q", line, got,
				c.shown)
		}
		want := voiceDir + c.file + ".mp3"
		if got := voicePath(c.l, c.l.Tr(line), 0); got != want {
			t.Errorf("%q is played from %q, want %q", line, got,
				want)
		}
	}
}

// The speech engine is given English tones spelt out: «Bb» would be read
// as two letters.
func TestTonesSaidInEnglish(t *testing.T) {
	for line, want := range map[string]string{
		"C#.": "C sharp.", "Bb.": "B flat.", "C.": "C.",
		"Be.": "Be.",
	} {
		if got := saidInEnglish(line); got != want {
			t.Errorf("%q is said %q, want %q", line, got, want)
		}
	}
}
