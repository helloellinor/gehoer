package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gehoer/internal/game"
)

// Making recordings here, in place of packaging/stemme.py: the same
// voices, pace, pitch and treatment, so a new line sounds like the old
// ones. TestAsInStemme holds the two to it.

const recordings = "assets/stemme"

// speaker is a voice, by the service's name for it.
type speaker string

const (
	finn   speaker = "nb-NO-FinnNeural"
	andrew speaker = "en-US-AndrewNeural" // the en- lines
	yves   speaker = "fr-FR-YvesNeural"   // the fr- lines
)

// speakerOf is the voice of a line, by its file's name.
func speakerOf(slug string) speaker {
	switch {
	case strings.HasPrefix(slug, "en-"):
		return andrew
	case strings.HasPrefix(slug, "fr-"):
		return yves
	}
	return finn
}

// locale is the language and country a voice is made for: nb-NO.
func (s speaker) locale() string { return string(s)[:5] }

// language is the voice's language, as the lexicon has it: nb.
func (s speaker) language() string { return string(s)[:2] }

const (
	// a touch slower and lower: close, not reading
	rate, pitch = "-6%", "-3Hz"
	// startOnWord takes away the quiet before the first word
	startOnWord = "silenceremove=start_periods=1:" +
		"start_threshold=-40dB:start_silence=0.005"
)

// treatment is what ffmpeg does to the voice, in turn.
var treatment = []string{
	"highpass=f=50",
	"equalizer=f=110:t=q:w=0.9:g=3.5", // chest
	"equalizer=f=420:t=q:w=1.2:g=-2",  // less box
	"equalizer=f=3200:t=q:w=1.5:g=-2", // softer edge
	"equalizer=f=9000:t=q:w=1:g=1.5",  // breath
	"acompressor=threshold=-22dB:ratio=3:attack=4:release=140:makeup=2",
	"aecho=0.85:0.5:28|55:0.08|0.05", // a small warm room
	"apad=pad_dur=0.12",
	"loudnorm=I=-15:TP=-1.5:LRA=7",
}

// atOnce are the lines said together with a sound, which start on the
// word. A single word does too, and praise that leads into a name.
var atOnce = map[string]bool{"feil": true, "kjapp-deg": true,
	"en-wrong": true, "en-hurry-up": true,
	"fr-faux": true, "fr-plus-vite": true}

// startsOnWord reports whether a line is to have no quiet before it.
func startsOnWord(slug, line string) bool {
	return atOnce[slug] || !strings.Contains(line, " ") ||
		strings.Contains(line, " <| ")
}

// missing are the lines with no recording, each its file's name and its
// words, in the order of the list.
func missing() ([]row, error) {
	var out []row
	for _, l := range game.VoiceLines() {
		slug, text, _ := strings.Cut(l, "\t")
		_, err := os.Stat(filepath.Join(recordings, slug+".mp3"))
		if errors.Is(err, os.ErrNotExist) {
			out = append(out, row{slug, text})
		} else if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// recordMissing makes every missing recording through Azure. With dry it
// only prints the requests, and needs no key. It goes on past a line that
// fails, which is then still missing for the next run.
func recordMissing(dry bool) error {
	lex, err := readLexicon()
	if err != nil {
		return err
	}
	lines, err := missing()
	if err != nil {
		return err
	}
	var failed []error
	for _, l := range lines {
		// the whole sentence is said, the mark in it taken out
		text := strings.Replace(l.Text, " <| ", " ", 1)
		request, err := ssml(speakerOf(l.Slug), text, lex)
		if strings.Contains(l.Text, " | ") {
			err = errors.New("a word cut from the end of a " +
				"sentence: only stemme.py does that")
		}
		if err == nil && dry {
			fmt.Printf("%s\n  %s\n", l.Slug, request)
			continue
		}
		if err == nil {
			err = record(l, request)
		}
		if err != nil {
			failed = append(failed,
				fmt.Errorf("%s: %w", l.Slug, err))
			continue
		}
		fmt.Println(l.Slug)
		time.Sleep(time.Second / 2) // not to be turned away
	}
	return errors.Join(failed...)
}

// record makes the recording of one line and puts it in its place.
func record(l row, request string) error {
	wav, err := azure(request)
	if err != nil {
		return err
	}
	return finish(l, wav, recordings)
}

// finish makes what the service said into a recording of the game's, and
// puts it in the folder given, whole or not at all.
func finish(l row, wav []byte, folder string) (err error) {
	if strings.Contains(l.Text, " <| ") {
		if wav, err = keepLead(wav); err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp("", "voice-line")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	spoken := filepath.Join(dir, "spoken.wav")
	treated := filepath.Join(dir, "treated.mp3")
	if err := os.WriteFile(spoken, wav, 0o644); err != nil {
		return err
	}
	err = ffmpeg(spoken, strings.Join(treatment, ","), treated)
	if err == nil && startsOnWord(l.Slug, l.Text) {
		trimmed := filepath.Join(dir, "trimmed.mp3")
		err = ffmpeg(treated, startOnWord, trimmed)
		treated = trimmed
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(treated)
	if err != nil {
		return err
	}
	out := filepath.Join(folder, l.Slug+".mp3")
	return os.WriteFile(out, data, 0o644)
}

// ffmpeg puts one sound file through a filter into an mp3, packed as every
// recording of the game is.
func ffmpeg(from, filter, to string) error {
	cmd := exec.Command("ffmpeg", "-v", "error", "-y", "-i", from,
		"-af", filter, "-ar", "44100", "-ac", "1",
		"-c:a", "libmp3lame", "-q:a", "3", to)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, b)
	}
	return nil
}

// keepLead keeps what is said before the name: of «Bra, rein kvint.» only
// «Bra,» and the pause its comma makes. The pause is the longest quiet in
// the sentence; the cut is just before the voice begins again.
func keepLead(wav []byte) ([]byte, error) {
	// the header of a WAV file ends with «data» and the size of the sound
	at := bytes.Index(wav, []byte("data"))
	if at < 0 || at+8 > len(wav) {
		return nil, errors.New("no sound in the WAV file")
	}
	head, sound := wav[:at+8], wav[at+8:]
	const (
		perSecond = 24000
		step      = perSecond / 100 // a hundredth of a second
	)
	var loud []float64
	for i := 0; i+2*step <= len(sound); i += 2 * step {
		sum := 0.0
		for j := i; j < i+2*step; j += 2 {
			// a sample is two bytes, the lower first
			s := float64(int16(binary.LittleEndian.Uint16(
				sound[j:])))
			sum += s * s
		}
		loud = append(loud, math.Sqrt(sum/step))
	}
	end, longest := pauseEnd(loud)
	if longest < 8 {
		return nil, errors.New("no pause after the comma")
	}
	// three hundredths before the name, as stemme.py cuts it
	keep := sound[:(end-3)*step*2]
	out := bytes.Clone(head)
	binary.LittleEndian.PutUint32(out[at+4:], uint32(len(keep)))
	binary.LittleEndian.PutUint32(out[4:], uint32(at+len(keep)))
	return append(out, keep...), nil
}

// pauseEnd finds the longest quiet between two sounds: where it ends and
// how long it is, counted in the steps of loud. Quiet is a fiftieth of the
// loudest.
func pauseEnd(loud []float64) (end, longest int) {
	limit := 0.0
	for _, l := range loud {
		limit = max(limit, l/50)
	}
	begun, still := false, 0
	for i, l := range loud {
		if l <= limit {
			still++
			continue
		}
		if begun && still > longest {
			end, longest = i, still
		}
		begun, still = true, 0
	}
	return end, longest
}
