//go:build audiodebug

package game

// The audio debug build (GEHOER_AUDIO_DEBUG=1 scripts/package-android.sh)
// writes to the log how Android plays the sound, at the start and the end
// of each correction, the difference played after a wrong answer: that is
// where the crackle was heard. docs/AUDIO.md tells how to read it.

import (
	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/sound"
)

// correctionEvent is a correction beginning or ending. Between the two of
// one Number the stream ran dry as many times as Underruns has grown,
// when Opens is the same in both.
type correctionEvent struct {
	Event  string `json:"event"` // correction_start or correction_end
	Number int    `json:"n"`
	Kind   string `json:"kind"`
	// Whole: it was played to its end. Only at the end.
	Whole bool `json:"whole"`
	// Read is false when the stream was just being opened, and could
	// not be read
	Read bool `json:"read"`
	sound.Readout
}

// openedEvent is a new stream, the first one or one opened again.
type openedEvent struct {
	Event string `json:"event"` // stream_opened
	sound.Readout
}

// audio is what the debug build has seen so far.
var audio struct {
	opens int // sound.StreamsOpened, as last logged

	open   bool       // a correction is being followed
	number int        // corrections begun
	now    *quiz.Part // the first part of the one now played; nil: none
	end    float64    // when it has rung out
	kind   string
}

// watchAudio is called last in every frame's Update.
func (g *Game) watchAudio() {
	now := look.Seconds()
	watchStream()
	g.watchCorrection(now)
	corrections.step(g, now)
	resumed.step(g, now)
}

// watchStream logs each stream opened.
func watchStream() {
	if sound.StreamsOpened() == audio.opens {
		return
	}
	// not to be read while it is being opened: then in a later frame
	if r, ok := sound.ReadAudio(); ok {
		audio.opens = r.Opens
		sound.LogAudio(openedEvent{"stream_opened", r})
	}
}

// watchCorrection logs the start and the end of each correction.
func (g *Game) watchCorrection(now float64) {
	var playing *quiz.Part
	if c := &g.comparison; len(c.parts) > 0 {
		playing = &c.parts[0]
	}
	if audio.open && (playing != audio.now || now >= audio.end) {
		audio.open = false
		logCorrection("correction_end", now >= audio.end)
	}
	if playing != nil && playing != audio.now {
		audio.open, audio.end = true, g.comparison.end
		audio.kind = kindName(g.q.kind)
		audio.number++
		logCorrection("correction_start", false)
	}
	audio.now = playing
}

func logCorrection(event string, whole bool) {
	r, ok := sound.ReadAudio()
	sound.LogAudio(correctionEvent{event, audio.number, audio.kind,
		whole, ok, r})
}

func kindName(k drill.Kind) string {
	switch k {
	case drill.KindInterval:
		return "interval"
	case drill.KindChord:
		return "chord"
	case drill.KindScale:
		return "scale"
	}
	return "other"
}
