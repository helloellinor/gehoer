package main

// The scale of the web page's loading picture (web/loading.js), in
// Firefox: internal/splash/scale_test.go asks the same of the app's.

import (
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"testing"

	"gehoer/internal/splash"
)

// scaleMidis are the tones of the scale, bottom to top.
var scaleMidis = []int{67, 69, 70, 72, 74, 75, 78, 79}

// silentTone is a WAV of silence, so many hundredths of a second long: by
// its length the test knows one tone from another.
func silentTone(hundredths int) string {
	const rate = 8000
	data := make([]byte, 2*rate*hundredths/100)
	b := []byte("RIFF")
	b = binary.LittleEndian.AppendUint32(b, uint32(36+len(data)))
	b = append(b, "WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00"...)
	b = binary.LittleEndian.AppendUint32(b, rate)
	b = binary.LittleEndian.AppendUint32(b, 2*rate)
	b = append(b, "\x02\x00\x10\x00data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(data)))
	return string(append(b, data...))
}

// climbed is what a scale did, all times in milliseconds of one clock.
type climbed struct {
	Heard [][2]float64 // each tone's length, and when it sounds
	Seen  []float64    // when each note is shown
	Ready float64      // when the game was
	Named float64      // when the sweep into the name began
	Open  bool         // sound could be heard
}

// climb has the page's scale go as drive says, and then the game ready.
// drive is JavaScript, with show(share) and sleep(ms).
const climb = `(async (drive, open) => {
	const l = await gehoerLasting, sound = gehoerLyd;
	// where there is no sound to play on, as on GitHub, it never opens
	if (open) await Promise.race([sound.resume(),
		new Promise((r) => setTimeout(r, 3000))]);
	else { await sound.suspend(); sound.resume = () => new Promise(() => {}); }
	await new Promise((r) => setTimeout(r, 500)); // the tones decoded
	const heard = [], seen = [], start = AudioBufferSourceNode.prototype.start;
	let named = 0;
	AudioBufferSourceNode.prototype.start = function (at = 0) {
		const now = performance.now(), clock = sound.currentTime;
		heard.push([Math.round(this.buffer.duration * 100),
			now + Math.max(0, at - clock) * 1000]);
		return start.call(this, at);
	};
	const box = document.getElementById("scale");
	new MutationObserver(() => {
		box.querySelectorAll(".tone").forEach((el, i) => {
			if (el.classList.contains("shown")) seen[i] ??= performance.now();
		});
		if (box.querySelector(".forward")) named ||= performance.now();
	}).observe(box, { subtree: true, childList: true, attributes: true });
	await drive(l.show, (ms) => new Promise((r) => setTimeout(r, ms)));
	const ready = performance.now();
	await l.logo();
	return { heard, seen, ready, named, open: sound.state === "running" };
})`

func TestScale(t *testing.T) {
	files := buildOf(t, "one")
	for i, midi := range scaleMidis {
		files[fmt.Sprintf("piano/%d.mp3", midi)] = silentTone(20 + i)
	}
	v := newVisitor(t, files)
	for _, c := range []struct {
		name, drive string
		shut        bool // the browser lets no sound out
		waits       bool // the whole scale is over before the game is ready
	}{
		{name: "ready before the first tone", drive: `{}`},
		{name: "fast", drive: `{ for (let i = 0; i <= 10; i++) {
			show(i / 10); await sleep(30); } }`},
		{name: "slow", drive: `{ for (let i = 0; i <= 7; i++) {
			show(i / 8); await sleep(400); } }`},
		{name: "uneven", drive: `{ show(0); await sleep(500); show(0.7);
			await sleep(300); show(0.6); await sleep(50); show(0.75);
			await sleep(700); }`},
		{name: "ready between two tones",
			drive: `{ show(1); await sleep(560); }`},
		{name: "ready long after the last tone", waits: true,
			drive: `{ show(1); await sleep(4000); }`},
		{name: "no sound allowed", shut: true,
			drive: `{ show(0.5); await sleep(900); }`},
	} {
		v.enter()
		v.until("the picture", `!!globalThis.gehoerLasting`)
		var got climbed
		v.ask(t, fmt.Sprintf(`%s(async (show, sleep) => %s, %v)`,
			climb, c.drive, !c.shut), &got)
		if !got.Open && !c.shut && runtime.GOOS == "darwin" {
			t.Fatalf("%s: the sound did not open", c.name)
		}
		got.check(t, c.name, !got.Open)
		t.Logf("%s: the name %.0f ms after ready, the notes %.0f",
			c.name, got.Named-got.Ready, got.steps())
		if after := got.Named - got.Ready; c.waits && after > 400 ||
			after > 8000*splash.RunStep+700 {
			t.Errorf("%s: the name came %.0f ms after the game "+
				"was ready", c.name, after)
		}
	}
}

// steps are the times from each note to the next.
func (c climbed) steps() (steps []float64) {
	for i := 1; i < len(c.Seen); i++ {
		steps = append(steps, c.Seen[i]-c.Seen[i-1])
	}
	return steps
}

// check wants each tone once and in order with its note, and an even run.
func (c climbed) check(t *testing.T, name string, shut bool) {
	t.Helper()
	if len(c.Seen) != len(scaleMidis) {
		t.Fatalf("%s: %d notes were shown", name, len(c.Seen))
	}
	for i := 1; i < len(c.Seen); i++ {
		if c.Seen[i] < c.Seen[i-1] {
			t.Errorf("%s: note %d came before the one under it", name, i)
		}
	}
	if shut {
		if len(c.Heard) > 0 {
			t.Errorf("%s: it sounded all the same", name)
		}
		return
	}
	if len(c.Heard) != len(scaleMidis) {
		t.Fatalf("%s: %d tones sounded: %v", name, len(c.Heard), c.Heard)
	}
	step := 1000 * splash.RunStep
	for i, tone := range c.Heard {
		if tone[0] != float64(20+i) {
			t.Errorf("%s: tone %d is another: %v", name, i, c.Heard)
		}
		if d := c.Seen[i] - tone[1]; math.Abs(d) > 150 {
			t.Errorf("%s: note %d is shown %.0f ms from its tone",
				name, i, d)
		}
		if i == 0 {
			continue
		}
		// the sound's clock, as the page reads it, goes in small steps
		apart := tone[1] - c.Heard[i-1][1]
		if apart < step-30 {
			t.Errorf("%s: tones %d and %d are %.0f ms apart",
				name, i-1, i, apart)
		}
		if c.Heard[i-1][1] > c.Ready+step+30 && apart > step+30 {
			t.Errorf("%s: %.0f ms in the run", name, apart)
		}
	}
}
