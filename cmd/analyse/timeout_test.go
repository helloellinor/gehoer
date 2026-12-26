package main

import (
	"encoding/json"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// A question of Spel whose time ran out is an answer, and wrong. It is no
// mix-up, for nothing was chosen, and tells of no time to think.
func TestTimeRanOut(t *testing.T) {
	at := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	var log []byte
	for i, chosen := range []int{drill.Perf5, drill.Perf4, -1} {
		line, err := json.Marshal(drill.AnswerRecord{
			Time:  at.Add(time.Duration(i) * time.Minute),
			Shape: drill.Perf5, Chosen: chosen, Root: 28,
			Millis: 1000 * min(1, chosen+1), Source: "spel"})
		if err != nil {
			t.Fatal(err)
		}
		log = append(append(log, line...), '\n')
	}
	answers, unread := parseLog[answer](log)
	if len(answers) != 3 || unread != 0 {
		t.Fatalf("%d answers read and %d lines not, want 3 and 0",
			len(answers), unread)
	}
	a := analyse("", logs{answers: map[string][]answer{"": answers}})
	fifth := a.Kinds[0].Shapes[drill.Perf5]
	if want := (share{Right: 1, All: 3}); fifth.Share != want {
		t.Errorf("the fifth is right %+v, want %+v", fifth.Share, want)
	}
	if fifth.Thinking != 1000 {
		t.Errorf("thought for %d ms, want 1000", fifth.Thinking)
	}
	if m := a.Kinds[0].MixUps; len(m) != 1 || m[0].Times != 1 {
		t.Errorf("mixed up %+v, want the one that was", m)
	}
}
