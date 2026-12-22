package game

import (
	"fmt"
	"gehoer/internal/control"
	"gehoer/internal/drill"
	"gehoer/internal/look"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// buttonH and buttonGap are look's, by their old names here: the
// rhythm screen (internal/rhythm) lays its buttons out by them too.
const buttonH, buttonGap = look.ButtonH, look.ButtonGap

// macColumns is how many answers stand in a row on the Mac: four, or,
// when there are more than eight, six or five, if their names still fit
// at full size, so there are two rows, not three, and the piano keeps its
// size.
func (g *Game) macColumns() int {
	n := len(g.lesson.Choices)
	if look.Touch || n <= 8 {
		return 4
	}
	key := fmt.Sprint(g.kind, g.lesson.Choices, g.Tongue.Name,
		look.ScreenWidth)
	if key != g.columnsFor {
		// asked many times a frame: worked out once for a lesson and
		// a width, when the answers are laid out, so never in the
		// midst of drawing
		g.columnsFor, g.columns = key, g.macColumnsNow()
	}
	return g.columns
}

func (g *Game) macColumnsNow() int {
	n := len(g.lesson.Choices)
	for _, cols := range []int{6, 5} {
		w := (look.ScreenWidth - 2*look.Margin -
			float32(cols-1)*buttonGap) / float32(cols)
		fits := true
		for i := 0; i < n && fits; i++ {
			fits = g.WidthIn(g.ButtonFont, g.Tr(g.shapeOf(i).Name), 24) <= w-20
		}
		if fits {
			return cols
		}
	}
	return 4
}

// choiceButtons lays out one button per choice of the lesson, four to a row
// (on the Mac maybe more: macColumns).
func (g *Game) choiceButtons() []control.Button {
	h, gap := float32(buttonH), float32(buttonGap)
	n := len(g.lesson.Choices)
	cols := g.macColumns()
	w := (look.ScreenWidth - 2*look.Margin - float32(cols-1)*gap) /
		float32(cols)
	var out []control.Button
	var phone []rl.Rectangle
	var top float32
	if look.Touch {
		phone = g.phoneChoices(n)
	} else {
		top = g.macAnswersTop()
	}
	for i := 0; i < n; i++ {
		row := i / cols
		inRow := cols
		if row == (n-1)/cols {
			inRow = n - row*cols
		}
		left := (look.ScreenWidth -
			(float32(inRow)*w + float32(inRow-1)*gap)) / 2
		b := control.Button{
			Rect: rl.NewRectangle(left+float32(i%cols)*(w+gap),
				top+float32(row)*(h+gap), w, h),
			Label: g.choiceLabel(i),
			Key:   g.shapeOf(i).Key,
		}
		if look.Touch {
			b.Rect, b.OnPanel = phone[i], true
			b.Corners = look.Corners{look.Small, look.Small,
				look.Small, look.Small}
		}
		if g.kind == drill.KindDegree {
			b.Key = fmt.Sprint(g.lesson.Choices[i] + 1) // the degree's number
		} else if g.kind != drill.KindInterval && i < 10 {
			b.Key = fmt.Sprint((i + 1) % 10)
		}
		out = append(out, b)
	}
	if g.circle() {
		g.placeCircle(out)
	}
	// all the answers have the text size of the one that needs the smallest
	common := float32(24)
	for _, b := range out {
		if b.Rect.Height < 40 {
			common = min(common, 18)
		}
		for common > 12 && g.WidthIn(g.ButtonFont, b.Label, common) >
			b.Rect.Width-20 {
			common--
		}
	}
	for i := range out {
		out[i].Size = common
	}
	if !look.Touch && len(out) > 0 {
		rs := make([]rl.Rectangle, len(out))
		for i, b := range out {
			rs[i] = b.Rect
		}
		d := moved("svar", look.Union(rs...))
		for i := range out {
			out[i].Rect = shift(out[i].Rect, d)
		}
	}
	return out
}

func (g *Game) controlButtons() (replay, next, mode control.Button) {
	if look.Touch {
		l := g.phoneLayoutNow()
		return l.replay, l.next, l.mode
	}
	// on the columns of the answers above: «Neste», the one most pressed,
	// spans the two middle ones; with no direction to choose, the two
	// buttons share the row half and half
	const h, gap = buttonH, buttonGap
	col := (look.ScreenWidth - 2*look.Margin - 3*gap) / 4
	at := func(from, span int) rl.Rectangle {
		return rl.NewRectangle(look.Margin+float32(from)*(col+gap),
			macControlsY, float32(span)*col+float32(span-1)*gap, h)
	}
	replay = control.Button{Rect: at(0, 1), Label: "Spel om att",
		Key: "mellomrom"}
	next = control.Button{Rect: at(1, 2), Label: "Neste", Key: "return"}
	mode = control.Button{Rect: at(3, 1), Key: "M"}
	if g.mode != modeFree {
		replay.Rect, next.Rect = at(0, 2), at(2, 2)
	}
	d := moved("knappar", look.Union(replay.Rect, next.Rect, mode.Rect))
	replay.Rect, next.Rect = shift(replay.Rect, d), shift(next.Rect, d)
	mode.Rect = shift(mode.Rect, d)
	return
}
