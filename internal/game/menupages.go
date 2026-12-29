package game

import (
	"strings"

	"gehoer/internal/commons"
	"gehoer/internal/kit"
	"gehoer/internal/menus"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The game's side of the pages behind home, which are a package of
// their own (internal/menus): the frame they are drawn in, and thin
// bridges from the table of screens (screens.go) to each page. Where a
// page leads when pressed stays here in game.

// menuFrame is what the score board (scoreboard.Frame) and the home screen
// (menus.HomeFrame) ask of the game round them. pageFrame has it too
// (ownpages.go).
type menuFrame struct{ *core }

// BackPressed reports whether the way back is asked.
func (f menuFrame) BackPressed() bool { return f.backPressed() }

// KeyHit reports whether key k went down this frame (keyHit).
func (f menuFrame) KeyHit(k int32) bool { return keyHit(k) }

// Enter reports whether return went down this frame (enter).
func (f menuFrame) Enter() bool { return enter() }

// Escape reports whether esc or the phone's back came (escape).
func (f menuFrame) Escape() bool { return escape() }

// The rest of menuFrame is what the home screen asks for
// (menus.HomeFrame).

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
	case menus.SettingAccount:
		g.accountPressed()
	}
}

// Version is the app's version, set when it is built (package-android.sh,
// package-mac.sh); "" where it is not, and then not shown. The settings
// page shows it (wire hands it over).
var Version string

// Commit and Branch are the commit the app was built from and the branch it
// was on, set as Version is (scripts/stamp.sh). They are apart from it, for
// the Mac app reads Version as a number. A commit that ends in + had changes
// never committed; no branch is main.
var Commit, Branch string

// builtFrom is the commit and the branch, short, as the settings show them.
func builtFrom() string {
	commit, changed := strings.CutSuffix(Commit, "+")
	commit = commit[:min(len(commit), 7)]
	if changed {
		commit += "+"
	}
	if Branch == "" {
		return commit
	}
	// without whose it is: the last part is the one that tells
	return commit + " " + Branch[strings.LastIndexByte(Branch, '/')+1:]
}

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
