package piano

import (
	"math"

	"gehoer/internal/look"
	"gehoer/internal/stopwatch"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How the Surface draws the piano into its picture: the case first,
// kept in a picture of its own, then the keys over it, then the names
// pressed into them.

// begin starts drawing the piano into the picture t, as the eye cam
// sees it; end ends it. Between them raylib draws in 3D: each point of
// the model is moved by the camera's lens onto the picture, and the
// depth buffer keeps only the nearest of all that lands on a pixel.
func (s *Surface) begin(t rl.RenderTexture2D, cam rl.Camera3D) {
	// The phone's depth buffer has 16 bits. Spread over raylib's
	// default clip range (0.01 to 1000) that is far too coarse to tell
	// neighbouring keys apart; with the clip planes close around the
	// piano it is enough.
	d := float64(rl.Vector3Distance(cam.Position, cam.Target))
	rl.BeginTextureMode(t)
	// see-through: the piano stands on its own
	rl.ClearBackground(rl.Blank)
	// close around the piano, for the coarse depth buffer
	rl.SetClipPlanes(math.Max(1, d-10), d+10)
	rl.BeginMode3D(cam)
	// raylib's lens is for the shape of the picture, which holds only
	// some rows of the view: the view's own lens, cut to those rows
	near := math.Max(1, d-10)
	up := near * math.Tan(float64(cam.Fovy)*math.Pi/360)
	side := up * float64(s.w) / float64(s.h)
	hi := up * (1 - 2*float64(s.top)/float64(s.h))
	lo := up * (1 - 2*float64(s.top+s.rows)/float64(s.h))
	rl.MatrixMode(rl.Projection)
	rl.LoadIdentity()
	rl.Frustum(-side, side, lo, hi, near, d+10)
	rl.MatrixMode(rl.Modelview)
	rl.DisableBackfaceCulling()
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
}

// end ends what begin started, and puts raylib back as it was.
func (s *Surface) end() {
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EndMode3D()
	rl.SetClipPlanes(0.01, 1000) // raylib's defaults again
	rl.EndTextureMode()
}

// camera is the eye the piano is seen with, in a view of the
// Surface's shape.
func (s *Surface) camera() rl.Camera3D {
	return Camera(float32(s.w) / float32(s.h))
}

// octaves is how many octaves the piano in the Surface's view shows.
func (s *Surface) octaves() int {
	return Octaves(float32(s.w) / float32(s.h))
}

// colors is the colour of each key's top for the shader: those of the
// keys shown, and none for the rest.
func (s *Surface) colors(f *Frame) (cols [24]rl.Color) {
	for _, k := range OctaveKeys[s.octaves()] {
		cols[k.Pitch] = f.Colors[k.Pitch]
	}
	return cols
}

// drawCase sets up the shader for the frame f and, with the plastic
// keys (Look 1), draws the case alone into a picture of its own when
// it is needed anew. Its wood is worked out point by point, which is
// dear: kept, it is worked out only when the view, the eye or the
// wood changes, never for a key that moves. The keys' pass then
// fetches the case from the kept picture (Mode 2).
func (s *Surface) drawCase(f *Frame) {
	stopwatch.Part("piano-case")
	cam := s.camera()
	n := s.octaves()
	cols := s.colors(f)
	Eye = cam.Position
	Mode = 0
	if Look != 1 {
		return
	}
	want := look.Fingerprint(14695981039346656037)
	want.Nums(int64(s.w), int64(s.h), int64(s.top), int64(s.rows),
		int64(n))
	eye := [...]float32{cam.Position.X, cam.Position.Y,
		cam.Position.Z, cam.Target.X, cam.Target.Y,
		cam.Target.Z, cam.Fovy}
	for _, v := range eye {
		want.Nums(int64(math.Float32bits(v)))
	}
	want.Col(look.Wood)
	if s.caseFor != want {
		// a render texture lives on the graphics card till it is
		// unloaded: the old one goes first
		if s.caseTex.ID != 0 {
			rl.UnloadRenderTexture(s.caseTex)
		}
		s.caseTex = rl.LoadRenderTexture(s.w, s.rows)
		// fetched pixel for pixel, never smoothed
		rl.SetTextureFilter(s.caseTex.Texture, rl.FilterPoint)
		s.caseFor = want
		Mode = 1
		s.begin(s.caseTex, cam)
		DrawMesh(n, &s.depth, &cols, look.Wood)
		s.end()
	}
	Mode, Bake = 2, s.caseTex.Texture
	Size = [2]float32{float32(s.w), float32(s.rows)}
}

// drawKeys opens the picture and draws the piano into it: the case
// (fetched from its kept picture with the plastic keys) and the keys,
// each down as far as it is now. The graphics card tips and lights
// them (shader.go); without it they are built here, block by block.
// The picture stays open for the names.
func (s *Surface) drawKeys(f *Frame) {
	stopwatch.Part("piano-keys")
	n := s.octaves()
	cols := s.colors(f)
	s.begin(s.target, s.camera())
	if !DrawMesh(n, &s.depth, &cols, look.Wood) {
		CaseBoxes(n, func(x0, x1, y0, y1, z0, z1 float32) {
			Block(x0, x1, y0, y1, z0, z1, look.Wood)
		})
		for _, k := range OctaveKeys[n] {
			DrawKey(k, s.depth[k.Pitch], cols[k.Pitch])
		}
	}
}

// Lettering draws the letters of the names pressed into the keys. The
// game knows the names, the language and the font; the piano lays the
// letters on the keys. Each picture is white on clear, drawn once and
// kept by the Lettering. The Surface asks for them before it opens its
// own picture: raylib draws into one picture at a time.
type Lettering interface {
	// Answer is the answer's name (Frame.Name) as it is written
	// across a white key, and its capitals one by one, to stand
	// one under the other on a black key.
	Answer(name string) (across rl.RenderTexture2D,
		capitals []rl.RenderTexture2D)
	// Key is the name of the pitch class pc (0 c, 1 c sharp, ...),
	// with what is typed of it so far.
	Key(pc int) Letters
}

// Letters are the pictures of a key's name, as Lettering.Key draws
// them: across, for a white key, or letter under letter, for a black.
type Letters struct {
	Across rl.RenderTexture2D // a white key's name
	// Filled is the letters of it typed so far, in the same places;
	// ID 0 for none
	Filled   rl.RenderTexture2D
	Capitals []rl.RenderTexture2D // a black key's name, in capitals
	Typed    int                  // how many of Capitals are typed
}

// keyNames are the pictures of all the names one frame presses in.
type keyNames struct {
	// answer and capitals are the answer's name (Lettering.Answer);
	// answer has ID 0 when there is none
	answer   rl.RenderTexture2D
	capitals []rl.RenderTexture2D
	keys     [12]Letters // each pitch class's name, when it is shown
	// lit is set when the keys in colour bear their names
	lit bool
}

// coloured reports whether c is a colour of its own, not the plain
// white or black of a key: such a key bears its name.
func coloured(c rl.Color) bool {
	return c != look.KeyWhite && c != KeyBlack
}

// names gets the pictures of the names f presses into the keys: the
// answer's, and while any key bears its name, every pitch class's.
func (s *Surface) names(f *Frame) keyNames {
	stopwatch.Part("piano-names")
	var ns keyNames
	if f.Name != "" {
		ns.answer, ns.capitals = f.Letters.Answer(f.Name)
	}
	// a key in colour bears its name, on every device: gold as the
	// ghost plays it, green, red. (A white or black key bears one
	// only where it is to be typed, KeyNames.)
	if !f.NamesOff {
		for _, k := range OctaveKeys[s.octaves()] {
			if coloured(f.Colors[k.Pitch]) {
				ns.lit = true
				break
			}
		}
	}
	if f.KeyNames || ns.lit {
		for pc := range ns.keys {
			ns.keys[pc] = f.Letters.Key(pc)
		}
	}
	return ns
}

// pressNames presses the names into the keys' tops, in the open
// picture: the answer's into its key once it is said; with a
// keyboard, while it is typed, every key's; and on every device the
// name of a key in colour.
func (s *Surface) pressNames(f *Frame, ns *keyNames) {
	stopwatch.Part("piano-labels")
	if ns.answer.ID == 0 && !f.KeyNames && !ns.lit {
		return
	}
	// the letters lie on the keys' tops: drawn over them, never
	// hidden by them
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	for _, k := range OctaveKeys[s.octaves()] {
		named := ns.answer.ID != 0 && f.Right[k.Pitch]
		col := f.Colors[k.Pitch]
		// with a keyboard every key bears its name, to be typed; on
		// the phone only a key in colour, as the ghost plays it: a
		// key the finger taps, white as it is, bears none
		if !named && !(ns.lit && coloured(col)) &&
			!(f.KeyNames && !look.Touch) {
			continue
		}
		d, l := s.depth[k.Pitch], &ns.keys[k.Pitch%12]
		switch {
		case named:
			// the answer's own name, on every device: it stays
			// when the letters to type have gone
			if k.Black {
				PressStack(k, ns.capitals, 0, col, d)
			} else {
				PressName(k, ns.answer, col, f.In, d)
			}
		case len(l.Capitals) > 0:
			PressStack(k, l.Capitals, l.Typed, col, d)
		case l.Across.ID != 0:
			PressLabel(k, l.Across, l.Filled, col, d)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
}
