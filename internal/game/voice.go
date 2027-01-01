package game

import (
	"gehoer/internal/look"
	"gehoer/internal/praise"
	"gehoer/internal/run"
	"gehoer/internal/voice"
)

// The game's side of the voice (internal/voice): what it is given to say
// with, and where its words flash.

// say queues a line, in the language shown; onStart, if given, runs the
// moment the voice begins it.
func (g *Game) say(text string, onStart ...func()) {
	g.speak(text, voice.Style{Color: look.Ink, Size: 36, Down: 60,
		Wait: true}, onStart...)
}

// speak queues a line in the language shown, said unless the voice is
// off (voice.Speak).
func (g *core) speak(text string, st voice.Style, onStart ...func()) {
	g.Voice.Speak(g.Tongue, g.Progress.VoiceOff, praise.RankNames, text, st,
		onStart...)
}

// flashSaid flashes what is said, for as long as it takes to say, in
// parts if it does not fit (voice.FlashSaid).
func (g *Game) flashSaid(text string, st voice.Style, now, length float64) {
	if wood, ok := g.woodNow(); ok && st.Part {
		// a part made for another shape of the window may be too long
		// for this one
		st.Part = g.fitsWood(text, wood)
	}
	fits := func(part string) bool { return g.partFits(text, part, st) }
	g.Voice.FlashSaid(text, st, now, length, fits,
		func(part string, share float64) {
			g.flashWords(part, st, now)
			g.stage.Hold(share)
		})
}

// partFits reports whether part of the line text has room as a flash of its
// own (voice.Voice's Fits).
func (g *Game) partFits(text, part string, st voice.Style) bool {
	if wood, ok := g.woodNow(); ok {
		return g.fitsWood(part, wood)
	}
	if part != text && !g.onBoard() {
		return true // a clause is shrunk to fit, not parted
	}
	return g.flashFits(part, st.Size)
}

// updateVoice starts the next line when the last one is done.
func (g *Game) updateVoice(now float64) {
	g.Voice.Update(now, g.flashSaid)
}

// VoiceLines gives every line in both languages, for making the files.
func VoiceLines() []string {
	return voice.Lines(praise.RankNames, run.BlitzLadder)
}
