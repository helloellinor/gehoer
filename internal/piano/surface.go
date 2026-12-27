package piano

import (
	"math"

	"gehoer/internal/look"
	"gehoer/internal/stopwatch"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A Surface is the piano as the game shows it: how far down each key
// is, and the picture of the piano. The game hands it a Frame each
// frame, saying what the keys should show; the Surface moves the keys
// towards it and draws the picture again when it has changed.
//
// The picture is a render texture: a picture on the graphics card that
// raylib can draw into, as into the screen, and then draw onto the
// screen like any other. It is drawn before the frame (Render), and
// laid over the screen while the frame is drawn (Draw).
type Surface struct {
	depth    [24]float32 // 0 up, 1 all the way down
	struckAt [24]float64 // when the key was last struck
	// drawn is a fingerprint of everything the picture shows: when
	// a frame's is the same, the picture is not drawn again
	drawn look.Fingerprint
	// target is the picture. It holds only the rows of the view the
	// piano stands in, top to top+rows, of the whole view w by h
	// pixels (see Rows); 0 by 0 before the first Render
	target    rl.RenderTexture2D
	w, h      int32
	top, rows int32
	board     Board // the Frame's
	// caseTex is the case alone, as large as target: its wood is
	// worked out once and fetched from here (pianoFrag, uMode);
	// caseFor is a fingerprint of what it was drawn for
	caseTex rl.RenderTexture2D
	caseFor look.Fingerprint
}

// A Frame is what the game wants the piano to show in one frame. The
// game builds a new one each frame and hands it to Surface.Render.
// Index i of each array is the key i semitones above the piano's
// lowest one.
type Frame struct {
	// Rect is the piano's view on the canvas (see Between), in the
	// canvas's units; the picture has as many pixels as the screen
	// shows there
	Rect rl.Rectangle
	// Board is which keys the piano has; the zero Board goes by Rect
	Board Board
	Held  int      // the key a finger holds down, -1 for none
	Lit   [24]bool // keys held down in colour, as their tones sound
	// Lift is a lit key let up for a moment, between two strokes
	// of the same key
	Lift   [24]bool
	Colors [24]rl.Color // the colour of each key's top
	// Name is the answer's name, pressed into the keys in Right;
	// "" for none.
	Name  string
	Right [24]bool
	// Typed is what the player has typed so far of a key's name
	Typed string
	// KeyNames is set while every key bears its name, to be typed.
	// A key in colour bears its name too, unless NamesOff.
	KeyNames bool
	NamesOff bool
	// Letters draws the letters of the names
	Letters Lettering
}

// KeyBlack is the top of a black key: not quite the ink, so its
// facets can catch the light. A key of another colour than KeyBlack
// or look.KeyWhite is lit, and bears its name.
var KeyBlack = rl.NewColor(34, 33, 36, 255)

// strikeTime is how long a struck key stays down, in seconds.
const strikeTime = 0.12

// Strike starts the press animation of a key: it goes down, and comes
// up again after strikeTime unless it is held or lit.
func (s *Surface) Strike(pitch int) { s.struckAt[pitch] = look.Seconds() }

// Size is the size of the piano's view in pixels: 0 by 0 before the
// first Render.
func (s *Surface) Size() (w, h int32) { return s.w, s.h }

// Render moves each key a step towards where the frame f wants it and,
// when anything it shows has changed, draws the piano into the
// picture again, sized to the piano's place on the screen in real
// pixels. It runs before the frame is drawn: raylib draws into one
// picture at a time, and while the frame is drawn that is the screen.
func (s *Surface) Render(f *Frame) {
	w, h := pixels(f.Rect)
	if w <= 0 || h <= 0 {
		return
	}
	s.animate(f)
	s.board = f.Board
	sig := s.fingerprint(f, w, h)
	changed := sig != s.drawn
	s.drawn = sig
	top, rows := s.board.rowsIn(f.Rect, viewScale(), h)
	same := s.w == w && s.h == h && s.top == top && s.rows == rows
	if !changed && same {
		return
	}
	if !same {
		s.resize(w, h, top, rows)
	}
	// the names' letters are drawn into pictures of their own, so
	// before the piano's picture is open
	names := s.names(f)
	s.drawCase(f)
	s.drawKeys(f)
	s.pressNames(f, &names)
	stopwatch.Part("piano-close")
	s.end()
}

// resize makes the picture anew for a view of w by h pixels, of
// which it holds the rows top to top+rows. A render texture lives on
// the graphics card until it is unloaded, so the old one is unloaded
// first: a window being resized would otherwise leave a trail of
// them.
func (s *Surface) resize(w, h, top, rows int32) {
	if s.target.ID != 0 {
		rl.UnloadRenderTexture(s.target)
	}
	s.top, s.rows = top, rows
	s.target = rl.LoadRenderTexture(w, rows)
	// smooth when laid over the screen at a size a little off
	rl.SetTextureFilter(s.target.Texture, rl.FilterBilinear)
	// clamp, so the smoothing at the top edge does not wrap round and
	// pick up the dark wood from the bottom as a thin line
	rl.SetTextureWrap(s.target.Texture, rl.WrapClamp)
	s.w, s.h = w, h
}

// Draw lays the picture over the view r on the canvas, where the
// piano stands: an object of its own, above the buttons and running
// over their edges. Nothing before the first Render.
func (s *Surface) Draw(r rl.Rectangle) {
	if s.w == 0 {
		return
	}
	// render textures are upside down
	src := rl.NewRectangle(0, 0, float32(s.w), -float32(s.rows))
	// the picture holds only the rows the piano stands in
	k := r.Height / float32(s.h)
	dst := rl.NewRectangle(r.X, r.Y+float32(s.top)*k,
		r.Width, float32(s.rows)*k)
	rl.DrawTexturePro(s.target.Texture, src, dst, rl.Vector2{}, 0,
		rl.White)
}

// KeysShown is the keys the board in the view r shows, the zero Board's by
// the shape of r in real pixels, as Render draws it; none when r has no
// pixels. Only these keys' colours are read from a Frame, so
// the game need work out no others.
func (b Board) KeysShown(r rl.Rectangle) []Key {
	w, h := pixels(r)
	if w <= 0 || h <= 0 {
		return nil
	}
	return b.in(float32(w) / float32(h)).Keys()
}

// pixels is how many pixels wide and high the view r is on the
// screen: sharp on a Retina screen, as many as are shown.
func pixels(r rl.Rectangle) (w, h int32) {
	scale := viewScale()
	return int32(r.Width * scale), int32(r.Height * scale)
}

// viewScale is how many pixels of the screen one unit of the canvas
// covers.
func viewScale() float32 {
	scale, _ := look.ViewScale()
	return scale * look.DrawScale()
}

// fingerprint sums up all that the picture of f shows, in a picture
// w by h pixels: its size, the keys' colours and how far down they
// are, the names on them and the wood of the case. Equal fingerprints
// make equal pictures, so an unchanged piano is not drawn again: the
// 3D piano is the dearest thing on the screen, and mostly it stands
// still. A hash and not a string: built every frame, a string was
// garbage for the collector, whose pauses drop frames in the browser.
func (s *Surface) fingerprint(f *Frame, w, h int32) look.Fingerprint {
	sig := look.NewFingerprint()
	b := f.Board.in(float32(w) / float32(h))
	sig.Nums(int64(w), int64(h), int64(f.Held), int64(b.First),
		int64(b.Whites))
	sig.Text(f.Name)
	sig.Text(f.Typed)
	sig.Col(look.Wood)
	if f.KeyNames {
		sig.Nums(1)
	}
	for i, d := range s.depth {
		if d > 0 { // to a ten-thousandth
			sig.Nums(int64(i), int64(math.Round(float64(d)*1e4)))
		}
	}
	for _, k := range b.Keys() {
		if c := f.Colors[k.Pitch]; c != (rl.Color{}) {
			sig.Nums(int64(k.Pitch))
			sig.Col(c)
		}
	}
	return sig
}

// animate moves each key a step towards where f wants it: down while
// held, lit or just struck, else up. The step is a fixed share of the
// way that is left, so a key moves fast at first and slows as it
// arrives.
func (s *Surface) animate(f *Frame) {
	now := look.Seconds()
	step := min(1, look.FrameSeconds()*28)
	for i := range s.depth {
		want := float32(0)
		struck := now-s.struckAt[i] < strikeTime
		if i == f.Held || struck || f.Lit[i] {
			want = 1
		}
		if f.Lift[i] {
			want = 0 // up between the two strokes
		}
		s.depth[i] += (want - s.depth[i]) * step
		if want == 0 && s.depth[i] < 0.001 {
			// at rest: no endless tiny changes to draw
			s.depth[i] = 0
		}
	}
}
