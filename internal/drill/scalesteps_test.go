package drill

import (
	"encoding/json"
	"maps"
	"math/rand/v2"
	"os"
	"testing"
	"time"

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

// Steps saved before they had times are read as they are, and one gets
// its time when it is practised.
func TestStepsWithoutTimes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := savedPath(t, "framgang.json")
	old := `{"best":{},"scaleSteps":{"0/2/d":3,"2/5/u":1},"scoreScale":2}`
	if err := files.WriteSaved(path, []byte(old)); err != nil {
		t.Fatal(err)
	}
	p := LoadProgress()
	third := ScaleStep{Scale: scaleMajor, Lower: 2, Down: true}
	sixth := ScaleStep{Scale: scaleHarmonic, Lower: 5}
	if p.Sureness(third) != 3 || p.Sureness(sixth) != 1 {
		t.Fatalf("read as %v", p.ScaleSteps)
	}
	p.GradeStep(third, false)
	p = LoadProgress()
	if p.Sureness(third) != 1 || p.Sureness(sixth) != 1 ||
		p.ScaleStepsAt["0/2/d"] == 0 || len(p.ScaleStepsAt) != 1 {
		t.Errorf("then %v at %v", p.ScaleSteps, p.ScaleStepsAt)
	}
}

// Two games open at once: a miss in the one is not undone by the other,
// nor what the other has practised.
func TestTwoGamesKeepEachOthersSteps(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	first, second := ScaleStep{}, ScaleStep{Lower: 1}
	p := LoadProgress()
	for range 3 {
		p.GradeStep(first, true)
	}
	a, b := LoadProgress(), LoadProgress()
	a.GradeStep(first, false)
	b.GradeStep(second, true)
	a.AddStar()
	got := LoadProgress()
	if got.Sureness(first) != 1 || got.Sureness(second) != 1 {
		t.Errorf("saved %v", got.ScaleSteps)
	}
}

// An answer counts after the one before it, though the clock is set back.
func TestStepAfterClockSetBack(t *testing.T) {
	old := Now
	defer func() { Now = old }()
	p, s := &Progress{}, ScaleStep{}
	Now = func() time.Time { return time.Unix(2000, 0) }
	p.GradeStep(s, true)
	before := Progress{ScaleSteps: maps.Clone(p.ScaleSteps),
		ScaleStepsAt: maps.Clone(p.ScaleStepsAt)}
	Now = func() time.Time { return time.Unix(1000, 0) }
	p.GradeStep(s, false)
	if p.JoinScaleSteps(&before); p.Sureness(s) != 0 {
		t.Error("the answer before it came back")
	}
}

// Whatever two or three devices have, their steps are joined to the same
// in any order and any number of times, and the last practice stands.
func TestJoinScaleSteps(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	device := func() *Progress {
		p := &Progress{}
		for _, key := range []string{"0/0/u", "0/1/u", "0/2/d"} {
			if r.IntN(4) > 0 { // few times, so that many are equal
				p.setStep(key, r.IntN(4), int64(r.IntN(4)))
			}
		}
		return p
	}
	joined := func(all ...*Progress) string {
		p := &Progress{}
		for _, one := range all {
			p.JoinScaleSteps(one)
			if !p.HasScaleSteps(one) {
				t.Fatal("joined, and has not all of it")
			}
		}
		data, _ := json.Marshal([]any{p.ScaleSteps, p.ScaleStepsAt})
		return string(data)
	}
	for range 5000 {
		a, b, c := device(), device(), device()
		want := joined(a, b, c)
		for _, got := range []string{joined(c, b, a), joined(b, a, c),
			joined(a, b, a, c, b, c)} {
			if got != want {
				t.Fatalf("%s and %s", got, want)
			}
		}
		for key, at := range a.ScaleStepsAt {
			if at > b.ScaleStepsAt[key] {
				p := &Progress{}
				p.JoinScaleSteps(b)
				p.JoinScaleSteps(a)
				if p.ScaleSteps[key] != a.ScaleSteps[key] {
					t.Fatalf("%s is not the last", key)
				}
			}
		}
	}
}
