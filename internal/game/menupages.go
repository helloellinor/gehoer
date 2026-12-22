package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the pages behind home, which are a package of
// their own (internal/menus): the frame they are drawn in, and thin
// bridges from the table of screens (screens.go) to each page. Where a
// page leads when pressed stays here in game.

// macRowTop is where a menu page's content begins on the Mac: under
// the title, its line and the back button. The lists scroll from
// there.
const macRowTop = 202

// menuFrame is the frame of a menu page, as the menu pages
// (menus.Frame) and the rhythm page (rhythm.Frame) ask for it: the
// room under the title, the title and the way back, and the keys.
type menuFrame struct{ *core }

// Area is the room under the title: on a phone the menu's, on the Mac
// from the first row's top to the margin.
func (f menuFrame) Area() rl.Rectangle {
	if look.Touch {
		return menuArea()
	}
	return rl.NewRectangle(look.Margin, macRowTop,
		look.ScreenWidth-2*look.Margin,
		look.ScreenHeight-macRowTop-look.Margin)
}

// DrawHeader draws the title: on a phone in the menu's header, with
// its back button; on the Mac in the top left, the esc button under.
func (f menuFrame) DrawHeader(title string) {
	if look.Touch {
		f.drawMenuHeader(title)
		return
	}
	ty := macTitleY(f.TitleFont, macMenuTitle)
	f.Title(title, look.Margin, ty, macMenuTitle, look.Ink)
	f.drawEscUnder(look.Margin, macMenuEscY(f.TitleFont))
}

// BackPressed reports whether the way back is asked.
func (f menuFrame) BackPressed() bool { return f.backPressed() }

// KeyHit reports whether key k went down this frame (keyHit).
func (f menuFrame) KeyHit(k int32) bool { return keyHit(k) }

// The rest of menuFrame is what the home screen asks for
// (menus.HomeFrame).

// AreaFrom is a menu's room from top down (menuRoom).
func (f menuFrame) AreaFrom(top float32) rl.Rectangle {
	return canvasNow().menuRoom(top)
}

// TopBar is the header panel with no direction button (header).
func (f menuFrame) TopBar() menus.Bar {
	h := layHeader(canvasNow(), homeHeader, false)
	return menus.Bar{Panel: h.panel, Corners: h.corners,
		Back: h.back.Rect, Stars: h.stars.Rect}
}

// Arranging reports whether the layout tool is open.
func (f menuFrame) Arranging() bool { return Arranging }

// Nudged moves a part by what was dragged in the layout tool (nudged).
func (f menuFrame) Nudged(name string, r rl.Rectangle) rl.Rectangle {
	return nudged(name, r)
}

// NudgedLogo moves the name by what was dragged in the layout tool,
// and makes its ink known to the tool.
func (f menuFrame) NudgedLogo(x, base float32) (float32, float32) {
	if Arranging {
		d := nudges[orientation()+"/logo"]
		x, base = x+d.X, base+d.Y
		seen["logo"] = f.GehorParts(
			x, base, kit.GehorSize(), f.LogoFont, f.ClefFont).Ink
	}
	return x, base
}

// DrawRankLine draws the rank's name and the points to the next
// (drawRankLine).
func (f menuFrame) DrawRankLine(xp int, x, y, width, size float32,
	ink rl.Color) {
	f.drawRankLine(xp, x, y, width, size, ink)
}

// WeeklyTestDue reports whether this week's test is due.
func (f menuFrame) WeeklyTestDue() bool { return f.weeklyTestDue() }

// NewerVersion reports whether the platform knows of a newer version.
func (f menuFrame) NewerVersion() bool {
	return platform.NewerVersion != nil && platform.NewerVersion()
}

// NewerBusy reports whether the newer version is being fetched.
func (f menuFrame) NewerBusy() bool {
	return platform.NewerBusy != nil && platform.NewerBusy()
}

// drawHome draws the home screen.
func (g *Game) drawHome() { g.homePage.Draw() }

// PreviewHome goes back to the home screen.
func (g *Game) PreviewHome() {
	g.Screen, g.HomeGroup, g.AtPerformance = commons.ScreenHome, -1, false
}

// updateNewer fetches the newer version when its button is pressed, and
// tells whether it was.
func (g *Game) updateNewer() bool {
	if !g.homePage.NewerPressed() {
		return false
	}
	if platform.FetchNewer != nil {
		platform.FetchNewer()
	}
	return true
}

// openStats reads the numbers from the answer log and opens the
// statistics.
func (g *Game) openStats() {
	g.statsPage.Load()
	g.Screen = commons.ScreenStats
}

// drawStats draws the statistics.
func (g *Game) drawStats() { g.statsPage.Draw() }

// PreviewStats fills the log with made-up answers and opens the page.
func (g *Game) PreviewStats() {
	g.statsPage.Preview()
	g.Screen = commons.ScreenStats
}

// drawCollectionPage draws the collection of medals.
func (g *Game) drawCollectionPage() { g.collectionPage.Draw() }

// drawSettings draws the settings.
func (g *Game) drawSettings() { g.settingsPage.Draw() }

// updateSettings goes home on the way back, and otherwise lets the
// page turn the setting chosen; then does the game's part of it: the
// buzz felt as it comes back, the reminder set anew.
func (g *Game) updateSettings() {
	if g.backPressed() {
		g.Screen = commons.ScreenHome
		return
	}
	switch g.settingsPage.Update() {
	case menus.SettingBuzz:
		buzzOff = g.Progress.BuzzOff
		buzz(hapticTick) // so you feel it come back
	case menus.SettingReminder:
		g.scheduleReminder()
	}
}

// Version is the app's version, set when it is built (package-android.sh,
// package-mac.sh); "" where it is not, and then not shown. The settings
// page shows it (wire hands it over).
var Version string

// PreviewSettings opens the settings page.
func (g *Game) PreviewSettings() { g.Screen = commons.ScreenSettings }

// updateScroll keeps the list of the open menu page where it was
// scrolled to: a program's lessons, or the settings.
func (g *Game) updateScroll() {
	switch g.Screen {
	case commons.ScreenProgram:
		g.lessonListPage.Scroll(g.program)
	case commons.ScreenSettings:
		g.settingsPage.Scroll()
	default:
		g.List.Reset() // back on the page, the list starts at the top
	}
}

// drawProgram draws the list of the open program's lessons.
func (g *Game) drawProgram() { g.lessonListPage.Draw(g.program) }
