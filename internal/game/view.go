package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/layout"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// FitScreen shapes the canvas to the window. It runs every frame.
func FitScreen() {
	sw, sh := look.WindowSize()
	if sw <= 0 || sh <= 0 {
		return
	}
	switch {
	case !look.Touch:
		look.ScreenWidth, look.ScreenHeight = max(1200, 800*sw/sh), 800
	case sw >= sh:
		look.ScreenWidth, look.ScreenHeight = 800*sw/sh, 800
	default:
		look.ScreenWidth, look.ScreenHeight = 800, 800*sh/sw
	}
	if look.Touch {
		// in the top left corner, its outer corner alongside the
		// screen's
		backButton = layout.LayHeader(canvasNow(), layout.HomeHeader, false).Back
		backButton.OnPanel = false
	} else {
		// the Mac has none: Escape goes back, and the corner is the
		// title's
		backButton = control.Button{}
	}
}

// canvasNow is the canvas as the window and the phone make it now.
func canvasNow() layout.Canvas {
	scale, offset := look.ViewScale()
	return layout.Canvas{
		W:         look.ScreenWidth,
		H:         look.ScreenHeight,
		Scale:     scale,
		TextScale: look.TextScale(),
		Corner:    look.ScreenCorner() / scale,
		Hole:      cameraHole(scale, offset),
	}
}

// cameraHole is the camera hole on the canvas, widened by a gap: the
// platform's Cutout, which is in window pixels. It is empty where there is
// none.
func cameraHole(scale float32, offset rl.Vector2) rl.Rectangle {
	if platform.Cutout == nil {
		return rl.Rectangle{}
	}
	c := platform.Cutout()
	if c[2] <= c[0] || c[3] <= c[1] {
		return rl.Rectangle{}
	}
	return rl.NewRectangle((c[0]-offset.X)/scale-look.Pad,
		(c[1]-offset.Y)/scale-look.Pad,
		(c[2]-c[0])/scale+2*look.Pad,
		(c[3]-c[1])/scale+2*look.Pad)
}

// layouts are the places of the parts of the screens that ask a question.
// A build uses phone or mac.
type layouts struct {
	phone     layout.Kept[layout.PhoneIn, layout.Phone]         // phoneLayoutNow
	mac       layout.Kept[layout.MacIn, layout.Mac]             // macLayoutNow
	ladder    layout.Kept[layout.Canvas, layout.Ladder]         // ladderNow
	signature layout.Kept[layout.SignatureIn, layout.Signature] // signatureNow
	// widest is the widest answer's name on the Mac (widestAnswer)
	widest widestKept
	// head is the exercise's title on the Mac (settleHead)
	head struct {
		title      string
		x, y, size float32
	}
}

// phoneInNow is what the layout depends on, as it is now.
func (g *Game) phoneInNow() layout.PhoneIn {
	return layout.PhoneIn{
		Canvas:    canvasNow(),
		Choices:   len(g.lesson.Choices),
		Free:      g.mode == modeFree,
		Circle:    g.circle(),
		StaffW:    g.staffWidth(),
		PianoRoom: pianoRoomLying(),
	}
}

// phoneLayoutNow is where everything stands for the lesson and the screen
// as they are now. It is asked for many times a frame, and worked out only
// when something it depends on is another than last time. It is lent: look,
// and change nothing in it.
func (g *Game) phoneLayoutNow() *layout.Phone {
	return g.phone.From(g.phoneInNow(), layout.LayPhone)
}

// pianoRoomLying is how much lower the piano stands lying down: room
// between its rail and the band over the hidden notes, which turns gold.
func pianoRoomLying() float32 {
	return look.ReadDial("telefon.liggjande.pianoluft", 16, 0, 60)
}

// headerOf is the header the screen s has.
func headerOf(s commons.Screen) layout.HeaderStyle {
	switch s {
	case commons.ScreenHome, commons.ScreenResult,
		commons.ScreenReviewDone, commons.ScreenGameOver:
		return layout.HomeHeader
	case commons.ScreenExercise:
		return layout.ExerciseHeader
	}
	return layout.MenuPageHeader
}

// headerNow is the header of the phone's exercise screen; withMode leaves
// room for the direction button.
func headerNow(withMode bool) layout.Header {
	return layout.LayHeader(canvasNow(), layout.ExerciseHeader, withMode)
}

// escape is Esc on a keyboard and the back gesture on a phone.
func escape() bool {
	return keyHit(rl.KeyEscape) || keyHit(rl.KeyBack) || frameBack
}

// The back gesture of a phone, and the browser's back: Platform.Back
// and Platform.WantBack.
var (
	frameBack bool // a back came this frame
	wantsBack bool // what WantBack was last told
)

// readBack takes this frame's back, before the screens look for it.
func readBack() {
	frameBack = platform.Back != nil && platform.Back()
}

// offerBack tells the platform, after the frame, whether the game now has
// a screen to go back from. A back taken is told again: the browser has
// used up its step.
func (g *core) offerBack() {
	if platform.WantBack == nil {
		return
	}
	// a group's own home goes back to the home screen
	want := g.Screen != commons.ScreenHome || g.HomeGroup >= 0 ||
		g.AtPerformance
	if want != wantsBack || frameBack {
		wantsBack = want
		platform.WantBack(want)
	}
}
