package scoreboard

import (
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// inside reports whether r lies whole in out.
func inside(r, out rl.Rectangle) bool {
	return r.X >= out.X && r.Y >= out.Y &&
		r.X+r.Width <= out.X+out.Width+0.01 &&
		r.Y+r.Height <= out.Y+out.Height+0.01
}

// The board at the end of Spel keeps on every screen, with news and
// without: the parts one under the other in the panel, the buttons under it
// on its edges, and room for the flashes over it.
func TestLayGame(t *testing.T) {
	w, h := look.ScreenWidth, look.ScreenHeight
	t.Cleanup(func() { look.ScreenWidth, look.ScreenHeight = w, h })
	for _, s := range [][2]float32{{1200, 800}, {1772, 800}, {1422, 800},
		{800, 1772}, {800, 1192}, {800, 1067}} {
		look.ScreenWidth, look.ScreenHeight = s[0], s[1]
		for _, fresh := range [][]int{nil, {drill.Min2}} {
			b := boardOf(t, 0)
			b.Result.Game.Fresh = fresh
			l := b.layGame()
			screen := rl.NewRectangle(0, 0, s[0], s[1])
			for _, r := range []rl.Rectangle{l.panel,
				l.again.Rect, l.home.Rect} {
				if !inside(r, screen) {
					t.Errorf("%v: %v is off the screen", s, r)
				}
			}
			if !inside(l.tray, l.panel) {
				t.Errorf("%v: the tray leaves the panel", s)
			}
			tops := []float32{l.panel.Y, l.scoreY, l.recordY,
				l.tray.Y, l.tray.Y + l.tray.Height, l.statsY,
				l.rankY, l.panel.Y + l.panel.Height,
				l.again.Rect.Y}
			for i := range len(tops) - 1 {
				if tops[i] >= tops[i+1] {
					t.Errorf("%v: part %d is not over the "+
						"next: %v", s, i, tops)
				}
			}
			both := look.Union(l.again.Rect, l.home.Rect)
			if both.X != l.panel.X || both.Width != l.panel.Width {
				t.Errorf("%v: the buttons %v leave the edges of "+
					"the panel %v", s, both, l.panel)
			}
			if l.flashY <= 0 || l.flashY >= l.panel.Y {
				t.Errorf("%v: the flashes stand at %v, the "+
					"panel at %v", s, l.flashY, l.panel.Y)
			}
		}
	}
}

// The news names two intervals at the most, and counts the rest.
func TestNewsLine(t *testing.T) {
	drill.BuildShapes()
	b := boardOf(t, 0)
	b.Tongue = localization.Nynorsk
	for _, c := range []struct {
		fresh []int
		want  string
	}{
		{nil, ""},
		{[]int{drill.Min2}, "Nytt: vesle sekund"},
		{[]int{drill.Min6, drill.Maj7},
			"Nytt: vesle sekst, stor septim"},
		{[]int{drill.Perf5, drill.Octave, drill.Maj3, drill.Perf4},
			"Nytt: rein kvint, rein oktav +2"},
	} {
		b.Result.Game.Fresh = c.fresh
		if got := b.newsLine(); got != c.want {
			t.Errorf("%v: %q, want %q", c.fresh, got, c.want)
		}
	}
}
