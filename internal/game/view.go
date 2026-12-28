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
}

// cutout is the platform's camera hole, or none.
func cutout() [4]float32 {
	if platform.Cutout == nil {
		return [4]float32{}
	}
	return platform.Cutout()
}

// layouts are the places of the parts of the exercise screen, reached
// through phoneLayoutNow and macLayoutNow. A build uses phone or mac.
type layouts struct {
	phone layout.Kept[layout.PhoneIn, layout.Phone]
	mac   layout.Kept[layout.MacIn, layout.Mac]
	// widest is the widest answer's name (widestAnswer)
	widest       widestKept
	exerciseHead // the exercise's title (settleHead)
}

// phoneInNow is what the layout depends on, as it is now.
func (g *Game) phoneInNow() layout.PhoneIn {
	return layout.PhoneIn{
		Canvas:    g.Canvas(),
		Choices:   len(g.q.lesson.Choices),
		Free:      g.q.mode == modeFree,
		Circle:    g.q.circle(),
		Widest:    g.widestAnswer(),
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

// headerNow is the header of the phone's exercise screen; withMode leaves
// room for the direction button.
func (g *Game) headerNow(withMode bool) layout.Header {
	return layout.LayHeader(g.Canvas(), layout.ExerciseHeader, withMode)
}

// escape is Esc on a keyboard and the back gesture on a phone.
func escape() bool {
	return keyHit(rl.KeyEscape) || keyHit(rl.KeyBack) || frameBack
}

// backPressed reports whether the way back is asked: esc, the back
// button or the esc button under a title.
func (g *core) backPressed() bool {
	return escape() || control.Clicked(g.BackButton()) ||
		control.Clicked(g.EscButton())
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
