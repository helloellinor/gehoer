// Package rhythm is the rhythm exercise: a bar is heard or read, and
// struck back on one or two pads in time with a click.
//
// What is taught (the stages, the cells, the bars, the cards) is in
// internal/drill. This package runs a round of it on the screen: the
// click, the strokes and their judging (round.go, judge.go), and the
// drawing of the strip, the notes and the pads (draw.go, notes.go).
//
// It builds on internal/commons, the state every screen shares, and
// imports nothing of package game. What it needs of the game round it
// (a page's title, the way back, the keys) comes in through Frame.
package rhythm

import (
	"gehoer/internal/commons"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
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

	// Beat is the click on every beat; Downbeat the heavier one on a
	// bar's first beat, so the bar line pulls. Either may be nil
	// (in tests): then that click is not heard.
	Beat, Downbeat *sound.Clip

	// round is the exercise as it runs: the bar, the strokes, the
	// click's clock.
	round round
}

// Frame is what the rhythm page needs from the game around it: the
// parts every menu page shares, which stay in package game. An
// interface keeps the dependency one way: game knows rhythm, rhythm
// knows only this.
type Frame interface {
	// Area is the room under a menu page's title.
	Area() rl.Rectangle
	// DrawHeader draws a menu page's title, and the way back.
	DrawHeader(title string)
	// BackPressed reports whether the way back is asked: esc, or the
	// back button.
	BackPressed() bool
	// KeyHit reports whether key k went down this frame, and notes
	// that a screen took it.
	KeyHit(k int32) bool
}
