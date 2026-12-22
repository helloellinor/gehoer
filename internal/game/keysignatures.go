package game

import (
	"math/rand"
	"strconv"

	"gehoer/internal/commons"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Faste forteikn (Sak 183): the signature of every key, and the
// relative minor that shares it (Norwegian: «parallell»). By turns the
// question goes both ways: the signs are shown and the key is named on
// the circle, or the key is named and its place, the number of signs,
// is chosen. The answer lights the major key and its relative minor
// together, one place on the circle, and the scale sounds.

// keySigMax is the most signs the keys of lesson n have.
var keySigMax = [...]int{1, 3, 5, 6}

// keySigQuestion is the question on the screen.
type keySigQuestion struct {
	place      int  // the key's place on the circle: 0 is C
	minor      bool // the minor key of that place is asked
	toSign     bool // the name is shown, the signs are asked
	shown      bool // answered: the truth is shown
	chosen     int  // the place answered
	choseMinor bool // and its ring: the minor keys'
}

// startKeySig opens lesson n and asks the first question.
func (g *Game) startKeySig(p, n int) {
	g.program, g.lessonNo = p, n
	g.kind = drill.KindScale
	g.Screen = commons.ScreenKeySig
	g.keySig.toSign = rand.Intn(2) == 0 // the next turns the other way
	g.newKeySigQuestion()
}

// keySigIn reports whether place p is among the lesson's keys.
func (g *Game) keySigIn(p int) bool {
	n := gamut.Signs(p)
	return max(n, -n) <= keySigMax[g.lessonNo]
}

// newKeySigQuestion draws a key of the lesson, turning the question round.
func (g *Game) newKeySigQuestion() {
	q := &g.keySig
	var places []int
	for p := range 12 {
		if g.keySigIn(p) && p != q.place {
			places = append(places, p)
		}
	}
	q.place = places[rand.Intn(len(places))]
	q.minor = rand.Intn(2) == 0
	q.toSign = !q.toSign
	q.shown = false
	g.later = g.later[:0]
	g.Player.Stop()
}

// keySigName is the name of the key asked: «Ess-dur», «c-moll».
func (g *Game) keySigName() string {
	major, minor := g.Tongue.CircleNames()
	if g.keySig.minor {
		return minor[g.keySig.place] + "-moll"
	}
	return major[g.keySig.place] + "-dur"
}

// answerKeySig takes the place tapped and shows the truth.
func (g *Game) answerKeySig(place int, minor bool) {
	q := &g.keySig
	q.shown, q.chosen, q.choseMinor = true, place, minor
	// right is the place: the key and its relative share it (keySigMood)
	g.counted(place == q.place)
	g.playKeySigScale()
}

// playKeySigScale sounds the asked key's scale up, an eighth apart.
func (g *Game) playKeySigScale() {
	g.Player.Stop()
	g.later = g.later[:0]
	tonic := 60 + g.keySig.place*7%12 // seven half steps a place
	steps := []int{0, 2, 4, 5, 7, 9, 11, 12}
	if g.keySig.minor {
		tonic -= 3 // the relative minor: a minor third under
		steps = []int{0, 2, 3, 5, 7, 8, 10, 12}
	}
	if tonic > 66 {
		tonic -= 12 // round the middle of the keys
	}
	for i, s := range steps {
		g.playLater(tonic+s, 0.15+float64(i)*0.3)
	}
}

// timedTone is a tone waiting for its moment (playLater).
type timedTone struct {
	at   float64
	midi int
}

// playLater queues a tone delay seconds from now. The player's own
// PlayIn does not wait: it plays at once, in every build (sound.Ahead is
// 0). So the screens that use this pump the queue each frame (pumpLater).
func (g *Game) playLater(midi int, delay float64) {
	g.Player.Load(midi)
	g.later = append(g.later, timedTone{look.Seconds() + delay, midi})
}

// pumpLater plays the queued tones whose moment has come.
func (g *Game) pumpLater() {
	now, keep := look.Seconds(), g.later[:0]
	for _, t := range g.later {
		if now >= t.at {
			g.Player.Play(t.midi)
		} else {
			keep = append(keep, t)
		}
	}
	g.later = keep
}

// keySigLayout places the staff, the circle and the two controls.
type keySigLayout struct {
	staff, circle rl.Rectangle
	promptY       float32
	replay, next  control.Button
	dockH         float32
	panels        bool
}

func (g *Game) keySigLayout() keySigLayout {
	W, H := look.ScreenWidth, look.ScreenHeight
	var l keySigLayout
	if look.Touch {
		l.panels = true
		hd := layHeader(canvasNow(), menuPageHeader, false)
		top := hd.bottom() + look.Pad
		l.dockH = control.ControlH + 2*look.Pad
		ctl := control.Row(rl.NewRectangle(look.Pad, H-l.dockH+look.Pad,
			W-2*look.Pad, control.ControlH), 2)

		l.replay = control.Button{Rect: ctl[0], Label: "Spel om att"}
		l.next = control.Button{Rect: ctl[1], Label: "Neste"}
		l.staff = rl.NewRectangle(0, top, W, 0.18*H)
		ct := l.staff.Y + l.staff.Height + look.Pad
		l.circle = rl.NewRectangle(sideMargin, ct, W-2*sideMargin,
			H-l.dockH-look.Pad-ct)
		if !look.Portrait() {
			// lying down: the staff on the left, the circle on the
			// right, all the height between header and dock
			bottom := H - l.dockH - look.Pad
			// the staff is zoomed to its height (drawStaffBlock):
			// a height that keeps it inside the left half
			block := float32(staffBlockBottom - staffBlockTop)
			h := min(bottom-top,
				(W/2-2*sideMargin)*block/(g.staffWidth()+40))
			l.staff = rl.NewRectangle(0, top+(bottom-top-h)/2,
				W/2, h)
			l.circle = rl.NewRectangle(W/2, top, W/2-sideMargin,
				bottom-top)
		}
		l.promptY = l.circle.Y + l.circle.Height/2
		return l
	}
	col := (W - 3*look.Margin) / 2
	y := H - buttonH - 40
	l.replay = control.Button{Rect: rl.NewRectangle(look.Margin, y, col, buttonH),
		Label: "Spel om att", Key: "mellomrom"}
	l.next = control.Button{Rect: rl.NewRectangle(2*look.Margin+col, y, col, buttonH),
		Label: "Neste", Key: "return"}
	// under the staff's block where it stands now (macStaff), so the
	// two never meet, whatever the window's size
	// the staff on the left (macStaff), the circle all the height
	// beside it, from the staff's top to the controls
	st := g.macStaff()
	cx := st.X + st.Width + look.Margin
	l.circle = rl.NewRectangle(cx, st.Y, W-look.Margin-cx, y-look.Pad-st.Y)
	l.promptY = l.circle.Y + l.circle.Height/2
	return l
}

// keySigSpots are the answers: both rings when the key is asked, the
// outer ring alone, named by its signs, when the signs are.
func (g *Game) keySigSpots() []control.Button {
	major, minor := g.Tongue.CircleNames()
	var out []control.Button
	for ring := range 2 {
		if ring == 1 && g.keySig.toSign {
			break
		}
		for p := range 12 {
			r := g.circleSpot(p, ring == 1)
			name := major[p]
			switch {
			case g.keySig.toSign:
				name = signsLabel(gamut.Signs(p))
			case ring == 1:
				name = minor[p]
			}
			out = append(out, control.Button{Rect: r, Label: name,
				Corners: material.RoundCorners(r, 1)})
		}
	}
	return out
}

// signsLabel names n signs: «ingen», «3 kryss», «2 b».
func signsLabel(n int) string {
	switch {
	case n > 0:
		return strconv.Itoa(n) + " kryss"
	case n < 0:
		return strconv.Itoa(-n) + " b"
	}
	return "ingen"
}

// updateKeySig takes a tap: back, an answer, replay, or the next.
func (g *Game) updateKeySig() {
	g.pumpLater()
	if g.backPressed() {
		g.later = g.later[:0]
		g.Player.Stop()
		g.Screen = commons.ScreenProgram
		return
	}
	l := g.keySigLayout()
	q := &g.keySig
	if !q.shown {
		for i, b := range g.keySigSpots() {
			if g.keySigIn(i%12) && control.Pressed(b) {
				g.answerKeySig(i%12, i >= 12)
				return
			}
		}
		return
	}
	if keyHit(rl.KeySpace) || control.Pressed(l.replay) {
		g.playKeySigScale()
	}
	if enter() || control.Pressed(l.next) {
		g.newKeySigQuestion()
	}
}

// keySigMood is a spot's look: its key right, chosen wrong, or out.
func (g *Game) keySigMood(i int) control.Mood {
	q := g.keySig
	p := i % 12
	switch {
	case !g.keySigIn(p):
		return control.Disabled
	case !q.shown:
		return control.Neutral
	case p == q.place: // the key and its relative, lit together
		return control.Right
	case p == q.chosen && (i >= 12) == q.choseMinor:
		return control.Wrong
	}
	return control.Neutral
}

// drawKeySig draws the staff, the prompt and the circle.
func (g *Game) drawKeySig() {
	title := "Faste forteikn"
	if look.Touch {
		g.drawMenuHeader(title)
	} else {
		ty := macTitleY(g.TitleFont, macMenuTitle)
		g.Title(title, look.Margin, ty, macMenuTitle, look.Ink)
		g.drawEscUnder(look.Margin, macMenuEscY(g.TitleFont))
	}
	l := g.keySigLayout()
	if l.panels {
		control.Dock(l.dockH)
	}
	q := g.keySig
	// the staff: the signs, unless they are what is asked
	sb := g.drawStaffBlock(g.staffWidth(), "gClef", l.staff, nil)
	if !q.toSign || q.shown {
		after := units.StaffSpacesToPixels(0.6) +
			g.Engraver.GlyphWidth("gClef")
		g.drawSigns(g.Buffer, sb.clefX+after, sb.y,
			gamut.Signs(q.place), false, look.StaffInk)
	}
	g.Buffer.Execute(g.Renderer)
	sb.done()
	// the prompt: the key's name, or only dur or moll
	prompt := "dur"
	if q.minor {
		prompt = "moll"
	}
	if q.toSign || q.shown {
		prompt = g.keySigName()
	}
	// in the ring's middle, never wider than the room inside it
	c := l.circle
	d := min(c.Width, c.Height)
	room := d - 2*outerSpot*d - 2*innerSpot*d - 0.04*d
	f, size := g.ButtonFont, float32(44)
	for size > 14 && g.WidthIn(f, prompt, size) > room {
		size--
	}
	g.CentredIn(f, prompt, c.X+c.Width/2,
		l.promptY-size*look.TextScale()/2, size, look.Ink)
	for i, b := range g.keySigSpots() {
		control.Pressable(g, b, g.keySigMood(i))
	}
	if q.shown {
		control.Pressable(g, l.next, control.Primary)
		control.Pressable(g, l.replay, control.Neutral)
	} else {
		control.Pressable(g, l.next, control.Disabled)
		control.Pressable(g, l.replay, control.Disabled)
	}
}

// PreviewKeySig opens lesson n, a question that way, answered or not.
func (g *Game) PreviewKeySig(n int, toSign, answered bool) {
	for p, pr := range g.Programs {
		if pr.KeySigs {
			g.startKeySig(p, n)
			g.keySig.toSign = toSign
			if answered {
				g.answerKeySig(g.keySig.place, g.keySig.minor)
			}
			return
		}
	}
}
