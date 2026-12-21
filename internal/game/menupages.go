package game

import (
	"gehoer/internal/commons"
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
		f.drawMenuHeader(title, "", true)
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
