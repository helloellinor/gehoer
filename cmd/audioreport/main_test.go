package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// test is a log of a test of n corrections, each with its underruns.
func test(want int, underruns ...int) string {
	var b strings.Builder
	line := func(format string, a ...any) {
		b.WriteString("  1766800000.123 I GehoerAudio: ")
		fmt.Fprintf(&b, format+"\n", a...)
	}
	b.WriteString("--------- beginning of main\n")
	line(`{"event":"test_start","want":%d}`, want)
	total := 7 // from before the test, and none of its own
	for i, n := range underruns {
		const at = `{"event":"correction_%s","n":%d,"whole":%v,` +
			`"read":true,"opens":1,"underruns":%d}`
		line(at, "start", i+1, false, total)
		total += n
		line(at, "end", i+1, true, total)
	}
	line(`{"event":"test_end","want":%d}`, want)
	return b.String()
}

func TestJudgeCorrections(t *testing.T) {
	for _, c := range []struct {
		name, log string
		exit      int
	}{
		{"no underrun", test(3, 0, 0, 0), 0},
		{"underruns", test(3, 0, 5, 1), 1},
		{"one correction short", test(3, 0, 0), 2},
		{"nothing logged", "", 2},
		{"cut off", strings.Replace(test(2, 0, 0), "test_end", "x", 1),
			2},
		{"opened anew on the way", strings.Replace(test(2, 0, 0),
			`"opens":1`, `"opens":2`, 1), 2},
		{"left on the way", test(1, 0) + `{"event":"resume"}`, 2},
		{"only the last test counts", test(1, 9) + test(1, 0), 0},
	} {
		events, err := read(strings.NewReader(c.log))
		if err != nil {
			t.Fatal(err)
		}
		if exit := judgeCorrections(io.Discard, events); exit != c.exit {
			t.Errorf("%s: exit %d, want %d", c.name, exit, c.exit)
		}
	}
}

func TestCountsWithinCorrections(t *testing.T) {
	events, _ := read(strings.NewReader(test(4, 0, 5, 1, 0)))
	got := count(events)
	if got.whole != 4 || got.underruns != 6 || got.dry != 2 {
		t.Errorf("got %+v, want 4 whole, 6 underruns in 2", got)
	}
}

func TestJudgeResume(t *testing.T) {
	const good = `{"event":"frozen","seen":true}
{"event":"sound","output_ms":40,"resume_ms":420}
{"event":"resume","running":true,"after_ms":330,"output":"speaker"}
{"event":"active_streams","count":1}`
	for _, c := range []struct {
		name, from, to string
		exit           int
	}{
		{"as it should be", "", "", 0},
		{"silent", `"running":true`, `"running":false`, 1},
		{"on the wrong output", "speaker", "bluetooth", 1},
		{"two streams", `"count":1`, `"count":2`, 1},
		{"too late", `"resume_ms":420`, `"resume_ms":1420`, 1},
		{"no tone", `"resume_ms":420`, `"resume_ms":0`, 1},
		{"never frozen", `"seen":true`, `"seen":false`, 2},
		{"never came back", `"event":"resume"`, `"event":"x"`, 2},
	} {
		log := strings.Replace(good, c.from, c.to, 1)
		events, _ := read(strings.NewReader(log))
		if exit := judgeResume(io.Discard, events, "speaker"); exit !=
			c.exit {
			t.Errorf("%s: exit %d, want %d", c.name, exit, c.exit)
		}
	}
}
