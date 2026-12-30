package game

import (
	"fmt"
	"testing"

	"gehoer/internal/look"
	"gehoer/internal/voice"
)

// gainRun is a run of points won, with what is to come of them.
type gainRun struct {
	name  string
	mode  mode
	best  int
	gains []int // one after the other
	// at which gain, from 1, each line is said; 0 for never
	recordAt, chaseAt int
	kept              int // the record saved when all is won
}

// Points won outside a right answer, as the hidden tone's: what is said
// of them, and what is saved.
func TestGain(t *testing.T) {
	seconds := look.Seconds
	defer func() { look.Seconds = seconds }()
	look.Seconds = func() float64 { return 10 }
	for _, c := range []gainRun{
		{"the first run has no record to beat", modeBlitz, 0,
			[]int{100, 200}, 0, 0, 300},
		{"near, then past", modeBlitz, 300,
			[]int{200, 60, 40, 1, 50}, 4, 2, 351},
		{"near is 85 of 100", modeBlitz, 1000,
			[]int{849, 1}, 0, 2, 1000},
		{"past in one leap: no chase", modeBlitz, 300,
			[]int{400, 10}, 1, 0, 410},
		{"level with it is not past it", modeBlitz, 200,
			[]int{200}, 0, 1, 200},
		{"a record of 200 is worth a cheer", modeBlitz, 200,
			[]int{201}, 1, 0, 201},
		{"one of 199 is not, but is chased", modeBlitz, 199,
			[]int{190, 10}, 0, 1, 200},
		{"a lesson's is kept quietly", modeLesson, 300,
			[]int{290, 20}, 0, 0, 310},
	} {
		t.Run(c.name, c.check)
	}
}

func (c gainRun) check(t *testing.T) {
	g := rightGame()
	j, stage := &g.juice, &g.stage
	g.q.mode = c.mode
	j.Best, j.key = c.best, "key"
	if c.best > 0 {
		g.Progress.Scores["key"] = c.best
	}
	record := voice.Style{Color: look.Star, Size: 56, Down: 70, Level: 4}
	chase := voice.Style{Color: look.Star, Size: 40, Down: 70}
	sum := 0
	for i, points := range c.gains {
		var want []saidLine
		sparks, jolt := 0, 0.0
		switch i + 1 {
		case c.recordAt:
			want = []saidLine{{"Ny rekord!", record}}
			sparks, jolt = 24, look.Seconds()
		case c.chaseAt:
			want = []saidLine{{"Rekordjakt", chase}}
		}
		sum += points
		stage.JoltAt, stage.Sparks = 0, nil

		g.gain(points, look.Seconds())

		checkSaid(t, g, spokenLines(g, look.Seconds()), want)
		if stage.JoltAt != jolt || len(stage.Sparks) != sparks {
			t.Errorf("gain %d: jolt at %v, %d sparks", i+1,
				stage.JoltAt, len(stage.Sparks))
		}
		if j.Score != sum || g.Progress.XP != sum {
			t.Errorf("gain %d: %d points, %d in all; want %d",
				i+1, j.Score, g.Progress.XP, sum)
		}
		if j.Record != (c.best > 0 && sum > c.best) {
			t.Errorf("gain %d: record %v", i+1, j.Record)
		}
	}
	if got := g.Progress.Scores["key"]; got != c.kept {
		t.Errorf("the record kept is %d, want %d", got, c.kept)
	}
	last := fmt.Sprintf("+%d", c.gains[len(c.gains)-1])
	if p := stage.Popups; len(p) != 1 || p[0].Text != last {
		t.Errorf("shown %v, want the last points alone, %s", p, last)
	}
}
