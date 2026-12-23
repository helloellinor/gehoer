package game

import (
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// haloKeepsView draws the name's staff for the first time, so the rubbing
// out behind the letters is painted in the middle of a frame, and looks at
// the view after it: what is drawn next stands where it should. The
// picture is moved a little, as after a wrong answer; at 1200 x 800 the
// view is otherwise the same as none. It needs a window, and TestMain runs
// it on the main thread.
func haloKeepsView() string {
	g, done, fault := hiddenGame(new(fakePlatform).Platform())
	defer done()
	if fault != "" {
		return fault
	}
	if g.LogoFont.Texture.ID == 0 || g.ClefFont.Texture.ID == 0 {
		return "the name's fonts are missing, so nothing is painted"
	}
	FitScreen()
	look.Shake = rl.NewVector2(30, 20)
	defer func() { look.Shake = rl.Vector2{} }()

	rl.BeginDrawing()
	look.BeginView()
	before := rl.GetMatrixModelview()
	g.DrawGehorStaff(rl.NewRectangle(0, 0, look.ScreenWidth, 200),
		look.Corners{}, 40, 120, 61, look.Background, false)
	after := rl.GetMatrixModelview()
	rl.EndMode2D()
	rl.EndDrawing()
	if after != before {
		return "the view is lost once the name's halo is painted"
	}
	return ""
}
