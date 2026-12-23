package menus

import (
	"testing"

	"gehoer/internal/commons"
	"gehoer/internal/drill"
)

// The collection's picture is there to show every look a medal has: all
// three metals, and the ring where none is won.
func TestCollectionPreview(t *testing.T) {
	drill.BuildShapes()
	p := &Collection{State: &commons.State{Progress: &drill.Progress{}}}
	p.Preview()
	shown := map[int]bool{}
	for s := range drill.Shapes[drill.KindInterval] {
		key := drill.MedalKey(drill.KindInterval, s, false)
		shown[p.Progress.Medals[key]] = true
	}
	for level := drill.MedalNone; level <= drill.MedalGold; level++ {
		if !shown[level] {
			t.Errorf("no interval shows the medal %d", level)
		}
	}
}

// The lesson list's picture shows a lesson passed, one tried and not
// passed, and so one after them that is still closed.
func TestLessonListPreview(t *testing.T) {
	programs := drill.BuildPrograms()
	p := &LessonList{State: &commons.State{Programs: programs,
		Progress: &drill.Progress{Best: map[string]int{}}}}
	p.Preview(0)
	if !p.LessonOpen(0, 1) {
		t.Error("the first lesson is not passed")
	}
	if _, tried := p.Progress.BestScore(programs[0].ID, 1); !tried {
		t.Error("the second lesson is not tried")
	}
	if p.LessonOpen(0, 2) {
		t.Error("the second lesson is passed")
	}
}
