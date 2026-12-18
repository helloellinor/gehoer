package game

import (
	"gehoer/internal/look"
	"math"
	"os"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The sticker store. The shader that draws a sticker (puffFrag) works its
// glow out layer by layer for every pixel; drawn anew every frame, a
// screen of buttons kept the graphics card busy, and in the browser each
// sticker cost a round of calls besides. A sticker that stays the same is
// drawn by the shader once, onto a texture of its own, and after that the
// texture is laid down: one cheap quad.
//
// Only a sticker seen unchanged for some frames is stored: one that moves
// or changes colour (pressed, a pulse) would make a new texture every
// frame, so it is drawn by the shader as before.

// puffKey is everything that makes a sticker look as it does, but where.
type puffKey struct {
	w, h     float32
	c        look.Corners
	col      puffColours
	glow     rl.Color
	strength float32
	px       float32
}

type puffStored struct {
	tex  rl.RenderTexture2D
	used int // the frame it was last drawn in
}

const (
	puffSteady   = 3   // frames unchanged before a sticker is stored
	puffPerFrame = 6   // stored at most so many a frame: no long frame
	puffMax      = 120 // textures kept at most
	// puffBudget: in a browser, stickers are stored in a frame only
	// so long
	puffBudget = 3 * time.Millisecond
	puffIdle   = 600 // frames unused before a texture is let go
)

var (
	puffStore = map[puffKey]*puffStored{}
	// key → the last frame it was seen in, and how many frames in a row
	puffSeen  = map[puffKey][2]int{}
	puffWant  []puffDraw // seen steady, to be stored
	puffFrame int
	// GEHOER_NO_STICKER_STORE=1: every sticker by the shader, to compare
	withoutPuffStore = os.Getenv("GEHOER_NO_STICKER_STORE") != ""
)

// drawPuffStored lays down the stored texture of the sticker d, and tells
// whether there was one. A sticker without one is counted, and asked for
// once it has been the same long enough.
func drawPuffStored(d puffDraw) bool {
	if withoutPuffStore {
		return false
	}
	px := puffPx()
	k := puffKey{d.r.Width, d.r.Height, d.c, d.col, d.glow, d.strength, px}
	if s, ok := puffStore[k]; ok {
		s.used = puffFrame
		b := d.box(px)
		t := s.tex.Texture
		// a texture drawn into lies upside down
		tw, th := float32(t.Width), float32(t.Height)
		src := rl.NewRectangle(0, 0, tw, -th)
		// whole pixels, as it was drawn: not stretched to the box
		dst := rl.NewRectangle(d.r.X+b.X, d.r.Y+b.Y, tw*px, th*px)
		// laid down as all else is: a blend mode of its own sent
		// what was gathered to the graphics card twice a sticker
		rl.DrawTexturePro(t, src, dst, rl.Vector2{}, 0, rl.White)
		return true
	}
	seen := puffSeen[k]
	switch seen[0] {
	case puffFrame: // twice in one frame: counted once
	case puffFrame - 1:
		seen[1]++
	default:
		seen[1] = 1
	}
	seen[0] = puffFrame
	puffSeen[k] = seen
	if seen[1] == puffSteady {
		seen[1]++ // asked for once
		puffSeen[k] = seen
		puffWant = append(puffWant, d)
	}
	return false
}

// puffAlways has the stickers stored while sound plays too: for
// measuring that wait (gehoerPuteAlltid, internal/game/answerkey_js.go)
var puffAlways = func() bool { return false }

// StorePuffs is storePuffs, for a frame loop of its own (cmd/layouttool).
func StorePuffs() { storePuffs() }

// storePuffs draws the stickers asked for onto textures of their own. It
// runs before the frame is drawn, as the piano's surface does.
func storePuffs() {
	puffFrame++
	// not while a sound plays: the work then starved the browser's sound
	// thread, which crackled (Sak 100); the stickers wait, drawn by the
	// shader meanwhile
	if busy != nil && busy() && !puffAlways() {
		return
	}
	n := 0
	var t0 time.Time
	if look.TinyWeb && len(puffWant) > 0 {
		t0 = time.Now()
	}
	for _, d := range puffWant {
		if n == puffPerFrame || len(puffStore) >= puffMax {
			break
		}
		storePuff(d)
		n++
		// in a browser a new texture is dear (5–12 ms each on a
		// phone, six of them 76 ms): no more when the time is up
		if look.TinyWeb && time.Since(t0) > puffBudget {
			break
		}
	}
	// the rest wait for the next frame, not forgotten
	puffWant = append(puffWant[:0], puffWant[n:]...)
	if puffFrame%60 == 0 {
		forgetPuffs()
	}
}

// storePuff draws one sticker with the shader onto a texture of its own,
// as the shader gives it: its colour, and its cover. Laid down like any
// picture it is the same as drawn straight on the canvas. Its soft edges
// stay clean when the texture is smoothed, for the shader gives the
// colour of the edge where there is no cover too (puffFrag).
func storePuff(d puffDraw) {
	px := puffPx()
	k := puffKey{d.r.Width, d.r.Height, d.c, d.col, d.glow, d.strength, px}
	if _, ok := puffStore[k]; ok {
		return
	}
	b := d.box(px)
	s := 1 / px // texture pixels a canvas unit
	w := int32(math.Ceil(float64(b.Width * s)))
	h := int32(math.Ceil(float64(b.Height * s)))
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return
	}
	rt := rl.LoadRenderTexture(w, h)
	rl.SetTextureFilter(rt.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(rt)
	rl.ClearBackground(rl.Color{})
	// colour and cover as they are: nothing under it to blend with
	const one, zero, add = 1, 0, 0x8006
	rl.SetBlendFactorsSeparate(one, zero, one, zero, add, add)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	rl.PushMatrix()
	rl.Scalef(s, s, 1)
	d.r.X, d.r.Y = -b.X, -b.Y // the box's corner at the texture's
	ok := drawPuffQuad(d)
	rl.PopMatrix()
	rl.EndBlendMode()
	rl.EndTextureMode()
	if !ok {
		rl.UnloadRenderTexture(rt)
		return
	}
	puffStore[k] = &puffStored{tex: rt, used: puffFrame}
}

// forgetPuffs lets go of textures unused for a while, and of stickers
// seen once and not since.
func forgetPuffs() {
	for k, s := range puffStore {
		if puffFrame-s.used > puffIdle {
			rl.UnloadRenderTexture(s.tex)
			delete(puffStore, k)
		}
	}
	for k, s := range puffSeen {
		if puffFrame-s[0] > 2 {
			delete(puffSeen, k)
		}
	}
}
