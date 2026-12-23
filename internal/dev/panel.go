package dev

import (
	"encoding/json"
	"fmt"
	"gehoer/internal/game"
	"gehoer/internal/look"
	"gehoer/internal/material"
	"os"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The panel of the layout tool, beside the phone: where Claude's proposals
// come in and the user answers, so small parts of the program can be worked
// on together without losing the thread.
//
//   - build/forslag.json is written by Claude: the task at hand, and
//     proposals, each a title, a few words, and values for dials and moves.
//     The panel reads it again whenever it changes.
//   - The proposals are cards; a click shows one live on the phone.
//   - The dials (see internal/look's dials.go) are sliders: drag to
//     change, right-click for the default.
//   - A note, and «Godta», write build/svar.json: the proposal chosen,
//     every dial, every move and the note, for Claude to read.
//
// The panel is drawn as immediate-mode UI: each frame DrawPanel walks
// down the panel with a cursor, drawing each section in turn and asking
// the mouse and keys about what it just drew. What must outlive the frame
// (the note, the dial being dragged, the scroll) lives in panel below;
// whether the note has the keyboard lives in game.Typing, as the game
// must know it too.

type proposal struct {
	ID    string                `json:"id"`
	Title string                `json:"tittel"`
	About string                `json:"om"`
	Dials map[string]float32    `json:"rattar"`
	Moves map[string][2]float32 `json:"flytt"`
}

type proposals struct {
	Task  string     `json:"oppgåve"`
	Items []proposal `json:"forslag"`
}

var panel struct {
	file     proposals
	loadedAt time.Time // the file's time when read
	checked  int       // frames since the file was last looked at
	chosen   string
	note     string
	sentAt   float64
	scroll   float32
	dragDial string
}

// ProposalFile and AnswerFile are where proposals come in and answers go
// out.
var (
	ProposalFile = "build/forslag.json"
	AnswerFile   = "build/svar.json"
)

// readProposals reads ProposalFile again when it has changed. It looks at
// the file's time only every 30th frame, so the disk is not asked 60
// times a second, and keeps what it had if the file will not parse (it
// may be half written).
func readProposals() {
	if panel.checked--; panel.checked > 0 {
		return
	}
	panel.checked = 30
	st, err := os.Stat(ProposalFile)
	if err != nil || !st.ModTime().After(panel.loadedAt) {
		return
	}
	if data, err := os.ReadFile(ProposalFile); err == nil {
		var p proposals
		if json.Unmarshal(data, &p) == nil {
			panel.file, panel.loadedAt = p, st.ModTime()
		}
	}
}

// apply shows a proposal on the phone: its dials and its moves.
func apply(p proposal) {
	for name, v := range p.Dials {
		if r := look.Dials[name]; r != nil {
			r.Value = max(r.Min, min(r.Max, v))
		} else {
			look.ReadDial(name, v, v/4, v*4)
		}
	}
	for key, m := range p.Moves {
		game.SetNudge(key, rl.NewVector2(m[0], m[1]))
	}
	panel.chosen = p.ID
}

// answer writes AnswerFile: the proposal chosen, every dial, every move
// and the note, with the time. On success the «Godta» button says, for a
// moment, that it was sent.
func answer() {
	moves := map[string][2]float32{}
	for k, v := range game.Nudges() {
		moves[k] = [2]float32{v.X, v.Y}
	}
	out := struct {
		Time   string                `json:"tid"`
		Chosen string                `json:"forslag"`
		Dials  map[string]float32    `json:"rattar"`
		Moves  map[string][2]float32 `json:"flytt"`
		Note   string                `json:"merknad"`
	}{
		time.Now().Format(time.RFC3339), panel.chosen,
		look.DialValues(), moves, panel.note,
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err == nil {
		err = os.MkdirAll("build", 0o755)
	}
	if err == nil {
		err = os.WriteFile(AnswerFile, data, 0o644)
	}
	if err != nil {
		// and not shown as sent
		fmt.Fprintln(os.Stderr, "panel:", err)
		return
	}
	panel.sentAt = look.Seconds()
}

// cursor walks down the panel as it is drawn, one frame at a time: (x, y)
// is where the next thing goes, width how wide it may be. Every section
// draws at the cursor and moves y down past what it drew. The cursor also
// carries what every section asks of the frame: the game's fonts, the
// scale, and the mouse.
//
// All of it is in the window's own pixels. u is how many of those make a
// point, so sizes are written in points and multiplied by u.
type cursor struct {
	g           *game.Game
	u           float32
	x, y, width float32
	// the column's own left edge and width, before any section indents
	// x and narrows width
	left, full float32
	mouse      rl.Vector2 // in window pixels
	inPanel    bool       // the mouse is over the panel
	click      bool       // the left button went down over the panel
}

// newCursor starts a cursor at the top of the panel, which runs from x0
// to the window's right edge at w, with a margin all round. It reads the
// mouse once, for the whole frame.
func newCursor(g *game.Game, x0, w float32) *cursor {
	u := look.PointScale()
	m := rl.GetMousePosition()
	mouse := rl.NewVector2(m.X*u, m.Y*u)
	inPanel := mouse.X >= x0
	pad := 18 * u
	c := &cursor{
		g: g, u: u, mouse: mouse, inPanel: inPanel,
		click: inPanel && rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		x:     x0 + pad, y: pad, width: w - x0 - 2*pad,
	}
	c.left, c.full = c.x, c.width
	return c
}

// text draws s at the cursor, wrapped to its width, and moves the cursor
// down past it. size is in points.
func (c *cursor) text(s string, size float32, f rl.Font, col rl.Color) {
	px := size * c.u
	for _, line := range wrapText(f, s, px, c.width) {
		rl.DrawTextEx(f, line, rl.NewVector2(c.x, c.y), px, 0, col)
		c.y += size * c.u * 1.25
	}
}

// over is whether the mouse is over r.
func (c *cursor) over(r rl.Rectangle) bool {
	return rl.CheckCollisionPointRec(c.mouse, r)
}

// clicked is whether r was clicked this frame.
func (c *cursor) clicked(r rl.Rectangle) bool {
	return c.click && c.over(r)
}

// DrawPanel draws the panel over the window from x0 to the right edge, in
// the window's own pixels, and handles the mouse and keys on it. The
// layout tool calls it each frame through AfterDraw of its game.Platform,
// after the game has drawn the phone.
func DrawPanel(g *game.Game, x0 float32) {
	readProposals()
	w := float32(rl.GetRenderWidth())
	h := float32(rl.GetRenderHeight())
	windowPixels(w, h)
	c := newCursor(g, x0, w)

	bg := look.ButtonFill
	rl.DrawRectangleRec(rl.NewRectangle(x0, 0, w-x0, h), bg)
	edge := rl.NewRectangle(x0, 0, 2*c.u, h)
	rl.DrawRectangleRec(edge, look.Shade(bg, 0.9))
	if wheel := rl.GetMouseWheelMove(); wheel != 0 && c.inPanel {
		panel.scroll = min(0, panel.scroll+wheel*40*c.u)
	}
	c.y += panel.scroll

	drawTask(c)
	drawProposals(c)
	drawDials(c)
	drawNote(c)
	drawAccept(c)
	c.text("Dra delane på telefonen. Hjul over logoen: storleik. "+
		"O: snu. R: nullstill.", 12, g.TextFont, look.Muted)
}

// windowPixels sets raylib to draw in the window's own pixels, w by h,
// the whole of it, with y growing down: the game may have left it
// drawing in points, or in the phone's part of the window.
func windowPixels(w, h float32) {
	rl.Viewport(0, 0, int32(w), int32(h))
	rl.MatrixMode(rl.Projection)
	rl.LoadIdentity()
	rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
	rl.MatrixMode(rl.Modelview)
	rl.LoadIdentity()
}

// drawTask draws the panel's title and the task Claude is working on.
func drawTask(c *cursor) {
	c.text("Flytt", 26, c.g.TitleFont, look.Ink)
	c.y += 6 * c.u
	if panel.file.Task != "" {
		c.text(panel.file.Task, 14, c.g.TextFont, look.Ink)
	} else {
		c.text("Ingen oppgåve enno.", 14, c.g.TextFont, look.Muted)
	}
	c.y += 14 * c.u
}

// drawProposals draws each proposal as a card: its title over a few
// words. A card is measured first, then drawn under its text; the one
// chosen is outlined, and a click on one applies it.
func drawProposals(c *cursor) {
	g, u := c.g, c.u
	if len(panel.file.Items) > 0 {
		c.text("Forslag", 15, g.ButtonFont, look.Muted)
		c.y += 4 * u
	}
	for _, p := range panel.file.Items {
		top := c.y
		c.y += 10 * u
		// the text inside the card, indented
		c.x += 12 * u
		c.width -= 24 * u
		lines := len(wrapText(g.ButtonFont, p.Title, 16*u, c.width)) +
			len(wrapText(g.TextFont, p.About, 13*u, c.width))
		cardH := float32(lines)*14*u*1.25 + 24*u + 6*u
		card := rl.NewRectangle(c.left, top, c.full, cardH)
		fill := look.KeyFill
		if c.over(card) {
			fill = look.HoverFill
		}
		round := look.Corners{12 * u, 12 * u, 12 * u, 12 * u}
		look.DrawShape(card, round, fill)
		if panel.chosen == p.ID {
			rl.DrawRectangleRoundedLinesEx(card, 0.15, 8, 3*u,
				look.Blue)
		}
		c.text(p.Title, 16, g.ButtonFont, look.Ink)
		c.text(p.About, 13, g.TextFont, look.Muted)
		c.x -= 12 * u
		c.width += 24 * u
		c.y = top + cardH + 10*u
		if c.clicked(card) {
			apply(p)
		}
	}
}

// drawDials draws every dial (look.Dials) as a slider: its name and
// value, and the default when it has been changed. Pressing on the track
// takes the dial, and it follows the mouse while the button is held; a
// right-click puts it back to its default.
func drawDials(c *cursor) {
	g, u := c.g, c.u
	c.y += 8 * u
	if names := look.DialNames(); len(names) > 0 {
		c.text("Rattar", 15, g.ButtonFont, look.Muted)
		c.y += 4 * u
		for _, name := range names {
			drawDial(c, name, look.Dials[name])
		}
	}
	if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		panel.dragDial = ""
	}
}

// drawDial draws one dial of drawDials and answers the mouse on it.
func drawDial(c *cursor, name string, r *look.Dial) {
	g, u := c.g, c.u
	label := fmt.Sprintf("%s  %.2f", name, r.Value)
	if r.Value != r.Default {
		label += fmt.Sprintf("  (var %.2f)", r.Default)
	}
	c.text(label, 13, g.TextFont, look.Ink)
	track := rl.NewRectangle(c.x, c.y+4*u, c.width, 8*u)
	groove := look.Shade(look.ButtonFill, 0.88)
	rl.DrawRectangleRounded(track, 1, 8, groove)
	f := (r.Value - r.Min) / (r.Max - r.Min)
	knob := rl.NewVector2(track.X+track.Width*f, track.Y+track.Height/2)
	done := rl.NewRectangle(track.X, track.Y, track.Width*f, track.Height)
	rl.DrawRectangleRounded(done, 1, 8, look.Blue)
	material.DrawSugarBall(knob.X, knob.Y, 9*u, look.Blue, true)
	// the track with room round it, easier to hit
	hit := rl.NewRectangle(track.X-10*u, track.Y-12*u,
		track.Width+20*u, track.Height+24*u)
	if c.clicked(hit) {
		panel.dragDial = name
	}
	right := rl.IsMouseButtonPressed(rl.MouseButtonRight)
	if c.inPanel && right && c.over(hit) {
		r.Value = r.Default
	}
	if panel.dragDial == name && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		t := max(0, min(1, (c.mouse.X-track.X)/track.Width))
		r.Value = r.Min + t*(r.Max-r.Min)
	}
	c.y += 28 * u
}

// drawNote draws the note to Claude in a box that grows with it. A click
// in the box gives it the keyboard (game.Typing), a click elsewhere in
// the panel takes it away. While typing, the characters of the frame are
// added and backspace takes the last one; a bar blinks where the next
// one goes.
func drawNote(c *cursor) {
	g, u := c.g, c.u
	c.y += 6 * u
	c.text("Merknad", 15, g.ButtonFont, look.Muted)
	c.y += 4 * u
	size, inner := 14*u, c.width-20*u
	// measured with the bar, so the box is tall enough when it blinks
	noteLines := wrapText(g.TextFont, panel.note+"|", size, inner)
	boxH := max(70*u, float32(len(noteLines))*14*u*1.3+20*u)
	box := rl.NewRectangle(c.x, c.y, c.width, boxH)
	round := look.Corners{10 * u, 10 * u, 10 * u, 10 * u}
	look.DrawShape(box, round, look.KeyFill)
	if game.Typing {
		rl.DrawRectangleRoundedLinesEx(box, 0.15, 8, 2*u, look.Blue)
	}
	if c.click {
		game.Typing = c.over(box)
	}
	if game.Typing {
		typeInto(&panel.note)
	}
	ty := c.y + 10*u
	shownNote := panel.note
	if game.Typing && int(look.Seconds()*2)%2 == 0 {
		shownNote += "|"
	}
	at := func(y float32) rl.Vector2 { return rl.NewVector2(c.x+10*u, y) }
	if shownNote == "" {
		rl.DrawTextEx(g.TextFont, "Skriv kva du meiner …", at(ty),
			size, 0, look.Faint)
	}
	for _, line := range wrapText(g.TextFont, shownNote, size, inner) {
		rl.DrawTextEx(g.TextFont, line, at(ty), size, 0, look.Ink)
		ty += 14 * u * 1.3
	}
	c.y += box.Height + 12*u
}

// typeInto adds the characters typed this frame to s, and takes off the
// last one for backspace, held down or not. Backspace is read with
// rl.IsKeyPressed and not the game's keyHit: keyHit only marks a key as
// taken so it thwocks, and while game.Typing is set every key thwocks.
func typeInto(s *string) {
	for ch := rl.GetCharPressed(); ch != 0; ch = rl.GetCharPressed() {
		*s += string(rune(ch))
	}
	back := rl.IsKeyPressed(rl.KeyBackspace) ||
		rl.IsKeyPressedRepeat(rl.KeyBackspace)
	if back && *s != "" {
		rs := []rune(*s)
		*s = string(rs[:len(rs)-1])
	}
}

// drawAccept draws «Godta», which saves the arrangement and writes the
// answer (answer); for two seconds after, it says it was sent.
func drawAccept(c *cursor) {
	g, u := c.g, c.u
	send := rl.NewRectangle(c.x, c.y, c.width, 46*u)
	fill := look.Ink
	if c.over(send) {
		fill = look.Shade(look.Ink, 3)
	}
	round := look.Corners{12 * u, 12 * u, 12 * u, 12 * u}
	look.DrawShape(send, round, fill)
	label := "Godta"
	if panel.sentAt > 0 && look.Seconds()-panel.sentAt < 2 {
		label = "Sendt til Claude"
	}
	size := 18 * u
	lw := rl.MeasureTextEx(g.ButtonFont, label, size, 0).X
	at := rl.NewVector2(send.X+(send.Width-lw)/2,
		send.Y+(send.Height-size)/2)
	rl.DrawTextEx(g.ButtonFont, label, at, size, 0, rl.White)
	if c.clicked(send) {
		game.SaveArrangement(g)
		answer()
	}
	c.y += send.Height + 14*u
}

// wrapText breaks text into lines no wider than width, at spaces; a
// newline always breaks. A word wider than width stands alone on its
// line, as it cannot be broken.
func wrapText(f rl.Font, s string, size, width float32) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if line != "" &&
				rl.MeasureTextEx(f, try, size, 0).X > width {
				lines = append(lines, line)
				line = word
			} else {
				line = try
			}
		}
		lines = append(lines, line)
	}
	return lines
}
