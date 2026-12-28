package kit

import (
	"bytes"
	"fmt"
	"time"
	"unsafe"

	"testing"

	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var aheadFault string // what paintedAhead found, run by TestMain

// The name, the staff and the tag, painted on a thread of their own while
// the loading picture shows, are to the pixel what the drawing paints
// itself, and are drawn without being painted again.
func TestPaintAhead(t *testing.T) {
	if windowSkip != "" {
		t.Skip(windowSkip)
	}
	if aheadFault != "" {
		t.Error(aheadFault)
	}
}

// paintedAhead paints one picture of each sort ahead, and compares it with
// the same painted at once. It needs a window; raylib's own font stands in
// for the name's, which is not in the repository.
func paintedAhead() string {
	f := rl.GetFontDefault()
	g := &Kit{LogoBig: f, ClefBig: f, ButtonFont: f}
	line := []rl.Rectangle{rl.NewRectangle(40, 40, 300, 7)}
	pictures := []Picture{
		g.NamePicture(61, look.InkFill),
		barsPicture(line, 21, look.InkFill),
		g.TagPicture(Stage, rl.NewRectangle(0, 0, 90, 40), 22, 21),
	}
	for frames := 0; !PaintAhead(pictures...); frames++ {
		if frames > 5000 {
			return "the pictures are never ready"
		}
		time.Sleep(2 * time.Millisecond)
	}
	before := PaintedLate()
	for i, p := range pictures {
		at := p.plan()().texture()
		have := p.get()
		if have.at != at.at {
			return fmt.Sprintf("picture %d lies at %v, want %v", i,
				have.at, at.at)
		}
		if !bytes.Equal(pixelsOf(have.tex), pixelsOf(at.tex)) {
			return fmt.Sprintf("picture %d is not the same when it "+
				"is painted ahead", i)
		}
		rl.UnloadTexture(at.tex)
	}
	if n := PaintedLate() - before; n > 0 {
		return fmt.Sprintf("%d pictures painted ahead were painted "+
			"again", n)
	}
	return ""
}

func pixelsOf(t rl.Texture2D) []byte {
	img := rl.LoadImageFromTexture(t)
	defer rl.UnloadImage(img)
	px := unsafe.Slice((*byte)(img.Data), int(t.Width*t.Height)*4)
	return bytes.Clone(px)
}
