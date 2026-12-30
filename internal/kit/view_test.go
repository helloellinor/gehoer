package kit

import (
	"fmt"
	"os"
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What needs a window is run by TestMain, as raylib wants the main
// thread; the tests below read what it found.
var (
	windowSkip string // why there is no window; "" where there is one
	viewFault  string
	namesKept  int
	oldWidths  string
)

func TestMain(m *testing.M) {
	switch {
	case os.Getenv("CI") != "":
		windowSkip = "CI is set; there the step «Test with a " +
			"window» runs this on a virtual screen"
	case look.DisplayAsleep():
		fmt.Println("FAIL:", look.ErrDisplayAsleep)
		os.Exit(1)
	default:
		rl.SetConfigFlags(rl.FlagWindowHidden)
		rl.InitWindow(1200, 800, "hidden")
		viewFault = metalKeepsView()
		aheadFault = paintedAhead()
		namesKept = dragWindow(40)
		oldWidths = widthsAfterLoading()
		rl.CloseWindow()
	}
	os.Exit(m.Run())
}

// While a window is dragged larger the name is painted anew for every
// size. The pictures of the sizes gone by are let go, or they would lie
// on the graphics card for as long as the game runs.
func TestNamesAreLetGo(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	if namesKept == 0 {
		t.Fatal("no name was painted")
	}
	if namesKept > keptPictures {
		t.Errorf("%d pictures of the name are kept, want %d at most",
			namesKept, keptPictures)
	}
}

// dragWindow draws the name in so many sizes, one in a frame, and gives
// how many pictures of it are kept. raylib's own font stands in for the
// name's, which is not in the repository.
func dragWindow(sizes int) (kept int) {
	f := rl.GetFontDefault()
	g := &Kit{LogoBig: f, ClefBig: f}
	for i := range sizes {
		rl.BeginDrawing()
		look.BeginView()
		g.puffyLogo(20+float32(i), look.InkFill)
		rl.EndMode2D()
		rl.EndDrawing()
	}
	return len(g.logoCache)
}

// The name's metal is painted the first time it is drawn, in the middle
// of a frame. In the browser the graphics card lights it, on a picture of
// its own, and raylib then leaves no view: all that was drawn after it
// that frame stood in the wrong place.
func TestMetalKeepsTheView(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	if viewFault != "" {
		t.Error(viewFault)
	}
}

// metalKeepsView paints a line of the staff in metal, lit as in the
// browser, and looks at the view after it. The picture is moved a little,
// as after a wrong answer, so that the view is not the same as none.
func metalKeepsView() string {
	was := material.GpuMetal
	material.GpuMetal = true
	look.Shake = rl.NewVector2(30, 20)
	defer func() {
		material.GpuMetal, look.Shake = was, rl.Vector2{}
	}()

	rl.BeginDrawing()
	look.BeginView()
	before := rl.GetMatrixModelview()
	line := []rl.Rectangle{rl.NewRectangle(40, 40, 200, 6)}
	new(Kit).drawPuffed(line, 20, look.InkFill)
	after := rl.GetMatrixModelview()
	rl.EndMode2D()
	rl.EndDrawing()
	if after != before {
		return "the view is lost once the metal is lit"
	}
	return ""
}

// raylib gives a font's number to the next one when it is let go. What was
// measured in the old one must not be taken for the new.
func TestLoadingForgetsWidths(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	if oldWidths != "" {
		t.Error(oldWidths)
	}
}

// widthsAfterLoading loads the fonts with widths left over from others, and
// tells which of them is still believed.
func widthsAfterLoading() string {
	const wrong = 9999
	for id := range uint32(256) {
		cells[id] = wrong
		widths[widthKey{id, "0"}] = wrong
	}
	new(Kit).LoadFonts(100)
	if len(cells) > 0 {
		return "a digit's cell is as wide as in a font let go"
	}
	for k, w := range widths {
		if w == wrong {
			return "«" + k.s + "» is as wide as in a font let go"
		}
	}
	return ""
}
