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
	// in the flash spot: written from X, Y is the top of its capitals.
	// Its Text may have several lines, with "\n" between them
	Slot bool
	// Centred: in the flash spot X is the middle of each line, not where
	// its ink begins
	Centred bool
	Pitch   float32 // from one line to the next
	// Most is how much larger the words may swell and still be in their
	// room; 0 is as much as their mood would have it
	Most  float32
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
// grows in step with its size, so one measure serves every size it is
// drawn at.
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

// Rise lets points rise from a point, in the mood of their luck.
func (s *Stage) Rise(text string, from rl.Vector2, at float64, level int,
	k *kit.Kit) {
	p := Popup{Text: text, X: from.X, Y: from.Y, At: at,
		Size: moodSize(level), Colour: MoodInk(level, 0, 0),
		Level: level}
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
	c := p.Colour
	c.A = uint8(float64(c.A) * alpha)
	y := p.Y - rise - size*look.TextScale()/2
	if p.Slot {
		y = p.Y - k.CapOffsetIn(k.TitleFont, size)
	}
	// a light edge, so the text stands out over the staff and the buttons
	edge := look.Background
	// drawn four times over itself, the edge would stay when the text is
	// nearly gone: each a share, so the four together are as faint as it
	edge.A = uint8(255 * (1 - math.Pow(1-float64(c.A)/255, 0.25)))
	switch {
	case p.Big:
		// like a text generator: the letters come one after another;
		// the line stands where the whole of it will, so nothing moves
		font := k.TitleFont
		written := p.letters[:min(len(p.letters), int(t*typeRate)+1)]
		if p.Level >= 1 {
			p.drawLively(font, written, y, t, c, edge)
			return
		}
		p.drawPlain(font, written, y, c, edge)
	case p.Level >= 1:
		// points in the mood of their luck, rising
		p.drawLively(k.DigitFont, p.letters, y, t, c, edge)
	default:
		k.CentredIn(k.DigitFont, p.Text, p.X, y, size, c)
	}
}

// lineX is where line n is drawn from, at a size that is scale times the
// font's own. It hangs on the whole line, never on how much of it is
// written, so no letter moves as the next one comes.
func (p *Popup) lineX(n int, scale float32) float32 {
	if p.Slot && !p.Centred {
		return p.X - p.lines[n].ink*scale
	}
	return p.X - p.lines[n].wide*scale/2
}

// drawPlain draws the letters written so far, a line at a time.
func (p *Popup) drawPlain(font rl.Font, written []letter, y float32,
	c, edge rl.Color) {
	scale := p.Size * look.TextScale() / float32(font.BaseSize)
	for len(written) > 0 {
		line, n := written[0].line, 1
		for n < len(written) && written[n].line == line {
			n++
		}
		start := written[0].end - len(written[0].text)
		shown := p.Text[start:written[n-1].end]
		written = written[n:]

		x, y := p.lineX(line, scale), y+float32(line)*p.Pitch
		for _, d := range edgeSteps {
			kit.DrawLetters(font, shown, x+d[0], y+d[1], p.Size,
				edge)
		}
		kit.DrawLetters(font, shown, x, y, p.Size, c)
	}
}

// edgeSteps are the steps to each side a text's light edge is drawn at.
var edgeSteps = [4][2]float32{{-3, 0}, {3, 0}, {0, -3}, {0, 3}}

// drawLively draws the letters written so far of a strong text, one by
// one, t seconds after it began. Level 1 swells softly, 2 beats once, as
// the last letter lands;
// 3 dances too, the letters bobbing in a wave; 4 does both and each
// letter runs through the colours of the game.
func (p *Popup) drawLively(font rl.Font, written []letter, y float32,
	t float64, c, edge rl.Color) {
	// the beat: a swell when the word is written out whole
	swell := Swell(t-p.writing(), MoodBeat(p.Level))
	if p.Most > 0 {
		swell = min(swell, max(1, p.Most))
	}
	size := p.Size * swell
	scale := size * look.TextScale() / float32(font.BaseSize)
	// it grows from where it begins, or centred from the middle
	from := scale / swell
	if p.Centred {
		from = scale
	}
	for i, l := range written {
		x, y := p.lineX(l.line, from), y+float32(l.line)*p.Pitch
		dy := float32(0)
		if p.Level >= 3 {
			dy = 5 * float32(math.Sin(t*9-float64(i)*0.7))
		}
		ink := c
		if p.Level >= 4 {
			ink = MoodInk(p.Level, t, i)
			ink.A = c.A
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
