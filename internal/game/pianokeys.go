package game

import (
	"fmt"
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/piano"
	"math"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The piano's keys: which one a point is on, the names written on
// them, and which are lit.

// keyAt is the key under a point of the canvas, found by casting a ray
// from the camera through it into the model; -1 when there is none.
func (g *Game) keyAt(pt rl.Vector2) int {
	r := g.pianoRect()
	w, h := g.piano.surface.Size()
	if w == 0 || !rl.CheckCollisionPointRec(pt, r) {
		return -1
	}
	u := (pt.X - r.X) / r.Width * float32(w)
	v := (pt.Y - r.Y) / r.Height * float32(h)
	aspect := float32(w) / float32(h)
	ray := rl.GetScreenToWorldRayEx(rl.NewVector2(u, v),
		piano.Camera(aspect), w, h)
	best, bestDist := -1, float32(math.MaxFloat32)
	for _, k := range piano.OctaveKeys[piano.Octaves(aspect)] {
		box := rl.NewBoundingBox(rl.NewVector3(k.X0, k.Y0, k.Z0),
			rl.NewVector3(k.X1, k.Y1, k.Z1))
		hit := rl.GetRayCollisionBox(ray, box)
		if hit.Hit && hit.Distance < bestDist {
			best, bestDist = k.Pitch, hit.Distance
		}
	}
	return best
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
	name := []rune(g.Tr(b.names[0]))
	name[0] = unicode.ToUpper(name[0]) // a capital, as on a key
	return string(name), 1
}

// bonusShown reports whether the bonus round is over and its keys show
// the answer, green and red.
func (g *Game) bonusShown() bool {
	return g.answered && g.bonus.state != bonusPending &&
		g.bonus.state != bonusNone && len(g.q.tones) > 0
}

// nameTexture is the name drawn once, white on clear, to lay on a key.
func (g *Game) nameTexture(name string) rl.RenderTexture2D {
	p := &g.piano
	if p.nameFor == name && p.nameTex.ID != 0 {
		return p.nameTex
	}
	if p.nameTex.ID != 0 {
		rl.UnloadRenderTexture(p.nameTex)
	}
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.ButtonFont, name, size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	// white, so the soft edges stay white
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0))
	rl.DrawTextEx(g.ButtonFont, name, rl.NewVector2(8, 4), size, 0,
		rl.White)
	rl.EndTextureMode()
	p.nameTex, p.nameFor = t, name
	return t
}

// labelTexture is a key's name as the answer's is written
// (nameTexture): across, its first letter a capital, white on clear,
// drawn once: all its letters, or (upTo ≥ 0) only the first upTo, in
// the same places, to fill the ones typed.
func (g *Game) labelTexture(name string, upTo int) rl.RenderTexture2D {
	p := &g.piano
	letters := []rune(g.Tr(name))
	letters[0] = unicode.ToUpper(letters[0])
	key := fmt.Sprint(string(letters), "/", upTo)
	if t, ok := p.upright[key]; ok {
		return t
	}
	if p.upright == nil {
		p.upright = map[string]rl.RenderTexture2D{}
	}
	const size = 128 // the font's own size: sharp
	m := rl.MeasureTextEx(g.ButtonFont, string(letters), size, 0)
	t := rl.LoadRenderTexture(int32(m.X)+16, int32(m.Y)+8)
	rl.SetTextureFilter(t.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(t)
	// white, so the soft edges stay white
	rl.ClearBackground(rl.NewColor(255, 255, 255, 0))
	shown := letters
	if upTo >= 0 && upTo < len(letters) {
		shown = letters[:upTo]
	}
	rl.DrawTextEx(g.ButtonFont, string(shown), rl.NewVector2(8, 4),
		size, 0, rl.White)
	rl.EndTextureMode()
	p.upright[key] = t
	return t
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
	across := g.nameTexture(name)
	var capitals []rl.RenderTexture2D
	for _, r := range strings.ToUpper(name) {
		capitals = append(capitals, g.labelTexture(string(r), -1))
	}
	return across, capitals
}

// Key is the name of the pitch class pc, as the answer's is written,
// and the letters typed so far of it, if it begins with them, filled.
func (l *keyLetters) Key(pc int) piano.Letters {
	g := (*Game)(l)
	var ls piano.Letters
	name := g.Tongue.PitchName(pc)
	if isBlack(pc) {
		for _, r := range strings.ToUpper(g.Tr(name)) {
			ls.Capitals = append(ls.Capitals,
				g.labelTexture(string(r), -1))
		}
		ls.Typed = g.typedOf(name)
		return ls
	}
	ls.Across = g.labelTexture(name, -1)
	if n := g.typedOf(name); n > 0 {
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
	t := []rune(strings.ToLower(g.bonus.typed))
	n := []rune(strings.ToLower(g.Tr(name)))
	if g.bonus.state != bonusPending || len(t) == 0 || len(t) > len(n) ||
		string(n[:len(t)]) != string(t) {
		return 0
	}
	return len(t)
}

// isBlack reports whether the pitch class pc is a black key.
func isBlack(pc int) bool {
	return pc == 1 || pc == 3 || pc == 6 || pc == 8 || pc == 10
}

// lit reports whether key p is held down in gold now, with its name: a
// tone of the comparison after a wrong answer, or of the shape played in
// «Lytt», for as long as its shape rings.
func (g *Game) lit(p int, now float64) bool {
	return (g.ghostPlays() || g.piano.openly[p]) &&
		now < g.piano.litUntil[p]
}

// ghostPlays reports whether the keys go down as the tones sound, as if
// someone played them: in the comparison, in «Lytt», and once the answer
// is known; never while it is asked, nor while the bonus waits.
func (g *Game) ghostPlays() bool {
	return g.compare != nil || g.mode == modeListen || g.revealed()
}

const (
	// between two strokes on one key, when both tones came at once
	againGap  = 0.22
	againLift = 0.08 // how long the key is up between them
)

// keyOf is the key a tone is played on: by octaves onto the keys shown,
// as light lays it.
func (g *Game) keyOf(midi int) int {
	lo, hi := g.pianoRange()
	for midi < lo {
		midi += 12
	}
	for midi > hi {
		midi -= 12
	}
	return midi - g.pianoLow()
}

// light strikes the key of midi and holds it down in gold until down: on
// the piano as shown, an octave up or down to bring it onto the keys, in
// a lighter gold for a tone above them and a darker for one below.
func (g *Game) light(midi int, down float64) {
	tone := midi
	lo, hi := g.pianoRange()
	for midi < lo {
		midi += 12
	}
	for midi > hi {
		midi -= 12
	}
	p := midi - g.pianoLow()
	if p >= 0 && p < len(g.piano.openly) {
		g.piano.openly[p] = g.piano.openNext
	}
	if p < 0 || p >= len(g.piano.litUntil) {
		return
	}
	pk := &g.piano
	now := look.Seconds()
	at := now
	if pk.openNext && now < pk.litUntil[p] && pk.againAt[p] == 0 {
		// a cadence's tone held over into the next chord, or doubled in
		// it: the key stays down, it does not bounce
		pk.litUntil[p] = max(pk.litUntil[p], down)
		return
	}
	pk.againAt[p] = 0
	pk.shadeBefore[p] = pk.shade[p]
	if now < pk.litUntil[p] {
		// still down from a tone before: the ghost player lets it up
		// and strikes it again, a moment later when both came at once
		at = max(now, pk.litAt[p]+againGap)
		pk.againAt[p] = at
	} else {
		pk.litAt[p] = now
	}
	pk.shadeAt[p] = at
	switch {
	case pk.lowNext:
		pk.shade[p] = -1 // the cadence's bass, below the key's octave
	case tone > midi:
		pk.shade[p] = 1
	case tone < midi:
		pk.shade[p] = -1
	default:
		pk.shade[p] = 0
	}
	pk.litUntil[p] = max(down, at+againLift+0.1)
}
