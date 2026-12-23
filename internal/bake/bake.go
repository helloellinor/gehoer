// Package bake keeps pictures that are slow to work out, so the player
// does not wait for them.
//
// The word is Old English bacan. A loaf is baked once, in the morning,
// and eaten all day. A baked picture is made the same way: once, on the
// computer that builds the game, and then only read.
//
// # Why the game needs them
//
// The game's metal, its candy and the shade of its buttons are worked
// out point by point, as light falling on a rounded shape. A computer
// does one in a moment. A browser on a phone needs half a second to a
// second for each, and the game stood still for it the first time a
// combo came (Sak 135).
//
// # Who bakes, and when
//
// scripts/bake-assets.sh does, before the game is packed. It draws every
// screen with GEHOER_BAKE set to a folder. Each picture asked for is then
// worked out, whatever is baked already, and written to that folder as a
// PNG. The script gathers them in assets/baked, which is packed with the
// game. They are not in git: whoever changes what a picture looks like
// bakes again.
//
// A file is named
//
//	<name>-<w>x<h>@<x>,<y>,<bw>,<bh>.png
//
// The name and the size are what the picture is found by. After the @
// comes the part of the picture the file holds: all of it that is not
// clear.
//
// # When one is missing
//
// Nothing breaks: the game works the picture out itself, and the player
// may see it come late. Later gives nil until the picture is done, and
// the caller draws without it meanwhile. Where there are threads the
// work is done on one of them. In the browser there is one Go thread, so
// RunLater does it between two frames, and a phone stands still while it
// does. Nor does anything complain, so bake-assets.sh ends by drawing
// an upright phone's screens once more, and counts the pictures that
// still had to be worked out (WorkedOut).
//
// # What the caller must see to
//
// The name must tell everything the picture hangs on: its shape, its
// colour, the measures of its metal. bake sees only the name and the
// size. If something that changes the picture is left out of the name,
// the old picture is shown. If a name changes and the picture does not,
// every file by the old name is lost to the game until the next bake.
//
// bake does not know what the pictures are of. The packages that draw
// them do, material most of all, and they hand it a function that works
// the picture out.
package bake

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gehoer/internal/files"
	"gehoer/internal/look"
	"gehoer/internal/threads"
)

const bakedDir = "assets/baked"

// bakeDir is the folder to bake into (GEHOER_BAKE): with one, every
// picture is worked out, and written there. Empty in the game.
func bakeDir() string { return os.Getenv("GEHOER_BAKE") }

// keyOf is what a picture is found by: its name and its size.
func keyOf(name string, w, h int) string {
	return fmt.Sprintf("%s-%dx%d", name, w, h)
}

// bakedFile is a baked picture's file and the part of the picture it holds.
type bakedFile struct {
	file       string
	x, y, w, h int
}

var bakedList map[string]bakedFile // by name and size; nil until read

// readBakedList lists the baked pictures, once.
func readBakedList() {
	bakedList = map[string]bakedFile{}
	for _, n := range files.Names(bakedDir) {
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
		b := bakedFile{file: bakedDir + "/" + n}
		var err [4]error
		b.x, err[0] = strconv.Atoi(v[0])
		b.y, err[1] = strconv.Atoi(v[1])
		b.w, err[2] = strconv.Atoi(v[2])
		b.h, err[3] = strconv.Atoi(v[3])
		if err[0] == nil && err[1] == nil && err[2] == nil &&
			err[3] == nil {
			bakedList[key] = b
		}
	}
}

// Picture is the picture named name, w × h: read from the baked ones, or
// worked out by build; name tells everything build's picture hangs on.
func Picture(name string, w, h int,
	build func() []color.RGBA) []color.RGBA {
	key := keyOf(name, w, h)
	if bakeDir() != "" {
		px := build()
		writeBaked(key, w, h, px)
		return px
	}
	if bakedList == nil {
		readBakedList()
	}
	t0 := time.Now()
	how := "computed"
	var px []color.RGBA
	if b, ok := bakedList[key]; ok {
		px, how = readBakedFile(b, w, h), "baked"
	}
	if px == nil {
		px, how = build(), "computed"
	}
	ms := time.Since(t0).Milliseconds()
	if how == "computed" {
		if look.TinyWeb { // for measuring: the page sends the line back
			println("computed:", key, ms, "ms")
		}
		workedOut = append(workedOut, fmt.Sprintf("%s %d ms", key, ms))
	}
	return px
}

var workedOut []string // by Picture, each with the time it took

// WorkedOut are the pictures Picture found no baked file for, each with
// the time it took: every one is a wait the first time it is shown.
// cmd/preview looks for such waits. It sets WaitForPictures, so Later
// asks Picture; in the game Later works a picture out itself, and it is
// not counted here.
func WorkedOut() []string { return workedOut }

// later holds the pictures worked out on a thread of their own, by
// their key, and laterMu guards it (Later).
var (
	later   = map[string]*laterPicture{}
	laterMu sync.Mutex
)

type laterPicture struct {
	px   []color.RGBA
	done bool
}

// WaitForPictures makes Later work a picture out at once and hold
// the frame till it is done. The game never sets it; cmd/preview does:
// how far a thread has come when a frame is drawn hangs on how busy the
// machine is, and with it whether the buttons have their shade.
var WaitForPictures = false

// Later is Picture without ever holding the drawing up (Sak 204): a
// baked file is read at once, but a picture to be worked out is
// worked out on a thread of its own, and nil is given till it is
// done; the caller draws without it meanwhile, and asks again. Where
// there is one thread only it waits in laterQueue, for RunLater.
// build must not call raylib: only the main thread may.
func Later(name string, w, h int,
	build func() []color.RGBA) []color.RGBA {
	key := keyOf(name, w, h)
	if WaitForPictures || bakeDir() != "" {
		return Picture(name, w, h, build) // at once
	}
	if bakedList == nil {
		readBakedList()
	}
	if b, ok := bakedList[key]; ok {
		if px := readBakedFile(b, w, h); px != nil {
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
			px := build()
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
// frames (RunLater), never in the middle of the drawing, where one
// stopped the game right when it was first shown.
var laterQueue []laterJob

type laterJob struct {
	key  string
	work func()
}

// laterBudget is how long RunLater may go on making pictures before a
// frame: one is always made, more only while there is time.
const laterBudget = 6 * time.Millisecond

// RunLater makes pictures from the queue, before a frame is drawn.
// Here raylib may be called: the metal is lit by the graphics card
// (metalImage).
func RunLater() {
	t0 := time.Now()
	for len(laterQueue) > 0 {
		j := laterQueue[0]
		laterQueue = laterQueue[1:]
		t := time.Now()
		j.work()
		if look.TinyWeb { // for measuring: the page sends the line back
			println("made:", j.key,
				time.Since(t).Milliseconds(), "ms")
		}
		if time.Since(t0) > laterBudget {
			return
		}
	}
}

// readBakedFile reads a baked file into its place in a clear picture.
func readBakedFile(b bakedFile, w, h int) []color.RGBA {
	data, err := files.Read(b.file)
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

// writeBaked writes the part of a picture that is not clear. The four
// bytes of a pixel are kept as they are, premultiplied or not.
func writeBaked(key string, w, h int, px []color.RGBA) {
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
	file := filepath.Join(bakeDir(), name)
	if err := os.WriteFile(file, buf.Bytes(), 0o644); err != nil {
		// the bake goes on; the picture missing is told
		fmt.Fprintln(os.Stderr, "GEHOER_BAKE:", err)
	}
}
