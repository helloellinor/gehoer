package kit

import (
	"image/color"
	"sync"

	"gehoer/internal/bake"
	"gehoer/internal/threads"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The puffed pictures of the start screen (the name, its staff and the
// tag) take a weak phone a second or more to paint. The app paints them
// while its loading picture shows (PaintAhead): on a thread of their own,
// so the drawing goes on evenly, and only the last step, the texture, is
// made on the drawing thread, one picture a frame.

// Picture is a puffed picture to be painted: what it is kept under, and
// how it is painted.
type Picture struct {
	key  string
	kept map[string]puffed // where it is kept when it is done
	// plan runs on the drawing thread and reads there what the picture
	// hangs on: the layout, the theme, the fonts. The painting it gives
	// may run on any thread.
	plan func() func() painted
}

// painted is a picture painted, but not yet a texture.
type painted struct {
	px    []color.RGBA
	w, h  int
	at    rl.Rectangle // as in puffed
	clamp bool         // the texture does not repeat past its edges
}

// texture makes the picture a texture. Only the drawing thread may.
func (d painted) texture() puffed {
	tex := bake.PixelTexture(d.w, d.h, d.px)
	rl.SetTextureFilter(tex, rl.FilterBilinear)
	if d.clamp {
		rl.SetTextureWrap(tex, rl.WrapClamp)
	}
	return puffed{tex: tex, at: d.at}
}

// ahead are the pictures being painted ahead, by their key. Only the
// drawing thread uses the map; each picture comes on its channel.
var ahead = map[string]chan painted{}

// aheadTurn has them painted one after another: all at once they would
// take every core from the drawing.
var aheadTurn sync.Mutex

// late are the pictures that were painted, or waited for, in the middle of
// the drawing, by their keys.
var late []string

// PaintedLate is the puffed pictures that have held the drawing up: painted
// when they were first drawn, or not yet done then. The tests ask.
func PaintedLate() []string { return late }

// get gives the picture as a texture: the one kept, or the one painted
// ahead, waited for if it is not done, or else painted here and now.
func (p Picture) get() puffed {
	if have, ok := p.kept[p.key]; ok {
		return have
	}
	late = append(late, p.key)
	if done, ok := ahead[p.key]; ok {
		return p.hang(<-done)
	}
	return p.hang(p.plan()())
}

// hang makes the painted picture a texture and keeps it.
func (p Picture) hang(d painted) puffed {
	delete(ahead, p.key)
	made := d.texture()
	keep(p.kept, p.key, made)
	return made
}

// PaintAhead has the pictures painted on a thread of their own, and gives
// whether all are ready to be drawn. Asked again every frame, it makes at
// most one texture each time. Where there is one thread only it does
// nothing: they are painted when they are first drawn.
func PaintAhead(pictures ...Picture) (ready bool) {
	if !threads.Own {
		return true
	}
	ready = true
	hung := false
	for _, p := range pictures {
		if _, ok := p.kept[p.key]; ok {
			continue
		}
		done, begun := ahead[p.key]
		if !begun {
			done = make(chan painted, 1)
			ahead[p.key] = done
			paint := p.plan()
			threads.Start(func() {
				aheadTurn.Lock()
				defer aheadTurn.Unlock()
				done <- paint()
			})
		}
		if hung {
			ready = false
			continue
		}
		select {
		case d := <-done:
			p.hang(d)
			hung = true
		default:
			ready = false
		}
	}
	return ready
}
