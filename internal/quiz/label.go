package quiz

import (
	"strconv"
	"strings"

	"gehoer/internal/drill"
	"gehoer/internal/gamut"
)

// Label is the shape's name. An interval has the key it is written with
// (6, V6), the others the number of their button, as far as there are
// number keys.
func (s *shape) Label(_ Host, r Round, _ *Question, i int) (text,
	key string) {
	sh := r.shape(s.kind, i)
	if s.kind != drill.KindInterval && i < 10 {
		return sh.Name, strconv.Itoa((i + 1) % 10)
	}
	return sh.Name, sh.Key
}

// Label is the name of the degree's note in the question's key, with a
// capital, and the degree's number.
func (d *degree) Label(h Host, r Round, q *Question, i int) (text,
	key string) {
	return capital(d.name(h, r, q, i)), strconv.Itoa(r.Choices[i] + 1)
}

// Label is a degree's, but a minor key has the name it has on the circle:
// small, or «La m» in French.
func (c *circle) Label(h Host, r Round, q *Question, i int) (text,
	key string) {
	text, key = c.degree.Label(h, r, q, i)
	if gamut.MinorDegree(r.Choices[i]) {
		text = h.MinorName(c.name(h, r, q, i))
	}
	return text, key
}

// name is the name of a degree's note in the question's key. Before the
// first question there is none, and the names are C major's.
func (*degree) name(h Host, r Round, q *Question, i int) string {
	root := q.Root
	if len(q.Tones) == 0 {
		root = r.middleC()
	}
	t, _ := gamut.Spell(r.shape(drill.KindDegree, i), root)
	return h.Name(t[1])
}

// capital is a note's name with a capital letter: Fiss.
func capital(name string) string {
	return strings.ToUpper(name[:1]) + name[1:]
}
