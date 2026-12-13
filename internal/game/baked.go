package game

import (
	"gehoer/internal/threads"

	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"gehoer/internal/files"
)

// Baked pictures. The game's metal is worked out point by point (pute):
// a moment's work for a computer, but half a second to a second for each
// picture in a browser on a phone, where it stopped the game the first
// time a combo came (Sak 135). So the build works them out and keeps
// them as PNGs in assets/bakt (bake-assets.sh), and the game reads a
// picture from there when it is there, and works it out when it is not.
//
// A file is named <name>-<w>x<h>@<x>,<y>,<bw>,<bh>.png: the picture's
// name and size, and the part of it the file holds, which is all of it
// that is not clear.

const baktMappe = "assets/bakt"

// GEHOER_BAK=<folder>: every picture is worked out, and written there
var bakUt = os.Getenv("GEHOER_BAK")

// baktFil is a baked picture's file and the part of the picture it holds.
type baktFil struct {
	fil        string
	x, y, w, h int
}

var baktListe map[string]baktFil // by name and size; nil until read

// lesBakt lists the baked pictures, once.
func lesBakt() {
	baktListe = map[string]baktFil{}
	for _, n := range files.Namn(baktMappe) {
		key, part, ok := strings.Cut(strings.TrimSuffix(n, ".png"), "@")
		if !ok {
			continue
		}
		// not fmt.Sscanf: it tells of a fault with a panic it
		// catches itself, which TinyGo in a browser cannot
		v := strings.Split(part, ",")
		if len(v) != 4 {
			continue
		}
		b := baktFil{fil: baktMappe + "/" + n}
		var err [4]error
		b.x, err[0] = strconv.Atoi(v[0])
		b.y, err[1] = strconv.Atoi(v[1])
		b.w, err[2] = strconv.Atoi(v[2])
		b.h, err[3] = strconv.Atoi(v[3])
		if err[0] == nil && err[1] == nil && err[2] == nil &&
			err[3] == nil {
			baktListe[key] = b
		}
	}
}

// baked is the picture named name, w × h: read from the baked ones, or
// worked out by lag; name tells everything lag's picture hangs on.
func baked(name string, w, h int, lag func() []color.RGBA) []color.RGBA {
	// the metal's measures are part of the name: a picture baked
	// with others is not this one (Sak 163)
	key := fmt.Sprintf("%s-%s-%dx%d", name, metalMark(), w, h)
	if bakUt != "" {
		px := lag()
		skrivBakt(key, w, h, px)
		return px
	}
	if baktListe == nil {
		lesBakt()
	}
	t0 := time.Now()
	how := "rekna ut"
	var px []color.RGBA
	if b, ok := baktListe[key]; ok {
		px, how = lesBaktFil(b, w, h), "bakt"
	}
	if px == nil {
		px, how = lag(), "rekna ut"
	}
	ms := time.Since(t0).Milliseconds()
	if len(baktLogg) < 64 {
		baktLogg = append(baktLogg,
			fmt.Sprintf("%s: %s, %d ms", key, how, ms))
	}
	if how == "rekna ut" {
		if tinyweb { // for measuring: the page sends the line back
			println("rekna ut:", key, ms, "ms")
		}
		reknaUt = append(reknaUt, fmt.Sprintf("%s %d ms", key, ms))
	}
	return px
}

// reknaUt are the pictures worked out while the game ran, each with the
// time it took: every one is a wait the first time it is shown.
var reknaUt []string

// WorkedOut is reknaUt, for a tool that looks for such waits (forsyn).
func WorkedOut() []string { return reknaUt }

// baktLogg tells of each picture whether it was baked or worked out, and
// later holds the pictures worked out on a thread of their own, by
// their key, and laterMu guards it (bakedLater).
var (
	later   = map[string]*laterPicture{}
	laterMu sync.Mutex
)

type laterPicture struct {
	px   []color.RGBA
	done bool
}

// bakedLater is baked without ever holding the game up (Sak 204): a
// baked file is read at once, but a picture to be worked out is
// worked out on a thread of its own, and nil is given till it is
// done; the caller draws without it meanwhile, and asks again. In a
// browser there is one thread only, and it is worked out at once.
// lag must not call raylib: only the main thread may.
func bakedLater(name string, w, h int,
	lag func() []color.RGBA) []color.RGBA {
	key := fmt.Sprintf("%s-%s-%dx%d", name, metalMark(), w, h)
	if bakUt != "" || runtime.GOOS == "js" {
		return baked(name, w, h, lag) // one thread: at once
	}
	if baktListe == nil {
		lesBakt()
	}
	if b, ok := baktListe[key]; ok {
		if px := lesBaktFil(b, w, h); px != nil {
			return px
		}
	}
	laterMu.Lock()
	defer laterMu.Unlock()
	p, ok := later[key]
	if !ok {
		p = &laterPicture{}
		later[key] = p
		work := func() {
			px := lag()
			laterMu.Lock()
			p.px, p.done = px, true
			laterMu.Unlock()
		}
		if threads.Own {
			threads.Start(work)
		} else {
			laterQueue = append(laterQueue, laterJob{key, work})
		}
	}
	if !p.done {
		return nil
	}
	delete(later, key) // the caller keeps its texture
	return p.px
}

// laterQueue are the pictures waiting to be worked out where there is
// one thread only (the browser built with TinyGo): made between two
// frames (runLater), never in the middle of the drawing, where one
// stopped the game right when it was first shown.
var laterQueue []laterJob

type laterJob struct {
	key  string
	work func()
}

// laterBudget is how long runLater may go on making pictures before a
// frame: one is always made, more only while there is time.
const laterBudget = 6 * time.Millisecond

// runLater makes pictures from the queue, before a frame is drawn.
// Here raylib may be called: the metal is lit by the graphics card
// (metalImage).
func runLater() {
	t0 := time.Now()
	for len(laterQueue) > 0 {
		j := laterQueue[0]
		laterQueue = laterQueue[1:]
		t := time.Now()
		j.work()
		if tinyweb { // for measuring: the page sends the line back
			println("laga:", j.key,
				time.Since(t).Milliseconds(), "ms")
		}
		if time.Since(t0) > laterBudget {
			return
		}
	}
}

// how long that took: for a test to read (gehoerStode, answerkey_js.go)
var baktLogg []string

// lesBaktFil reads a baked file into its place in a clear picture.
func lesBaktFil(b baktFil, w, h int) []color.RGBA {
	data, err := files.Les(b.fil)
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	var pix []uint8
	var stride int
	switch n := img.(type) {
	case *image.NRGBA:
		pix, stride = n.Pix, n.Stride
	case *image.RGBA: // a picture with nothing see-through in it
		pix, stride = n.Pix, n.Stride
	default:
		return nil
	}
	r := img.Bounds()
	if r.Dx() != b.w || r.Dy() != b.h || b.x+b.w > w || b.y+b.h > h {
		return nil
	}
	px := make([]color.RGBA, w*h)
	for y := range b.h {
		row := pix[y*stride:]
		for x := range b.w {
			px[(b.y+y)*w+b.x+x] = color.RGBA{row[4*x], row[4*x+1],
				row[4*x+2], row[4*x+3]}
		}
	}
	return px
}

// skrivBakt writes the part of a picture that is not clear. The four
// bytes of a pixel are kept as they are, premultiplied or not.
func skrivBakt(key string, w, h int, px []color.RGBA) {
	x0, y0, x1, y1 := w, h, 0, 0
	for i, c := range px {
		if c.A == 0 {
			continue
		}
		x, y := i%w, i/w
		x0, y0 = min(x0, x), min(y0, y)
		x1, y1 = max(x1, x+1), max(y1, y+1)
	}
	if x1 <= x0 {
		return
	}
	img := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := px[y*w+x]
			img.SetNRGBA(x-x0, y-y0, color.NRGBA(c))
		}
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return
	}
	name := fmt.Sprintf("%s@%d,%d,%d,%d.png", key, x0, y0, x1-x0, y1-y0)
	os.WriteFile(filepath.Join(bakUt, name), buf.Bytes(), 0o644)
}
