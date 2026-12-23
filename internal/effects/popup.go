package effects

import (
	"math"
	"slices"
	"unicode/utf8"

	"gehoer/internal/kit"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Popup is a text shown for a moment: points that rise, or a flash, words
// written letter by letter as the voice says them.
type Popup struct {
	Text   string
	X, Y   float32
	At     float64
	Size   float32
	Colour rl.Color
	// a flash: it stands still while it is written, in the title font
	Big bool
	// in the flash spot: written from X, Y is the top of its capitals
	Slot  bool
	Hold  float64 // at least so long it stands: while it is said
	Level int     // its mood (moods.go)
	// when it was made to fade, with the notes it named (Fade); 0: not
	Cut     float64
	letters []letter // Text, set when it was shown (lettersOf)
}

// letter is one letter of a text: the letter, where it ends in the text's
// bytes, and how wide all before it is, at the font's own size.
type letter struct {
	text string
	end  int
	left float32
}

// lettersOf measures the letters of text in font f. It is done once, as
// the text is shown: with no space between letters a text grows in step
// with its size, so one measure serves every size it is drawn at.
func lettersOf(f rl.Font, text string) []letter {
	out := make([]letter, 0, utf8.RuneCountInString(text))
	for start, r := range text {
		l := letter{end: start + utf8.RuneLen(r)}
		l.text = text[start:l.end]
		// no font is loaded in a test without a window. Measured as
		// written: a piece is no word to translate
		if f.Texture.ID != 0 {
			l.left = kit.Measure(f, text[:start],
				float32(f.BaseSize))
		}
		out = append(out, l)
	}
	return out
}

// Rise lets points rise from a point, in the mood of their luck.
func (s *Stage) Rise(text string, from rl.Vector2, at float64, level int,
	k *kit.Kit) {
	s.Popups = append(s.Popups, Popup{Text: text, X: from.X, Y: from.Y,
		At: at, Size: moodSize(level), Colour: MoodInk(level, 0, 0),
		Level: level, letters: lettersOf(k.DigitFont, text)})
}

// Flash shows p as a flash, and keeps its centre for the sparks that go
// with it. One in the flash spot takes the place of the one before it.
func (s *Stage) Flash(p Popup, centre rl.Vector2, k *kit.Kit) {
	p.Big = true
	p.letters = lettersOf(k.TitleFont, p.Text)
	if p.Slot {
		s.Popups = slices.DeleteFunc(s.Popups,
			func(q Popup) bool { return q.Slot })
	}
	s.Popups = append(s.Popups, p)
	s.FlashCentre = centre
}

// Hold keeps the flash just written standing at least d seconds: as long
// as the voice takes to say it, so it can be read along to the end.
func (s *Stage) Hold(d float64) {
	if n := len(s.Popups); n > 0 && s.Popups[n-1].Big {
		s.Popups[n-1].Hold = d
	}
}

// flashCut is how long a flash takes to fade when the question it belongs
// to goes, together with its notes.
const flashCut = 0.35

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
	return now-p.At > p.life() || p.Cut > 0 && now-p.Cut > flashCut
}

// draw draws the text as it is now.
func (p *Popup) draw(k *kit.Kit, now float64) {
	t := now - p.At
	f := float32(t / p.life())
	size, rise := p.Size, 90*f
	if p.Big {
		rise = 0 // it stands still while it is written
	}
	// it fades out gently, eased at both ends, not in a straight line
	alpha := 1.0
	if f > 0.6 {
		alpha = 1 - easeInOut((float64(f)-0.6)/0.4)
	}
	if p.Cut > 0 {
		alpha *= 1 - easeInOut((now-p.Cut)/flashCut)
	}
	c, edge := p.Colour, look.EdgeOf(p.Colour)
	c.A = uint8(float64(c.A) * alpha)
	y := p.Y - rise - size*look.TextScale()/2
	if p.Slot {
		y = p.Y - k.CapOffsetIn(k.TitleFont, size)
	}
	// the edge makes the text stand out over the staff and the buttons;
	// drawn four times over itself, the edge would stay when the text is
	// nearly gone: each a share, so the four together are as faint as it
	edge.A = uint8(255 * (1 - math.Pow(1-float64(c.A)/255, 0.25)))
	switch {
	case p.Big:
		// like a text generator: the letters come one after another;
		// the line stands where the whole of it will, so nothing moves
		font := k.TitleFont
		x := p.X - k.WidthIn(font, p.Text, size)/2
		if p.Slot {
			x = p.X - k.InkLeft(font, p.Text, size)
		}
		written := p.letters[:min(len(p.letters), int(t*typeRate)+1)]
		if p.Level >= 1 {
			p.drawLively(font, written, x, y, t, c, edge)
			return
		}
		shown := ""
		if n := len(written); n > 0 {
			shown = p.Text[:written[n-1].end]
		}
		for _, d := range edgeSteps {
			kit.DrawLetters(font, shown, x+d[0], y+d[1], size, edge)
		}
		kit.DrawLetters(font, shown, x, y, size, c)
	case p.Level >= 1:
		// points in the mood of their luck, rising
		font := k.DigitFont
		x := p.X - k.WidthIn(font, p.Text, size)/2
		p.drawLively(font, p.letters, x, y, t, c, edge)
	default:
		k.CentredIn(k.DigitFont, p.Text, p.X, y, size, c)
	}
}

// edgeSteps are the steps to each side a text's light edge is drawn at.
var edgeSteps = [4][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}}

// Edged writes a word at x, y in the colour c, its edge first
// (look.EdgeOf), so many units thick: write is called for each time the
// word is drawn.
func Edged(x, y, thick float32, c rl.Color,
	write func(x, y float32, c rl.Color)) {
	k := thick / 3 // of a flash's edge
	for _, d := range edgeSteps {
		write(x+d[0]*k, y+d[1]*k, look.EdgeOf(c))
	}
	write(x, y, c)
}

// drawLively draws the letters written so far of a strong text, one by
// one, t seconds after it began. Level 1 swells softly, 2 beats once, as
// the last letter lands;
// 3 dances too, the letters bobbing in a wave; 4 does both and each
// letter runs through the colours of the game.
func (p *Popup) drawLively(font rl.Font, written []letter, x, y float32,
	t float64, c, edge rl.Color) {
	// the beat: a swell when the word is written out whole
	size := p.Size * Swell(t-p.writing(), MoodBeat(p.Level))
	scale := size * look.TextScale() / float32(font.BaseSize)
	for i, l := range written {
		dy := float32(0)
		if p.Level >= 3 {
			dy = 5 * float32(math.Sin(t*9-float64(i)*0.7))
		}
		ink := c
		if p.Level >= 4 {
			a, b := c.A, edge.A
			ink = MoodInk(p.Level, t, i)
			edge = look.EdgeOf(ink)
			ink.A, edge.A = a, b
		}
		lx, ly := x+l.left*scale, y+dy-(size-p.Size)*0.6
		for _, d := range edgeSteps {
			kit.DrawLetters(font, l.text, lx+d[0], ly+d[1], size,
				edge)
		}
		kit.DrawLetters(font, l.text, lx, ly, size, ink)
	}
}

// easeInOut eases t from 0 to 1: slow at the start and the end.
func easeInOut(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}
