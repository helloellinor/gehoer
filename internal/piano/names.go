package piano

import (
	"strings"

	"gehoer/internal/localization"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Names is the Lettering of the game: the names of the tones, in the
// language and the font it is given (Set), white on clear, each drawn
// once and kept. A piano with its names showing is drawn again for every
// frame a key moves, and asks for twelve names or more each time: what is
// kept is found again without making anything new.
type Names struct {
	font   rl.Font
	tongue *localization.Language
	typed  string // what is typed so far of a name; "" for nothing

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

// Set says how the names are written from now on, and what is typed so far
// of one; "" when no name is being typed.
func (n *Names) Set(font rl.Font, l *localization.Language, typed string) {
	n.font, n.tongue, n.typed = font, l, typed
}

// Written is a name as it stands on a key across, in the language l: its
// first letter a capital. It is asked every frame, so the last is kept.
func (n *Names) Written(name string, l *localization.Language) string {
	if name = l.Tr(name); name != n.capitalOf {
		n.capital, n.capitalOf = localization.Capital(name), name
	}
	return n.capital
}

// Answer is the answer's name across, for a white key, and on a black
// key as every black key's name stands: capitals, one under the other.
func (n *Names) Answer(name string) (rl.RenderTexture2D,
	[]rl.RenderTexture2D) {
	if n.answerFor != name || n.answer.ID == 0 {
		if n.answer.ID != 0 {
			rl.UnloadRenderTexture(n.answer)
		}
		n.answer, n.answerFor = n.draw(name, name), name
	}
	return n.answer, n.stack(name)
}

// Key is the name of the pitch class pc, as the answer's is written,
// and the letters typed so far of it, if it begins with them, filled.
func (n *Names) Key(pc int) Letters {
	name := n.tongue.Tr(n.tongue.PitchName(pc))
	typed := typedOf(name, n.typed)
	if isBlack(pc) {
		return Letters{Capitals: n.stack(name), Typed: typed}
	}
	ls := Letters{Across: n.label(name, -1)}
	if typed > 0 {
		ls.Filled = n.label(name, typed)
	}
	return ls
}

// draw is a new picture with room for all of name, white on clear, to lay
// on a key; only shown, the letters it begins with, are drawn.
func (n *Names) draw(name, shown string) rl.RenderTexture2D {
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(n.font, name, size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	// white, so the soft edges stay white
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0))
	rl.DrawTextEx(n.font, shown, rl.NewVector2(8, 4), size, 0, rl.White)
	rl.EndTextureMode()
	return t
}

// label is a name in the language shown as the answer's is written:
// across, its first letter a capital, drawn once: all its letters, or
// (upTo ≥ 0) only the first upTo, in the same places, to fill the ones
// typed.
func (n *Names) label(name string, upTo int) rl.RenderTexture2D {
	l := label{name, upTo}
	if t, ok := n.labels[l]; ok {
		return t
	}
	if n.labels == nil {
		n.labels = map[label]rl.RenderTexture2D{}
	}
	whole := localization.Capital(name)
	shown := whole
	if r := []rune(whole); upTo >= 0 && upTo < len(r) {
		shown = string(r[:upTo])
	}
	t := n.draw(whole, shown)
	n.labels[l] = t
	return t
}

// stack is the letters of a name in the language shown, as every black
// key's name stands: capitals, one under the other.
func (n *Names) stack(name string) []rl.RenderTexture2D {
	if s, ok := n.stacks[name]; ok {
		return s
	}
	if n.stacks == nil {
		n.stacks = map[string][]rl.RenderTexture2D{}
	}
	var s []rl.RenderTexture2D
	for _, r := range strings.ToUpper(name) {
		// as it is: a letter alone could be a tone's name (French «d»)
		s = append(s, n.label(string(r), -1))
	}
	n.stacks[name] = s
	return s
}

// typedOf is how many letters of the name have been typed, if what is
// typed so far is how the name begins; else 0.
func typedOf(name, typed string) int {
	if typed == "" {
		return 0
	}
	// «re» is typed for «ré» where the keyboard has no é
	t := []rune(localization.Plain(strings.ToLower(typed)))
	n := []rune(localization.Plain(strings.ToLower(name)))
	if len(t) > len(n) || string(n[:len(t)]) != string(t) {
		return 0
	}
	return len(t)
}

// isBlack reports whether the pitch class pc is a black key.
func isBlack(pc int) bool {
	return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10
}
