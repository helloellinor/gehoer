package menus

import (
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
	"gehoer/internal/kit"
	"gehoer/internal/localization"
	"gehoer/internal/look"
)

// No lesson's title lies under its listen button, in any language, on any
// phone or tablet lying down: where five columns are too narrow there are
// fewer, and the list is longer.
func TestLessonTitlesClearOfListen(t *testing.T) {
	if !look.Touch {
		t.Skip("on a Mac the list has one column")
	}
	text, label := kit.MeasureText, kit.MeasureLabel
	w, h := look.ScreenWidth, look.ScreenHeight
	old := look.SetDisplay(look.Display{
		WindowSize: func() (float32, float32) {
			return look.ScreenWidth, look.ScreenHeight
		}})
	defer func() {
		kit.MeasureText, kit.MeasureLabel = text, label
		look.SetDisplay(old)
		look.ScreenWidth, look.ScreenHeight = w, h
	}()
	programs := drill.BuildPrograms()
	p := &LessonList{State: &commons.State{Programs: programs}}
	// every letter half as wide as it is high, about as in the text font
	kit.MeasureText = func(s string, size float32) float32 {
		letters := float32(len([]rune(s)))
		return letters * size * look.TextScale() / 2
	}
	kit.MeasureLabel = func(s string, size float32) float32 {
		return kit.MeasureText(p.Tr(s), size)
	}
	covered := func(program int) bool {
		rows := p.buttonsAt(program, 0)
		return p.titleTooWide(rows, p.rowTitleSize(rows))
	}
	look.ScreenHeight = 800
	for _, look.ScreenWidth = range []float32{1200, 1422, 1772} {
		for _, p.Tongue = range localization.Languages {
			for i, program := range programs {
				if covered(i) {
					t.Errorf("%s, %v wide, %s", program.ID,
						look.ScreenWidth, p.Tongue.Name)
				}
			}
		}
	}
}
