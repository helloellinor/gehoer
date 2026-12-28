package rhythm

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/material"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How the rhythm screen is drawn: the pads, the strip with the bar and
// the player's strokes, and the preview for screenshots. Where things
// lie on the screen (rhythmParts) is in round.go.

// Draw draws the rhythm screen.
func (p *Page) Draw() {
	r := &p.round
	now := p.heard(look.Seconds() + pictureLead)
	title := "Fri øving"
	if r.cardID != "" {
		title = "Gjentaking"
	} else if r.p >= 0 {
		title = p.Programs[r.p].Lessons[r.n].Title
	}
	p.DrawPageHeader(title)
	strip, tap, again, next := p.rhythmParts()
	p.drawRhythmStrip(strip, now)

	// the pads: down a moment with each stroke; off while it sounds
	live := r.state == rhythmWaits
	fill, ink := look.ButtonFill, look.Ink
	if !live {
		fill, ink = look.OffFill, look.Faint
	}
	// Finn feilen: a button under each cell; answered, the cell
	// swapped is green, and the one tapped red when it was another
	for i, b := range p.cellButtons() {
		if r.step != drill.StepCorrect {
			break
		}
		switch {
		case r.state == rhythmDone && i == r.changed:
			control.Draw(p, b, look.Right, look.OnRight, false)
		case r.state == rhythmDone && i == r.chosen:
			control.Draw(p, b, look.Wrong, look.OnWrong, false)
		default:
			control.Draw(p, b, fill, ink, live)
		}
	}
	if r.step != drill.StepCorrect {
		p.drawPads(tap, now, fill, ink)
	}
	if r.state == rhythmPlays {
		control.Draw(p, again, look.OffFill, look.Faint, false)
	} else {
		control.Draw(p, again, look.ButtonFill, look.Ink, true)
	}
	if r.state == rhythmDone {
		if r.total > 0 && r.asked >= r.total {
			next.Label = "Ferdig"
		}
		control.Draw(p, next, look.MainFill, look.OnMain, true)
	} else {
		control.Draw(p, next, look.OffFill, look.Faint, false)
	}
	p.drawTempo()
}

// drawPads draws the pads to strike: down a moment with each stroke. While
// a bar is counted in, the count stands on them in place of their names.
func (p *Page) drawPads(tap control.Button, now float64, fill,
	ink rl.Color) {
	r := &p.round
	beat, gone, counting := r.counting(now)
	pads, _ := p.rhythmPads(tap)
	for h := 0; h < r.hands(); h++ {
		pad := pads[h]
		pad.Corners = material.RoundCorners(pad.Rect, 0.25)
		down := now-r.downAt[h] < 0.08
		switch {
		case counting:
			pad.Label, pad.Key = "", ""
			control.Draw(p, pad, fill, ink, false)
			drawCount(pad.Rect, beat, gone)
		case r.state == rhythmWaits && down:
			material.DrawPuffy(pad.Rect, pad.Corners,
				look.HoverFill, true)
			pad.Rect.Y += material.Sink
			p.drawRhythmLabel(pad, ink)
		default:
			control.Draw(p, pad, fill, ink, false)
		}
	}
}

// drawCount draws a bar's four beats as balls in r: those that have been
// heard are filled, and the one just heard is a little larger. The first
// is the largest, as its click is the heavy one. When the last has had its
// time the pad comes alive: that is the one to strike on.
func drawCount(r rl.Rectangle, beat int, gone float64) {
	step := r.Width / (drill.RhythmBeats + 1)
	size := min(step*0.3, r.Height*0.2)
	for b := range drill.RhythmBeats {
		radius := size
		if opensBar(b) {
			radius *= 1.3
		}
		if b == beat {
			radius *= 1 + 0.25*float32(math.Exp(-6*gone))
		}
		material.DrawSugarBall(r.X+step*float32(b+1),
			r.Y+r.Height/2, radius, look.Star, b <= beat)
	}
}

// drawTempo draws the tempo between the two buttons: slower, the
// beats a minute, faster; a button that can go no further is off. The
// number is in the dot font, as every number the player can set.
func (p *Page) drawTempo() {
	slower, faster, label := p.rhythmTempo()
	bpm := p.rhythmBpm(p.round)
	p.drawTempoButton(slower, bpm > drill.RhythmBpmMin)
	p.drawTempoButton(faster, bpm < drill.RhythmBpmMax)
	word, wordX, numberX := p.placeTempo(label)
	// the word's capitals on the middle of the row, and the number on
	// their baseline
	mid := label.Y + label.Height/2
	f := p.ButtonFont
	capital := p.CapHeight(f, tempoSize)
	kit.DrawLetters(f, word, wordX, mid-capital/2-
		p.CapOffsetIn(f, tempoSize), tempoSize, look.Ink)
	up := (p.CapHeight(p.DigitFont, tempoDigits) - capital) / 2
	p.Digits(strconv.Itoa(int(math.Round(bpm))), numberX,
		p.DigitsTop(mid-up, tempoDigits), tempoDigits, look.Ink)
}

// The sizes of «Tempo» and of its number.
const tempoSize, tempoDigits = 24, 30

// placeTempo is «Tempo» with the space after it, and where it and its
// number begin, the two centred in label. There is always room for three
// digits, so nothing moves when the number goes from 96 to 100.
func (p *Page) placeTempo(label rl.Rectangle) (word string, wordX,
	numberX float32) {
	word, _, _ = strings.Cut(p.Tr("Tempo %d"), "%d")
	ts := look.TextScale()
	w := kit.Measure(p.ButtonFont, word, tempoSize*ts)
	number := kit.Measure(p.DigitFont, "100", tempoDigits*ts)
	wordX = label.X + (label.Width-w-number)/2
	return word, wordX, wordX + w
}

// drawTempoButton draws slower or faster: off at the end of the range.
func (p *Page) drawTempoButton(b control.Button, live bool) {
	if live {
		control.Draw(p, b, look.ButtonFill, look.Ink, true)
		return
	}
	control.Draw(p, b, look.OffFill, look.Faint, false)
}

// drawRhythmLabel writes a button's label on its middle.
func (p *Page) drawRhythmLabel(b control.Button, ink rl.Color) {
	const size = 24
	y := b.Rect.Y + (b.Rect.Height-size*look.TextScale())/2
	p.CentredIn(p.ButtonFont, p.Tr(b.Label), b.Rect.X+b.Rect.Width/2,
		y, size, ink)
}

// named reports whether the syllables are shown over the notes now:
// in the two steps with syllables always, in the reading step and in
// Finn feilen when the bar is answered.
func (r *round) named() bool {
	switch r.step {
	case drill.StepName, drill.StepReadNamed:
		return true
	case drill.StepRead, drill.StepCorrect:
		return r.state == rhythmDone || r.replay
	}
	return false
}

// rhythmRows is where the strip's rows lie: each hand's line of notes
// and, under it, the row of the player's strokes; and a staff space.
func (r *round) rhythmRows(s rl.Rectangle, bw float32) (line,
	taps [2]float32, sp float32) {
	if r.hands() == 1 {
		sp = min(s.Height*0.075, bw*0.14)
		line[drill.HandR] = s.Y + s.Height*0.5
		taps[drill.HandR] = s.Y + s.Height*0.8
		return
	}
	// small enough that the lower stems clear the upper strokes
	sp = min(s.Height*0.047, bw*0.14)
	line[drill.HandR] = s.Y + s.Height*0.36
	line[drill.HandL] = s.Y + s.Height*0.72
	for h := range line {
		taps[h] = line[h] + 2.6*sp
	}
	return
}

// barWidth is how wide the bar is with its time signature, in beats: with
// room after the last sixteenth, before the bar line.
const barWidth = drill.RhythmBeats + 0.8

// drawRhythmStrip draws the bar on a panel: each hand's notes on its
// line; the cursor, where in the bar the click is; a mark for each
// beat, lit as it sounds; the syllables when they are shown (named);
// and under each line the player's strokes, green where in time.
func (p *Page) drawRhythmStrip(s rl.Rectangle, now float64) {
	r := &p.round
	c := material.RoundCorners(s, 0.25)
	if look.Touch {
		c = look.Corners{control.PanelRound, control.PanelRound,
			control.PanelRound, control.PanelRound}
	}
	look.DrawShape(s, c, look.ButtonFill)
	if r.total > 0 {
		// how far the lesson has come, as the panel's bottom edge
		look.DrawBand(s, c, 10, 1, look.Shade(look.ButtonFill, 0.9))
		look.DrawBand(s, c, 10, float32(r.asked)/float32(r.total),
			look.Right)
	}
	in := float32(look.Pad)
	bw := (s.Width - 2*in) / barWidth
	x := func(beat float64) float32 {
		return s.X + in + (float32(beat)+0.75)*bw
	}
	line, taps, sp := r.rhythmRows(s, bw)
	dot := 0.8 * sp
	hands := r.hands()

	// the beat sounding now, and the cursor over the bar's notes
	sounding := -1
	if now >= r.first {
		// before the bar the click goes on towards it (nextCleanBeat)
		n := int(math.Floor((now - r.origin) / r.beat))
		sounding = (n%drill.RhythmBeats + drill.RhythmBeats) %
			drill.RhythmBeats
	}
	_, _, counting := r.counting(now)
	if r.state != rhythmDone && now >= r.at && !counting {
		at := math.Mod((now-r.at)/r.beat, drill.RhythmBeats)
		top := line[drill.HandR] - 4*sp
		cursor := rl.NewRectangle(x(at)-sp, top, 2*sp,
			taps[hands-1]+1.6*dot-top)
		look.DrawShape(cursor, material.RoundCorners(cursor, 1),
			look.Shade(look.ButtonFill, 0.9))
	}
	// tall marks before the bar begins
	markH := 1.2 * sp
	if r.state == rhythmPlays && !r.replay && (now < r.at || counting) {
		markH = 2.4 * sp
	}
	for h := 0; h < hands; h++ {
		for b := 0; b < drill.RhythmBeats; b++ {
			ink := look.Faint
			if sounding == b {
				ink = look.Ink
			}
			mark := rl.NewRectangle(x(float64(b))-1.5,
				taps[h]-markH/2, 3, markH)
			rl.DrawRectangleRec(mark, ink)
		}
		p.drawRhythmNotes(s, r.bars[h], x, line[h], sp)
	}
	if r.named() {
		p.drawRhythmNames(x, s.Y+in/2)
	}
	done := r.state == rhythmDone || r.replay
	for h := 0; h < hands; h++ {
		// Finn feilen has no strokes to set beside their targets
		if done && r.step != drill.StepCorrect {
			p.drawRhythmTargets(h, x, taps[h], dot)
		}
		p.drawRhythmTaps(h, x, taps[h], dot, done)
	}
}

// hands are the words for who strikes (drill.Weave): together, the right
// and the left.
var hands = map[string]string{"S": "Saman", "H": "Høgre", "V": "Venstre"}

// handLetter is the letter a hand's word begins with, in the language it is
// in: H, or R, or D.
func handLetter(word string) string {
	_, n := utf8.DecodeRuneInString(word)
	return word[:n]
}

// drawRhythmNames writes what is said at height y, each piece over
// the middle of its own note: one hand's syllables, or for two hands
// who strikes (weave).
func (p *Page) drawRhythmNames(x func(float64) float32, y float32) {
	r := &p.round
	if r.hands() == 2 {
		for _, st := range drill.Weave(r.onsets) {
			p.TextCentered(handLetter(p.Tr(hands[st.Who])), x(st.At),
				y, 20, look.Muted)
		}
		return
	}
	b := 0.0
	for _, c := range r.bars[drill.HandR] {
		for i, say := range drill.Cells[c].Syllables() {
			at := x(b + drill.Cells[c].Notes[i].At)
			p.TextCentered(say, at, y, 20, look.Muted)
		}
		b += float64(drill.Cells[c].Beats)
	}
}

// drawRhythmTaps draws hand h's strokes at y, where they fell on the
// click; judged, green in time and red out.
func (p *Page) drawRhythmTaps(h int, x func(float64) float32,
	y, dot float32, judged bool) {
	r := &p.round
	if _, any := r.firstTap(); !any {
		return
	}
	d := r.barStart() // the cursor's clock
	for i, t := range r.taps[h] {
		beat := (t - d) / r.beat
		ink := look.Star // yellow while you strike (Sak 174)
		if judged {
			ink = look.Wrong
			if i < len(r.hit[h]) && r.hit[h][i] {
				ink = look.Right
			}
		}
		if beat < drill.RhythmBeats+0.25 {
			p.rhythmBall(x(beat), y, dot, ink)
		}
	}
}

// drawRhythmTargets draws, faint under hand h's strokes once judged,
// where each should have come: a ring at its time. A stroke beside its
// ring was early or late. No words: they were feared to look odd
// (2026-12-18). How long a note lasts stands in the notes.
func (p *Page) drawRhythmTargets(h int, x func(float64) float32,
	y, dot float32) {
	r := &p.round
	ink := rl.Fade(look.Faint, 0.6)
	for _, o := range r.onsets[h] {
		at := rl.NewVector2(x(o), y)
		rl.DrawRing(at, dot*1.15, dot*1.15+2, 0, 360, 32, ink)
	}
}

// rhythmBall is a stroke's mark: a sugar ball in its colour (Sak 170).
func (p *Page) rhythmBall(cx, cy, radius float32, ink rl.Color) {
	material.DrawSugarBall(cx, cy, radius, ink, true)
}

// previewBars is a bar of each stage for Preview.
var previewBars = [][2][]int{
	{{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa}},
	{{drill.CellDotted, drill.CellTakada, drill.CellTaDa,
		drill.CellDotted}},
	{{drill.CellTiki, drill.CellTaTiki, drill.CellTikiTa, drill.CellTa}},
	{{drill.CellTaaKa, drill.CellTaa}},
	{{drill.CellTa, drill.CellPause, drill.CellTaka, drill.CellPause}},
	{{drill.CellTieTaka, drill.CellTieTaa}},
	{{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa},
		{drill.CellTa, drill.CellTaka, drill.CellTaka, drill.CellTa}},
	{{drill.CellTa, drill.CellKa, drill.CellTa, drill.CellTa},
		{drill.CellKa, drill.CellTa, drill.CellTa, drill.CellKa}},
	{{drill.CellTaka, drill.CellTa, drill.CellTaka, drill.CellTaka},
		{drill.CellTa, drill.CellTa, drill.CellTa, drill.CellTa}},
	{{drill.CellTaka, drill.CellTa, drill.CellTaa},
		{drill.CellTa, drill.CellTaka, drill.CellTa, drill.CellTaka}},
	{{drill.CellHemi, drill.CellDotted, drill.CellDotted},
		{drill.CellDotted, drill.CellDotted, drill.CellHemi}},
}

// Preview sets the round begun (Start) to a fixed bar of stage, for
// screenshots: asked, or answered with one stroke out of time. The
// click stands still.
func (p *Page) Preview(stage int, answered bool) {
	r := &p.round
	p.Track = nil // the picture's own clock
	r.bars = previewBars[stage]
	r.setLines()
	r.cues = nil
	r.origin = look.Seconds() + 1e6
	r.at, r.starts, r.first = r.origin, r.origin, r.origin
	r.state = rhythmWaits
	if r.step == drill.StepCorrect {
		if answered && r.changed >= 0 { // the cell after it tapped
			r.chosen = (r.changed + 1) % len(r.bars[drill.HandR])
			p.judgeRhythm()
		}
		return
	}
	if answered {
		// on the bar line: from now, a million seconds off it, the
		// bar was found a third of a beat away (barStart)
		t := r.at
		for h := 0; h < r.hands(); h++ {
			for i, o := range r.onsets[h] {
				if h == drill.HandR && i == 2 {
					o += 0.3 // one stroke late
				}
				r.taps[h] = append(r.taps[h], t+o*r.beat)
			}
		}
		p.judgeRhythm()
	}
}

// PreviewCount sets the round begun (Start) to a fixed bar of stage, while
// it is counted in: just after beat, from 0, or on the bar line itself
// when beat is RhythmBeats.
func (p *Page) PreviewCount(stage, beat int) {
	p.Preview(stage, false)
	r := &p.round
	r.origin = p.now() - (float64(beat)+0.1)*r.beat
	r.first, r.at, r.starts = r.origin, r.origin, r.origin+r.bar()
	r.counts = true
	if beat < drill.RhythmBeats {
		r.state = rhythmPlays
	}
}
