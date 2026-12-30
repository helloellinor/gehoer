package rhythm

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/look"
	"gehoer/internal/notation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The joints of a note are measured in the pixels drawn: a stem against its
// head, a flag and a beam against their stems. The notes are drawn at every
// size there is, from two hands' notes on a small screen to the staff of a
// large phone, and never twice at the same place within a pixel.
//
// To see what is measured, a staff space 33 pixels high:
//
//	JOINTS_PICTURE=/tmp/joints.png go test ./internal/rhythm \
//		-run TestNotesMeetTheirStems

// What needs a window is run by TestMain, as raylib wants the main thread;
// the test below reads what it found.
var (
	windowSkip string // why there is no window; "" where there is one
	joints     []joint
)

func TestMain(m *testing.M) {
	switch {
	case os.Getenv("CI") != "":
		windowSkip = "CI is set; there the step «Test with a " +
			"window» runs this on a virtual screen"
	case look.DisplayAsleep():
		fmt.Println("FAIL:", look.ErrDisplayAsleep)
		os.Exit(1)
	default:
		joints = measureJoints()
	}
	os.Exit(m.Run())
}

// joint is one measure, in the screen's pixels: 0 is a perfect fit.
type joint struct {
	what  string
	space float32 // the size: a staff space
	off   float64
	most  float64 // how far off it may be
}

func TestNotesMeetTheirStems(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	type sum struct {
		n, bad     int
		low, high  float64
		worst      float32
		sum, limit float64
	}
	sums, order := map[string]*sum{}, []string{}
	for _, j := range joints {
		s := sums[j.what]
		if s == nil {
			s = &sum{low: j.off, high: j.off}
			sums[j.what], order = s, append(order, j.what)
		}
		s.n, s.sum, s.limit = s.n+1, s.sum+j.off, j.most
		if math.Abs(j.off) > max(math.Abs(s.low), math.Abs(s.high)) {
			s.worst = j.space
		}
		s.low, s.high = min(s.low, j.off), max(s.high, j.off)
		if !(math.Abs(j.off) <= j.most) { // and not a number
			s.bad++
		}
	}
	if len(order) == 0 {
		t.Fatal("nothing was measured")
	}
	for _, what := range order {
		s := sums[what]
		say := t.Logf
		if s.bad > 0 {
			say = t.Errorf
		}
		say("%-34s %+.2f to %+.2f px, mean %+.2f; %d of %d past "+
			"%.2f, worst at a space of %.1f", what, s.low, s.high,
			s.sum/float64(s.n), s.bad, s.n, s.limit, s.worst)
	}
}

// ink is a picture of black on white, read as how black each pixel is.
type ink struct {
	pix  []color.RGBA
	w, h int
}

func (k ink) at(x, y int) float64 {
	if x < 0 || y < 0 || x >= k.w || y >= k.h {
		return 0
	}
	return 1 - float64(k.pix[y*k.w+x].R)/255
}

// edge goes from pixel (x, y) in steps of dx, dy to the first ink, and
// tells where it begins, within a pixel: a pixel half covered counts half.
// smeared is how much of the edge lies in pixels partly covered.
func (k ink) edge(x, y, dx, dy, steps int) (at, smeared float64) {
	for range steps {
		if k.at(x, y) > 0.02 {
			break
		}
		x, y = x+dx, y+dy
	}
	part, last := 0.0, 0.0
	for range 4 {
		d := k.at(x, y)
		if d > 0.98 || d < last { // whole, or a thin line's far side
			break
		}
		part, last = part+d, d
		smeared = max(smeared, min(d, 1-d))
		x, y = x+dx, y+dy
	}
	// the near side of the first whole pixel, less what is before it
	at = float64(x*abs(dx) + y*abs(dy))
	if dx+dy < 0 {
		return at + 1 + part, smeared
	}
	return at - part, smeared
}

func abs(v int) int { return max(v, -v) }

// sideOf is how far out the ink reaches in rows y0 to y1, coming from x.
func (k ink) sideOf(x, dx, steps int, y0, y1 float64) float64 {
	best := math.Inf(dx)
	for y := int(math.Ceil(y0)); y < int(y1); y++ {
		if at, _ := k.edge(x, y, dx, 0, steps); dx < 0 {
			best = max(best, at)
		} else {
			best = min(best, at)
		}
	}
	return best
}

const (
	jointW, jointH = 1200, 800
	// canvasSpace is a staff space on the canvas, as rhythm has it on
	// the Mac; the camera makes it larger and smaller
	canvasSpace = 16.5
)

func measureJoints() (out []joint) {
	if err := os.Chdir("../.."); err != nil { // the font is read from there
		panic(err)
	}
	defer func() { _ = os.Chdir("internal/rhythm") }()
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden | rl.FlagMsaa4xHint)
	rl.InitWindow(jointW, jointH, "hidden")
	defer rl.CloseWindow()
	font, err := notation.LoadMusicFont(
		"assets/fonts/Leland/leland_metadata.json",
		"assets/fonts/Leland/Leland.otf")
	if err != nil {
		panic(err)
	}
	state := &commons.State{Kit: kit.Kit{
		Engraver: notation.NewEngraver(font),
		Buffer:   notation.NewCommandBuffer(),
		Renderer: notation.NewRaylibRenderer()}}
	p := &Page{State: state, Frame: &tracer{}}

	was := look.Ink
	look.Ink = rl.Black
	defer func() { look.Ink = was }()
	// zoom is how many of the screen's own pixels one of the canvas
	// takes. On a Retina screen the window has two to a point.
	// The phone's window is measured in real pixels (preview).
	wide, high := rl.GetRenderWidth(), rl.GetRenderHeight()
	if look.Touch {
		defer look.SetDisplay(look.SetDisplay(look.Display{
			DrawScale: func() float32 { return 1 },
			WindowSize: func() (float32, float32) {
				return float32(wide), float32(high)
			}}))
	}
	w, h := look.ScreenWidth, look.ScreenHeight
	defer func() { look.ScreenWidth, look.ScreenHeight = w, h }()
	zoom := float32(1)
	setZoom := func(z float32) {
		zoom = z
		look.ScreenWidth = float32(wide) / z
		look.ScreenHeight = float32(high) / z
	}

	if os.Getenv("JOINTS_PICTURE") != "" {
		setZoom(33. / canvasSpace)
		return rhythmJoints(p, 33, zoom, 3)
	}
	for i := range 110 {
		space := 9 + 0.37*float32(i) // 9 to 49 pixels
		setZoom(space / canvasSpace)
		out = append(out, rhythmJoints(p, space, zoom, i)...)
	}
	for i := range 60 {
		setZoom(0.45 + 0.031*float32(i))
		out = append(out, staffJoints(p, zoom, i)...)
	}
	return out
}

// picture is what draw draws on a white window.
func picture(draw func()) ink {
	rl.BeginDrawing()
	rl.ClearBackground(rl.White)
	look.BeginView()
	draw()
	rl.EndMode2D()
	img := rl.LoadImageFromScreen()
	rl.EndDrawing()
	defer rl.UnloadImage(img)
	if f := os.Getenv("JOINTS_PICTURE"); f != "" {
		rl.ExportImage(*img, f)
	}
	pix := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(pix)
	return ink{append([]color.RGBA(nil), pix...),
		int(img.Width), int(img.Height)}
}

// rhythmJoints measures rhythm's notes where a staff space is space pixels.
func rhythmJoints(p *Page, space, zoom float32, i int) (out []joint) {
	add := func(what string, off, most float64) {
		out = append(out, joint{"rhythm, " + what, space, off, most})
	}
	s := float64(space)
	line := 5*s + 0.13*float64(i)
	// where in the window the middle of a cell's head at beat b stands,
	// half a dozen spaces to a beat
	at := func(cell int) func(float64) float64 {
		return func(b float64) float64 {
			return 3*s + 0.29*float64(i) + 0.41*float64(cell) +
				4.5*s*float64(cell%4) + 5*s*b
		}
	}
	const row = 5.5
	cells := []int{drill.CellTa, drill.CellTaa, drill.CellTaaKa,
		drill.CellTaka, drill.CellTakaTaka}
	lines := []float64{line, line, line + row*s, line + 2*row*s,
		line + 2*row*s}
	k := picture(func() {
		for n, c := range cells {
			x := at(n)
			p.drawCell(drill.Cells[c], 0, func(b float64) float32 {
				return float32(x(b)) / zoom
			}, float32(lines[n])/zoom, canvasSpace)
		}
	})
	far := int(2 * s)
	stem := func(x, y float64) (left, right, smeared float64) {
		row := int(y)
		right, a := k.edge(int(x+1.05*s), row, -1, 0, far)
		left, b := k.edge(int(x+0.1*s), row, 1, 0, far)
		return left, right, max(a, b)
	}
	for n, name := range []string{"black", "white"} {
		x, y := at(n)(0), lines[n]
		left, right, smeared := stem(x, y-1.5*s)
		head := k.sideOf(int(x+1.2*s), -1, far, y-0.13*s, y+0.2*s)
		add(name+" head's side to stem's", right-head, 0.5)
		add("stem's sides smeared", smeared, 0.1)
		_, smeared = k.edge(int((left+right)/2), int(y-4.5*s), 0, 1,
			far)
		add("stem's end smeared", smeared, 0.1)
	}

	// the flag, on the eighth after a dotted quarter
	x, y := at(2)(1.5), lines[2]
	left, _, _ := stem(x, y-0.6*s)
	top := math.Inf(1)
	for c := int(left); c < int(left+0.5*s); c++ {
		edge, _ := k.edge(c, int(y-4.5*s), 0, 1, far)
		top = min(top, edge)
	}
	// Leland's flag has a round cap, that stands 0.056 of a space over
	// the stem's end: its box less its anchor
	dl, dr, _ := stem(at(2)(0), y-1.5*s) // the dotted quarter beside it
	plain, _ := k.edge(int((dl+dr)/2), int(y-4.5*s), 0, 1, far)
	add("flag's cap to its stem's end", top-plain+0.056*s, 0.6)
	reach := k.sideOf(int(x+3*s), -1, int(3*s), y-3.3*s, y-0.7*s)
	head := k.sideOf(int(x+1.2*s), -1, far, y-0.13*s, y+0.2*s) -
		k.sideOf(int(x-1.2*s), 1, far, y-0.2*s, y+0.3*s)
	add("flag beside its stem", reach-left-1.157*head/1.3, 0.8)

	// the beams, from the first stem to the last
	for n, last := range map[int]float64{3: 0.5, 4: 0.75} {
		x, y := at(n), lines[n]
		left, _, _ := stem(x(0), y-0.9*s)
		_, right, _ := stem(x(last), y-0.9*s)
		row := int(y - 3.25*s)
		l, _ := k.edge(int(x(0)), row, 1, 0, far)
		r, _ := k.edge(int(x(last)+1.5*s), row, -1, 0, far)
		add("beam's start to its stem", l-left, 0.1)
		add("beam's end to its stem", r-right, 0.1)
		over, smeared := k.edge(int((l+r)/2), int(y-4.5*s), 0, 1, far)
		end, _ := k.edge(int(left+1), int(y-4.5*s), 0, 1, far)
		add("beam's top to its stem's", over-end, 0.1)
		add("beam smeared", smeared, 0.1)
	}
	return out
}

// staffJoints measures the notes of the staff, stems up and down.
func staffJoints(p *Page, zoom float32, i int) (out []joint) {
	room := rl.NewRectangle(20.3+0.17*float32(i), 40.7, 500, 208)
	var staff notation.Staff
	heads := []string{"noteheadBlack", "noteheadHalf"}
	none := func(int) rl.Color { return rl.Blank }
	x := func(n int) float32 { return staff.X + 120 + 70.3*float32(n) }
	k := picture(func() {
		e, buf := p.Engraver, p.Buffer
		staff = e.BeginStaff(buf, "gClef", 480, room, none)
		for n := range 4 {
			e.Head(buf, heads[n/2], x(n), staff.Y, 1+6*(n%2), "", 0,
				rl.Black)
		}
		buf.Execute(p.Renderer)
		staff.End()
	})
	unit := staff.ToCanvas(rl.NewRectangle(0, 0, 20, 20)).Width * zoom
	s := float64(unit)
	for n := range 4 {
		up := n%2 == 0
		at := staff.ToCanvas(rl.NewRectangle(x(n),
			notation.PosY(staff.Y, 1+6*(n%2)), 0, 0))
		left, y := float64(at.X*zoom), float64(at.Y*zoom)
		if left > jointW-3*s || y > jointH-4*s {
			continue // past the window
		}
		add := func(what string, off, most float64) {
			name := map[bool]string{true: "up, ", false: "down, "}[up]
			out = append(out, joint{"staff, " + name + what, unit,
				off, most})
		}
		color := []string{"black", "white"}[n/2]
		far := int(2 * s)
		if up {
			side, smeared := k.edge(int(left+2*s), int(y-1.5*s),
				-1, 0, far)
			head := k.sideOf(int(left+1.8*s), -1, far, y-0.13*s,
				y+0.2*s)
			add(color+" head's side to stem's", side-head, 0.5)
			add("stem smeared", smeared, 0.1)
		} else {
			side, smeared := k.edge(int(left-0.8*s), int(y+1.5*s),
				1, 0, far)
			head := k.sideOf(int(left-0.8*s), 1, far, y-0.2*s,
				y+0.13*s)
			add(color+" head's side to stem's", side-head, 0.5)
			add("stem smeared", smeared, 0.1)
		}
	}
	return out
}
