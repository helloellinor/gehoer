package drill

import (
	"fmt"
	"slices"
	"testing"

	"gehoer/internal/localization"
)

// The ids are the keys of the progress file: one gone or renamed
// loses every player's progress in that program.
func TestBuildProgramsKeepsIDs(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	var ids []string
	for _, p := range BuildPrograms() {
		ids = append(ids, p.ID)
	}
	for _, id := range []string{
		"intervall", "bass", "tonestige", "intervall-stille",
		"akkordar", "skalaer", "forteikn", "tonekjonn",
		"tonekjonn-treklang", "tonetrinn", "kvintsirkel",
	} {
		if !slices.Contains(ids, id) {
			t.Errorf("no program %q any more", id)
		}
	}
	for _, st := range RhythmStages {
		if id := "rhythm-" + st.ID; !slices.Contains(ids, id) {
			t.Errorf("no program %q for its stage", id)
		}
	}
}

// ownScreen: a program drawn by a screen of its own, which asks no
// shapes from its lessons.
func ownScreen(p Program) bool { return p.Step || p.KeySigs }

// shapeCount is how many shapes a program's choices can name.
func shapeCount(p Program) int {
	if p.Kind == KindRhythm {
		return len(Cells)
	}
	return len(Shapes[p.Kind])
}

// programRules hold for every program; each says how p breaks it,
// or "".
var programRules = []struct {
	name   string
	broken func(p Program) string
}{
	{"has an id, a title and lessons", func(p Program) string {
		if p.ID == "" || p.Title == "" || len(p.Lessons) == 0 {
			return "id, title or lessons missing"
		}
		return ""
	}},
	{"its kind is one the game has", func(p Program) string {
		if p.Kind < 0 || p.Kind > KindRhythm {
			return fmt.Sprintf("kind %d", p.Kind)
		}
		return ""
	}},
	{"lesson titles differ", func(p Program) string {
		seen := map[string]bool{}
		for _, l := range p.Lessons {
			if seen[l.Title] {
				return l.Title + " twice"
			}
			seen[l.Title] = true
		}
		return ""
	}},
	{"the bass clef has intervals", func(p Program) string {
		if p.Bass && p.Kind != KindInterval {
			return "bass"
		}
		return ""
	}},
	{"the circle is of degrees", func(p Program) string {
		if p.Circle && p.Kind != KindDegree {
			return "circle"
		}
		if len(p.Signs) > 0 && !p.Circle {
			return "signs off the circle"
		}
		return ""
	}},
	{"signs name lessons", func(p Program) string {
		for i := range p.Signs {
			if i < 0 || i >= len(p.Lessons) {
				return fmt.Sprintf("sign %d", i)
			}
		}
		return ""
	}},
	{"a rhythm program is its stage's", func(p Program) string {
		if p.Kind != KindRhythm {
			return ""
		}
		if p.Stage < 0 || p.Stage >= len(RhythmStages) {
			return fmt.Sprintf("stage %d", p.Stage)
		}
		want := "rhythm-" + RhythmStages[p.Stage].ID
		if p.ID != want {
			return "id is not " + want
		}
		return ""
	}},
}

// lessonRules hold for every lesson l of every program p.
var lessonRules = []struct {
	name   string
	broken func(p Program, l Lesson) string
}{
	{"has a title", func(p Program, l Lesson) string {
		if l.Title == "" {
			return "no title"
		}
		return ""
	}},
	{"choices are shapes of its kind", func(p Program, l Lesson) string {
		for _, c := range l.Choices {
			if c < 0 || c >= shapeCount(p) {
				return fmt.Sprintf("choice %d", c)
			}
		}
		return ""
	}},
	{"choices differ", func(p Program, l Lesson) string {
		seen := map[int]bool{}
		for _, c := range l.Choices {
			if seen[c] {
				return fmt.Sprintf("choice %d twice", c)
			}
			seen[c] = true
		}
		return ""
	}},
	{"asks two or more, and has an end",
		func(p Program, l Lesson) string {
			if ownScreen(p) {
				return ""
			}
			if len(l.Choices) < 2 || l.Questions <= 0 {
				return fmt.Sprintf("%d choices, %d questions",
					len(l.Choices), l.Questions)
			}
			return ""
		}},
	{"on a screen of its own, asks no shapes",
		func(p Program, l Lesson) string {
			if ownScreen(p) &&
				(l.Choices != nil || l.Questions != 0) {
				return "choices or questions"
			}
			return ""
		}},
	{"style is one of the three", func(p Program, l Lesson) string {
		if l.Style < 0 || l.Style >= StyleCount {
			return fmt.Sprintf("style %d", l.Style)
		}
		return ""
	}},
	{"inversions are of chords", func(p Program, l Lesson) string {
		if l.Inverted && p.Kind != KindChord {
			return "inverted"
		}
		return ""
	}},
	{"a moving key is for degrees", func(p Program, l Lesson) string {
		if l.Keys && p.Kind != KindDegree {
			return "keys"
		}
		return ""
	}},
	// Written reads the choices as intervals, whatever the kind; a
	// rhythm lesson's choices are cells, and it never reaches the
	// exercise screen that asks (startLesson sends it to startRhythm)
	{"written lessons are of intervals",
		func(p Program, l Lesson) string {
			if p.Kind == KindRhythm {
				return ""
			}
			if l.Written() && p.Kind != KindInterval {
				return "written"
			}
			return ""
		}},
}

// Every program and every lesson is one the game can play.
func TestBuildProgramsRules(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	programs := BuildPrograms()
	for _, r := range programRules {
		t.Run(r.name, func(t *testing.T) {
			for _, p := range programs {
				if s := r.broken(p); s != "" {
					t.Errorf("%s: %s", p.ID, s)
				}
			}
		})
	}
	for _, r := range lessonRules {
		t.Run(r.name, func(t *testing.T) {
			for _, p := range programs {
				for i, l := range p.Lessons {
					s := r.broken(p, l)
					if s != "" {
						t.Errorf("%s lesson %d: %s",
							p.ID, i, s)
					}
				}
			}
		})
	}
}

// The programs are new each time they are built, their ids differ,
// and each stands on a home card.
func TestBuildProgramsWhole(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	programs := BuildPrograms()
	seen := map[string]bool{}
	for _, p := range programs {
		if seen[p.ID] {
			t.Errorf("%q twice", p.ID)
		}
		seen[p.ID] = true
	}

	again := BuildPrograms()
	again[0].Lessons[0].Choices[0] = -1
	if programs[0].Lessons[0].Choices[0] == -1 {
		t.Error("two builds share their lessons")
	}

	shown := map[int]bool{}
	for _, g := range BuildGroups(programs) {
		for _, p := range g.Programs {
			if p < 0 || p >= len(programs) {
				t.Fatalf("%q: program %d", g.Title, p)
			}
			shown[p] = true
		}
	}
	for i, p := range programs {
		if !shown[i] {
			t.Errorf("%s is on no card", p.ID)
		}
	}
}
