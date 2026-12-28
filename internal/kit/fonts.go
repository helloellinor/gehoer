package kit

import (
	"fmt"
	"gehoer/internal/bake"
	"gehoer/internal/files"
	"gehoer/internal/localization"
	"gehoer/internal/look"
	"math"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The house fonts: Ubuntu for text, a step heavier on buttons, Union Gothic
// wide for titles and the big words of the game, and the dot font Ndot 57
// for scores and counts.
const (
	// the house fonts of the studio (see the wiki, Stilboka §12)
	fontDir = "assets/fonts/hus/"

	// textFontPath is the UI text font; raylib's own is used if it is
	// missing
	textFontPath = fontDir + "Ubuntu-R.ttf"
	// buttonFontPath is the text on buttons: the same family, a step
	// heavier
	buttonFontPath = fontDir + "Ubuntu-M.ttf"
	// titleFontPath is for titles and the big words of the game: Union
	// Gothic, wide
	titleFontPath = fontDir + "UnionGothic-Vid.ttf"
	// digitFontPath is for scores and counts: the dot font Ndot 57
	digitFontPath = fontDir + "Ndot-57.otf"
)

// loadFont loads a font at the given atlas size, or gives fallback.
func loadFont(path string, size int32, runes []rune, fallback rl.Font) rl.Font {
	if !files.Exists(path) {
		return fallback
	}
	f := rl.LoadFontEx(path, size, runes, int32(len(runes)))
	if f.Texture.ID == 0 {
		return fallback
	}
	makeThinSpace(f)
	rl.GenTextureMipmaps(&f.Texture)
	rl.SetTextureFilter(f.Texture, rl.FilterTrilinear)
	// clamp, not repeat: at a glyph in the atlas corner, smoothing would
	// otherwise reach round to the white square raylib keeps in the far corner
	rl.SetTextureWrap(f.Texture, rl.WrapClamp)
	return f
}

// makeThinSpace gives a font the narrow space of French, if it was loaded
// with one: no font of the game's has it, and raylib makes a letter without
// a picture or a width of it. It is two thirds of the font's own space.
func makeThinSpace(f rl.Font) {
	glyphs := unsafe.Slice(f.Chars, f.CharsCount)
	space := func(r rune) *rl.GlyphInfo {
		for i := range glyphs {
			if glyphs[i].Value == r {
				return &glyphs[i]
			}
		}
		return nil
	}
	thin, whole := space(localization.ThinSpace), space(' ')
	if thin == nil || whole == nil {
		return
	}
	thin.AdvanceX = whole.AdvanceX * 2 / 3
}

// LoadFonts loads the house fonts, the name's and the clef; bigScore is
// the size the large score is drawn at, so its atlas is as large.
func (g *Kit) LoadFonts(bigScore float32) {
	def := rl.GetFontDefault()
	letters := localization.Letters
	// large atlas: letters come out even when drawn small
	g.TextFont = loadFont(textFontPath, 128, letters, def)
	g.ButtonFont = loadFont(buttonFontPath, 128, letters, g.TextFont)
	g.TitleFont = loadFont(titleFontPath, 128, letters, g.TextFont)
	g.DigitFont = loadFont(digitFontPath, 128, letters, g.TextFont)
	if files.Exists(logoFontPath) {
		name := []rune(localization.NameLetters)
		g.LogoFont = loadFont(logoFontPath, 160, name, rl.Font{})
		g.LogoBig = rl.LoadFontEx(logoFontPath, 800, name, 4)
	} else {
		// Union Gothic is licensed and not in the
		// repository: the name in the buttons' Ubuntu, as
		// the web page does (web/loading.js), and not
		// puffed. Its own atlas of four letters would not
		// do: raylib makes it too small for the «r».
		g.LogoFont = g.ButtonFont
	}
	// the atlas of the large score is as large as it is drawn
	g.BigFont = loadFont(digitFontPath,
		int32(math.Ceil(float64(bigScore)*2)), []rune("0123456789%"),
		g.DigitFont)
	// the clef is drawn large: no smaller copies, which would let the white
	// corner raylib keeps in every atlas bleed into it
	const leland = "assets/fonts/Leland/Leland.otf"
	if files.Exists(leland) {
		g.ClefFont = rl.LoadFontEx(leland, 256, []rune{0xE050}, 1)
		rl.SetTextureFilter(g.ClefFont.Texture, rl.FilterBilinear)
		// a large copy for painting the puffy name, so it is never
		// enlarged; 1024, since at some sizes (300, 360, 1200) the
		// rasterizer cuts the bottom of the clef's tail
		g.ClefBig = rl.LoadFontEx(leland, 1024, []rune{0xE050}, 1)
		rl.SetTextureWrap(g.ClefFont.Texture, rl.WrapClamp)
	}
	MeasureText = g.TextWidth
	MeasureLabel = g.LabelWidth
}

// TextIn draws s in the given font, scaled like all text.
func (g *Kit) TextIn(f rl.Font, s string, x, y, size float32, color rl.Color) {
	rl.DrawTextEx(f, g.Tr(s), rl.NewVector2(x, y),
		size*look.TextScale(), 0, color)
}

// DrawLetters draws s as it is, never put into another language: for
// a text already in its language and drawn a piece at a time. A piece
// can be a word of its own in the word list: the lone h of «this» was
// the tone H, and came out as B, «tBis» (Sak 213).
func DrawLetters(f rl.Font, s string, x, y, size float32, c rl.Color) {
	rl.DrawTextEx(f, s, rl.NewVector2(x, y), size*look.TextScale(), 0, c)
}

func (g *Kit) WidthIn(f rl.Font, s string, size float32) float32 {
	return Measure(f, g.Tr(s), size*look.TextScale())
}

// widthKey names a text in a font.
type widthKey struct {
	font uint32 // the font's texture, which is its own
	s    string
}

// widths holds each text's width at its font's own size. With no spacing
// between the letters a text grows in step with its size, so one
// measurement serves every size, and the loops that step a title down until
// it fits cost nothing. Each measurement is a call into raylib.
var widths = map[widthKey]float32{}

// Measure is what rl.MeasureTextEx(f, s, size, 0).X gives, to the bit.
func Measure(f rl.Font, s string, size float32) float32 {
	k := widthKey{f.Texture.ID, s}
	w, ok := widths[k]
	if !ok {
		w = rl.MeasureTextEx(f, s, float32(f.BaseSize), 0).X
		widths[k] = w
	}
	return w * (size / float32(f.BaseSize))
}

func (g *Kit) CentredIn(f rl.Font, s string, cx, y, size float32,
	color rl.Color) {
	g.TextIn(f, s, cx-g.WidthIn(f, s, size)/2, y, size, color)
}

// Title draws a Title in Union Gothic.
func (g *Kit) Title(s string, x, y, size float32, color rl.Color) {
	g.TextIn(g.TitleFont, s, x, y, size, color)
}

// Digits draws a score or a count in the dot font.
func (g *Kit) Digits(s string, x, y, size float32, color rl.Color) {
	g.TextIn(g.DigitFont, s, x, y, size, color)
}

// GehorSize is the size of the name on the home screen: larger than other
// titles.
func GehorSize() float32 {
	switch {
	case look.Touch && look.Portrait():
		// upright: large (as arranged in Flytt)
		return look.ReadDial("heim.logo.ståande", 98, 30, 140)
	case look.Touch:
		return look.ReadDial("heim.logo.liggjande", 62, 20, 90)
	}
	return 70
}

// The name is set in its own cut of Union Gothic: width 110, where the «e»
// is as broad for its height as the clef's curl (1.35 against 1.34), so the
// clef and the letters are of one build.
const logoFontPath = "assets/fonts/hus/UnionGothic-Logo.ttf"

// GehorSpace is a staff space of the clef in the name at a size: half the
// height of the «e», so the E line lies on the baseline and the H line on
// the top of the «e».
func (g *Kit) GehorSpace(size float32) float32 {
	scale := size * look.TextScale() / float32(g.LogoFont.BaseSize)
	return rl.GetGlyphAtlasRec(g.LogoFont, 'e').Height * scale * 0.97 / 2
}

// Leland's G clef, in staff spaces from its G line: 4.392 above and 2.632
// below; a font em is four spaces, and raylib's size is the line height,
// 4.024 em (see measures.go in notation)
const ClefAbove, ClefBelow = 4.392, 2.632

// GehorAbove is how far the name reaches above its baseline: the clef's top.
func (g *Kit) GehorAbove(size float32) float32 {
	return (1 + ClefAbove) * g.GehorSpace(size)
}

// DrawGehorStaff draws the staff the name's clef sits on, across within,
// following its round corners c:
// five lines a clef's space apart, the E line on the letters' baseline.
// Round the letters «ehør» the lines are rubbed out, so they stand free on
// paper, the colour behind them; only the clef sits on the staff.
func (g *Kit) DrawGehorStaff(within rl.Rectangle, c look.Corners,
	x, base, size float32, paper rl.Color, final bool) {
	if g.ClefFont.Texture.ID == 0 || g.LogoFont.Texture.ID == 0 {
		return
	}
	space := g.GehorSpace(size)
	thick := g.StaffThick()
	// how far in the curve of a corner of radius r is, dy from its end
	in := func(r, dy float32) float32 {
		if dy >= r || r <= 0 {
			return 0
		}
		return r - float32(math.Sqrt(float64(r*r-(r-dy)*(r-dy))))
	}
	var parts []rl.Rectangle
	end := within.X + within.Width
	for i := 0; i < 5; i++ {
		y := base - float32(i)*space
		// each line ends where the paper does: in a round corner, where
		// the curve is at that height
		top, bottom := y-within.Y, within.Y+within.Height-y
		x0 := within.X + max(in(c[0], top), in(c[3], bottom))
		x1 := end - max(in(c[1], top), in(c[2], bottom))
		if x1 > x0 {
			parts = append(parts, rl.NewRectangle(x0, y-thick/2, x1-x0, thick))
		}
	}
	if final {
		// the final barline, in Leland's own measures: thin 0.18, thick
		// 0.55, 0.37 apart, the thick one's right edge where the lines end
		top, h := base-4*space-thick/2, 4*space+thick
		parts = append(parts,
			rl.NewRectangle(end-0.55*space, top, 0.55*space, h),
			rl.NewRectangle(end-(0.55+0.37+0.18)*space, top, 0.18*space, h))
	}
	g.drawPuffed(parts, space, look.InkFill)
	// the rubbing out: the letters drawn in the paper's colour, a little
	// wider all round (0.315 of a space until 2026-12-08, 30 % thinner now)
	p := g.GehorParts(x, base, size, g.LogoFont, g.ClefFont)
	if NameBorder <= 0 {
		if ClearEye {
			g.clearEye(p, paper)
		}
		return
	}
	r := space * NameBorder
	g.drawLogoHalo(p.text, p.textSize, r, paper)
}

// NameBorder is how wide the staff's lines are rubbed out round «ehør», in
// staff spaces; at 0 they run on behind the letters. A variable only so
// that cmd/preview can show the name without it (PREVIEW_LOGO).
var NameBorder float32 = 0.22

// ClearEye keeps the line out of the eye of the «ø» when there is no
// NameBorder: there it crosses the letter's own stroke. In the «e» the
// crossbar hides it. A variable for cmd/preview, as NameBorder is.
var ClearEye bool

// clearEye covers the eye of the «ø» in paper: an ellipse that reaches
// into the ring round the eye and never past it, so the letter, drawn
// after, hides its edge.
func (g *Kit) clearEye(p GehorParts, paper rl.Color) {
	f := g.LogoFont
	scale := p.textSize / float32(f.BaseSize)
	before := rl.MeasureTextEx(f, "eh", p.textSize, 0).X
	info, ink := rl.GetGlyphInfo(f, 'ø'), rl.GetGlyphAtlasRec(f, 'ø')
	// the eye's middle is the middle of the letter's ink
	mx := p.text.X + before + (float32(info.OffsetX)+ink.Width/2)*scale
	my := p.text.Y + (float32(info.OffsetY)+ink.Height/2)*scale
	rl.DrawEllipse(int32(math.Round(float64(mx))),
		int32(math.Round(float64(my))),
		ink.Width*scale*0.30, ink.Height*scale*0.33, paper)
}

// drawLogoHalo draws the rubbing out behind "ehør" (49 passes of the
// letters in the paper's colour) from a texture painted once, so a
// frame draws one picture instead of 49 lines of text. The texture
// lies on whole pixels, and the letters in it keep their place within
// a pixel, so the picture is the same as drawn letter by letter.
func (g *Kit) drawLogoHalo(textPos rl.Vector2, textSize, r float32,
	paper rl.Color) {
	k := logoK()
	padPx := r + 4
	// where the texture's corner falls within a real pixel
	ds := look.DrawScale()
	at := rl.GetWorldToScreen2D(rl.NewVector2(textPos.X-padPx,
		textPos.Y-padPx), look.ViewCamera())
	fx := at.X*ds - float32(math.Floor(float64(at.X*ds)))
	fy := at.Y*ds - float32(math.Floor(float64(at.Y*ds)))
	colBits := float32(uint32(paper.R)<<16 | uint32(paper.G)<<8 |
		uint32(paper.B))
	key := [6]float32{textSize, r, k, colBits, fx, fy}
	h := &g.logoHalo
	if h.tex.ID == 0 || h.key != key {
		m := rl.MeasureTextEx(g.LogoFont, "ehør", textSize, 0)
		cw, ch := m.X+2*padPx, m.Y+2*padPx
		tw := int32(math.Ceil(float64(cw*k))) + 1
		th := int32(math.Ceil(float64(ch*k))) + 1
		if tw <= 1 || th <= 1 {
			return
		}
		if h.tex.ID != 0 {
			rl.UnloadRenderTexture(h.tex)
		}
		rt := rl.LoadRenderTexture(tw, th)
		rl.SetTextureFilter(rt.Texture, rl.FilterBilinear)
		rl.SetTextureWrap(rt.Texture, rl.WrapClamp)
		rl.BeginTextureMode(rt)
		// Clear RGB to paper with alpha 0 so BlendCustomSeparate keeps
		// straight RGB = paper and exact accumulated Porter-Duff alpha.
		rl.ClearBackground(rl.Color{R: paper.R, G: paper.G,
			B: paper.B, A: 0})
		const srcAlpha, one, oneMinusSrcAlpha = 0x0302, 1, 0x0303
		const add = 0x8006
		rl.SetBlendFactorsSeparate(srcAlpha, oneMinusSrcAlpha,
			one, oneMinusSrcAlpha, add, add)
		rl.BeginBlendMode(rl.BlendCustomSeparate)
		rl.PushMatrix()
		rl.Scalef(k, k, 1)
		// the letters' corner, with its place within a pixel
		ox, oy := padPx+fx/k, padPx+fy/k
		for i := 0; i < 48; i++ {
			a := float64(i) * math.Pi / 24
			d := rl.NewVector2(ox+r*float32(math.Cos(a)),
				oy+r*float32(math.Sin(a)))
			rl.DrawTextEx(g.LogoFont, "ehør", d, textSize, 0, paper)
		}
		rl.DrawTextEx(g.LogoFont, "ehør", rl.NewVector2(ox, oy),
			textSize, 0, paper)
		rl.PopMatrix()
		rl.EndBlendMode()
		rl.EndTextureMode()
		// raylib leaves a texture with no camera at all: without this
		// the rest of the frame is drawn small in the top left corner
		look.BeginView()
		h.key, h.tex = key, rt
		h.w, h.h = float32(tw)/k, float32(th)/k
	}
	t := h.tex.Texture
	src := rl.NewRectangle(0, 0, float32(t.Width), -float32(t.Height))
	// the corner on the whole pixel at or before the letters' own
	dst := rl.NewRectangle(textPos.X-padPx-fx/k, textPos.Y-padPx-fy/k,
		h.w, h.h)
	rl.DrawTexturePro(t, src, dst, rl.Vector2{}, 0, rl.White)
}

// StaffThick is how thick the lines of the name's staff are drawn:
// a clef's space × 0.16, as the web page's loading picture has it. What
// stands on that staff, like the bar of the day's goal, is drawn as thin.
func (g *Kit) StaffThick() float32 {
	return max(1, g.GehorSpace(GehorSize())*0.16)
}

// DrawGehor writes the name with a G clef for its G, on the baseline base.
// The clef is sized and placed by its own staff: the E line lies on the
// baseline and the H line on the top of the «e», so its curl is exactly
// the height of the small letters beside it; its tail hangs below. Between
// the clef's ink and the «e»'s is the same distance as between the ink of
// any two letters.
func (g *Kit) DrawGehor(x, base, size float32, color rl.Color) {
	if g.ClefFont.Texture.ID == 0 || g.LogoFont.Texture.ID == 0 {
		g.Title("Gehør", x, base-size*look.TextScale()*0.8, size, color)
		return
	}
	if t, at, ok := g.puffyLogo(size, color); ok {
		// the name drawn once, puffed up like the sugar (see puffyLogo)
		to := rl.NewRectangle(x+at.X, base+at.Y, at.Width, at.Height)
		rl.DrawTexturePro(t, whole(t), to, rl.Vector2{}, 0, rl.White)
		return
	}
	// not puffed: the clef and the letters straight from their fonts,
	// the clef five times, each a little to the side, so it is bolder
	p := g.GehorParts(x, base, size, g.LogoFont, g.ClefFont)
	for _, d := range []float32{-p.bold, -p.bold / 2, 0, p.bold / 2, p.bold} {
		at := rl.NewVector2(p.clef.X+d, p.clef.Y)
		rl.DrawTextCodepoint(g.ClefFont, 0xE050, at, p.clefSize, color)
	}
	rl.DrawTextEx(g.LogoFont, "ehør", p.text, p.textSize, 0, color)
}

// GehorParts is where the parts of the name go for a baseline at (x, base):
// where the clef and the letters are drawn, at what sizes, and the box of
// all the ink. It is measured from the fonts given, so the same layout can
// be drawn on the screen or painted into an image.
type GehorParts struct {
	// where the clef is drawn from (as DrawTextCodepoint)
	clef           rl.Vector2
	clefSize, bold float32
	text           rl.Vector2 // where «ehør» is drawn from
	textSize       float32
	Ink            rl.Rectangle
}

func (g *Kit) GehorParts(x, base, size float32, f, cf rl.Font) GehorParts {
	scale := size * look.TextScale() / float32(f.BaseSize)
	e := rl.GetGlyphInfo(f, 'e')
	hh := rl.GetGlyphInfo(f, 'h')
	eRec := rl.GetGlyphAtlasRec(f, 'e')
	hRec := rl.GetGlyphAtlasRec(f, 'h')
	// the baseline, from the top of the line: the foot of the «h», which
	// has no overshoot
	baseFromTop := (float32(hh.OffsetY) + hRec.Height) * scale
	space := eRec.Height * scale * 0.97 / 2
	gLine := base - space
	fs := 4 * space * 4.024
	cs := fs / float32(cf.BaseSize)
	clef := rl.GetGlyphInfo(cf, 0xE050)
	clefRec := rl.GetGlyphAtlasRec(cf, 0xE050)
	bold := space * 0.07
	cx := x + bold - float32(clef.OffsetX)*cs // the clef's ink begins at x
	inkRight := cx + bold + (float32(clef.OffsetX)+clefRec.Width)*cs
	// ink to ink between two letters: what «e» leaves on its right and
	// «h» on its left
	gap := (float32(e.AdvanceX) - float32(e.OffsetX) - eRec.Width +
		float32(hh.OffsetX)) * scale
	text := rl.NewVector2(inkRight+gap-float32(e.OffsetX)*scale,
		base-baseFromTop)
	ts := size * look.TextScale()
	right := text.X + rl.MeasureTextEx(f, "ehør", ts, 0).X
	top, bottom := gLine-ClefAbove*space, gLine+ClefBelow*space
	return GehorParts{
		clef: rl.NewVector2(cx, gLine-fs/2), clefSize: fs, bold: bold,
		text: text, textSize: ts,
		Ink: rl.NewRectangle(x, top, right-x, bottom-top),
	}
}

// puffedCache keeps the puffed pictures of plain shapes, by what they are.
var puffedCache = map[string]puffed{}

// drawPuffed draws the rectangles in parts as one thing blown up like the
// name, in its metal (metalPixels), with the measures of the web page's
// loading picture (web/loading.js): a cushion 0.35 of a staff space deep,
// smoothed over 0.05 of one; space is the staff space. The picture is
// painted once, at twice the size it is drawn, and kept.
func (g *Kit) drawPuffed(parts []rl.Rectangle, space float32, ink rl.Color) {
	depth := space * 0.35
	if len(parts) == 0 {
		return
	}
	box := look.Union(parts...)
	key := fmt.Sprint(parts, space, ink, look.Dark)
	p, ok := puffedCache[key]
	if !ok {
		const k = 2
		m := depth*2 + 2 // clear room round the ink
		W, H := int((box.Width+2*m)*k), int((box.Height+2*m)*k)
		cover := CoverOf(W, H, func(img *rl.Image) {
			for _, r := range parts {
				// from the canvas to the picture's own pixels
				at := rl.NewRectangle((r.X-box.X+m)*k,
					(r.Y-box.Y+m)*k, r.Width*k,
					r.Height*k)
				rl.ImageDrawRectangleRec(img, at, rl.White)
			}
		})
		smooth := max(1, int(math.Round(float64(space*k)/12*0.6)))
		// in the name's satin metal, as round bars (Sak 151)
		px := homeMetal(cover, W, H, float64(depth*k), smooth)
		tex := bake.PixelTexture(W, H, px)
		rl.SetTextureFilter(tex, rl.FilterBilinear)
		// the picture begins m outside the ink's corner, and is
		// drawn k times smaller than it is painted
		at := rl.NewRectangle(box.X-m, box.Y-m,
			float32(W)/k, float32(H)/k)
		p = puffed{tex: tex, at: at}
		keep(puffedCache, key, p)
	}
	rl.DrawTexturePro(p.tex, whole(p.tex), p.at, rl.Vector2{}, 0, rl.White)
}
