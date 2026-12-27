package drill

import (
	"os"
	"testing"

	"gehoer/internal/files"
)

// A step grows surer by one, and a miss brings the help back.
func TestGradeStep(t *testing.T) {
	p, s := &Progress{}, ScaleStep{Scale: scaleHarmonic, Lower: 5}
	if s.Key() != "2/5/u" {
		t.Errorf("the key is %q, and must never change", s.Key())
	}
	for i, c := range []struct {
		right bool
		want  int
	}{
		{false, 0}, {true, 1}, {true, 2}, {true, 3}, {true, 3},
		{false, 1}, {false, 0},
	} {
		if p.GradeStep(s, c.right); p.Sureness(s) != c.want {
			t.Errorf("answer %d: %d, want %d", i+1,
				p.Sureness(s), c.want)
		}
	}
	s.Down = true
	if p.Sureness(s) != 0 {
		t.Error("the same step down is another")
	}
}

// The steps are saved beside all else, and change nothing of it.
func TestScaleStepsAreSaved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := savedPath(t, "framgang.json")
	old := `{"best":{"skalaer/1":90},"stars":4,"xp":12,"scoreScale":2}`
	if err := files.WriteSaved(path, []byte(old)); err != nil {
		t.Fatal(err)
	}
	s := ScaleStep{Scale: scaleMajor, Lower: 2, Down: true}
	LoadProgress().GradeStep(s, true)
	p := LoadProgress()
	if p.Sureness(s) != 1 || p.Best["skalaer/1"] != 90 ||
		p.Stars != 4 || p.XP != 12 {
		data, _ := os.ReadFile(path)
		t.Errorf("saved as %s", data)
	}
}
