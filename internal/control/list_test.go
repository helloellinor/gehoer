package control

import (
	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A finger that comes down and is gone by the frame chooses the row
// under it, and only that row; it sounds once.
func TestTapChoosesRow(t *testing.T) {
	look.Seconds = func() float64 { return 10 }
	// the window as big as the canvas: a tap's pixel is its point
	size := func() (float32, float32) {
		return look.ScreenWidth, look.ScreenHeight
	}
	old := look.SetDisplay(look.Display{WindowSize: size})
	clicks := 0
	Click = func() { clicks++ }
	defer func() {
		look.SetDisplay(old)
		fingers, Click = false, func() {}
	}()

	area := rl.NewRectangle(0, 0, 400, 400)
	row := Button{Rect: rl.NewRectangle(0, 100, 400, 80)}
	other := Button{Rect: rl.NewRectangle(0, 200, 400, 80)}
	at := rl.NewVector2(200, 140)
	taps := func() []rl.Vector2 { return []rl.Vector2{at} }

	var l List
	BeginFrame(taps)
	l.Update("page", 1000, area)
	if !l.Chosen(row) {
		t.Fatal("the row under the finger was not chosen")
	}
	if l.Chosen(other) {
		t.Fatal("a row the finger did not touch was chosen")
	}
	if l.Scrolling() || l.Off() != 0 {
		t.Fatalf("a tap moved the list: off %v", l.Off())
	}
	if clicks == 0 {
		t.Fatal("no sound for the tap")
	}
}

// A tap ends the drag before it, also one so quick that the finger is
// gone by the frame: rows show pressed again.
func TestQuickTapEndsDrag(t *testing.T) {
	size := func() (float32, float32) {
		return look.ScreenWidth, look.ScreenHeight
	}
	old := look.SetDisplay(look.Display{WindowSize: size})
	defer func() {
		look.SetDisplay(old)
		fingers = false
	}()
	l := List{key: "page", moved: true} // dragged, and let go
	BeginFrame(func() []rl.Vector2 {
		return []rl.Vector2{rl.NewVector2(200, 140)}
	})
	l.Update("page", 1000, rl.NewRectangle(0, 0, 400, 400))
	if l.Scrolling() {
		t.Error("the list still counts as dragged after a tap")
	}
}

// RowsHeight runs from the top of the first row to the foot of the last.
func TestRowsHeight(t *testing.T) {
	rows := []Button{
		{Rect: rl.NewRectangle(0, 50, 10, 20)},
		{Rect: rl.NewRectangle(0, 80, 10, 20)},
	}
	if h := RowsHeight(rows); h != 50 {
		t.Fatalf("height %v, want 50", h)
	}
	if RowsHeight(nil) != 0 {
		t.Fatal("no rows should stand 0 high")
	}
}
