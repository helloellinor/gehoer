// preview draws Gehør as a phone shows it, in a hidden window, and saves the
// home screen and the bonus question as PNG files. Build with -tags touch.
// Run from the project folder: go run -tags touch ./cmd/preview <out-folder> [upright]
// The Mac app: go run ./cmd/preview <out-folder> mac
//
// Two runs of the same code on the same machine give the same pictures,
// byte for byte; cmd/previewcompare compares two folders of them. What
// would differ is held still here: the clock, the date, the draw of the
// questions, and the pictures worked out on threads.
//
// The go:debug line under this comment is a directive to the go command,
// for this program only: math/rand starts from the same seed on every
// run, so the same questions are drawn. The game does not have it.
//
//go:debug randautoseed=0
package main

import (
	"os"
	"path/filepath"
	"time"

	"gehoer/internal/drill"
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/piano"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	out := os.Args[1]
	// progress and cards go to a folder of their own, never the player's
	home, _ := os.MkdirTemp("", "forsyn")
	defer os.RemoveAll(home)
	os.Setenv("HOME", home)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	w, h := int32(2392/2), int32(1080/2)
	upright := len(os.Args) > 2 && os.Args[2] == "upright"
	// mac: the Mac app's window (build without -tags touch), as it opens
	mac := len(os.Args) > 2 && os.Args[2] == "mac"
	if upright {
		w, h = h, w
	}
	if mac {
		w, h = 1200, 800
	}
	rl.InitWindow(w, h, "forsyn")
	defer rl.CloseWindow()
	prefix := "liggjande-"
	var p game.Platform
	if !mac {
		// the window is drawn at twice its size on a Retina screen
		p.WindowSize = func() (float32, float32) {
			return float32(rl.GetRenderWidth()),
				float32(rl.GetRenderHeight())
		}
		// the window is measured in pixels here
		p.DrawScale = func() float32 { return 1 }
		// the phone's screen corners: a radius of 100 pixels
		p.ScreenCorner = func() float32 { return 100 }
		// the camera hole of the phone, upright: at the top, left of
		// the middle
		p.Cutout = func() [4]float32 {
			if upright {
				return [4]float32{519, 47, 562, 90}
			}
			return [4]float32{47, 519, 90, 562} // lying with the top to the left
		}
	} else {
		prefix = "mac-"
	}
	if os.Getenv("PREVIEW_PIANO") != "" {
		piano.Look = 1 // the proposal: plastic keys, grained wood
	}
	if os.Getenv("PREVIEW_DARK") != "" {
		p.DarkMode = func() bool { return true } // the dark theme
	}
	// a clock of its own that moves one frame per frame drawn, so the
	// same screen gives the same picture on every run
	clock := 10.0
	look.Seconds = func() float64 { return clock }
	look.FrameSeconds = func() float32 { return 1.0 / 60 }
	// and a date of its own, for the days of the statistics
	day := time.Date(2026, 12, 17, 12, 0, 0, 0, time.Local)
	drill.Now = func() time.Time { return day }
	// a picture not baked is worked out before it is drawn, so no
	// screen is taken with a button's shade still missing
	look.WaitForPictures = true
	g := game.New(p)
	rl.SetMasterVolume(0) // pictures only: no sound out of the speakers
	if upright {
		prefix = "ståande-"
	}
	shoot := func(name string) {
		var img *rl.Image
		for i := range 3 {
			if i == 2 {
				// taken when the last frame is drawn, before
				// it is shown: showing it swaps the window's
				// buffers, and what is read after that is an
				// older frame, whichever the system hands back
				game.AfterDraw = func() {
					img = rl.LoadImageFromScreen()
				}
			}
			game.FitScreen()
			g.RenderPiano()
			g.Draw()
			clock += 1.0 / 60
		}
		game.AfterDraw = nil
		rl.ExportImage(*img, filepath.Join(out, prefix+name))
		rl.UnloadImage(img)
	}
	g.PreviewRecord()
	shoot("heim.png")
	g.PreviewSettings()
	shoot("innstillingar.png")
	g.PreviewStats()
	shoot("statistikk.png")
	g.PreviewCollection()
	shoot("samling.png")
	g.PreviewHome()
	shoot("heim-samling.png")
	g.PreviewProgram()
	shoot("leksjonar.png")
	g.PreviewLesson()
	shoot("leksjon.png")
	g.PreviewReview()
	shoot("gjentaking.png")
	g.PreviewReviewDone()
	shoot("gjentaking-slutt.png")
	g.PreviewWeeklyTestBoard()
	shoot("vekeprove-slutt.png")
	g.PreviewWeeklyTestAnswers()
	shoot("vekeprove-svar.png")
	g.PreviewBonus()
	shoot("bonus.png")
	g.PreviewWrongKey()
	shoot("feil.png")
	g.PreviewGame()
	shoot("spel.png")
	g.PreviewGameWrong()
	shoot("spel-feil.png")
	g.PreviewGameLastWrong()
	shoot("spel-siste-feil.png")
	g.PreviewFallingWrong()
	shoot("fallande-feil.png")
	g.PreviewGame()
	g.PreviewGameRight()
	shoot("spel-rett.png")
	g.PreviewGameOver()
	shoot("spel-slutt.png")
	g.PreviewGameOverShort()
	shoot("spel-slutt-nær.png")
	g.PreviewResult()
	shoot("resultat.png")
	g.PreviewFreeEdit()
	shoot("fri-vel.png")
	g.PreviewInversion()
	shoot("omvending.png")
	g.PreviewListen()
	shoot("lytt.png")
	g.PreviewDegree(false)
	shoot("tonetrinn.png")
	g.PreviewDegree(true)
	shoot("tonetrinn-feil.png")
	g.PreviewDegreeWay()
	shoot("tonetrinn-veg.png")
	g.PreviewStep(0)
	shoot("tonestige.png")
	g.PreviewStep(1)
	shoot("tonestige-f.png")
	g.PreviewKeySig(3, false, false)
	shoot("forteikn-namn.png")
	g.PreviewKeySig(3, true, false)
	shoot("forteikn-teikn.png")
	g.PreviewKeySig(3, false, true)
	shoot("forteikn-svar.png")
	g.PreviewGroup(0)
	shoot("side-intervall.png")
	g.PreviewGroup(3)
	shoot("side-toneartar.png")
	g.PreviewGroup(1)
	shoot("side-akkordar.png")
	g.PreviewCircle(false)
	shoot("kvintsirkel.png")
	g.PreviewCircle(true)
	shoot("kvintsirkel-feil.png")
	for c, name := range []string{"bronze", "silver", "gold"} {
		g.PreviewCombo(c + 2)
		shoot("kombo-" + name + ".png")
	}
	g.PreviewCircleCompare(0)
	shoot("kvintsirkel-skilnad-ditt.png")
	g.PreviewCircleCompare(1)
	shoot("kvintsirkel-skilnad-rett.png")
	g.PreviewCircleSigns()
	shoot("kvintsirkel-les.png")
	g.PreviewCircleList()
	shoot("kvintsirkel-leksjonar.png")
	g.PreviewGroup(5)
	shoot("side-rytme.png")
	g.PreviewGroup(6)
	shoot("side-rytme-ei-hand.png")
	g.PreviewGroup(7)
	shoot("side-rytme-to-hender.png")
	// each stage's notes, answered; and the four steps of the first
	for st, name := range []string{"ta", "tredelt", "sekstendelar",
		"lange", "pausar", "bogar"} {
		g.PreviewRhythm(st, 2, true)
		shoot("rytme-notar-" + name + ".png")
	}
	for step, name := range []string{"hoyr", "stavingar",
		"les-stavingar", "les"} {
		g.PreviewRhythm(0, step, false)
		shoot("rytme-steg-" + name + ".png")
	}
	// two hands: each stage with who strikes, answered
	for i, name := range []string{"saman", "annankvar", "puls",
		"to-rytmar", "to-mot-tre"} {
		g.PreviewRhythm(6+i, 1, true)
		shoot("rytme-hender-" + name + ".png")
	}
	g.PreviewRhythm(0, 0, true)
	shoot("rytme-steg-hoyr-svara.png")
	// PREVIEW_WAITS=1: the pictures worked out on the way, which the
	// build did not bake: each is a wait the first time it is shown
	if os.Getenv("PREVIEW_WAITS") != "" {
		for _, l := range look.WorkedOut() {
			println("computed:", l)
		}
	}
}
