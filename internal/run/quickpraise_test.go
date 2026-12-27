package run

import "testing"

// The first quick answer is praised, then one after three that were not
// quick, eight answers later at the soonest. One praised in words leaves
// this praise to the next quick answer.
func TestQuickPraise(t *testing.T) {
	for _, c := range []struct{ name, answers, want string }{
		// s slow or wrong, q quick, S and Q the same, praised in words
		{"always quick", "qqqqqqqqqqqqqqqqqqqq", "x..................."},
		{"never quick", "ssssssssssss", "............"},
		{"late in the run", "sssssq", ".....x"},
		{"after three slow", "qqqqqsssq", "x.......x"},
		{"after two slow", "qqqqqqqssq", "x........."},
		{"too soon", "qsssqqqqqq", "x........."},
		{"the slow not in a row", "qsqsqsqsqsq", "x.........."},
		{"words first", "QQqq", "..x."},
		{"words, then due", "qqqqqsssQq", "x........x"},
		{"words for a slow one", "qqqqqssSq", "x.......x"},
	} {
		var p QuickPraise
		got := ""
		for _, a := range c.answers {
			mark := "."
			if p.After(a == 'q' || a == 'Q',
				a == 'Q' || a == 'S') {
				mark = "x"
			}
			got += mark
		}
		if got != c.want {
			t.Errorf("%s: %s gives %s, want %s", c.name, c.answers,
				got, c.want)
		}
	}
}
