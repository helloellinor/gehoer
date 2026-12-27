package voice

import (
	"slices"

	"testing"

	"gehoer/internal/localization"
	"gehoer/internal/praise"
)

// Until French has recordings nothing is said in it: no line finds one,
// though the same line is recorded in the other languages.
func TestFrenchFindsNoRecording(t *testing.T) {
	fr := localization.French
	if fr.Spoken() {
		t.Skip("French has a voice now")
	}
	t.Chdir("../..") // the recordings lie at the project's root
	recordings := 0  // in nynorsk, of the same lines
	for _, text := range Texts(fr, praise.RankNames, nil) {
		if voicePath(localization.Nynorsk, text, 0) != "" {
			recordings++
		}
		for _, key := range []string{text, fr.Tr(text)} {
			if p := voicePath(fr, key, 0); p != "" {
				t.Errorf("%q would sound %s", key, p)
			}
		}
	}
	if recordings == 0 {
		t.Error("nynorsk has none either: the test proves nothing")
	}
}

// With nobody to say them the words must be readable: one that ends on a
// comma comes together with the next, and no line pushes away another.
func TestFrenchIsReadable(t *testing.T) {
	var v Voice
	fr := localization.French
	started := 0
	count := func() { started++ }
	v.Speak(fr, false, nil, "komma Endeleg!", Style{Comma: true}, count)
	v.Speak(fr, false, nil, "Rein kvint", Style{}, count)
	v.Speak(fr, false, nil, "Jackpot!", Style{})
	got := run(&v, 1, 9)
	if len(got) != 2 {
		t.Fatalf("shown %q, want two texts", texts(got))
	}
	if want := "Enfin, quinte juste."; got[0].text != want {
		t.Errorf("shown %q first, want %q", got[0].text, want)
	}
	if wait := got[1].at - got[0].at; wait < 0.8 || wait > 3 {
		t.Errorf("the next came after %.2f s", wait)
	}
	if started != 2 || v.Busy(9) {
		t.Errorf("%d of 2 begun, busy: %v", started, v.Busy(9))
	}
	if slices.Contains(texts(got), "") {
		t.Error("an empty text is shown")
	}
}
