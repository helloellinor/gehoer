package game

import (
	"encoding/json"
	"fmt"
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
//   - The dials (see dials.go) are sliders: drag to change, right-click
//     for the default.
//   - A note, and «Godta», write build/svar.json: the proposal chosen, every
//     dial, every move and the note, for Claude to read.

// AfterDraw, when set, is drawn over the whole window after the game,
// before the frame is shown: the layout tool's panel.
var AfterDraw func()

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
	typing   bool
	sentAt   float64
	scroll   float32
	dragDial string
}

// ProposalFile and AnswerFile are where proposals come in and answers go out.
var (
	ProposalFile = "build/forslag.json"
	AnswerFile   = "build/svar.json"
)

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
		nudges[key] = rl.NewVector2(m[0], m[1])
	}
	panel.chosen = p.ID
}

func answer() {
	moves := map[string][2]float32{}
	for k, v := range nudges {
		moves[k] = [2]float32{v.X, v.Y}
	}
	out := struct {
		Time   string                `json:"tid"`
		Chosen string                `json:"forslag"`
		Dials  map[string]float32    `json:"rattar"`
		Moves  map[string][2]float32 `json:"flytt"`
		Note   string                `json:"merknad"`
	}{time.Now().Format(time.RFC3339), panel.chosen, look.DialValues(), moves, panel.note}
	data, err := json.MarshalIndent(out, "", "  ")
	if err == nil {
		err = os.MkdirAll("build", 0o755)
	}
	if err == nil {
		err = os.WriteFile(AnswerFile, data, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "panel:", err) // and not shown as sent
		return
	}
	panel.sentAt = look.Seconds()
}

// DrawPanel draws the panel over the window from x to the right edge, in
// the window's own pixels, and handles the mouse and keys on it.
func (g *Game) DrawPanel(x0 float32) {
	readProposals()
	w, h := float32(rl.GetRenderWidth()), float32(rl.GetRenderHeight())
	// draw in the window's own pixels, the whole of it
	rl.Viewport(0, 0, int32(w), int32(h))
	rl.MatrixMode(rl.Projection)
	rl.LoadIdentity()
	rl.Ortho(0, float64(w), float64(h), 0, 0, 1)
	rl.MatrixMode(rl.Modelview)
	rl.LoadIdentity()

	u := look.PointScale()
	m := rl.GetMousePosition()
	mouse := rl.NewVector2(m.X*u, m.Y*u)
	inPanel := mouse.X >= x0
	click := inPanel && rl.IsMouseButtonPressed(rl.MouseButtonLeft)

	rl.DrawRectangleRec(rl.NewRectangle(x0, 0, w-x0, h), look.ButtonFill)
	rl.DrawRectangleRec(rl.NewRectangle(x0, 0, 2*u, h), look.Shade(look.ButtonFill, 0.9))
	if wheel := rl.GetMouseWheelMove(); wheel != 0 && inPanel {
		panel.scroll = min(0, panel.scroll+wheel*40*u)
	}
	pad := 18 * u
	x, y := x0+pad, pad+panel.scroll
	width := w - x0 - 2*pad
	text := func(s string, size float32, f rl.Font, c rl.Color) {
		for _, line := range wrapText(f, s, size*u, width) {
			rl.DrawTextEx(f, line, rl.NewVector2(x, y), size*u, 0, c)
			y += size * u * 1.25
		}
	}

	text("Flytt", 26, g.TitleFont, look.Ink)
	y += 6 * u
	if panel.file.Task != "" {
		text(panel.file.Task, 14, g.TextFont, look.Ink)
	} else {
		text("Ingen oppgåve enno.", 14, g.TextFont, look.Muted)
	}
	y += 14 * u

	// the proposals
	if len(panel.file.Items) > 0 {
		text("Forslag", 15, g.ButtonFont, look.Muted)
		y += 4 * u
	}
	for _, p := range panel.file.Items {
		top := y
		y += 10 * u
		x += 12 * u
		width -= 24 * u
		// measure, then draw the card under the text
		lines := len(wrapText(g.ButtonFont, p.Title, 16*u, width)) + len(wrapText(g.TextFont, p.About, 13*u, width))
		cardH := float32(lines)*14*u*1.25 + 24*u + 6*u
		card := rl.NewRectangle(x0+pad, top, w-x0-2*pad, cardH)
		active := panel.chosen == p.ID
		fill := look.KeyFill
		if rl.CheckCollisionPointRec(mouse, card) {
			fill = look.HoverFill
		}
		look.DrawShape(card, look.Corners{12 * u, 12 * u, 12 * u, 12 * u}, fill)
		if active {
			rl.DrawRectangleRoundedLinesEx(card, 0.15, 8, 3*u, look.Blue)
		}
		text(p.Title, 16, g.ButtonFont, look.Ink)
		text(p.About, 13, g.TextFont, look.Muted)
		x -= 12 * u
		width += 24 * u
		y = top + cardH + 10*u
		if click && rl.CheckCollisionPointRec(mouse, card) {
			apply(p)
		}
	}

	// the dials
	y += 8 * u
	if names := look.DialNames(); len(names) > 0 {
		text("Rattar", 15, g.ButtonFont, look.Muted)
		y += 4 * u
		for _, name := range names {
			r := look.Dials[name]
			label := fmt.Sprintf("%s  %.2f", name, r.Value)
			if r.Value != r.Default {
				label += fmt.Sprintf("  (var %.2f)", r.Default)
			}
			text(label, 13, g.TextFont, look.Ink)
			track := rl.NewRectangle(x, y+4*u, width, 8*u)
			rl.DrawRectangleRounded(track, 1, 8, look.Shade(look.ButtonFill, 0.88))
			f := (r.Value - r.Min) / (r.Max - r.Min)
			knob := rl.NewVector2(track.X+track.Width*f, track.Y+track.Height/2)
			rl.DrawRectangleRounded(rl.NewRectangle(track.X, track.Y, track.Width*f, track.Height), 1, 8, look.Blue)
			material.DrawSugarBall(knob.X, knob.Y, 9*u, look.Blue, true)
			hit := rl.NewRectangle(track.X-10*u, track.Y-12*u, track.Width+20*u, track.Height+24*u)
			if click && rl.CheckCollisionPointRec(mouse, hit) {
				panel.dragDial = name
			}
			if inPanel && rl.IsMouseButtonPressed(rl.MouseButtonRight) && rl.CheckCollisionPointRec(mouse, hit) {
				r.Value = r.Default
			}
			if panel.dragDial == name && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
				t := max(0, min(1, (mouse.X-track.X)/track.Width))
				r.Value = r.Min + t*(r.Max-r.Min)
			}
			y += 28 * u
		}
	}
	if rl.IsMouseButtonReleased(rl.MouseButtonLeft) {
		panel.dragDial = ""
	}

	// the note, and the answer
	y += 6 * u
	text("Merknad", 15, g.ButtonFont, look.Muted)
	y += 4 * u
	noteLines := wrapText(g.TextFont, panel.note+"|", 14*u, width-20*u)
	box := rl.NewRectangle(x, y, width, max(70*u, float32(len(noteLines))*14*u*1.3+20*u))
	look.DrawShape(box, look.Corners{10 * u, 10 * u, 10 * u, 10 * u}, look.KeyFill)
	if panel.typing {
		rl.DrawRectangleRoundedLinesEx(box, 0.15, 8, 2*u, look.Blue)
	}
	if click {
		panel.typing = rl.CheckCollisionPointRec(mouse, box)
	}
	if panel.typing {
		for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
			panel.note += string(rune(c))
		}
		if (keyHit(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)) && panel.note != "" {
			rs := []rune(panel.note)
			panel.note = string(rs[:len(rs)-1])
		}
	}
	ty := y + 10*u
	shownNote := panel.note
	if panel.typing && int(look.Seconds()*2)%2 == 0 {
		shownNote += "|"
	}
	if shownNote == "" {
		rl.DrawTextEx(g.TextFont, "Skriv kva du meiner …", rl.NewVector2(x+10*u, ty), 14*u, 0, look.Faint)
	}
	for _, line := range wrapText(g.TextFont, shownNote, 14*u, width-20*u) {
		rl.DrawTextEx(g.TextFont, line, rl.NewVector2(x+10*u, ty), 14*u, 0, look.Ink)
		ty += 14 * u * 1.3
	}
	y += box.Height + 12*u

	send := rl.NewRectangle(x, y, width, 46*u)
	fill := look.Ink
	if rl.CheckCollisionPointRec(mouse, send) {
		fill = look.Shade(look.Ink, 3)
	}
	look.DrawShape(send, look.Corners{12 * u, 12 * u, 12 * u, 12 * u}, fill)
	label := "Godta"
	if panel.sentAt > 0 && look.Seconds()-panel.sentAt < 2 {
		label = "Sendt til Claude"
	}
	lw := rl.MeasureTextEx(g.ButtonFont, label, 18*u, 0).X
	rl.DrawTextEx(g.ButtonFont, label, rl.NewVector2(send.X+(send.Width-lw)/2, send.Y+(send.Height-18*u)/2), 18*u, 0, rl.White)
	if click && rl.CheckCollisionPointRec(mouse, send) {
		g.saveArrangement()
		answer()
	}
	y += send.Height + 14*u

	text("Dra delane på telefonen. Hjul over logoen: storleik. O: snu. R: nullstill.", 12, g.TextFont, look.Muted)
}

// wrapText breaks text into lines no wider than width.
func wrapText(f rl.Font, s string, size, width float32) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if line != "" && rl.MeasureTextEx(f, try, size, 0).X > width {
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

// Typing reports whether the panel's note has the keyboard, so the keys
// do not also move or turn things.
func Typing() bool { return panel.typing }
