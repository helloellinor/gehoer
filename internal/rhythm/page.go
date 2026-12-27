// Package rhythm is the rhythm exercise: a bar is heard or read, and
// struck back on one or two pads in time with a click.
//
// What is taught (the stages, the cells, the bars, the cards) is in
// internal/drill. This package runs a round of it on the screen: the
// click, the strokes and their judging (round.go, judge.go), and the
// drawing of the strip, the notes and the pads (draw.go, notes.go). It
// all goes by one clock, the sound's (time.go).
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. What it needs of the game round it
// (the way back, the keys) comes in through Frame.
package rhythm

import (
	"gehoer/internal/commons"
	"gehoer/internal/sound"
)

// Page is the rhythm screen: the state every screen shares, the frame
// the game draws round it, and the round that runs on it.
//
// The game keeps one Page and fills in State and Frame once, before
// the first frame; Beat and Downbeat once the sounds are made.
type Page struct {
	// State is what every screen shares: the kit (fonts, sounds,
	// drawing), the programs, progress and cards, the open screen.
	// It is embedded, so p.Progress and p.Title reach it directly.
	*commons.State

	// Frame is what the game around the page provides.
	Frame Frame

	// Track is where the page's sounds are put, and its clock (time.go).
	// Nil is no sound, and the clock of the pictures (look.Seconds).
	Track *sound.Track

	// Beat is the click on every beat; Downbeat the heavier one on a
	// bar's first beat, so the bar line pulls. Either may be nil
	// (in tests): then that click is not heard.
	Beat, Downbeat *sound.Clip

	// KeepResult is given how each bar was struck. Nil: only the log is.
	KeepResult func(Result)
	// lag is the output's delay, added up over so many frames (lags)
	// since the last result.
	lag  float64
	lags int

	// round is the exercise as it runs: the bar, the strokes, the
	// click's clock.
	round round
}

// Frame is what the rhythm page needs from the game around it: the way
// back, the keys, and the day an answer counts towards. An interface keeps
// the dependency one way: game knows rhythm, rhythm knows only this.
type Frame interface {
	// BackPressed reports whether the way back is asked: esc, or the
	// back button.
	BackPressed() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
	// Counted makes an answer count towards the day, as every answer in
	// the app does. The game may celebrate it, in words and sound.
	Counted(right bool)
	// Ahead is how long that goes on yet, in seconds: the next bar
	// waits for it (playRhythm).
	Ahead() float64
	// Felt has a stroke felt in the finger, on what can buzz.
	Felt()
}
