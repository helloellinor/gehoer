package game

import (
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A newer version of the app: the Android app given out from the site asks
// the site for it each start (GehoerActivity.askForNewer). When there is
// one, a button stands on the home screen, left of the gear (on the Mac,
// left of the status row), that fetches it. The Mac app asks too
// (cmd/gehoer/newversion_mac.go).

// NewerVersion tells whether a newer version is to be had; FetchNewer gets
// it; NewerBusy tells whether it is being fetched. The Android and Mac
// builds set them.
var (
	NewerVersion = func() bool { return false }
	FetchNewer   = func() {}
	NewerBusy    = func() bool { return false }
)

var (
	newerAskedAt float64 // asked once a second, not every frame
	newerKnown   bool
)

// newerAvailable is NewerVersion, asked at most once a second.
func newerAvailable() bool {
	if now := look.Seconds(); now-newerAskedAt >= 1 || newerAskedAt == 0 {
		newerAskedAt = now
		newerKnown = NewerVersion()
	}
	return newerKnown
}

// newerButton is the button for the newer version: on the phone as tall as
// the gear, left of it, the common gap between; on the Mac left of the
// status row, on its middle.
func (g *core) newerButton() control.Button {
	label := "Ny versjon"
	if NewerBusy() {
		label = "Hentar …"
	}
	w := g.TextWidth("Ny versjon", 22) + 2*look.Pad
	if !look.Touch {
		h := float32(44)
		right := g.macStatusRowLeft() - macGap
		return control.Button{Rect: rl.NewRectangle(right-w, g.macHomeMid()-h/2, w, h), Label: label, Size: 22,
			Corners: look.Corners{h / 2, h / 2, h / 2, h / 2}}
	}
	gear := g.gearButton().Rect
	h := min(gear.Height, 56*look.TextScale())
	r := rl.NewRectangle(gear.X-look.Pad-w, gear.Y+(gear.Height-h)/2, w, h)
	return control.Button{Rect: r, Label: label, Size: 22, Corners: look.Corners{h / 2, h / 2, h / 2, h / 2}, OnPanel: true}
}

// drawNewer draws the button when there is a newer version.
func (g *core) drawNewer() {
	if !newerAvailable() {
		return
	}
	if NewerBusy() {
		control.Draw(g, g.newerButton(), look.OffFill, look.Muted, false)
		return
	}
	control.Draw(g, g.newerButton(), look.Blue, rl.White, true)
}

// updateNewer fetches the newer version when its button is pressed, and
// tells whether it was.
func (g *Game) updateNewer() bool {
	if !newerAvailable() || NewerBusy() || !control.Pressed(g.newerButton()) {
		return false
	}
	FetchNewer()
	return true
}
