// audioreport reads what the audio debug build logged on the phone, and
// tells whether the sound ran dry (docs/AUDIO.md).
//
//	go run ./cmd/audioreport <log> …             the corrections' test
//	go run ./cmd/audioreport -resume <output> <log>   coming back, with
//	                                             the sound on <output>
//
// A log is what adb logcat wrote (scripts/audio-test.sh).
//
// Exit 0: every log is a whole test with no underrun (or the sound ran
// again as it should). Exit 1: not so. Exit 2: a log is no whole test, and
// says nothing.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// event is any line of the log, with the fields read here. The game writes
// them (internal/game/audiodebug.go, audiotest.go, internal/sound/delay.go),
// and scripts/audio-test.sh two of its own, frozen and active_streams.
type event struct {
	Event string `json:"event"`

	Number int    `json:"n"`
	Kind   string `json:"kind"`
	Whole  bool   `json:"whole"`
	Read   bool   `json:"read"`

	Want    int    `json:"want"`
	Done    int    `json:"done"`
	Version string `json:"version"`

	Opens     int    `json:"opens"`
	Opened    string `json:"opened"`
	Underruns int    `json:"underruns"`
	Buffer    int    `json:"buffer"`
	Capacity  int    `json:"capacity"`
	Callback  int    `json:"callback"`
	Largest   int    `json:"largest_callback"`
	Burst     int    `json:"burst"`
	Mode      string `json:"mode"`
	Output    string `json:"output"`

	OutputMS float64 `json:"output_ms"`
	TapMS    float64 `json:"tap_ms"`
	ResumeMS float64 `json:"resume_ms"`

	Running bool    `json:"running"`
	AfterMS float64 `json:"after_ms"`
	Seen    bool    `json:"seen"`
	Count   int     `json:"count"`
}

func main() {
	output := flag.String("resume", "",
		"judge coming back to the game, with the sound on this `output`")
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	worst := 0
	for _, path := range flag.Args() {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "audioreport:", err)
			os.Exit(2)
		}
		events, err := read(f)
		f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "audioreport: %s: %v\n", path, err)
			os.Exit(2)
		}
		fmt.Println(path)
		var exit int
		if *output != "" {
			exit = judgeResume(os.Stdout, events, *output)
		} else {
			exit = judgeCorrections(os.Stdout, events)
		}
		worst = max(worst, exit)
	}
	os.Exit(worst)
}

// read reads the events of a log: what stands from the first { of each
// line. Lines that are none are passed over (logcat writes some itself).
func read(r io.Reader) (events []event, err error) {
	lines := bufio.NewScanner(r)
	for lines.Scan() {
		at := strings.Index(lines.Text(), "{")
		if at < 0 {
			continue
		}
		var e event
		if json.Unmarshal([]byte(lines.Text()[at:]), &e) == nil {
			events = append(events, e)
		}
	}
	return events, lines.Err()
}

// tally is what the corrections of a log come to.
type tally struct {
	whole     int // corrections played to their end
	underruns int // in them, all together
	dry       int // corrections with an underrun
	unknown   int // could not be counted: the stream was opened anew
	kinds     map[string]int
}

func count(events []event) tally {
	t := tally{kinds: map[string]int{}}
	var start event
	for _, e := range events {
		switch e.Event {
		case "correction_start":
			start = e
		case "correction_end":
			if !e.Whole || e.Number != start.Number {
				continue
			}
			t.whole++
			t.kinds[e.Kind]++
			// a new stream counts from nothing, and what the one
			// before had is gone; -1 is AAudio giving no number
			if !start.Read || !e.Read || e.Opens != start.Opens ||
				start.Underruns < 0 || e.Underruns < 0 {
				t.unknown++
				continue
			}
			if n := e.Underruns - start.Underruns; n > 0 {
				t.underruns += n
				t.dry++
			}
		}
	}
	return t
}

// judgeCorrections writes what the corrections' test showed.
func judgeCorrections(w io.Writer, events []event) (exit int) {
	// an earlier test in the same log is another test
	for i, e := range slices.Backward(events) {
		if e.Event == "test_start" {
			events = events[i:]
			break
		}
	}
	t := count(events)
	var ended event
	skipped, resumed := 0, 0
	for _, e := range events {
		switch e.Event {
		case "test_end":
			ended = e
		case "test_skip":
			skipped++
		case "resume":
			resumed++
		}
	}
	fmt.Fprintf(w, "  version      %s\n", ended.Version)
	fmt.Fprintf(w, "  corrections  %d of %d whole: %d chords, "+
		"%d intervals, %d scales\n", t.whole, ended.Want,
		t.kinds["chord"], t.kinds["interval"], t.kinds["scale"])
	streams(w, events)
	fmt.Fprintf(w, "  underruns    %d, in %d of the corrections\n",
		t.underruns, t.dry)
	delays(w, "output delay", events,
		func(e event) float64 { return e.OutputMS })
	delays(w, "tap to sound", events,
		func(e event) float64 { return e.TapMS })
	switch {
	case ended.Want == 0 || t.whole < ended.Want || skipped > 0:
		fmt.Fprintf(w, "  NOT A WHOLE TEST (%d passed over)\n", skipped)
		return 2
	case t.unknown > 0:
		fmt.Fprintf(w, "  NOT PROVEN: %d corrections not counted; "+
			"the output changed, or could not be read\n", t.unknown)
		return 2
	case resumed > 0:
		fmt.Fprintln(w, "  NOT PROVEN: the game was left on the way")
		return 2
	case t.underruns > 0:
		fmt.Fprintln(w, "  IT RAN DRY")
		return 1
	}
	fmt.Fprintln(w, "  no underrun")
	return 0
}

// streams writes each way the stream was seen to be set up, once.
func streams(w io.Writer, events []event) {
	var seen []string
	for _, e := range events {
		if !e.Read || !strings.HasPrefix(e.Event, "correction_") {
			continue
		}
		s := fmt.Sprintf("%s, mode %s, buffer %d of %d, "+
			"callback %d, burst %d", e.Output, e.Mode, e.Buffer,
			e.Capacity, e.Callback, e.Burst)
		if !slices.Contains(seen, s) {
			seen = append(seen, s)
			fmt.Fprintln(w, "  stream      ", s)
		}
	}
}

// delays writes the middle and the slow end of one of the times.
func delays(w io.Writer, name string, events []event,
	of func(event) float64) {
	var ms []float64
	for _, e := range events {
		if e.Event == "sound" && of(e) != 0 {
			ms = append(ms, of(e))
		}
	}
	if len(ms) == 0 {
		fmt.Fprintf(w, "  %s not measured\n", name)
		return
	}
	slices.Sort(ms)
	fmt.Fprintf(w, "  %s median %.0f ms, 95th percentile %.0f ms, "+
		"of %d\n", name, ms[len(ms)/2], ms[len(ms)*95/100], len(ms))
}

// resumeWithin is how soon the sound must be heard after coming back.
const resumeWithin = 1000.0

// judgeResume writes how the sound came back, the last time the player
// did.
func judgeResume(w io.Writer, events []event, output string) (exit int) {
	var back, frozen, active event
	tone, reopened := 0.0, "none"
	for _, e := range events {
		switch e.Event {
		case "frozen":
			frozen = e
		case "resume":
			back = e
		case "active_streams":
			active = e
		case "sound":
			if e.ResumeMS != 0 {
				tone = e.ResumeMS
			}
		case "stream_opened":
			reopened = e.Opened
		}
	}
	fmt.Fprintf(w, "  runs again    %v, after %.0f ms, on %s\n",
		back.Running, back.AfterMS, back.Output)
	fmt.Fprintf(w, "  tone heard    %.0f ms after coming back "+
		"(0: never)\n", tone)
	fmt.Fprintf(w, "  last opened   by %s\n", reopened)
	fmt.Fprintf(w, "  streams going %d\n", active.Count)
	switch {
	case back.Event == "":
		fmt.Fprintln(w, "  NOT A WHOLE TEST: never came back")
		return 2
	case !frozen.Seen:
		fmt.Fprintln(w, "  NOT PROVEN: Android had not frozen the app")
		return 2
	case !back.Running || back.Output != output || active.Count != 1 ||
		tone == 0 || tone > resumeWithin:
		fmt.Fprintf(w, "  FAULT: wanted one stream on %s within %.0f "+
			"ms\n", output, resumeWithin)
		return 1
	}
	fmt.Fprintln(w, "  as it should be")
	return 0
}
