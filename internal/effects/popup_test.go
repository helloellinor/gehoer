package effects

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Words stand at one size and in one place from start to end, in every mood:
// a letter may bob, and no more.
func TestWordsNeverGrow(t *testing.T) {
	font := rl.Font{BaseSize: 40}
	for level := 1; level <= 4; level++ {
		text := "Knallbra!"
		p := Popup{Text: text, Big: true, Size: 40, Level: level}
		for i, l := range strings.Split(text, "") {
			p.letters = append(p.letters, letter{text: l, end: i + 1,
				left: float32(i) * 20})
		}
		p.lines = []extent{{wide: 180}}
		p.setLively(font, p.letters, 100, 0, rl.Gold)
		first := append([]piece(nil), word...)
		for at := 0.0; at < p.life(); at += 1. / 60 {
			p.setLively(font, p.letters, 100, at, rl.Gold)
			for i, w := range word {
				off := w.y - 100
				if w.x != first[i].x || off < -5 || off > 5 ||
					level < 3 && off != 0 {
					t.Fatalf("level %d, %.2f s: %q moves "+
						"from %v to %v", level, at,
						w.text, first[i], w)
				}
			}
		}
	}
}
