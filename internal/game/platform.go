package game

import (
	"time"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"gehoer/internal/rhythm"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Platform is what a build gives the game from the machine it runs on:
// the Mac (cmd/gehoer/main_desktop.go, newversion_mac.go), Android
// (main_android.go), the browser (main_tinyweb.go, main_tinyweb_touch.go)
// and the tools (cmd/preview, cmd/layouttool). Each build fills in what
// it has and leaves the rest nil; nil is the game's own way, as said by
// each field.
//
// It is a struct of funcs rather than an interface because a missing
// hook means something: no Taps is a mouse, no Back is a platform with
// no back gesture. A build sets only what it has; an interface would
// need every method in every build and a second way to say «none».
//
// A field left out by oversight looks the same as one left out on
// purpose, and shows on that one platform only. So the test in cmd/gehoer
// (hooks_test.go) reads every build and asks for a reason for each field
// it does not set.
type Platform struct {
	// Display is the theme, and the window's size and shape
	// (look.Display). It is embedded: a build writes p.DarkMode.
	look.Display

	// Intro shows the loading picture while the game loads. False where
	// the wait is short (the Mac), or covered by something else.
	Intro bool

	// Languages are those the phone, computer or browser is set to, as
	// tags («fr-CA»), in the person's own order. Until one is chosen in
	// it, the game starts in the first that it has. Nil is none.
	Languages func() []string
	// FormerLanguage is the language an earlier version would have
	// started in with these: who plays already keeps it. Nil, from it or
	// in its place, is nynorsk.
	FormerLanguage func(tags []string) *localization.Language

	// StartLanguage is the language until one is chosen, where the device
	// remembers that itself: in a browser, whose save may be an account's
	// and so shared with others. The two above and the save's LangAtStart
	// are then not asked. Nil: they are.
	StartLanguage func() *localization.Language

	// UTCOffset tells how many seconds the player's clock is ahead of
	// UTC at t. It is asked for every date, and never kept: a page can
	// stay open past midnight, into summer time and through a journey.
	// Nil is Go's time.Local, which is UTC in the browser and on
	// Android (drill/day.go).
	UTCOffset func(t time.Time) int

	// Taps gives every finger that came down since the last frame, in
	// window pixels and with its moment, so no tap is lost however
	// quick. Nil: no fingers, the mouse is read from raylib.
	Taps func() []control.Tap
	// DownAt gives when a key last went down, or the mouse button, as
	// control.DownAt has it: raylib only knows the frame. Nil: the
	// frame it is.
	DownAt func(key int32) float64
	// Finger is where the finger is, in window pixels, and whether it
	// is down: as the page saw it last, not as raylib passes it on,
	// which lagged a sliding finger. Nil: raylib's pointer.
	Finger func() (rl.Vector2, bool)

	// Back tells whether the back gesture of a phone, or the browser's
	// back, has come since the last frame; it goes back a screen, as
	// Esc does. WantBack tells the platform whether there is a screen
	// to go back from: on the home screen there is none, and the
	// gesture leaves the game, as it leaves any app or page. Nil: no
	// back but Esc.
	Back     func() bool
	WantBack func(bool)

	// Basso is the Mac's own «no», for a key no screen takes. Nil is
	// silent.
	Basso func()
	// Haptic makes the phone give a short buzz of the kind given
	// (hapticTick, hapticHeavy, hapticWrong). Nil is still.
	Haptic func(kind int)
	// Cutout is the camera hole in window pixels: left, top, right,
	// bottom; all zero when there is none. Nil is none.
	Cutout func() [4]float32

	// Remind sets the reminder's notification for the time at, with
	// its title and text; a zero time takes it away. Nil: no reminder.
	Remind func(at time.Time, title, text string)
	// ReviewAsked tells whether gjentaking was asked for from outside
	// the game since it was last asked: the reminder's notification
	// tapped. Nil is never.
	ReviewAsked func() bool

	// NewerVersion tells whether a newer version is to be had;
	// FetchNewer gets it; NewerBusy tells whether it is being fetched.
	// Nil: there is never a newer one.
	NewerVersion func() bool
	FetchNewer   func()
	NewerBusy    func() bool

	// Account is the account the player is signed in to, or nil when
	// they are not. It is asked every frame, and says what it knows at
	// once. The progress is then kept in step with it (accountsync.go).
	// Nil: no signing in; in a browser the page does it.
	Account func() drill.Account
	// SignIn has the player sign in, in the browser; language is
	// the code of the game's. SignOut signs them out here. Neither waits:
	// Account tells when it is done. Nil: as Account.
	SignIn  func(language string)
	SignOut func()
	// Device is what the points won here go by, as Account.Device, also
	// when nobody is signed in. It is asked once as the game starts, on
	// a thread of its own, and may take its time. Nil: no accounts.
	Device func() (string, error)
	// OnLeave is given what to call when the player leaves the app, on
	// the game's thread and between two frames. It is for a platform
	// where the game then stands still, and sees nothing of it before
	// the player is back. Nil: the game goes on, and sees it itself.
	OnLeave func(leaving func())

	// Build names the build where Version is not set (menupages.go). The
	// first time a build starts, what is saved is copied (saved.go).
	// Nil, and no Version: none is taken.
	Build func() string
	// RestoreWish is a developer's wish to have such a copy back
	// (drill.Copies.RestoreOnce), or "list", to have them told of in
	// the log. Nil is none.
	RestoreWish func() string

	// KeepResult keeps how a bar of Rytme was struck, for measuring the
	// output's delay. It must return at once. Nil: none is kept.
	KeepResult func(rhythm.Result)

	// TakeSaved is asked where the game rests, before each frame. It
	// puts progress that has come from the player's account in place of
	// what is saved, and tells whether it did: the game then reads all
	// of it anew. Nil: nothing comes from anywhere.
	TakeSaved func() bool

	// AfterDraw is called when the game has drawn its frame, before the
	// frame is shown (Draw, draw.go). It is for the tools: the layout
	// tool draws its panel over the window, and cmd/preview takes its
	// picture. Nil, as in every app: nothing more is drawn.
	AfterDraw func()
}

// platform is the Platform New was given.
var platform Platform

// applyPlatform puts p in place: here, and in the three packages under the
// game that ask it something of their own. It is the first thing New
// does, before anything is measured or dated.
//
// Everything else of p is read from platform where it is used. drill's
// clock is a variable there, because the server and the tests count days
// too, and have no Platform.
func applyPlatform(p Platform) {
	platform = p
	look.SetDisplay(p.Display)
	control.DownAt = p.DownAt
	drill.UTCOffset = p.UTCOffset
	FitScreen() // the canvas, shaped to the platform's window
}
