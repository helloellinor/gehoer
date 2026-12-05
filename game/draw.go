package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"gehoer/renderer"
	"gehoer/units"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	colBackground = rl.NewColor(250, 248, 243, 255)
	colInk        = rl.NewColor(30, 30, 30, 255)
	colMuted      = rl.NewColor(120, 118, 112, 255)
	colFaint      = rl.NewColor(190, 187, 180, 255)
	colButton     = rl.NewColor(235, 231, 222, 255)
	colHover      = rl.NewColor(222, 216, 203, 255)
	colOff        = rl.NewColor(243, 241, 236, 255)
	colKey        = rl.NewColor(253, 252, 249, 255) // a button on a panel
	colRight      = rl.NewColor(46, 139, 87, 255)
	colWrong      = rl.NewColor(196, 62, 54, 255)
	colStar       = rl.NewColor(214, 158, 46, 255)
	colUnknown    = rl.NewColor(120, 118, 112, 38) // band where the unknown tones will appear

	inkRight = renderer.Color{R: 46, G: 139, B: 87, A: 255}
	inkWrong = renderer.Color{R: 196, G: 62, B: 54, A: 255}
)

const margin = 55

type button struct {
	rect    rl.Rectangle
	label   string
	key     string
	corners corners // own radius per corner, for shapes that follow the screen
	onPanel bool    // lies on a dock or panel: drawn light on the darker panel
	size    float32 // text size, when a group of buttons shares one; 0 fits the button alone
}

var backButton = button{rect: rl.NewRectangle(margin, 28, 130, 36), label: "Attende", key: ""}

// ---- layout ----

// homeCards are the programs followed by free practice, repetition and statistics.
func (g *Game) homeCards() []button {
	h, gap := float32(176), float32(22)
	cols := 2
	if touch && portrait() {
		cols = 1
	}
	w := (ScreenWidth - 2*margin - 30*float32(cols-1)) / float32(cols)
	top, left, colGap := float32(160), float32(margin), float32(30)
	labels := []string{}
	for _, p := range g.programs {
		labels = append(labels, p.Title)
	}
	labels = append(labels, "Fri øving", "Repetisjon", "Statistikk")
	var cards []button
	if touch {
		// all on one screen under the header, out to the edges
		rows := float32((len(labels) + cols - 1) / cols)
		top, left, colGap, gap = menuTop(), margin2, pad, pad
		area := menuArea()
		left = area.X
		w = (area.Width - colGap*float32(cols-1)) / float32(cols)
		h = min(260, (ScreenHeight-top-margin2-(rows-1)*gap)/rows)
	}
	for i, label := range labels {
		cards = append(cards, button{
			rect:  rl.NewRectangle(left+float32(i%cols)*(w+colGap), top+float32(i/cols)*(h+gap), w, h),
			label: label,
		})
	}
	return cards
}

// listenButton is the small button at the right end of a lesson row.
func listenButton(row button) button {
	if touch {
		r := rl.NewRectangle(row.rect.X+row.rect.Width-130, row.rect.Y+12, 118, row.rect.Height-24)
		return button{rect: r, label: "Lytt", corners: screenCorners(r)}
	}
	return button{rect: rl.NewRectangle(row.rect.X+row.rect.Width-92, row.rect.Y+4, 84, 28), label: "Lytt"}
}

func (g *Game) lessonRows() []button {
	if touch {
		// big tiles, five to a column, all on one screen: no scrolling
		top, gap := menuTop(), float32(pad)
		n := len(g.programs[g.program].Lessons)
		perCol := 5
		if portrait() {
			perCol = n
		}
		cols := (n + perCol - 1) / perCol
		area := menuArea()
		w := (area.Width - float32(cols-1)*gap) / float32(cols)
		h := (area.Height - float32(perCol-1)*gap) / float32(perCol)
		var tiles []button
		for i, l := range g.programs[g.program].Lessons {
			c, r := i/perCol, i%perCol
			tiles = append(tiles, button{rect: rl.NewRectangle(area.X+float32(c)*(w+gap), top+float32(r)*(h+gap), w, h), label: l.Title})
		}
		return tiles
	}
	var rows []button
	for i, l := range g.programs[g.program].Lessons {
		rows = append(rows, button{
			rect:  rl.NewRectangle(margin, 150+float32(i)*42, ScreenWidth-2*margin, 36),
			label: l.Title,
		})
	}
	return rows
}

// The answer buttons start at choicesY, under the staff and its text.
const (
	choicesY           = 496
	buttonH, buttonGap = 52, 12
)

// choiceButtons lays out one button per choice of the lesson, four to a row.
func (g *Game) choiceButtons() []button {
	h, gap := float32(buttonH), float32(buttonGap)
	w := (ScreenWidth - 2*margin - 3*gap) / 4
	n := len(g.lesson.Choices)
	var out []button
	var phone []rl.Rectangle
	if touch {
		phone = g.phoneChoices(n)
	}
	for i := 0; i < n; i++ {
		row := i / 4
		inRow := 4
		if row == (n-1)/4 {
			inRow = n - row*4
		}
		left := (ScreenWidth - (float32(inRow)*w + float32(inRow-1)*gap)) / 2
		b := button{
			rect:  rl.NewRectangle(left+float32(i%4)*(w+gap), choicesY+float32(row)*(h+gap), w, h),
			label: g.shapeOf(i).name,
			key:   g.shapeOf(i).key,
		}
		if touch {
			b.rect, b.onPanel, b.corners = phone[i], true, corners{small, small, small, small}
		}
		if g.kind != kindInterval && i < 10 {
			b.key = fmt.Sprint((i + 1) % 10)
		}
		out = append(out, b)
	}
	// all the answers have the text size of the one that needs the smallest
	common := float32(24)
	for _, b := range out {
		if b.rect.Height < 40 {
			common = min(common, 18)
		}
		for common > 12 && g.textWidth(b.label, common) > b.rect.Width-20 {
			common--
		}
	}
	for i := range out {
		out[i].size = common
	}
	return out
}

func (g *Game) controlButtons() (replay, next, mode button) {
	if touch {
		l := g.phone()
		return l.replay, l.next, l.mode
	}
	const h, gap = buttonH, 14
	w := (ScreenWidth - 2*margin - 2*gap) / 3
	y := float32(choicesY + 3*(buttonH+buttonGap) + 4)
	replay = button{rect: rl.NewRectangle(margin, y, w, h), label: "Spel om att", key: "mellomrom"}
	next = button{rect: rl.NewRectangle(margin+w+gap, y, w, h), label: "Neste", key: "return"}
	mode = button{rect: rl.NewRectangle(margin+2*(w+gap), y, w, h), key: "M"}
	return
}

func resultButtons() (again, next, back button) {
	const w, h, gap = 300, 58, 14
	if touch && portrait() {
		// one above the other
		x, y := (ScreenWidth-w-100)/2, float32(520)
		again = button{rect: rl.NewRectangle(x, y, w+100, h+20), label: "Ein gong til"}
		next = button{rect: rl.NewRectangle(x, y+h+20+gap, w+100, h+20), label: "Neste leksjon"}
		back = button{rect: rl.NewRectangle(x, y+2*(h+20+gap), w+100, h+20), label: "Heim"}
		return
	}
	left := float32(ScreenWidth-(3*w+2*gap)) / 2
	y := float32(520)
	again = button{rect: rl.NewRectangle(left, y, w, h), label: "Ein gong til", key: "mellomrom"}
	next = button{rect: rl.NewRectangle(left+w+gap, y, w, h), label: "Neste leksjon", key: "return"}
	back = button{rect: rl.NewRectangle(left+2*(w+gap), y, w, h), label: "Heim", key: "esc"}
	return
}

// ---- text and buttons ----

func (g *Game) text(s string, x, y, size float32, color rl.Color) {
	s = tr(s)
	size *= textScale()
	rl.DrawTextEx(g.textFont, s, rl.NewVector2(x, y), size, 0, color)
}

func (g *Game) textWidth(s string, size float32) float32 {
	return rl.MeasureTextEx(g.textFont, tr(s), size*textScale(), 0).X
}

func (g *Game) textCentered(s string, cx, y, size float32, color rl.Color) {
	g.text(s, cx-g.textWidth(s, size)/2, y, size, color)
}

func (g *Game) textRight(s string, right, y, size float32, color rl.Color) {
	g.text(s, right-g.textWidth(s, size), y, size, color)
}

func hovered(b button) bool {
	return rl.CheckCollisionPointRec(mousePos(), b.rect)
}

func (g *Game) drawButton(b button, fill, ink rl.Color, active bool) {
	if b.onPanel && fill == colButton {
		fill = colKey
	}
	if active && hovered(b) && (fill == colButton || fill == colKey) {
		fill = colHover
	}
	if b.corners != (corners{}) {
		drawShape(b.rect, b.corners, fill)
	} else {
		rl.DrawRectangleRounded(b.rect, 0.25, 8, fill)
	}
	if b.label == "‹" {
		// back: a chevron, drawn, as the text font has none
		cx, cy := b.rect.X+b.rect.Width/2, b.rect.Y+b.rect.Height/2
		rl.DrawLineEx(rl.NewVector2(cx+6, cy-14), rl.NewVector2(cx-8, cy), 5, ink)
		rl.DrawLineEx(rl.NewVector2(cx-8, cy), rl.NewVector2(cx+6, cy+14), 5, ink)
		rl.DrawCircleV(rl.NewVector2(cx-8, cy), 2.5, ink)
		return
	}
	size := float32(24)
	if b.rect.Height < 40 {
		size = 18
	}
	if b.size > 0 {
		size = b.size
	}
	// smaller until it fits the button
	for size > 12 && g.textWidth(b.label, size) > b.rect.Width-20 {
		size--
	}
	g.textCentered(b.label, b.rect.X+b.rect.Width/2, b.rect.Y+(b.rect.Height-size*textScale())/2, size, ink)
	if b.key != "" && !touch {
		keyInk := colMuted
		if ink == rl.White {
			keyInk = rl.NewColor(255, 255, 255, 190)
		}
		if b.key == "return" {
			drawReturnKey(b.rect.X+11, b.rect.Y+8, 13, keyInk)
		} else {
			g.text(b.key, b.rect.X+10, b.rect.Y+7, 14, keyInk)
		}
	}
}

// ---- screens ----

func (g *Game) Draw() {
	rl.BeginDrawing()
	rl.ClearBackground(colBackground)
	beginView()
	switch g.screen {
	case screenHome:
		g.drawHome()
	case screenProgram:
		g.drawProgram()
	case screenExercise:
		g.drawExercise()
	case screenResult:
		g.drawResult()
	case screenReviewDone:
		g.drawReviewDone()
	case screenStats:
		g.drawStats()
	}
	rl.EndMode2D()
	rl.EndDrawing()
}

// drawMenuHeader draws the top panel of a menu on a phone: the back button
// (when there is somewhere to go back to), the title with a line under it,
// and the stars in the top right corner.
func (g *Game) drawMenuHeader(title, sub string, back bool) {
	h := header(false)
	drawShape(h.panel, h.corners, colButton)
	x := menuArea().X + float32(28)
	if back {
		b := backButton
		b.onPanel = true
		g.drawButton(b, colButton, colInk, true)
		x = h.titleX
	}
	if portrait() {
		x = h.titleX
	}
	right := h.stars.rect.X - 16
	if portrait() {
		right = ScreenWidth - pad
	}
	g.text(title, x, h.titleY, titleSize, colInk)
	g.wrapped(sub, x, h.titleY+titleSize*textScale()+titleGap, subSize, right-x, colMuted)
	headerSub = sub
	g.drawStarChip(h.stars)
}

// menuArea is the space for the menu tiles under the header. It keeps out of
// the camera hole, and leaves the same margin on the other side, so the grid
// stays centred on the screen.
func menuArea() rl.Rectangle {
	top := menuTop()
	full := rl.NewRectangle(margin2, top, ScreenWidth-2*margin2, ScreenHeight-top-margin2)
	a := clear(full)
	in := max(a.X-full.X, (full.X+full.Width)-(a.X+a.Width))
	return rl.NewRectangle(full.X+in, top, full.Width-2*in, full.Height)
}

// menuTop is where a menu's content begins, under the header panel.
func menuTop() float32 {
	h := header(false)
	return h.panel.Y + h.panel.Height + pad
}

func (g *Game) drawHome() {
	if touch {
		g.drawMenuHeader("Gehør", "Vel eit program. Kvart program går steg for steg frå det lette til det vanskelege.", false)
	} else {
		g.text("Gehør", margin, 44, 44, colInk)
		g.text("Vel eit program. Kvart program går steg for steg frå det lette til det vanskelege.", margin, 102, 20, colMuted)
		g.drawStars(ScreenWidth-margin, 58)
	}

	g.drawButton(g.langButton(), colButton, colInk, true)

	for i, b := range g.homeCards() {
		fill := colButton
		if hovered(b) {
			fill = colHover
		}
		if touch {
			drawShape(b.rect, screenCornersOr(b.rect, panelRound), fill)
		} else {
			rl.DrawRectangleRounded(b.rect, 0.1, 8, fill)
		}
		// same inner margin on every side of the card
		const in = 28
		x, y := b.rect.X+in, b.rect.Y+in
		g.text(b.label, x, y, 30, colInk)
		about, status := "", ""
		switch i - len(g.programs) {
		case 0:
			about = "Alle intervalla utan ende. Vel sjølv retning og kva intervall som er med."
		case 1:
			about = "Det du har møtt i leksjonane kjem att her, rett før du ville ha gløymt det."
			total := g.cards.count()
			switch due := g.cards.dueCount(time.Now()); {
			case total == 0:
				status = "Ingen kort enno. Ta ein leksjon først."
			case due == 0:
				soonest, _ := g.cards.soonest()
				status = "Ingenting no. Neste kort " + inWords(soonest) + "."
			default:
				status = fmt.Sprintf("%d av %d kort er klare no", due, total)
			}
		case 2:
			about = "Kva du forvekslar oftast, delt på spelemåte og grunntone."
		default:
			p := g.programs[i]
			about = p.About
			status = fmt.Sprintf("%d av %d leksjonar greidde", g.progress.passed(p), len(p.Lessons))
		}
		g.wrapped(about, x, y+30*textScale()+8, 19, b.rect.Width-2*in, colMuted)
		g.text(status, x, b.rect.Y+b.rect.Height-in-18*textScale(), 18, colInk)
	}
}

// wrapped draws text broken into lines no wider than width.
func (g *Game) wrapped(s string, x, y, size, width float32, color rl.Color) {
	s = tr(s)
	line := ""
	flush := func() {
		g.text(line, x, y, size, color)
		y += size * 1.3
		line = ""
	}
	word := ""
	for _, r := range s + " " {
		if r != ' ' {
			word += string(r)
			continue
		}
		candidate := word
		if line != "" {
			candidate = line + " " + word
		}
		if line != "" && g.textWidth(candidate, size) > width {
			flush()
			candidate = word
		}
		line = candidate
		word = ""
	}
	if line != "" {
		flush()
	}
}

func (g *Game) drawProgram() {
	p := g.programs[g.program]
	if touch {
		g.drawMenuHeader(p.Title, fmt.Sprintf("Ein leksjon er greidd med %d%% rette. «Lytt» spelar leksjonen utan spørsmål.", PassPercent), true)
	} else {
		g.drawButton(backButton, colButton, colInk, true)
		g.text(p.Title, margin, 84, 36, colInk)
		g.textRight(fmt.Sprintf("Ein leksjon er greidd med %d%% rette. «Lytt» spelar leksjonen utan spørsmål.", PassPercent), ScreenWidth-margin, 98, 18, colMuted)
	}

	for i, b := range g.lessonRows() {
		fill := colButton
		if hovered(b) && !hovered(listenButton(b)) {
			fill = colHover
		}
		if touch {
			drawShape(b.rect, screenCorners(b.rect), fill)
		} else {
			rl.DrawRectangleRounded(b.rect, 0.3, 8, fill)
		}
		y := b.rect.Y + 9
		if touch {
			// number and title, and under them how it went
			y = b.rect.Y + b.rect.Height/2 - 30
			g.text(fmt.Sprintf("%d", i+1), b.rect.X+18, y, 20, colMuted)
			g.text(b.label, b.rect.X+60, y, 20, colInk)
			status, color := fmt.Sprintf("%d spørsmål", p.Lessons[i].Questions), colFaint
			if best, tried := g.progress.best(p.ID, i); tried {
				status, color = fmt.Sprintf("ikkje greidd · %d%%", best), colWrong
				if best >= PassPercent {
					status, color = fmt.Sprintf("greidd · %d%%", best), colRight
				}
			}
			g.text(status, b.rect.X+60, y+34, 16, color)
			g.drawButton(listenButton(b), colBackground, colInk, false)
			continue
		}
		if best, tried := g.progress.best(p.ID, i); tried {
			color, word := colWrong, "ikkje greidd"
			if best >= PassPercent {
				color, word = colRight, "greidd"
			}
			g.textRight(fmt.Sprintf("%s · %d%%", word, best), b.rect.X+b.rect.Width-110, y, 20, color)
		} else {
			g.textRight(fmt.Sprintf("%d spørsmål", p.Lessons[i].Questions), b.rect.X+b.rect.Width-110, y, 20, colFaint)
		}
		lb := listenButton(b)
		lfill := colBackground
		if hovered(lb) {
			lfill = rl.White
		}
		g.drawButton(lb, lfill, colInk, false)
	}
}

func (g *Game) drawExercise() {
	if touch {
		defer g.drawPiano() // last: the piano lies over the buttons
	}
	now := rl.GetTime()
	if touch {
		l := g.phone()
		// the panels first: the feedback text lies on the answer panel
		drawShape(l.dock, l.dockCorners, colButton)
		drawShape(l.panel, corners{panelRound, panelRound, panelRound, panelRound}, colButton)
		drawShape(l.head.panel, l.head.corners, colButton)
		back := backButton
		back.onPanel = true
		g.drawButton(back, colButton, colInk, true)
	} else {
		g.drawButton(backButton, colButton, colInk, true)
	}
	title := g.lesson.Title
	if g.program >= 0 {
		title = fmt.Sprintf("%s %d: %s", g.programs[g.program].Title, g.lessonNo+1, g.lesson.Title)
	}
	subtitle := kindQuestions[g.kind]
	switch {
	case g.listen:
		title = "Lytt – " + title
		subtitle = "Ingen spørsmål. Klikk på eit namn for å høyra det frå same grunntone."
	case g.review:
		subtitle += " (" + styleNames[g.style] + ")"
	}
	if touch {
		// beside the back button: the title, and under it the question
		// and how it goes; the stars at the right
		hd := header(g.free())
		x := hd.titleX
		g.text(title, x, hd.titleY, titleSize, colInk)
		g.headTitle = title
		status := ""
		switch {
		case g.listen:
		case g.review:
			status = fmt.Sprintf("%d av %d rette · %d kort att", g.right, g.total, g.cards.dueCount(time.Now()))
		case g.lesson.Questions > 0:
			status = fmt.Sprintf("Spørsmål %d av %d · %d rette", g.asked, g.lesson.Questions, g.right)
		default:
			status = fmt.Sprintf("%d av %d rette", g.right, g.total)
		}
		if !g.listen {
			subtitle += "   " + status
		}
		g.text(subtitle, x, hd.titleY+titleSize*textScale()+titleGap, subSize, colMuted)
		g.headSub = subtitle
		headerSub = subtitle
		if !g.listen {
			g.drawStarChip(hd.stars)
		}
	} else {
		g.text(title, margin, 80, 28, colInk)
		g.text(subtitle, margin, 116, 20, colMuted)
	}

	switch {
	case g.listen || touch:
	case g.review:
		g.textRight(fmt.Sprintf("%d av %d rette", g.right, g.total), ScreenWidth-margin, 36, 24, colInk)
		g.textRight(fmt.Sprintf("%d kort att", g.cards.dueCount(time.Now())), ScreenWidth-margin, 70, 20, colMuted)
	default:
		g.textRight(fmt.Sprintf("%d av %d rette", g.right, g.total), ScreenWidth-margin, 36, 24, colInk)
		if g.lesson.Questions > 0 {
			g.textRight(fmt.Sprintf("Spørsmål %d av %d", g.asked, g.lesson.Questions), ScreenWidth-margin, 70, 20, colMuted)
		} else if g.streak > 1 {
			g.textRight(fmt.Sprintf("%d på rad", g.streak), ScreenWidth-margin, 70, 20, colMuted)
		}
	}

	if !g.listen && !touch {
		g.drawStars(ScreenWidth-margin, 100)
	}

	g.drawStaff()

	feedbackY, fx := float32(392), ScreenWidth/2
	if touch {
		feedbackY, fx = g.phone().feedbackY, g.phone().feedbackX
	}
	name := g.shapeOf(g.q.choice).name
	if touch && g.phone().feedOwn && (g.answered || g.listen || g.vesle) {
		// the feedback board floats in the header, left of the stars, sized to its text
		hd := header(g.free())
		w := float32(520)
		line1 := "Rett! Det var " + name + "."
		if g.chosen != g.q.choice {
			line1 = "Feil. Det var " + name + ", ikkje " + g.shapeOf(g.chosen).name + "."
		}
		w = max(w, g.textWidth(line1, 26)+2*pad)
		right := g.starChipRect(hd.stars).X - pad
		// it fills the bar from the end of the title text to the stars
		left := hd.titleX + max(g.textWidth(g.headTitle, titleSize), g.textWidth(g.headSub, subSize)) + pad
		if right-left > w {
			w = right - left
		}
		board := rl.NewRectangle(right-w, hd.back.rect.Y, w, hd.back.rect.Height)
		drawShape(rl.NewRectangle(board.X, board.Y+4, board.Width, board.Height), corners{small, small, small, small}, rl.NewColor(0, 0, 0, 24))
		drawShape(board, corners{small, small, small, small}, colKey)
		fx = board.X + board.Width/2
		feedbackY = board.Y + (board.Height-(feedSize+lineSize)*textScale()-lineGap)/2
	}
	switch {
	case g.listen:
		g.textCentered(name, fx, feedbackY-4, 32, colRight)
	case g.answered && g.chosen == g.q.choice:
		g.textCentered("Rett! Det var "+name+".", fx, feedbackY, 26, colRight)
	case g.answered:
		g.textCentered("Feil. Det var "+name+", ikkje "+g.shapeOf(g.chosen).name+".", fx, feedbackY, 26, colWrong)
	case g.vesle:
		g.textCentered("vesle ...", fx, feedbackY, 26, colMuted)
	}
	if g.answered && !g.listen {
		switch {
		case g.comparing():
			line := "Høyr skilnaden ..."
			for _, seg := range g.compare {
				if now >= seg.at {
					line = "Høyr skilnaden – " + seg.text
				}
			}
			g.textCentered(line, fx, feedLine2(feedbackY), 20, colInk)
		case g.bonus.state == bonusPending:
			g.drawBonusLine(fx, feedLine2(feedbackY), now)
		case g.bonus.state == bonusWrong || g.bonus.state == bonusSkipped:
			line := "Tonen var " + g.bonus.names[0] + "."
			if k := g.bonus.key - 1; k >= 0 && g.bonus.state == bonusWrong {
				line = "Du spela " + pitchNames[k] + ". Tonen var " + g.bonus.names[0] + "."
			}
			lineColor := colMuted
			if g.bonus.key > 0 && g.bonus.state == bonusWrong {
				lineColor = colWrong // a wrong key: say so in red, like the key
			}
			if g.review {
				line += "  Kjem att " + inWords(g.nextDue) + "."
			}
			g.textCentered(line, fx, feedLine2(feedbackY), 20, lineColor)
		case g.review:
			g.textCentered("Dette kortet kjem att "+inWords(g.nextDue)+".", fx, feedLine2(feedbackY), 18, colMuted)
		}
	}

	locked := !g.answered && now < g.unlockAt

	for i, b := range g.buttons {
		fill, ink := colButton, colInk
		switch {
		case g.answered && i == g.q.choice:
			fill, ink = colRight, rl.White
		case g.answered && i == g.chosen:
			fill, ink = colWrong, rl.White
		case !g.enabled[i]:
			fill, ink = colOff, colFaint
		case locked:
			ink = colMuted
		}
		g.drawButton(b, fill, ink, g.listen || (!g.answered && !locked && g.enabled[i]))
	}

	replay, next, mode := g.controlButtons()
	if g.listen {
		replay.label = "Pause"
		if g.paused {
			replay.label = "Hald fram"
		}
		g.drawButton(replay, colButton, colInk, true)
		g.drawButton(next, colButton, colInk, true)
		return
	}
	g.drawButton(replay, colButton, colInk, true)
	if g.answered {
		if g.lastQuestion() {
			next.label = "Sjå resultatet"
		}
		if g.bonus.state == bonusPending {
			next.label = "Hopp over bonus"
		}
		g.drawButton(next, colInk, rl.White, true)
	} else {
		g.drawButton(next, colOff, colFaint, false)
	}
	if g.free() {
		mode.label = "Retning: " + styleNames[g.style]
		if touch {
			mode.label = styleNames[g.style]
		}
		g.drawButton(mode, colButton, colInk, true)
	}
	if g.free() && !touch {
		g.textCentered("Høgreklikk på eit intervall for å ta det ut av eller inn i øvinga.", ScreenWidth/2, ScreenHeight-30, 16, colMuted)
	}
}

func (g *Game) drawResult() {
	p := g.programs[g.program]
	pct := g.percent()
	g.textCentered(fmt.Sprintf("%s %d: %s", p.Title, g.lessonNo+1, g.lesson.Title), ScreenWidth/2, 170, 26, colMuted)
	color, verdict := colWrong, fmt.Sprintf("Ikkje greidd enno. Du treng %d%%.", PassPercent)
	if pct >= PassPercent {
		color, verdict = colRight, "Leksjonen er greidd."
	}
	score := fmt.Sprintf("%d%%", pct)
	scoreWidth := rl.MeasureTextEx(g.bigFont, score, bigScoreSize, 0).X
	rl.DrawTextEx(g.bigFont, score, rl.NewVector2((ScreenWidth-scoreWidth)/2, 240), bigScoreSize, 0, color)
	g.textCentered(fmt.Sprintf("%d av %d rette", g.right, g.total), ScreenWidth/2, 370, 28, colInk)
	g.textCentered(verdict, ScreenWidth/2, 420, 24, color)

	again, next, back := resultButtons()
	g.drawButton(again, colButton, colInk, true)
	if g.hasNextLesson() {
		fill, ink := colButton, colInk
		if pct >= PassPercent {
			fill, ink = colInk, rl.White
		}
		g.drawButton(next, fill, ink, true)
	} else {
		g.drawButton(next, colOff, colFaint, false)
	}
	g.drawButton(back, colButton, colInk, true)
}

// drawStaff writes the first tone, and all the others once the answer is given.
// staffWidth is the length of the staff: room for the clef and the notes.
func (g *Game) staffWidth() float32 {
	const lead = 170
	width := float32(440)
	if g.style != styleTogether {
		spacing := [...]float32{130, 92, 64}[g.kind]
		width = max(width, lead+float32(len(g.order()))*spacing)
	}
	return width
}

func (g *Game) drawStaff() {
	const staffY = 300 // bottom line
	e := g.engraver
	buf := g.buffer
	buf.Clear()

	tones := g.order()
	together := g.style == styleTogether
	spacing := [...]float32{130, 92, 64}[g.kind]

	const lead = 170 // from the start of the staff to the first notehead
	width := g.staffWidth()
	staffX := (ScreenWidth - width) / 2
	if touch {
		// On a phone the staff is drawn larger, as large as fits between the
		// header and the feedback text. The staff with its notes, high and low,
		// takes up about y 150 to 370 of the canvas.
		l := g.phone()
		zoom := l.staff.Height / (staffBlockBottom - staffBlockTop)
		scale, offset := viewScale()
		rl.EndMode2D()
		rl.BeginMode2D(rl.Camera2D{
			Offset: rl.NewVector2(offset.X+(l.staff.X+l.staff.Width/2)*scale, offset.Y+(l.staff.Y+l.staff.Height/2)*scale),
			Target: rl.NewVector2(ScreenWidth/2, (staffBlockTop+staffBlockBottom)/2),
			Zoom:   scale * zoom,
		})
		defer func() { rl.EndMode2D(); rl.BeginMode2D(viewCamera()) }()
	}

	e.Staff(buf, staffX, staffY, width, renderer.Black)
	e.Barline(buf, staffX, staffY, renderer.Black)
	e.Barline(buf, staffX+width, staffY, renderer.Black)
	e.Clef(buf, "gClef", staffX+units.StaffSpacesToPixels(0.6), staffY, renderer.Black)

	const head = "noteheadWhole"
	headWidth := e.GlyphWidth(head)
	ink := inkRight
	if g.answered && g.chosen != g.q.choice {
		ink = inkWrong
	}
	firstX := staffX + lead

	if together {
		firstX = staffX + 250
		accidentals := 0
		for _, t := range tones {
			if t.accidental != "" {
				accidentals++
			}
		}
		columns := 2
		if accidentals > 2 {
			columns = 3
		}
		// from the top down, so stacked accidentals can zigzag out of each other's way
		seen := 0
		for i := len(tones) - 1; i >= 0; i-- {
			t := tones[i]
			if i > 0 && !g.revealed() {
				continue
			}
			color := ink
			if i == 0 {
				color = renderer.Black
			}
			x := firstX
			shift := float32(0)
			if i > 0 && t.diatonic-tones[i-1].diatonic == 1 {
				x += headWidth // a second cannot be stacked
				shift = headWidth
			}
			if t.accidental != "" {
				shift += float32(seen%columns) * units.StaffSpacesToPixels(1.2)
				seen++
			}
			e.Note(buf, head, x, staffY, staffPos(t.diatonic), t.accidental, shift, color)
		}
	} else {
		for i, t := range tones {
			if i > 0 && !g.revealed() {
				break
			}
			color := ink
			if i == 0 {
				color = renderer.Black
			}
			e.Note(buf, head, firstX+float32(i)*spacing, staffY, staffPos(t.diatonic), t.accidental, 0, color)
		}
	}
	// The tones not yet shown are marked by a band that covers every height
	// a note can land on, so its placement gives nothing away. It is drawn
	// first, so the staff lines and the first note lie on top of it.
	pad := units.StaffSpacesToPixels(0.6)
	left, right := firstX+spacing-pad, firstX+float32(len(tones)-1)*spacing+headWidth+pad
	if together {
		left, right = firstX-pad, firstX+2*headWidth+pad
	}
	top := staffY - units.StaffSpacesToPixels(4+3.5)
	bottom := staffY + units.StaffSpacesToPixels(3.5)
	band := rl.NewRectangle(left, top, right-left, bottom-top)
	{
		// the band stays, also once the notes are shown: they lie on top of it
		roundness := 2 * small / min(right-left, bottom-top) // same corner as the buttons
		rl.DrawRectangleRounded(band, roundness, 8, colUnknown)
	}
	// A right name stays where it was typed, as the label of the note. It is
	// drawn before the notes, so the note lies on top of it.
	if b := g.bonus; b.state == bonusWon || b.state == bonusSlow {
		g.drawLabel(b.typed, band, colRight)
		if b.state == bonusWon {
			x := band.X + band.Width/2 + g.textWidth(b.typed, labelSize)/2 + 14
			drawStar(x, band.Y+band.Height-12-labelSize/2, 9, colStar)
		}
	}
	buf.Execute(g.renderer)

	// In the bonus round the typed name labels the hidden note, and the lower
	// edge of the band is the time left for a star. Nothing stands there
	// before the first letter.
	if g.bonus.state == bonusPending {
		cx := band.X + band.Width/2
		g.drawLabel(g.bonus.typed, band, colInk)
		if left := float32((g.bonus.until - rl.GetTime()) / bonusSeconds); left > 0 {
			w := (band.Width - 20) * left
			rl.DrawRectangleRounded(rl.NewRectangle(cx-w/2, band.Y+band.Height-8, w, 3), 1, 4, colStar)
		}
	}
}

// labelSize is the text size of the typed tone name.
const labelSize = 28

// drawLabel writes a tone name in the foot of the band, under the staff and
// under the lowest ledger line a note can need, so nothing but notes stands
// on the staff.
func (g *Game) drawLabel(word string, band rl.Rectangle, color rl.Color) {
	if word == "" {
		return
	}
	g.textCentered(word, band.X+band.Width/2, band.Y+band.Height-labelSize-12, labelSize, color)
}

func (g *Game) drawReviewDone() {
	g.drawButton(backButton, colButton, colInk, true)
	if g.cards.count() == 0 {
		g.textCentered("Ingen kort enno", ScreenWidth/2, 280, 40, colInk)
		g.textCentered("Kvart intervall, kvar akkord og kvar skala du møter i ein leksjon, blir eit kort her.", ScreenWidth/2, 350, 22, colMuted)
		return
	}
	g.textCentered("Ferdig for no", ScreenWidth/2, 260, 40, colInk)
	if g.total > 0 {
		g.textCentered(fmt.Sprintf("%d av %d rette i denne økta.", g.right, g.total), ScreenWidth/2, 330, 26, colInk)
	}
	if soonest, ok := g.cards.soonest(); ok {
		g.textCentered("Neste kort er klart "+inWords(soonest)+".", ScreenWidth/2, 380, 22, colMuted)
	}
}

var kindLabels = [...]string{"Intervall", "Akkord", "Skala"}
var rootNames = [...]string{"C", "D", "E", "F", "G", "A", "H"}

func (g *Game) drawStats() {
	g.drawButton(backButton, colButton, colInk, true)
	g.text("Statistikk", margin, 84, 36, colInk)
	st := g.stats
	if st.answers == 0 && st.bonus.rounds == 0 {
		g.text("Ingen svar er loggførte enno. Kvart svar frå no av blir skrive ned.", margin, 150, 22, colMuted)
		return
	}
	if st.answers > 0 {
		g.textRight(fmt.Sprintf("%d svar sidan %s, %d av dei feil.", st.answers, st.since.Format("02.01.2006"), st.wrong), ScreenWidth-margin, 98, 18, colMuted)
	}

	// left column: which shapes are taken for which
	const colWidth = 530
	g.text("Forvekslingar", margin, 142, 22, colInk)
	if len(st.confusions) == 0 {
		g.text("Ingen feil enno.", margin, 180, 18, colMuted)
	}
	const h, gap = 62, 7
	for i, cf := range st.confusions {
		if i == 8 {
			break
		}
		y := 178 + float32(i)*(h+gap)
		rl.DrawRectangleRounded(rl.NewRectangle(margin, y, colWidth, h), 0.2, 8, colButton)
		names := shapes[cf.kind]
		g.text(fmt.Sprintf("%s: %s høyrt som %s", kindLabels[cf.kind], names[cf.asked].name, names[cf.chosen].name), margin+14, y+10, 18, colInk)
		g.textRight(fmt.Sprintf("%d av %d", cf.count, cf.askedTotal), margin+colWidth-14, y+10, 18, colWrong)

		var styles, roots []string
		for s, n := range cf.byStyle {
			if n > 0 {
				styles = append(styles, fmt.Sprintf("%s %d", styleNames[s], n))
			}
		}
		for r, n := range cf.byRoot {
			if n > 0 {
				roots = append(roots, fmt.Sprintf("%s %d", rootNames[r], n))
			}
		}
		g.text(strings.Join(styles, ", ")+"  ·  grunntone "+strings.Join(roots, ", "), margin+14, y+36, 16, colMuted)
	}

	// right column: the bonus rounds, per interval and per tone
	x := float32(margin + colWidth + 30)
	bs := st.bonus
	g.text("Bonus: tonenamn", x, 142, 22, colInk)
	if bs.rounds == 0 {
		g.text("Ingen bonusrundar enno.", x, 180, 18, colMuted)
		return
	}
	g.text(fmt.Sprintf("%d rundar: %d stjerner, %d rette men seine, %d feil, %d hoppa over", bs.rounds, bs.stars, bs.slow, bs.wrong, bs.skipped), x, 178, 16, colMuted)

	y := float32(212)
	table := func(title string, rows []tally) {
		g.text(title, x, y, 18, colInk)
		y += 28
		for i, t := range rows {
			if i == 8 {
				break
			}
			rl.DrawRectangleRounded(rl.NewRectangle(x, y, colWidth, 28), 0.3, 8, colButton)
			g.text(t.name, x+14, y+5, 18, colInk)
			color := colRight
			if t.right < t.total {
				color = colWrong
			}
			g.text(fmt.Sprintf("%d av %d rette", t.right, t.total), x+190, y+5, 18, color)

			// what was typed instead, most frequent first
			var typed []string
			for name := range t.typed {
				typed = append(typed, name)
			}
			sort.Slice(typed, func(a, b int) bool {
				if t.typed[typed[a]] != t.typed[typed[b]] {
					return t.typed[typed[a]] > t.typed[typed[b]]
				}
				return typed[a] < typed[b]
			})
			for j, name := range typed {
				typed[j] = fmt.Sprintf("%s %d", name, t.typed[name])
			}
			if len(typed) > 0 {
				g.textRight("skreiv: "+strings.Join(typed, ", "), x+colWidth-14, y+6, 16, colMuted)
			}
			y += 33
		}
		y += 14
	}
	table("Etter intervall", bs.byInterval)
	table("Etter tone", bs.byTone)
}

// drawStar draws a five-pointed star centred on (cx, cy).
func drawStar(cx, cy, r float32, color rl.Color) {
	var pts [10]rl.Vector2
	for i := range pts {
		radius := float64(r)
		if i%2 == 1 {
			radius *= 0.42
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		pts[i] = rl.NewVector2(cx+float32(radius*math.Cos(angle)), cy+float32(radius*math.Sin(angle)))
	}
	centre := rl.NewVector2(cx, cy)
	for i := range pts {
		rl.DrawTriangle(centre, pts[(i+1)%10], pts[i], color) // counter-clockwise on screen
	}
}

// drawBonusLine asks for the hidden tone; the name is typed onto the band
// over that tone on the staff.
func (g *Game) drawBonusLine(x, y float32, now float64) {
	which := "den andre tonen"
	if g.style == styleTogether {
		which = "den øvste tonen"
	}
	line := "Bonus: namnet på " + which + "?"
	late := now > g.bonus.until
	if late {
		line = "For seint for stjerne."
	}
	if !late {
		drawStar(x-g.textWidth(line, 20)/2-18, y+11, 10, colStar)
	}
	g.textCentered(line, x, y, 20, colInk)
}

// drawStarChip shows the number of stars on a chip in the header.
// starChipRect is the star box fitted to what is in it, with the common gap
// on each side and room for its corner curve; its right edge stays put.
func (g *Game) starChipRect(b button) rl.Rectangle {
	w := g.textWidth(fmt.Sprint(g.progress.Stars), 30) + 2*18 + 12
	right := b.rect.X + b.rect.Width
	r := b.rect
	r.Width = w + 2*pad + max(b.corners[1], b.corners[2])*(1-0.7071)
	r.X = right - r.Width
	return r
}

func (g *Game) drawStarChip(b button) {
	count := fmt.Sprint(g.progress.Stars)
	const size, r = 30, 18
	w := g.textWidth(count, size) + 2*r + 12
	b.rect = g.starChipRect(b)
	g.drawButton(button{rect: b.rect, corners: b.corners, onPanel: true}, colButton, colInk, false)
	// centred in the part of the box inside its corner curves: a large
	// corner on one side takes room there, so the content moves away from it
	inL := max(b.corners[0], b.corners[3]) * (1 - 0.7071) // how far each curve reaches in at mid-height of the corner
	inR := max(b.corners[1], b.corners[2]) * (1 - 0.7071)
	x := b.rect.X + inL + (b.rect.Width-inL-inR-w)/2
	cy := b.rect.Y + b.rect.Height/2
	drawStar(x+r, cy, r, colStar)
	g.text(count, x+2*r+12, cy-size*textScale()/2, size, colInk)
}

// drawStars shows the number of bonus stars, right-aligned at (right, y).
func (g *Game) drawStars(right, y float32) {
	count := fmt.Sprint(g.progress.Stars)
	w := g.textWidth(count, 20)
	g.text(count, right-w, y, 20, colInk)
	drawStar(right-w-16, y+10, 10, colStar)
}

// drawReturnKey draws the Return symbol of a Mac keyboard: an arrow that
// goes down and then points left.
func drawReturnKey(x, y, size float32, color rl.Color) {
	const thick = 1.5
	right, mid := x+size, y+size*0.6
	rl.DrawLineEx(rl.NewVector2(right, y), rl.NewVector2(right, mid), thick, color)
	rl.DrawLineEx(rl.NewVector2(right, mid), rl.NewVector2(x, mid), thick, color)
	rl.DrawLineEx(rl.NewVector2(x, mid), rl.NewVector2(x+size*0.3, mid-size*0.28), thick, color)
	rl.DrawLineEx(rl.NewVector2(x, mid), rl.NewVector2(x+size*0.3, mid+size*0.28), thick, color)
}
