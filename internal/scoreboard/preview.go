package scoreboard

// What cmd/preview shows on the boards, made up here where it is drawn.
// The game opens the board first, as after any run (Show).

// PreviewLesson makes the lesson on the board one that is passed, with
// one answer wrong and the record still to beat, when it has counted.
func (b *Board) PreviewLesson() {
	r := &b.Result
	r.Run.Score, r.Run.Best = 820, 1100
	r.Answers = []bool{true, true, true, false, true, true, true, true,
		true, true}
	r.Right, r.Total, r.Percent = 9, 10, 90
	r.BestCombo = 6
	b.Skip(3)
}

// PreviewNearly makes the run on the board end a little short of the
// record.
func (b *Board) PreviewNearly() {
	r := &b.Result.Run
	r.Record, r.Best = false, r.Score+150
}
