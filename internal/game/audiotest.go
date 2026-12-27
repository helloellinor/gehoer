//go:build audiodebug

package game

// The scripted tests of the audio debug build. scripts/audio-test.sh
// starts them by the settings of the phone's that they read, and
// cmd/audioreport reads what they log (docs/AUDIO.md).
//
//	corrections=<n>  asks questions and answers them wrong, till n
//	                 corrections have been played whole: a chord, an
//	                 interval and a scale by turns
//	resume=1         plays a tone when the player comes back to the
//	                 game, as soon as the sound runs again

import (
	"strconv"

	"gehoer/internal/drill"
	"gehoer/internal/sound"
)

// AudioDebug is what the audio debug build asks of the phone. cmd/gehoer
// fills it in; where it is nil there are no tests.
var AudioDebug struct {
	Setting   func(name string) string // debug.gehoer.<name>
	KeepAwake func()                   // the screen stays lit
}

// debugSetting is a setting of the phone's, "" when there is none.
func debugSetting(name string) string {
	if AudioDebug.Setting == nil {
		return ""
	}
	return AudioDebug.Setting(name)
}

// testEvent is the corrections' test beginning, passing over a question
// and ending.
type testEvent struct {
	Event   string `json:"event"` // test_start, test_skip or test_end
	Want    int    `json:"want"`
	Done    int    `json:"done"`
	Version string `json:"version"`
	Voice   bool   `json:"voice"` // the voice is switched on
}

// correctionTest asks, answers wrong, listens to the correction and goes
// on, until want have been played.
type correctionTest struct {
	read  bool // the setting has been read
	want  int
	done  int
	asked int
	phase testPhase
	until float64 // the next question comes, or this one is given up
	begun int     // audio.number as the wrong answer was given
}

type testPhase int

const (
	testResting testPhase = iota
	testAsking
	testCorrecting
)

const (
	// testRest is from a correction's end to the next question: short,
	// so that its last tones still ring, and are faded out.
	testRest = 0.5
	// testGiveUp is the longest a question and its correction may take.
	testGiveUp = 60
)

var corrections correctionTest

// step does what the test does in one frame.
func (t *correctionTest) step(g *Game, now float64) {
	if !t.read {
		t.read = true
		t.want, _ = strconv.Atoi(debugSetting("corrections"))
		if t.want <= 0 {
			return
		}
		if AudioDebug.KeepAwake != nil {
			AudioDebug.KeepAwake()
		}
		t.log(g, "test_start")
	}
	if t.want <= 0 {
		return
	}
	switch t.phase {
	case testResting:
		if now < t.until {
			return
		}
		if t.done == t.want || t.asked == 2*t.want {
			t.log(g, "test_end")
			t.want = 0
			g.leave()
			return
		}
		program, lesson, choice := testQuestion(g.Programs, t.asked)
		t.asked++
		g.startLesson(program, lesson)
		g.ask(choice)
		t.phase, t.until = testAsking, now+testGiveUp
	case testAsking:
		wrong := (g.q.Choice + 1) % len(g.q.lesson.Choices)
		if g.q.canAnswer(wrong) {
			t.phase, t.begun = testCorrecting, audio.number
			g.answer(wrong)
			return
		}
		t.giveUp(g, now)
	case testCorrecting:
		if audio.number > t.begun && !audio.open {
			t.done++
			t.phase, t.until = testResting, now+testRest
			return
		}
		t.giveUp(g, now)
	}
}

// giveUp passes over a question that has taken too long, so that one
// fault does not stop the test.
func (t *correctionTest) giveUp(g *Game, now float64) {
	if now >= t.until {
		t.log(g, "test_skip")
		t.phase, t.until = testResting, now
	}
}

func (t *correctionTest) log(g *Game, event string) {
	sound.LogAudio(testEvent{event, t.want, t.done, Version,
		!g.Progress.VoiceOff})
}

// testQuestion is question n of the test, the same in every run: a chord,
// an interval and a scale by turns, each through its first program's
// lessons and their choices. Only the root is drawn anew.
func testQuestion(programs []drill.Program, n int) (p, lesson, choice int) {
	kinds := [...]drill.Kind{drill.KindChord, drill.KindInterval,
		drill.KindScale}
	kind, round := kinds[n%len(kinds)], n/len(kinds)
	for p, program := range programs {
		if program.Kind != kind || program.Silent || program.Step ||
			program.KeySigs || program.ScaleSteps {
			continue
		}
		// a lesson that is read has no difference to hear
		var heard []int
		for i, l := range program.Lessons {
			if len(l.Choices) > 1 && !l.Written() {
				heard = append(heard, i)
			}
		}
		if len(heard) == 0 {
			continue
		}
		lesson = heard[round%len(heard)]
		return p, lesson,
			round % len(program.Lessons[lesson].Choices)
	}
	panic("no lesson to test")
}

// resumeEvent tells whether the sound runs again after the player came
// back to the game.
type resumeEvent struct {
	Event string `json:"event"` // resume
	// Running: it runs resumeJudged seconds after
	Running bool `json:"running"`
	// After is how long it took till it ran, in ms; -1 when it did not
	After float64 `json:"after_ms"`
	Read  bool    `json:"read"`
	sound.Readout
}

const (
	// resumeJudged is how long after coming back it is judged.
	resumeJudged = 3.0
	// resumeBeats is how many callbacks make a stream that runs: one or
	// two may be left over from a stream that is gone.
	resumeBeats = 3
	// resumeTone is the tone played, middle C.
	resumeTone = 60
)

// resumeWatch follows the sound after the player has come back.
type resumeWatch struct {
	at    int64   // the coming back it follows (sound.ResumedAt)
	from  float64 // the first frame after it; 0: judged
	beats int     // the callbacks there had been then
	after float64
	last  int // the callbacks, and when they were last seen to grow
	grew  float64
}

var resumed resumeWatch

// step follows the sound for one frame.
func (r *resumeWatch) step(g *Game, now float64) {
	if sound.ResumedAt == nil {
		return
	}
	beats := sound.Callbacks()
	if at := sound.ResumedAt(); at != r.at {
		*r = resumeWatch{at: at, from: now, beats: beats, after: -1,
			last: beats, grew: now}
	}
	if r.from == 0 {
		return
	}
	if beats != r.last {
		r.last, r.grew = beats, now
	}
	if r.after < 0 && beats-r.beats >= resumeBeats {
		r.after = (now - r.from) * 1000
		if debugSetting("resume") != "" {
			g.Player.Play(resumeTone)
		}
	}
	if now-r.from >= resumeJudged {
		out, ok := sound.ReadAudio()
		sound.LogAudio(resumeEvent{"resume",
			r.after >= 0 && now-r.grew < 0.5, r.after, ok, out})
		r.from = 0
	}
}
