package menus

import (
	"gehoer/internal/control"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A newer version of the app: the Android app given out from the site asks
// the site for it each start (GehoerActivity.askForNewer). When there is
// one, a button stands on the home screen, left of the gear (on the Mac,
// left of the status row), that fetches it. The Mac app asks too
// (cmd/gehoer/newversion_mac.go). Both give Platform.NewerVersion,
// FetchNewer and NewerBusy; the game asks them for the home screen
// (HomeFrame) and fetches.

// newerAvailable is NewerVersion, asked at most once a second.
func (p *Home) newerAvailable() bool {
	now := look.Seconds()
	if now-p.newerAskedAt >= 1 || p.newerAskedAt == 0 {
		p.newerAskedAt = now
		p.newerKnown = p.Frame.NewerVersion()
	}
	return p.newerKnown
}

// newerButton is the button for the newer version: on the phone as tall as
// the gear, left of it, the common gap between; on the Mac left of the
// status row, on its middle.
func (p *Home) newerButton() control.Button {
	label := "Ny versjon"
	if p.Frame.NewerBusy() {
		label = "Hentar …"
	}
	w := p.TextWidth("Ny versjon", 22) + 2*look.Pad
	if !look.Touch {
		h := float32(44)
		right := p.macStatusRowLeft() - MacGap
		r := rl.NewRectangle(right-w, p.macHomeMid()-h/2, w, h)
		return control.Button{Rect: r, Label: label, Size: 22,
			Corners: look.Corners{h / 2, h / 2, h / 2, h / 2}}
	}
	gear := p.GearButton().Rect
	h := min(gear.Height, 56*look.TextScale())
	r := rl.NewRectangle(gear.X-look.Pad-w, gear.Y+(gear.Height-h)/2, w, h)
	return control.Button{Rect: r, Label: label, Size: 22,
		Corners: look.Corners{h / 2, h / 2, h / 2, h / 2},
		OnPanel: true}
}

// drawNewer draws the button when there is a newer version.
func (p *Home) drawNewer() {
	if !p.newerAvailable() {
		return
	}
	if p.Frame.NewerBusy() {
		control.Draw(p, p.newerButton(), look.OffFill, look.Muted,
			false)
		return
	}
	control.Draw(p, p.newerButton(), look.BlueFill, look.White, true)
}

// NewerPressed reports whether the button for the newer version was
// pressed, while there is one and it is not being fetched already.
func (p *Home) NewerPressed() bool {
	return p.newerAvailable() && !p.Frame.NewerBusy() &&
		control.Pressed(p.newerButton())
}
