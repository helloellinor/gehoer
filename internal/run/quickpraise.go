package run

// Every quick answer in Spel fills two balls. Now and then one is praised
// besides, without words, on those balls (chips.View.DrawPips): the first
// of a run, and one that comes after some that were not quick. A player who
// is always quick is praised once, and then the balls say it.

const (
	// praiseAfter is the answers in a row that were not quick, before a
	// quick one is praised again.
	praiseAfter = 3
	// praiseApart is the least answers from one praise to the next.
	praiseApart = 8
)

// QuickPraise decides which quick answers of a run are praised. The zero
// QuickPraise is ready for a new run.
type QuickPraise struct {
	answers int // in this run
	last    int // the answer last praised, counted from 1; 0 for none
	slow    int // answers since the last quick one
}

// After counts an answer, and reports whether it is praised. worded is
// whether it has a praise in words, for a level won or anything else: that
// one shows alone, and the next quick answer may have this one instead.
func (p *QuickPraise) After(quick, worded bool) bool {
	p.answers++
	if !quick {
		p.slow++
		return false
	}
	if worded {
		return false
	}
	due := p.last == 0 || (p.slow >= praiseAfter &&
		p.answers-p.last >= praiseApart)
	p.slow = 0
	if due {
		p.last = p.answers
	}
	return due
}
