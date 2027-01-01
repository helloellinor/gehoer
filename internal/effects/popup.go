package effects

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Popup is a text shown for a moment: points just won, or a flash, words
// written letter by letter as the voice says them.
type Popup struct {
	Text   string
	X, Y   float32
	At     float64
	Size   float32
	Colour rl.Color
	// a flash: it stands still while it is written, in the title font
	Big bool
	// in the flash spot: written from X, Y is the top of its capitals.
	// Its Text may have several lines, with "\n" between them
	Slot bool
	// Wood is the front of the piano, when the words are burnt into it
	// (burn.go). They are then in the flash spot, and on one line. Hot
	// ones never cool
	Wood  rl.Rectangle
	Hot   bool
	Pitch float32 // from one line to the next
	Hold  float64 // at least so long it stands: while it is said
	Level int     // its mood (moods.go)
	// when it was made to fade, with the notes it named (Fade); 0: not
	Cut     float64
	letters []letter // Text, set when it was shown (lettersOf)
	lines   []extent // and its lines
}

// letter is one letter of a text: the letter, where it ends in the text's
// bytes, which line it is on, and how wide all before it on that line is,
// at the font's own size.
type letter struct {
	text string
	end  int
	line int
	left float32
}

// extent is how far a line reaches, at the font's own size: how far in its
// ink begins, and how wide it is.
type extent struct{ ink, wide float32 }

// lettersOf measures the letters of text in font f, and its lines. It is
// done once, as the text is shown: with no space between letters a text
// grows in step with its size, so one measure serves every size.
func lettersOf(f rl.Font, text string) ([]letter, []extent) {
	out := make([]letter, 0, utf8.RuneCountInString(text))
	var lines []extent
	from := 0 // where this line begins in the text
	for n, line := range strings.Split(text, "\n") {
		// no font is loaded in a test without a window. Measured as
		// written: a piece is no word to translate
		loaded := f.Texture.ID != 0
		var e extent
		if loaded {
			e.wide = kit.Measure(f, line, float32(f.BaseSize))
		}
		for start, r := range line {
			l := letter{line: n, text: string(r)}
			l.end = from + start + len(l.text)
			if loaded {
				l.left = kit.Measure(f, line[:start],
					float32(f.BaseSize))
				if start == 0 {
					info := rl.GetGlyphInfo(f, r)
					e.ink = float32(info.OffsetX)
				}
			}
			out = append(out, l)
		}
		lines = append(lines, e)
		from += len(line) + 1
	}
	return out, lines
}

// Points shows points just won, with their middle at mid, in the mood of
// their luck. They take the place of the ones before them, and stand still:
// there is no way to rise that is clear of the names and the piano.
func (s *Stage) Points(text string, mid rl.Vector2, size float32, at float64,
	level int, k *kit.Kit) {
	s.Popups = slices.DeleteFunc(s.Popups,
		func(p Popup) bool { return !p.Big })
	p := Popup{Text: text, X: mid.X, Y: mid.Y, At: at, Size: size,
		Colour: MoodInk(level, 0, 0), Level: level}
	p.letters, p.lines = lettersOf(k.DigitFont, text)
	s.Popups = append(s.Popups, p)
}

// Flash shows p as a flash, and keeps its centre for the sparks that go
// with it. One in the flash spot takes the place of the one before it.
func (s *Stage) Flash(p Popup, centre rl.Vector2, k *kit.Kit) {
	p.Big = true
	p.letters, p.lines = lettersOf(k.TitleFont, p.Text)
	if p.Slot {
		s.Popups = slices.DeleteFunc(s.Popups,
			func(q Popup) bool { return q.Slot })
	}
	if p.burnt() {
		s.burning.make(k.TitleFont, &p)
	}
	s.Popups = append(s.Popups, p)
	s.FlashCentre = centre
}

// burnt reports whether the words are burnt into the piano's wood.
func (p *Popup) burnt() bool { return p.Wood.Height > 0 }

// Hold keeps the flash just written standing at least d seconds: as long
// as the voice takes to say it, so it can be read along to the end.
func (s *Stage) Hold(d float64) {
	if n := len(s.Popups); n > 0 && s.Popups[n-1].Big {
		s.Popups[n-1].Hold = d
	}
}

// FlashCut is how long a flash takes to fade when the question it belongs
// to goes, together with its notes.
const FlashCut = 0.35

// Fade makes the flashes now standing fade.
func (s *Stage) Fade(now float64) {
	for i := range s.Popups {
		if p := &s.Popups[i]; p.Big && p.Cut == 0 {
			p.Cut = now
		}
	}
}

// typeRate is how many letters a second a flash is written at.
const typeRate = 26

// Written is when the flashes now standing are written out to their last
// letter, and a moment to see them whole; 0 if there is none.
func (s *Stage) Written() float64 {
	t := 0.0
	for _, p := range s.Popups {
		if p.Big && p.Cut == 0 {
			t = max(t, p.At+p.writing()+0.35)
		}
	}
	return t
}

// FlashesOver is when the last of the flashes now standing is gone; 0 if
// there is none.
func (s *Stage) FlashesOver() float64 {
	t := 0.0
	for _, p := range s.Popups {
		if p.Big && p.Cut == 0 {
			t = max(t, p.At+p.life())
		}
	}
	return t
}

// writing is how long the text takes to write, in seconds.
func (p *Popup) writing() float64 {
	return float64(utf8.RuneCountInString(p.Text)) / typeRate
}

// life is how long the text is shown, in seconds.
func (p *Popup) life() float64 {
	life := 0.9
	if p.Big {
		// written out letter by letter, then held a moment
		life = 1.1 + p.writing()
	}
	// it stands while it is said, and a moment after
	return max(life, p.Hold+0.5)
}

func (p *Popup) over(now float64) bool {
	return now-p.At > p.life() || p.Cut > 0 && now-p.Cut > FlashCut
}

// left is how much of the text is left as it goes, from 1 to 0. It fades out
// gently, eased at both ends, not in a straight line.
func (p *Popup) left(now float64) float64 {
	f := (now - p.At) / p.life()
	alpha := 1.0
	if f > 0.6 {
		alpha = 1 - easeInOut((f-0.6)/0.4)
	}
	if p.Cut > 0 {
		alpha *= 1 - easeInOut((now-p.Cut)/FlashCut)
	}
	return alpha
}

// draw draws the text as it is now; burn is the picture of what is burnt.
func (p *Popup) draw(k *kit.Kit, burn *burning, now float64) {
	t, alpha := now-p.At, p.left(now)
	if p.burnt() {
		p.drawBurnt(burn, k.TitleFont, t, alpha)
		return
	}
	size := p.Size
	c := p.Colour
	c.A = uint8(float64(c.A) * alpha)
	y := p.Y - size*look.TextScale()/2
	if p.Slot {
		y = p.Y - k.CapOffsetIn(k.TitleFont, size)
	}
	switch {
	case p.Big:
		// like a text generator: the letters come one after another;
		// the line stands where the whole of it will, so nothing moves
		font := k.TitleFont
		written := p.letters[:min(len(p.letters), int(t*typeRate)+1)]
		if p.Level >= 1 {
			p.drawLively(k, font, written, y, t, c)
			return
		}
		p.setLines(font, written, y, c)
		p.drawWord(k, font, size)
	case p.Level >= 1:
		// points in the mood of their luck
		p.drawLively(k, k.DigitFont, p.letters, y, t, c)
	default:
		k.CentredIn(k.DigitFont, p.Text, p.X, y, size, c)
	}
}

// lineX is where line n is drawn from. It hangs on the whole line, never on
// how much of it is written, so no letter moves as the next one comes.
func (p *Popup) lineX(f rl.Font, n int) float32 {
	return p.X - p.lines[n].from(p.Slot)*p.Size*look.TextScale()/
		float32(max(1, f.BaseSize))
}

// from is how far left of a popup's X the line is drawn from, at the font's
// own size: in the flash spot its ink begins at X, elsewhere X is its middle.
func (e extent) from(slot bool) float32 {
	if slot {
		return e.ink
	}
	return e.wide / 2
}

// word is what is drawn now, kept so that a frame makes no new one.
var word []piece

// setLines makes word of the letters written so far, a piece for each line.
func (p *Popup) setLines(f rl.Font, written []letter, y float32, c rl.Color) {
	word = word[:0]
	for len(written) > 0 {
		line, n := written[0].line, 1
		for n < len(written) && written[n].line == line {
			n++
		}
		start := written[0].end - len(written[0].text)
		y := y + float32(line)*p.Pitch
		word = append(word, piece{p.Text[start:written[n-1].end],
			p.lineX(f, line), y, y, c})
		written = written[n:]
	}
}

// drawWord draws word: a flash in FlashStyle, points always outlined.
func (p *Popup) drawWord(k *kit.Kit, font rl.Font, size float32) {
	height := size * look.TextScale()
	switch {
	case !p.Big:
		drawOutlined(font, word, size, DotOutlineOf(height))
	case FlashStyle == Plated && platable(word):
		drawPlated(k, font, word, size)
	default:
		drawOutlined(font, word, size, OutlineOf(height))
	}
}

// drawLively draws the letters written so far of a strong text, one by
// one, t seconds after it began, all the time at one size.
func (p *Popup) drawLively(k *kit.Kit, font rl.Font, written []letter,
	y float32, t float64, c rl.Color) {
	p.setLively(font, written, y, t, c)
	p.drawWord(k, font, p.Size)
}

// dance is how far up and down the letters of a strong flash go.
const dance = 5

// Inks are the boxes round the letters of a flash in the flash spot,
// wherever they dance, with their outline; in the wood they never do. It has
// none where no font is loaded, as in a test without a window.
func (p Popup) Inks(k *kit.Kit) []rl.Rectangle {
	f := k.TitleFont
	if f.Texture.ID == 0 {
		return nil
	}
	height := p.Size * look.TextScale()
	reach := OutlineOf(height)
	if p.burnt() {
		reach = 0
	}
	up := reach
	if p.Level >= 3 && !p.burnt() {
		up += dance
	}
	y := p.Y - k.CapOffsetIn(f, p.Size)
	letters, lines := lettersOf(f, p.Text)
	p.lines = lines
	out := make([]rl.Rectangle, 0, len(letters))
	for _, l := range letters {
		ink := kit.Written{Font: f, Text: l.text, Size: height,
			X: p.lineX(f, l.line) + l.left*height/
				float32(max(1, f.BaseSize)),
			Y: y + float32(l.line)*p.Pitch}.Ink()
		if ink.Width > 0 {
			out = append(out, rl.NewRectangle(ink.X-reach,
				ink.Y-up, ink.Width+2*reach, ink.Height+2*up))
		}
	}
	return out
}

// setLively makes word of the letters written so far, a piece for each. From
// level 3 a flash's dance, bobbing in a wave; at 4 each runs through the
// colours of the game too. They never grow: that was tiresome (2026-12-27).
// Points stand right by the score, and stand still.
func (p *Popup) setLively(font rl.Font, written []letter, y float32,
	t float64, c rl.Color) {
	scale := p.Size * look.TextScale() / float32(max(1, font.BaseSize))
	word = word[:0]
	for i, l := range written {
		x, y := p.lineX(font, l.line), y+float32(l.line)*p.Pitch
		dy := float32(0)
		if p.Big && p.Level >= 3 {
			dy = dance * float32(math.Sin(t*9-float64(i)*0.7))
		}
		ink, line := c, y
		if p.Level >= 4 {
			ink = MoodInk(p.Level, t, i)
			ink.A = c.A
			line += dy // its plate is its own, and dances with it
		}
		word = append(word, piece{l.text, x + l.left*scale, y + dy,
			line, ink})
	}
}

// easeInOut eases t from 0 to 1: slow at the start and the end.
func easeInOut(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}
