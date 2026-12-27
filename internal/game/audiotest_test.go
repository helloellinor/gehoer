//go:build audiodebug

package game

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/look"
	"gehoer/internal/quiz"
	"gehoer/internal/sound"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// logged takes the audio log's lines while a test runs, by their event.
func logged(t *testing.T) map[string][]map[string]any {
	was := sound.LogLine
	t.Cleanup(func() { sound.LogLine = was })
	return takeLog()
}

// takeLog has the audio log's lines gathered from here on.
func takeLog() map[string][]map[string]any {
	events := map[string][]map[string]any{}
	sound.LogLine = func(line string) {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			panic(err)
		}
		name := e["event"].(string)
		events[name] = append(events[name], e)
	}
	return events
}

// Each correction is logged as it starts and once as it ends: when it has
// rung out, when it is cut off, and when another takes its place.
func TestWatchCorrection(t *testing.T) {
	events := logged(t)
	audio.now, audio.open, audio.number = nil, false, 0
	g := rightGame()
	at := func(now float64) { g.watchCorrection(now) }
	at(1)
	g.comparison.start([]quiz.Part{{At: 2}}, 5)
	at(1.1)
	at(4.9)
	at(5) // rung out
	at(9)
	g.comparison.start([]quiz.Part{{At: 10}}, 15)
	at(9.1)
	g.comparison.start([]quiz.Part{{At: 11}}, 16) // heard again
	at(10)
	g.comparison.stop()
	at(11)
	at(12)
	starts, ends := events["correction_start"], events["correction_end"]
	if len(starts) != 3 || len(ends) != 3 {
		t.Fatalf("%d starts and %d ends, want 3 of each", len(starts),
			len(ends))
	}
	for i, whole := range []bool{true, false, false} {
		if ends[i]["n"] != float64(i+1) || ends[i]["whole"] != whole {
			t.Errorf("end %d: %v, want whole %v", i+1, ends[i], whole)
		}
	}
}

// The test's questions are a third of each kind, can all be heard, and
// are the same each time.
func TestTestQuestions(t *testing.T) {
	programs := drill.BuildPrograms()
	kinds := map[drill.Kind]int{}
	for n := range 99 {
		p, lesson, choice := testQuestion(programs, n)
		l := programs[p].Lessons[lesson]
		if l.Written() || choice >= len(l.Choices) {
			t.Errorf("question %d: %+v, choice %d", n, l, choice)
		}
		kinds[programs[p].Kind]++
	}
	for _, k := range []drill.Kind{drill.KindChord, drill.KindInterval,
		drill.KindScale} {
		if kinds[k] != 33 {
			t.Errorf("%d questions of kind %d, want 33", kinds[k], k)
		}
	}
}

// hundredSkip and hundredFaults are what came of hundredCorrections.
var (
	hundredSkip   = "AUDIO_WINDOW=1 opens the window it needs"
	hundredFaults []string
)

// A window must be opened on the main thread, which init runs on and a
// test does not.
func init() {
	if os.Getenv("AUDIO_WINDOW") != "" {
		hundredSkip, hundredFaults = "", hundredCorrections()
	}
}

// The whole test is played through in the real game: a hundred
// corrections, none cut short, no question passed over.
func TestHundredCorrections(t *testing.T) {
	if hundredSkip != "" {
		t.Skip(hundredSkip)
	}
	for _, f := range hundredFaults {
		t.Error(f)
	}
}

// hundredCorrections plays the test on a clock of its own, in a window
// that is hidden and muted, and tells what went wrong.
func hundredCorrections() (faults []string) {
	fault := func(format string, a ...any) {
		faults = append(faults, fmt.Sprintf(format, a...))
	}
	home, err := os.MkdirTemp("", "audiotest")
	if err != nil {
		return []string{err.Error()}
	}
	defer os.RemoveAll(home)
	os.Unsetenv("XDG_CONFIG_HOME")
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", home) // a progress of its own
	defer os.Setenv("HOME", oldHome)
	wd, _ := os.Getwd()
	os.Chdir("../..") // the assets lie at the project's root
	defer os.Chdir(wd)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(400, 800, "audiotest")
	defer rl.CloseWindow()
	FitScreen()
	g := New(new(fakePlatform).Platform())
	defer g.Close()
	if rl.SetMasterVolume(0); rl.GetMasterVolume() != 0 {
		return []string{"the sound would be heard"}
	}
	seconds, line := look.Seconds, sound.LogLine
	defer func() {
		look.Seconds, sound.LogLine = seconds, line
		AudioDebug.Setting = nil
		corrections = correctionTest{}
	}()
	events := takeLog()
	now := 100.0
	look.Seconds = func() float64 { return now }
	const want = 100
	AudioDebug.Setting = func(name string) string {
		if name == "corrections" {
			return fmt.Sprint(want)
		}
		return ""
	}
	for len(events["test_end"]) == 0 && now < 1e4 {
		g.beforeFrame()
		g.Update()
		now += 1.0 / 30
	}
	fmt.Printf("%d corrections in %.0f minutes of the test's clock\n",
		len(events["correction_end"]), (now-100)/60)
	if len(events["test_end"]) != 1 || len(events["test_skip"]) > 0 {
		fault("ended %v, passed over %v", events["test_end"],
			events["test_skip"])
	}
	if n := len(events["correction_end"]); n != want {
		fault("%d corrections, want %d", n, want)
	}
	for _, e := range events["correction_end"] {
		if e["whole"] != true {
			fault("cut short: %v", e)
		}
	}
	return faults
}
