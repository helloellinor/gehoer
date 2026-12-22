package main

// The tone names: the round after an answer, where the player names the
// tone that was not written on the staff (bonus.jsonl).

import "sort"

// toneStats is how the rounds with one tone went.
//
// The name is the one the game used, in the language it was set to. So
// a tone can have two rows (fiss, f#), and b is both the English B and
// the Norwegian b, a half step lower. toneRound.Midi could tell them
// apart, but is not looked at.
type toneStats struct {
	Name        string
	Stars       int    // right, and in time
	Late        int    // right, too late for a star
	Wrong       int    // another name given
	Skipped     int    // no name given
	CommonWrong string // the wrong name given most

	typed map[string]int // the wrong names given
}

// All is how many rounds the tone had.
func (t toneStats) All() int {
	return t.Stars + t.Late + t.Wrong + t.Skipped
}

// Percent is the part that was right, late or not. A round passed over
// counts as not right. It is rounded down, unlike share.Percent.
func (t toneStats) Percent() int {
	if t.All() == 0 {
		return 0
	}
	return (t.Stars + t.Late) * 100 / t.All()
}

// add counts one round.
func (t *toneStats) add(r toneRound) {
	switch r.Result {
	case "stjerne":
		t.Stars++
	case "sein":
		t.Late++
	case "feil":
		t.Wrong++
		if r.Typed != "" {
			t.typed[r.Typed]++
		}
	case "hoppa":
		t.Skipped++
	}
}

// commonWrong is the wrong name given most; of equal ones, the first by
// the alphabet.
func (t *toneStats) commonWrong() string {
	common := ""
	for _, name := range sortedKeys(t.typed) {
		if t.typed[name] > t.typed[common] {
			common = name
		}
	}
	return common
}

// countTones gives the tones, the ones that go worst first, and how many
// rounds were right in all.
func countTones(rounds map[string][]toneRound) ([]*toneStats, share) {
	tones := map[string]*toneStats{}
	var total share
	for _, list := range rounds {
		for _, r := range list {
			t := tones[r.Tone]
			if t == nil {
				t = &toneStats{Name: r.Tone,
					typed: map[string]int{}}
				tones[r.Tone] = t
			}
			t.add(r)
			total.add(r.Result == "stjerne" || r.Result == "sein")
		}
	}
	var out []*toneStats
	for _, name := range sortedKeys(tones) {
		tones[name].CommonWrong = tones[name].commonWrong()
		out = append(out, tones[name])
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Percent() < out[j].Percent()
	})
	return out, total
}
