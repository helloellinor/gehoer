package praise

// Run is the score of one run: a lesson, a session of cards or a game,
// from its first question to its last. The zero Run is one with no record
// to beat.
type Run struct {
	Score int
	Best  int // the record as the run began; 0 for none
	// Record is set once the run has beaten Best
	Record bool
	// chased: it has been said that the record is near, once a run
	chased bool
}

// News is what points just won have to tell of the record.
type News int

const (
	NoNews News = iota
	// NewRecord: the record is beaten, by a run where that is cheered
	NewRecord
	// RecordNear: the record is within reach
	RecordNear
)

const (
	// a record is cheered only when the one beaten was at least this
	recordWorth = 200
	// so many percent of the record, and it is near
	nearPercent = 85
)

// Gain adds points won, and gives what they have to tell of the record.
// It tells only in the game (cheered), and only over a record worth the
// name: in a lesson, or over a short first try, one answer would break
// it. The record is beaten all the same, quietly.
func (r *Run) Gain(points int, cheered bool) News {
	r.Score += points
	if r.Best <= 0 || r.Record {
		return NoNews
	}
	if r.Score > r.Best {
		r.Record = true
		if cheered && r.Best >= recordWorth {
			return NewRecord
		}
		return NoNews
	}
	if cheered && !r.chased && r.Score*100 >= r.Best*nearPercent {
		r.chased = true
		return RecordNear
	}
	return NoNews
}

// Left is how many points the run lacked to be level with the record; 0
// when it was, or when there was none to beat.
func (r *Run) Left() int { return max(0, r.Best-r.Score) }

// NearlyBeaten reports whether a run that is over came so close to the
// record that it is worth telling how close: within a fifth of it.
func (r *Run) NearlyBeaten() bool {
	return !r.Record && r.Left() > 0 && r.Left()*5 <= r.Best
}
