package game

import (
	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/gamut"
	"gehoer/internal/layout"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"gehoer/internal/notation"
	"gehoer/internal/quiz"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The staff of the exercise screen: which notes stand on it, when they
// are shown and in which colours. How they are set and drawn is in
// package notation; the band over the hidden ones is in staffband.go.

// staffWidth is the length of the staff: room for the clef and the notes.
func (g *Game) staffWidth() float32 {
	if g.Screen == commons.ScreenStep || g.Screen == commons.ScreenKeySig {
		return layout.PageStaffW // it has a page of its own
	}
	width := float32(440)
	if g.style != drill.StyleTogether {
		notes := float32(len(g.q.Tones))
		width = max(width,
			layout.StaffLead+notes*g.traits.NoteGap+
				g.compareRoom())
	}
	return width
}

// staffIn is the room a staff stands in: area on a phone, and on the Mac
// the staff's own room, the same on every screen.
func (g *Game) staffIn(area rl.Rectangle) rl.Rectangle {
	if look.Touch {
		return area
	}
	return g.macStaff()
}

// drawStaff writes the first tone, and all the others once the answer is
// given.
func (g *Game) drawStaff() {
	e := g.Engraver
	buf := g.Buffer
	clef := "gClef"
	if g.bass() {
		clef = "fClef"
	}
	width, area := g.staffRoom()
	staff := e.BeginStaff(buf, clef, width, g.staffIn(area), nil)
	defer staff.End()
	if g.traits.Signature {
		// the key's signature after the clef (fifthssignature.go)
		after := notation.StaffSpacesToPixels(0.6) + e.GlyphWidth(clef)
		g.drawSignature(buf, staff.ClefX+after, staff.Y, look.StaffInk)
		if g.signsAsked() {
			buf.Execute(g.Renderer)
			return
		}
	}

	notes, _, headWidth := g.notesFrom(staff.X)
	e.Notes(buf, notation.WholeNote, notes, staff.Y)
	// the band over the hidden tones (staffband.go) is drawn first, so
	// the staff lines and the first note lie on top of it. It stays once
	// the notes are shown: they lie on it
	band := g.bandRect(staff.Y)
	fill := look.Unknown
	if g.bonus.state == bonusPending {
		// the bonus round: the band turns gold, the hidden note is
		// asked for
		pulse := float32(0.5 + 0.5*math.Sin(look.Seconds()*4))
		fill = rl.NewColor(look.Star.R, look.Star.G, look.Star.B,
			uint8(70+40*pulse))
	}
	notation.DrawBand(band, fill)
	// while the difference is played, each note glows in its colour as
	// it sounds
	g.glowNotes(notes, staff.Y, headWidth)
	// the name of the hidden tone is not written in the band: it flashes,
	// and is said, when the round ends (see onBonus)
	buf.Execute(g.Renderer)

	// In the bonus round the typed name labels the hidden note, and the
	// star at the top is the time left for it. Nothing stands at the foot
	// before the first letter.
	if g.bonus.state == bonusPending {
		cx := band.X + band.Width/2
		// a star at the top: there is one to win. Nothing stands where
		// the note will: the gold band is the question
		left := max(0, float32((g.bonus.until-look.Seconds())/
			(g.bonus.until-g.bonus.started)))
		// the star is the time: it shrinks away, and with it the star
		// to win
		if left > 0 {
			material.DrawSugarStar(cx, band.Y+26, 18*left, true)
		}
		g.drawLabel(g.bonus.typed, band, look.Ink)
	}
}

// noteOf is a tone as a note for the staff, in the clef in use.
func (g *Game) noteOf(t gamut.Tone) notation.Note {
	return notation.Note{Pos: g.pos(t.Diatonic), Midi: t.Midi,
		Accidental: t.Accidental}
}

// staffNotes sets the tones of the question on the staff. After a wrong
// answer your tones stand with the right ones: the right in green, yours in
// red, each pair in one column, so the staff shows where they part.
func (g *Game) staffNotes(firstX, spacing,
	headWidth float32) []notation.Note {
	right := g.order()
	var wrong []gamut.Tone
	if g.revealed() && g.chosen >= 0 && g.chosen != g.q.Choice {
		wrong = g.inOrder(g.shapeTones(g.chosen))
	}
	if g.style == drill.StyleTogether {
		return notation.SetColumn(g.chordNotes(right, wrong), firstX,
			headWidth)
	}
	var out []notation.Note
	x := firstX
	// tonetrinn: the column of the tone asked, where the way home is
	// flashed
	wayX := float32(-1)
	for i := range max(len(right), len(wrong)) {
		if i == 1 && g.traits.WayHome {
			wayX = x
		}
		col := g.columnNotes(right, wrong, i)
		beside := g.Engraver.SetBeside(col, x, headWidth)
		if beside > 0 {
			// yours just after the right one; the notes after move
			// along, with a little air after the pair
			out = append(out, col...)
			x += spacing + beside +
				notation.StaffSpacesToPixels(0.4)
			continue
		}
		out = append(out, notation.SetColumn(col, x, headWidth)...)
		x += spacing
	}
	if g.traits.WayHome && g.revealed() && wayX >= 0 {
		out = g.addWayHome(out, wayX, headWidth)
	}
	return out
}

// chordNotes are the notes of a chord, all in one column: the right ones,
// and those of yours that are not among them.
func (g *Game) chordNotes(right, wrong []gamut.Tone) []notation.Note {
	var col []notation.Note
	for i, t := range right {
		col = append(col, g.toneNote(t, i, look.NoteRight))
	}
	for _, t := range wrong {
		if !slices.Contains(right, t) {
			col = append(col, g.toneNote(t, 1, look.NoteWrong))
		}
	}
	return col
}

// columnNotes are the notes of column i, where the tones come one after the
// other: the right one, and yours where it is another.
func (g *Game) columnNotes(right, wrong []gamut.Tone, i int) []notation.Note {
	var col []notation.Note
	if i < len(right) {
		col = append(col, g.toneNote(right[i], i, look.NoteRight))
	}
	if i < len(wrong) && (i >= len(right) || wrong[i] != right[i]) {
		col = append(col, g.toneNote(wrong[i], max(i, 1),
			look.NoteWrong))
	}
	for j := range col {
		col[j].Column = i
	}
	return col
}

// toneNote is tone number i of the question as a note, in colour c once the
// answer is given. The first is given, in the staff's own ink; the others
// are hidden until then, or gold if they are shown from the start.
func (g *Game) toneNote(t gamut.Tone, i int, c rl.Color) notation.Note {
	n := g.noteOf(t)
	n.Color, n.Given = c, i == 0
	n.Hidden = i > 0 && !g.revealed() && !g.shown()
	if n.Given {
		n.Color = look.StaffInk
	} else if g.shown() && !g.revealed() {
		n.Color = look.NoteStar
	}
	return n
}

// addWayHome puts the tones of the way home (tonetrinn) under the notes,
// flashed over the column of the tone asked, at x, as they sound: stepping
// up or down to the tonic, in gold, neutral, for they only show the way.
func (g *Game) addWayHome(notes []notation.Note,
	x, headWidth float32) []notation.Note {
	for _, w := range g.wayNow(look.Seconds()) {
		// red and green, wrong and right, always win: where the way
		// passes a note of the answer, that note stays as it is
		if slices.ContainsFunc(notes, func(n notation.Note) bool {
			return n.Column == 1 && !n.Hidden && n.Midi == w.t.Midi
		}) {
			continue
		}
		// in the gold of the key that plays it: lighter for a tone
		// above the keys, darker for one below
		k := g.keyGold(w.t.Midi)
		n := g.noteOf(w.t)
		n.Column = 1
		n.Color = rl.Color{R: k.R, G: k.G, B: k.B,
			A: uint8(255 * w.alpha)}
		n.Glow = wayGlow(n.Color, w.glow)
		// drawn first, under the notes of the answer: red and green on
		// top
		notes = append(notation.SetColumn([]notation.Note{n}, x,
			headWidth), notes...)
	}
	return notes
}

// wayGlow is the halo of a note of the way home, in its colour c: there as
// long as the note shows, and brighter as it is struck (strike, 0 to 1).
// The halo of the lightest gold (a tone above the keys) is the deep gold,
// so the light note reads.
func wayGlow(c rl.Color, strike float32) notation.Glow {
	glow := rl.NewColor(c.R, c.G, c.B, 255)
	if glow == look.StarLight {
		glow = look.StarDeep
	}
	shown := float32(c.A) / 255
	glow.A = uint8(min(255, 255*shown*(0.45+0.4*strike)))
	return notation.Glow{Color: glow, Size: 1.2 + 0.4*strike}
}

// compareRoom is the room the notes set beside each other in a comparison
// add to the staff (see staffNotes).
func (g *Game) compareRoom() float32 {
	if g.chosen >= len(g.lesson.Choices) {
		return 0 // an answer left from a lesson with more choices
	}
	if g.style == drill.StyleTogether || !g.revealed() || g.chosen < 0 ||
		g.chosen == g.q.Choice || g.Engraver == nil {
		return 0
	}
	head := g.Engraver.GlyphWidth(notation.WholeNote)
	right := g.order()
	wrong := g.inOrder(g.shapeTones(g.chosen))
	room := float32(0)
	for i := range min(len(right), len(wrong)) {
		if wrong[i] == right[i] {
			continue
		}
		pair := [2]notation.Note{g.noteOf(right[i]), g.noteOf(wrong[i])}
		if b := g.Engraver.SetBeside(pair[:], 0, head); b > 0 {
			room += b + notation.StaffSpacesToPixels(0.4)
		}
	}
	return room
}

// glowNotes draws the glow of the notes that have one: those of the way
// home, and those that sound in the comparison.
func (g *Game) glowNotes(notes []notation.Note, staffY, headWidth float32) {
	g.lightCompared(notes, look.Seconds())
	for _, n := range notes {
		if n.Glow.Size > 0 {
			notation.DrawGlow(n, staffY, headWidth, n.Glow)
		}
	}
}

// lightCompared gives the notes that sound now in the comparison a glow,
// each in its own colour: the right ones green, yours red, the black root
// grey.
func (g *Game) lightCompared(notes []notation.Note, now float64) {
	if g.compare == nil || g.chosen < 0 {
		return
	}
	right := g.order()
	wrong := g.inOrder(g.shapeTones(g.chosen))
	for _, part := range g.compare {
		tones := right
		if part.Yours {
			tones = wrong
		}
		for i, t := range tones {
			if i < part.First {
				continue
			}
			at := part.At
			if g.style != drill.StyleTogether {
				at += float64(i-part.First) * g.traits.ToneGap
			}
			since := now - at
			if since < 0 || since > quiz.RingTime {
				continue
			}
			// a quick rise, then it fades as the tone dies away
			a := float32(min(since/0.06, 1) *
				(1 - since/quiz.RingTime))
			pos := g.pos(t.Diatonic)
			for j, n := range notes {
				if n.Pos != pos || n.Midi != t.Midi ||
					g.style != drill.StyleTogether &&
						n.Column != i {
					continue
				}
				// the glow is the note's own colour: green,
				// red, or for the black root a grey shade
				c := n.Color
				if n.Given {
					c = look.SoftInk
				}
				c.A = uint8(200 * a)
				notes[j].Glow = notation.Glow{Color: c,
					Size: 1.3}
			}
		}
	}
}
