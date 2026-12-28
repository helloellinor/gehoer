package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Nothing here asks the service, plays a sound or needs a key.

// A line made here is to sound like those packaging/stemme.py has made, so
// the two must have the same voices, pace, pitch and treatment.
func TestAsInStemme(t *testing.T) {
	data, err := os.ReadFile("../../packaging/stemme.py")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	want := append([]string{string(finn), string(andrew), string(yves),
		rate, pitch}, treatment...)
	for slug := range atOnce {
		want = append(want, slug)
	}
	want = append(want, startOnWord)
	for _, w := range want {
		if !strings.Contains(script, `"`+w+`"`) {
			t.Errorf("stemme.py has not %q", w)
		}
	}
	// and the filters are as many, in the same order
	_, chain, _ := strings.Cut(script, `FILTER = ",".join([`)
	chain, _, _ = strings.Cut(chain, "\n])")
	at := 0
	for _, f := range treatment {
		i := strings.Index(chain[at:], f)
		if i < 0 {
			t.Fatalf("%q is not in its place in stemme.py", f)
		}
		at += i
	}
	if n := strings.Count(chain, "\n    \""); n != len(treatment) {
		t.Errorf("stemme.py has %d filters, here are %d", n,
			len(treatment))
	}
}

// The words go to the service as they are written, with IPA where the
// lexicon has it. A word that was spelt wrong on purpose is refused
// without: the service would say it wrong.
func TestRequest(t *testing.T) {
	lex := lexicon{"nb": {"ein": "æɪn"}}
	got, err := ssml(finn, "No fekk du éin 5-ar, rein kvint.", lex)
	if err != nil {
		t.Fatal(err)
	}
	const want = `No fekk du <phoneme alphabet="ipa" ph="æɪn">ein` +
		`</phoneme> 5-ar, rein kvint.</prosody>`
	if !strings.Contains(got, want) {
		t.Errorf("asked %s", got)
	}
	for _, w := range []string{`xml:lang="nb-NO"`, `rate="-6%"`,
		`name="nb-NO-FinnNeural"`, `pitch="-3Hz"`} {
		if !strings.Contains(got, w) {
			t.Errorf("no %s in %s", w, got)
		}
	}
	if _, err := ssml(finn, "Stor tærs.", lex); err == nil {
		t.Error("«tærs» was sent as it is, with no IPA for «ters»")
	}
	got, _ = ssml(andrew, "R&B", lex)
	if !strings.Contains(got, "R&amp;B") {
		t.Errorf("a sign of XML's own is sent bare: %s", got)
	}
}

// tone is so many hundredths of a second of sound at 24 000 samples a
// second, or of silence.
func tone(hundredths int, loud float64) []byte {
	var b bytes.Buffer
	for i := range hundredths * 240 {
		s := int16(loud * math.Sin(float64(i)/10))
		_ = binary.Write(&b, binary.LittleEndian, s)
	}
	return b.Bytes()
}

// wavHead is the header of a WAV file as the service sends it: one channel
// of 24 000 samples a second, two bytes each.
func wavHead(size int) []byte {
	var b bytes.Buffer
	put := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	b.WriteString("RIFF")
	put(uint32(36 + size))
	b.WriteString("WAVEfmt ")
	put(uint32(16))
	put([]uint16{1, 1})
	put([]uint32{24000, 48000})
	put([]uint16{2, 16})
	b.WriteString("data")
	put(uint32(size))
	return b.Bytes()
}

// What the service says comes out as an mp3 in the folder, through the
// whole treatment.
func TestFinish(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg here")
	}
	sound := bytes.Join([][]byte{tone(60, 9000), tone(25, 0),
		tone(60, 9000), tone(90, 0)}, nil)
	folder := t.TempDir()
	err := finish(row{"komma-endeleg", "Endeleg, <| rein kvint."},
		append(wavHead(len(sound)), sound...), folder)
	if err != nil {
		t.Fatal(err)
	}
	made, err := os.Stat(filepath.Join(folder, "komma-endeleg.mp3"))
	if err != nil || made.Size() < 3000 {
		t.Errorf("made %v, %v", made, err)
	}
}

// Of a lead and a name, the lead and the pause after it are kept, and the
// header tells the new length.
func TestKeepLead(t *testing.T) {
	head := wavHead(0)
	sound := bytes.Join([][]byte{
		tone(10, 0), tone(30, 9000), // a quiet start is no pause
		tone(4, 0), tone(20, 9000), // nor is one inside a word
		tone(25, 0), tone(60, 9000), tone(90, 0),
	}, nil)
	got, err := keepLead(append(head, sound...))
	if err != nil {
		t.Fatal(err)
	}
	const kept = (10 + 30 + 4 + 20 + 25 - 3) * 240 * 2
	if len(got) != 44+kept {
		t.Errorf("%d bytes of sound kept, want %d", len(got)-44, kept)
	}
	if n := binary.LittleEndian.Uint32(got[40:]); n != kept {
		t.Errorf("the header says %d bytes, want %d", n, kept)
	}
	if n := binary.LittleEndian.Uint32(got[4:]); n != 36+kept {
		t.Errorf("the file is said to be %d long, want %d", n, 36+kept)
	}
	if _, err := keepLead(append(head, tone(50, 9000)...)); err == nil {
		t.Error("a line with no pause was cut all the same")
	}
}
