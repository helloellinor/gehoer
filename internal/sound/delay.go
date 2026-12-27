//go:build audiodebug

package sound

// How long a sound takes from the moment the game starts it till it is
// heard, and from the tap that asked for it. AAudio tells when a frame
// it was given a while ago reached the output; from there it is counted
// on to the first frame of the sound just started, which raylib mixes
// next.
//
// It is as good as what the phone itself knows. Over Bluetooth the last
// part, inside the headphones, is what they have told the phone, or not
// there at all. So the numbers are for comparing two builds on the same
// output, not one output with another.

// soundEvent is a sound started. A time is left out when it is not known.
type soundEvent struct {
	Event string `json:"event"` // sound
	// Output is from the game starting it till it is heard, in ms.
	Output float64 `json:"output_ms"`
	// Tap is from the finger touching the glass; only the first sound
	// after a tap has it.
	Tap float64 `json:"tap_ms,omitempty"`
	// Resume is from the player coming back to the game; only the first
	// sound after that has it.
	Resume float64 `json:"resume_ms,omitempty"`
}

// TapAt is when a finger last came down, and ResumedAt when the player
// last came back to the game, both on now's clock; 0 is never.
// cmd/gehoer sets them; nil: not known.
var TapAt, ResumedAt func() int64

const (
	// tapWithin is how long after a tap a sound is still taken for the
	// tap's own, resumeWithin the same for coming back.
	tapWithin    = 500e6
	resumeWithin = 10e9
)

var tapTaken, resumeTaken int64 // the last ones that had their sound

func soundPlayed() {
	at := now()
	due, ok := nextFrameDue()
	if !ok {
		return
	}
	e := soundEvent{Event: "sound", Output: ms(due - at)}
	e.Tap = firstSince(TapAt, &tapTaken, tapWithin, at, due)
	e.Resume = firstSince(ResumedAt, &resumeTaken, resumeWithin, at, due)
	LogAudio(e)
}

// firstSince is how long due comes after the last moment when tells of,
// in ms, when no sound has been counted from that moment before, and it
// was no more than within ago; else 0.
func firstSince(when func() int64, taken *int64, within, at,
	due int64) float64 {
	if when == nil {
		return 0
	}
	from := when()
	if from == 0 || from == *taken {
		return 0
	}
	*taken = from
	if at-from > within {
		return 0
	}
	return ms(due - from)
}

// ms is ns in milliseconds, to a tenth.
func ms(ns int64) float64 { return float64(ns/1e5) / 10 }
