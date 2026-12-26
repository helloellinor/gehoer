package game

// The degrees of a key are named by their notes in that key: the third is
// E in C major, and F sharp (fiss) in D. On the circle of fifths a degree
// stands for a key of its own, and a minor key has a small letter, on its
// button and wherever else it is named.
//
// These checks read the names that flash on the staff: in Lytt, which
// shows a lesson and asks nothing, and after a right answer on the circle.
// The names wanted are written out by hand, key by key.
//
// They need a window and the sound, so TestMain makes them.

import (
	"strings"
	"testing"

	"gehoer/internal/localization"
)

// keyNamesMade is what TestMain found wrong with the names.
var keyNamesMade []string

// makeKeyNames runs the checks in one window.
func makeKeyNames() []string {
	tr, done, fault := openTracer()
	defer done()
	if fault != "" {
		return []string{fault}
	}
	c := &checker{tr: tr, g: tr.g}
	c.listenNames()
	c.circleAnswerNames()
	return c.found
}

// A degree is named in the key it is heard in.
func TestKeyNames(t *testing.T) {
	if windowSkip != "" {
		t.Skip("the names need a window: " + windowSkip)
	}
	for _, w := range keyNamesMade {
		t.Error(w)
	}
}

// The tonics of the keys below, as letters counted from C.
const (
	onC = 0
	onD = 1
	onE = 2
	onF = 3
)

// listenNames shows each degree of a lesson in Lytt, in a key wanted.
func (c *checker) listenNames() {
	nynorsk, english := localization.Nynorsk, localization.English
	for _, l := range []struct {
		name, program string
		lesson, tonic int
		language      *localization.Language
		want          string
	}{
		{"degrees in C", "tonetrinn", 5, onC, nynorsk,
			"C D E F G A H"},
		{"degrees in D", "tonetrinn", 6, onD, nynorsk,
			"D E Fiss G A H Ciss"},
		{"degrees in F", "tonetrinn", 6, onF, nynorsk,
			"F G A B C D E"},
		{"degrees in F, English", "tonetrinn", 6, onF, english,
			"F G A Bb C D E"},
		{"keys round C", "kvintsirkel", 6, onC, nynorsk,
			"C d e F G a"},
		{"keys round E", "kvintsirkel", 8, onE, nynorsk,
			"E fiss giss A H ciss"},
		{"keys round D, English", "kvintsirkel", 8, onD, english,
			"D e f# G A b"},
	} {
		c.name = "Lytt, " + l.name
		c.tr.name = c.name
		c.tr.fresh()
		c.g.Tongue = l.language
		c.g.startListen(c.tr.program(l.program), l.lesson)
		c.named(l.tonic, l.want, func(choice int) {
			c.g.showShape(choice, -1)
		})
	}
}

// circleAnswerNames answers each key of a circle lesson right.
func (c *checker) circleAnswerNames() {
	for _, l := range []struct {
		name  string
		tonic int
		want  string
	}{
		{"round C", onC, "C d e F G a"},
		{"round F", onF, "F g a B C d"},
	} {
		c.name = "answered right, " + l.name
		c.tr.name = c.name
		c.tr.fresh()
		c.g.startLesson(c.tr.program("kvintsirkel"), 8)
		c.named(l.tonic, l.want, c.g.ask)
	}
}

// named shows each choice of the lesson in the key wanted, answers it if
// it is asked, and compares the names that flash with those wanted.
func (c *checker) named(tonic int, want string, show func(choice int)) {
	g := c.g
	var got []string
	for i := range g.q.lesson.Choices {
		if !c.inKey(tonic, func() { show(i) }) {
			c.wrongf("tonic %d never comes", tonic)
			return
		}
		if !g.q.answered {
			g.q.unlockAt = 0
			g.answer(i)
		}
		name := strings.TrimPrefix(c.tr.names(), "; names ")
		got = append(got, strings.Trim(name, `".`))
	}
	if now := strings.Join(got, " "); now != want {
		c.wrongf("named %s, want %s", now, want)
	}
}

// inKey shows a choice again and again until the key drawn is the one
// wanted, and tells whether it came.
func (c *checker) inKey(tonic int, show func()) bool {
	for range 1000 {
		c.g.Voice.Hush()
		show()
		if c.g.q.Root%7 == tonic {
			return true
		}
	}
	return false
}
