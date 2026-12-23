package game

import (
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"gehoer/internal/voice"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The piano's keys: the names written on them, and when a tone may light
// one. Which are lit, and which one a point is on: internal/piano.

// keyAt is the key under a point of the canvas; -1 when there is none.
func (g *Game) keyAt(pt rl.Vector2) int {
	w, h := g.piano.surface.Size()
	return piano.KeyAt(pt, g.pianoRect(), w, h)
}

// keyPictures are the names on the keys, white on clear, each drawn once
// and kept. A piano with its names showing is drawn again for every frame
// a key moves, and asks for twelve names or more each time: what is kept
// is found again without making anything new.
type keyPictures struct {
	// answer is the name pressed into the answer's key, answerFor whose
	// name it is. Only the last is kept
	answer    rl.RenderTexture2D
	answerFor string
	// labels are the other keys' names, across, and single letters
	labels map[label]rl.RenderTexture2D
	// stacks are the black keys' names, letter under letter
	stacks map[string][]rl.RenderTexture2D
	// capital is capitalOf with its first letter a capital
	capital, capitalOf string
}

// A label says what a kept picture shows: a name, in the language shown,
// and how many of its letters are drawn, -1 for all. It is the key of a
// map, and being a struct it costs nothing to make; a string put together
// of the two would be new garbage each time.
type label struct {
	name string
	upTo int
}

// keyName is the name of the hidden tone to press into its key, and how
// far it has come in (0 to 1); "" when there is none. It comes on the
// key the very frame the key turns green: the same test as keyColor.
func (g *Game) keyName() (string, float32) {
	b := &g.bonus
	if !g.bonusShown() || len(b.names) == 0 ||
		sayToneName && b.namedAt == 0 {
		return "", 0
	}
	// asked every frame, so the last one is kept
	k := &g.piano.names
	if name := g.Tr(b.names[0]); name != k.capitalOf {
		k.capital, k.capitalOf = voice.Capital(name), name
	}
	return k.capital, 1
}

// bonusShown reports whether the bonus round is over and its keys show
// the answer, green and red.
func (g *Game) bonusShown() bool {
	return g.answered && g.bonus.state != bonusPending &&
		g.bonus.state != bonusNone && len(g.q.tones) > 0
}

// drawName is a new picture with room for all of name, white on clear, to
// lay on a key; only shown, the letters it begins with, are drawn.
func (g *Game) drawName(name, shown string) rl.RenderTexture2D {
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.ButtonFont, name, size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	// white, so the soft edges stay white
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0))
	rl.DrawTextEx(g.ButtonFont, shown, rl.NewVector2(8, 4), size, 0,
		rl.White)
	rl.EndTextureMode()
	return t
}

// nameTexture is the answer's name.
func (g *Game) nameTexture(name string) rl.RenderTexture2D {
	k := &g.piano.names
	if k.answerFor == name && k.answer.ID != 0 {
		return k.answer
	}
	if k.answer.ID != 0 {
		rl.UnloadRenderTexture(k.answer)
	}
	k.answer, k.answerFor = g.drawName(name, name), name
	return k.answer
}

// labelTexture is a key's name as the answer's is written
// (nameTexture): across, its first letter a capital, white on clear,
// drawn once: all its letters, or (upTo ≥ 0) only the first upTo, in
// the same places, to fill the ones typed.
func (g *Game) labelTexture(name string, upTo int) rl.RenderTexture2D {
	k := &g.piano.names
	l := label{g.Tr(name), upTo}
	if t, ok := k.labels[l]; ok {
		return t
	}
	if k.labels == nil {
		k.labels = map[label]rl.RenderTexture2D{}
	}
	whole := voice.Capital(l.name)
	shown := whole
	if r := []rune(whole); upTo >= 0 && upTo < len(r) {
		shown = string(r[:upTo])
	}
	t := g.drawName(whole, shown)
	k.labels[l] = t
	return t
}

// stackTextures are the letters of a name in the language shown, as every
// black key's name stands: capitals, one under the other.
func (g *Game) stackTextures(name string) []rl.RenderTexture2D {
	k := &g.piano.names
	if s, ok := k.stacks[name]; ok {
		return s
	}
	if k.stacks == nil {
		k.stacks = map[string][]rl.RenderTexture2D{}
	}
	var s []rl.RenderTexture2D
	for _, r := range strings.ToUpper(name) {
		s = append(s, g.labelTexture(string(r), -1))
	}
	k.stacks[name] = s
	return s
}

// keyLetters is the Game as the piano's Lettering: the same value under
// a type of its own, so the methods the piano calls do not show on
// Game. (*keyLetters)(g) turns a *Game into one, at no cost.
type keyLetters Game

// Answer is the answer's name across, for a white key, and on a black
// key as every black key's name stands: capitals, one under the other.
func (l *keyLetters) Answer(name string) (rl.RenderTexture2D,
	[]rl.RenderTexture2D) {
	g := (*Game)(l)
	return g.nameTexture(name), g.stackTextures(name)
}

// Key is the name of the pitch class pc, as the answer's is written,
// and the letters typed so far of it, if it begins with them, filled.
func (l *keyLetters) Key(pc int) piano.Letters {
	g := (*Game)(l)
	name := g.Tongue.PitchName(pc)
	n := g.typedOf(name)
	if isBlack(pc) {
		return piano.Letters{Capitals: g.stackTextures(g.Tr(name)),
			Typed: n}
	}
	ls := piano.Letters{Across: g.labelTexture(name, -1)}
	if n > 0 {
		ls.Filled = g.labelTexture(name, n)
	}
	return ls
}

// keyNamesShown tells whether the keys show their names, where a key is
// an answer: unless they are turned off in the settings, while the
// hidden tone can still be named for a star, and in tonetrinn while the
// degree is asked for. On the phone too, where they are tapped. Once
// the round is over they all go at once, and only the answer's key
// keeps its name (keyName).
func (g *Game) keyNamesShown() bool {
	if g.Progress.KeyNamesOff || len(g.q.tones) == 0 {
		return false
	}
	if g.kind == drill.KindDegree {
		// a degree is not typed: a key bears its name only in colour
		return false
	}
	return g.answered && g.bonus.state == bonusPending
}

// typedOf is how many letters of the name have been typed, if what is
// typed so far is how the name begins; else 0.
func (g *Game) typedOf(name string) int {
	if g.bonus.state != bonusPending || g.bonus.typed == "" {
		return 0
	}
	t := []rune(strings.ToLower(g.bonus.typed))
	n := []rune(strings.ToLower(g.Tr(name)))
	if len(t) > len(n) || string(n[:len(t)]) != string(t) {
		return 0
	}
	return len(t)
}

// isBlack reports whether the pitch class pc is a black key.
func isBlack(pc int) bool {
	return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10
}

// ghostPlays reports whether the keys go down as the tones sound, as if
// someone played them: in the comparison, in «Lytt», and once the answer
// is known; never while it is asked, nor while the bonus waits.
func (g *Game) ghostPlays() bool {
	return g.compare != nil || g.mode == modeListen || g.revealed()
}

// light strikes the key of the tone ev and holds it down in gold until
// down: on the piano as shown, an octave up or down to bring it onto the
// keys, in a lighter gold for a tone above them and a darker for one below.
func (g *Game) light(ev event, down float64) {
	keys := g.pianoRange()
	shade := keys.Shade(ev.midi)
	if ev.low {
		// the cadence's bass, below the key's octave
		shade = piano.Below
	}
	g.piano.lights.Strike(piano.Stroke{Key: keys.Key(ev.midi),
		Shade: shade, Until: down, Open: ev.show}, look.Seconds())
}

// shadeGold is the gold of a key lit in the shade s: light above the keys,
// as high tones are, and dark below.
func shadeGold(s piano.Shade) rl.Color {
	switch s {
	case piano.Above:
		return look.StarLight
	case piano.Below:
		return look.StarDeep
	}
	return look.Star
}
