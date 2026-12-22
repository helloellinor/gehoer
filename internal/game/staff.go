package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/engraver"
	"gehoer/internal/gamut"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/renderer"
	"gehoer/internal/units"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The staff of the exercise screen: its notes, the band over the hidden
// ones, and the glow of the notes as they sound.

// staffWidth is the length of the staff: room for the clef and the notes.
func (g *Game) staffWidth() float32 {
	const lead = 170
	if g.Screen == commons.ScreenStep || g.Screen == commons.ScreenKeySig {
		return honestWidth // the tone ladder's scale, C4..C5
	}
	width := float32(440)
	if g.style != drill.StyleTogether {
		spacing := [...]float32{130, 92, 64, 130}[g.kind]
		width = max(width, lead+float32(len(g.order()))*spacing+g.compareRoom())
	}
	return width
}

// drawStaff writes the first tone, and all the others once the answer is
// given.
func (g *Game) drawStaff() {
	e := g.Engraver
	buf := g.Buffer
	together := g.style == drill.StyleTogether
	spacing := [...]float32{130, 92, 64, 130}[g.kind]

	const lead = 170 // from the start of the staff to the first notehead
	clef := "gClef"
	if g.bass() {
		clef = "fClef"
	}
	width := g.staffWidth()
	var area rl.Rectangle
	if look.Touch {
		l := g.phoneLayoutNow()
		width += l.staffSnap // its end on a key's line (snapStaffEnd)
		area = l.staff
	}
	sb := g.drawStaffBlock(width, clef, area, nil)
	defer sb.done()
	staffX, staffY, clefX, toCanvas := sb.x, sb.y, sb.clefX, sb.toCanvas
	if g.circle() {
		// the key's signature after the clef (fifthssignature.go)
		after := units.StaffSpacesToPixels(0.6) + e.GlyphWidth(clef)
		g.drawSignature(buf, clefX+after, staffY, look.StaffInk)
		if g.signs() && !g.answered {
			buf.Execute(g.Renderer) // the signature alone is asked
			return
		}
	}

	const head = "noteheadWhole"
	headWidth := e.GlyphWidth(head)
	firstX := staffX + lead
	if together {
		firstX = staffX + 250
	}
	notes := g.staffNotes(firstX, spacing, headWidth)
	g.engraveNotes(head, notes, staffY)
	// The tones not yet shown are marked by a band that covers every height
	// a note can land on, so its placement gives nothing away. It is drawn
	// first, so the staff lines and the first note lie on top of it.
	// It fits round the notes it covers, with their sharps and flats: the
	// same room on both sides, centred on them, never cutting one off. It
	// grows and shrinks smoothly when what it covers changes.
	pad := units.StaffSpacesToPixels(0.6)
	ext := units.StaffSpacesToPixels(0.4) // ledger lines reach out past the head
	lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
	cover := func(l, r float32) { lo, hi = min(lo, l), max(hi, r) }
	// Before the answer it has one size whatever it hides: the smallest,
	// round the heads alone, as if no hidden note had a sign before it nor
	// a chord a second in it, so the band's width gives nothing away. Once
	// answered it grows to fit what it covers.
	for _, n := range notes {
		if n.first && !together {
			continue // the first tone is not hidden
		}
		if !g.revealed() && !g.shown() {
			x := n.x
			if together {
				x = firstX // the heads' own column, not one moved aside for a second
			}
			cover(x-ext, x+headWidth+ext)
			continue
		}
		cover(n.x-ext, n.x+headWidth+ext)
		sign := gamut.Tone{Accidental: n.accidental()}
		if w := g.accidentalWidth(sign); w > 0 {
			cover(n.x-w-n.shift, n.x)
		}
	}
	g.bandL += (lo - pad - g.bandL) * min(1, look.FrameSeconds()*12)
	g.bandR += (hi + pad - g.bandR) * min(1, look.FrameSeconds()*12)
	if g.bandL == 0 && g.bandR == 0 || math.Abs(float64(g.bandL-(lo-pad))) > 400 {
		g.bandL, g.bandR = lo-pad, hi+pad // the first frame: no sliding in from nothing
	}
	band := staffBand(g.bandL, g.bandR, staffY)
	left, right, top, bottom := band.X, band.X+band.Width,
		band.Y, band.Y+band.Height
	if look.Touch && !look.Portrait() {
		// lying down, the band reaches as far up and down as the answer
		// panel beside it: the same gap to the header and to the dock
		l := g.phoneLayoutNow()
		zoom := l.staff.Height / (staffBlockBottom - staffBlockTop)
		mid := float32(staffBlockTop+staffBlockBottom) / 2
		fromCanvas := func(y float32) float32 { return mid + (y-(l.staff.Y+l.staff.Height/2))/zoom }
		top, bottom = fromCanvas(l.panel.Y), fromCanvas(l.panel.Y+l.panel.Height)
	}
	band = rl.NewRectangle(left, top, right-left, bottom-top)
	{
		// the band stays once the notes are shown: they lie on it
		fill := look.Unknown
		if g.bonus.state == bonusPending {
			// the bonus round: the band turns gold, the hidden note is asked for
			pulse := float32(0.5 + 0.5*math.Sin(look.Seconds()*4))
			fill = rl.NewColor(look.Star.R, look.Star.G, look.Star.B, uint8(70+40*pulse))
		}
		drawStaffBand(band, fill)
	}
	g.bandCanvas = toCanvas(band)
	// while the difference is played, each note glows in its colour as it sounds
	g.glowNotes(notes, staffY, headWidth)
	// A right name stays where it was typed, as the label of the note. It is
	// drawn before the notes, so the note lies on top of it.
	// the name of the hidden tone is not written in the band: it flashes, and
	// is said, when the round ends (see onBonus)
	buf.Execute(g.Renderer)

	// In the bonus round the typed name labels the hidden note, and the star
	// at the top is the time left for it. Nothing stands at the foot before
	// the first letter.
	if g.bonus.state == bonusPending {
		cx := band.X + band.Width/2
		// a star at the top: there is one to win. Nothing stands where the
		// note will: the gold band is the question
		left := max(0, float32((g.bonus.until-look.Seconds())/(g.bonus.until-g.bonus.started)))
		// the star is the time: it shrinks away, and with it the star to win
		if left > 0 {
			material.DrawSugarStar(cx, band.Y+26, 18*left, true)
		}
		g.drawLabel(g.bonus.typed, band, look.Ink)
	}
}

// staffNote is a note as it is set on the staff.
type staffNote struct {
	t      gamut.Tone
	x      float32 // the left edge of the head
	shift  float32 // how much further left its accidental stands
	color  renderer.Color
	first  bool    // the first tone, always shown, in black
	hidden bool    // not to be shown yet
	col    int     // which column it stands in, in the order played
	sign   string  // an accidental shown that the tone has not: a natural, beside a sharp or flat
	way    float32 // tonetrinn: a tone of the way home, and how bright its glow is now
	isWay  bool    // tonetrinn: a tone of the way home: it has a halo
}

// accidental is the sign drawn before the note.
func (n staffNote) accidental() string {
	if n.sign != "" {
		return n.sign
	}
	return n.t.Accidental
}

// staffNotes sets the tones of the question on the staff. After a wrong
// answer your tones stand with the right ones: the right in green, yours in
// red, each pair in one column, so the staff shows where they part.
func (g *Game) staffNotes(firstX, spacing, headWidth float32) []staffNote {
	right := g.order()
	var wrong []gamut.Tone
	if g.revealed() && g.chosen >= 0 && g.chosen != g.q.choice {
		wrong = g.inOrder(g.shapeTones(g.chosen))
	}
	note := func(t gamut.Tone, i int, c renderer.Color) staffNote {
		hide := i > 0 && !g.revealed() && !g.shown()
		n := staffNote{t: t, color: c, first: i == 0, hidden: hide}
		if n.first {
			n.color = look.StaffInk
		} else if g.shown() && !g.revealed() {
			n.color = look.NoteStar // neutral gold before the answer
		}
		return n
	}
	var out []staffNote
	if g.style == drill.StyleTogether {
		var col []staffNote
		for i, t := range right {
			col = append(col, note(t, i, look.NoteRight))
		}
		for _, t := range wrong {
			if !slices.Contains(right, t) {
				col = append(col, note(t, 1, look.NoteWrong))
			}
		}
		return setColumn(col, firstX, headWidth)
	}
	x := firstX
	wayX := float32(-1) // tonetrinn: the column of the tone asked, where the way home is flashed
	for i := range max(len(right), len(wrong)) {
		var col []staffNote
		if i == 1 && g.kind == drill.KindDegree {
			wayX = x
		}
		if i < len(right) {
			col = append(col, note(right[i], i, look.NoteRight))
		}
		if i < len(wrong) && (i >= len(right) || wrong[i] != right[i]) {
			col = append(col, note(wrong[i], max(i, 1), look.NoteWrong))
		}
		for j := range col {
			col[j].col = i
		}
		if beside := g.besideRoom(col, headWidth); beside > 0 {
			// yours and the right one on the same line or a step apart: not
			// stacked as in a chord, where the accidentals would stand off
			// before the other note, but yours just after the right one,
			// its accidental right before it; the notes after move along
			col[0].x, col[1].x = x, x+beside
			if col[1].t.Diatonic == col[0].t.Diatonic &&
				col[1].t.Accidental == "" &&
				col[0].t.Accidental != "" {
				col[1].sign = "natural" // the sharp or flat just before would hold
			}
			out = append(out, col...)
			x += spacing + beside + units.StaffSpacesToPixels(0.4) // a little air after the pair
			continue
		}
		out = append(out, setColumn(col, x, headWidth)...)
		x += spacing
	}
	if g.kind == drill.KindDegree && g.revealed() && wayX >= 0 {
		// tonetrinn: the tones of the way home, flashed over the column of
		// the tone asked as they sound, stepping up or down to the tonic;
		// in gold, neutral: they only show the way
		for _, w := range g.wayNow(look.Seconds()) {
			// red and green, wrong and right, always win: where the way
			// passes a note of the answer, that note stays as it is
			mine := false
			for _, o := range out {
				if o.col == 1 && !o.hidden &&
					o.t.Midi == w.t.Midi {
					mine = true
				}
			}
			if mine {
				continue
			}
			// in the gold of the key that plays it: lighter for a tone
			// above the keys, darker for one below
			k := g.keyGold(w.t.Midi)
			c := renderer.Color{R: k.R, G: k.G, B: k.B, A: uint8(255 * w.alpha)}
			n := staffNote{t: w.t, color: c, col: 1, way: w.glow, isWay: true}
			// drawn first, under the notes of the answer: red and green on top
			out = append(setColumn([]staffNote{n}, wayX, headWidth), out...)
		}
	}
	return out
}

// besideRoom is how far to the right of the first of a column of two the
// second stands, when they are on the same line or a step apart, so it is
// clearly a note of its own with its accidental just before it; 0 when the
// column is stacked as usual.
func (g *Game) besideRoom(col []staffNote, headWidth float32) float32 {
	if len(col) != 2 {
		return 0
	}
	d := col[1].t.Diatonic - col[0].t.Diatonic
	if d < -1 || d > 1 {
		return 0
	}
	t := col[1].t
	if t.Diatonic == col[0].t.Diatonic && t.Accidental == "" &&
		col[0].t.Accidental != "" {
		t.Accidental = "natural" // it will have one (see staffNotes)
	}
	return headWidth + g.accidentalWidth(t) + units.StaffSpacesToPixels(0.6)
}

// accidentalWidth is how much room a tone's accidental takes before its head.
func (g *core) accidentalWidth(t gamut.Tone) float32 {
	names := map[string]string{"sharp": "accidentalSharp", "flat": "accidentalFlat", "natural": "accidentalNatural",
		"doublesharp": "accidentalDoubleSharp", "doubleflat": "accidentalDoubleFlat"}
	if n, ok := names[t.Accidental]; ok {
		return g.Engraver.GlyphWidth(n) + units.StaffSpacesToPixels(0.3)
	}
	return 0
}

// compareRoom is the room the notes set beside each other in a comparison
// add to the staff (see staffNotes).
func (g *Game) compareRoom() float32 {
	if g.chosen >= len(g.lesson.Choices) {
		return 0 // an answer left from a lesson with more choices
	}
	if g.style == drill.StyleTogether || !g.revealed() || g.chosen < 0 || g.chosen == g.q.choice || g.Engraver == nil {
		return 0
	}
	head := g.Engraver.GlyphWidth("noteheadWhole")
	right := g.order()
	w := g.shapeTones(g.chosen)
	wrong := g.inOrder(w)
	room := float32(0)
	for i := range min(len(right), len(wrong)) {
		if wrong[i] != right[i] {
			if b := g.besideRoom([]staffNote{{t: right[i]}, {t: wrong[i]}}, head); b > 0 {
				room += b + units.StaffSpacesToPixels(0.4)
			}
		}
	}
	return room
}

// glowNotes lights the notes of the comparison as they sound, each in its
// own colour: the right ones green, yours red, the black root grey.
func (g *Game) glowNotes(notes []staffNote, staffY, headWidth float32) {
	for _, n := range notes {
		if !n.isWay {
			continue
		}
		// the way home's gold note has a halo as long as it shows, and
		// glows brighter as it is struck. The halo of the lightest gold
		// (a tone above the keys) is the deep gold, so the light note reads
		glow := rl.NewColor(n.color.R, n.color.G, n.color.B, 255)
		if glow == look.StarLight {
			glow = look.StarDeep
		}
		shown := float32(n.color.A) / 255
		inner := glow
		inner.A = uint8(min(255, 255*shown*(0.45+0.4*n.way)))
		outer := glow
		outer.A = 0
		cy := engraver.PosY(staffY, g.pos(n.t.Diatonic))
		rl.DrawCircleGradient(int32(n.x+headWidth/2), int32(cy), headWidth*(1.2+0.4*n.way), inner, outer)
	}
	if g.compare == nil || g.chosen < 0 {
		return
	}
	now := look.Seconds()
	right := g.order()
	w := g.shapeTones(g.chosen)
	wrong := g.inOrder(w)
	for k, seg := range g.compare {
		tones := right
		if k == 1 {
			tones = wrong
		}
		for i, t := range tones {
			at := seg.at
			if g.style != drill.StyleTogether {
				at += float64(i) * toneGap[g.kind]
			}
			since := now - at
			if since < 0 || since > ringTime {
				continue
			}
			// a quick rise, then it fades as the tone dies away
			a := float32(min(since/0.06, 1) * (1 - since/ringTime))
			for _, n := range notes {
				if n.t != t || g.style != drill.StyleTogether && n.col != i {
					continue
				}
				// the glow is the note's own colour: green, red, or for the
				// black root a grey shade
				glow := rl.NewColor(n.color.R, n.color.G, n.color.B, 255)
				if n.first {
					glow = look.Muted
				}
				inner := glow
				inner.A = uint8(200 * a)
				outer := glow
				outer.A = 0
				cy := engraver.PosY(staffY, g.pos(t.Diatonic))
				rl.DrawCircleGradient(int32(n.x+headWidth/2), int32(cy), headWidth*1.3, inner, outer)
			}
		}
	}
}

// setColumn stands notes one above the other at x, as a chord is set: from
// the top down, a note on or next to the one under it steps aside to the
// right, and accidentals zigzag in columns out of each other's way.
func setColumn(col []staffNote, x, headWidth float32) []staffNote {
	slices.SortFunc(col, func(a, b staffNote) int {
		return a.t.Midi - b.t.Midi
	})
	accidentals := 0
	for _, n := range col {
		if n.t.Accidental != "" {
			accidentals++
		}
	}
	columns := 2
	if accidentals > 2 {
		columns = 3
	}
	aside := make([]bool, len(col))
	for i := 1; i < len(col); i++ {
		aside[i] = col[i].t.Diatonic-col[i-1].t.Diatonic <= 1 &&
			!aside[i-1]
	}
	seen := 0
	for i := len(col) - 1; i >= 0; i-- {
		col[i].x = x
		if aside[i] {
			col[i].x += headWidth
			col[i].shift = headWidth
		}
		if col[i].t.Accidental != "" {
			col[i].shift += float32(seen%columns) * units.StaffSpacesToPixels(1.2)
			seen++
		}
	}
	return col
}
