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
		viewFault = metalKeepsView()
	}
	os.Exit(m.Run())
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
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(1200, 800, "hidden")
	defer rl.CloseWindow()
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
