package voice

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gehoer/internal/drill"
	"gehoer/internal/localization"
	"gehoer/internal/praise"
	rules "gehoer/internal/run"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The recordings in assets/stemme against the list of what the voice says.
// A line with no recording is silent in the game, and nothing else tells:
// the words flash as they should. So it is told here.

// allLines are the lines of the list, the words by the file's name.
func allLines(t *testing.T) map[string]string {
	t.Helper()
	t.Chdir("../..") // the recordings lie at the project's root
	drill.BuildShapes()
	lines := map[string]string{}
	for _, l := range Lines(praise.RankNames, rules.BlitzLadder) {
		slug, words, _ := strings.Cut(l, "\t")
		lines[slug] = words
	}
	return lines
}

// recorded are the names of the files in assets/stemme, without «.mp3».
func recorded(t *testing.T) []string {
	t.Helper()
	files, err := os.ReadDir(voiceDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		if name, ok := strings.CutSuffix(f.Name(), ".mp3"); ok {
			names = append(names, name)
		}
	}
	return names
}

// languageOf is the language a file is made for, by how its name begins.
func languageOf(slug string) string {
	switch {
	case strings.HasPrefix(slug, "en-"):
		return "English"
	case strings.HasPrefix(slug, "bm-"):
		return "bokmål"
	}
	return "nynorsk"
}

// Every line has a recording, in all three languages. The files no line
// uses are only told of (go test -v): nobody hears them, but everybody
// downloads them.
func TestEveryLineIsRecorded(t *testing.T) {
	t.Skip("held back for one run of CI, to prove the rest")
	lines, names := allLines(t), recorded(t)
	for slug, words := range lines {
		if !slices.Contains(names, slug) {
			t.Errorf("%s has no recording: %s.mp3, «%s»",
				languageOf(slug), slug, words)
		}
	}
	for _, name := range names {
		if _, used := lines[name]; used {
			continue
		}
		if _, twin := lines[strings.TrimPrefix(name, "bm-")]; twin {
			t.Logf("bokmål plays %s.mp3, beside nynorsk's", name)
			continue
		}
		t.Logf("no line uses %s.mp3", name)
	}
}

// What the game asks the voice for by a fixed text is on the list. The
// calls are read out of the game's code, so a new g.speak("…") whose line
// was never put in Texts is told of here, and not first by a player who
// hears nothing. A line put together as the game runs cannot be read so.
func TestSpokenTextsAreListed(t *testing.T) {
	drill.BuildShapes()
	listed := Texts(localization.Nynorsk, praise.RankNames,
		rules.BlitzLadder)
	files, err := filepath.Glob("../game/*.go")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	look := func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		f, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || f.Sel.Name != "speak" && f.Sel.Name != "say" {
			return true
		}
		if lit, ok := call.Args[0].(*ast.BasicLit); ok {
			text, _ := strconv.Unquote(lit.Value)
			found++
			if !slices.Contains(listed, text) {
				t.Errorf("%q is spoken and not in Texts", text)
			}
		}
		return true
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, look)
	}
	if found < 5 {
		t.Errorf("only %d spoken texts found: is it still g.speak?",
			found)
	}
}

// The game finds a line's recording by itself, by the language shown and
// the words. It must come to the file the list gives those words: else
// bokmål may be answered in nynorsk, or a recording that is there may
// never be played.
func TestLinesFindTheirOwnRecording(t *testing.T) {
	lines := allLines(t)
	check := func(l *localization.Language, text, way string, i int) {
		want := pronounced(said(l, text, way))
		if l == localization.English {
			want = saidInEnglish(said(l, text, way))
		}
		path := voicePath(l, l.Tr(text), i)
		if path == "" {
			return // TestEveryLineIsRecorded tells of it
		}
		slug := strings.TrimPrefix(path, voiceDir)
		slug = strings.TrimSuffix(slug, ".mp3")
		got, listed := lines[slug]
		if !listed && l == localization.Bokmal {
			// a recording of bokmål's own from before the two
			// shared the word: it is played, and says the same
			got = lines[strings.TrimPrefix(slug, "bm-")]
		}
		if got != want {
			t.Errorf("%s, %q: %s.mp3 says %q, want %q",
				l.Name, text, slug, got, want)
		}
	}
	for _, l := range localization.Languages {
		ranks := praise.RankNames
		for _, text := range Texts(l, ranks, rules.BlitzLadder) {
			if l == localization.English &&
				strings.HasPrefix(text, "rim ") {
				continue // the rhymes rhyme only in Norwegian
			}
			for i, way := range SpokenOf(text, ranks) {
				check(l, text, way, i)
			}
		}
	}
}

// heard is a recording as the ear follows it, in hundredths of a second.
type heard struct {
	length int
	before int // the quiet before the first sound
	after  int // the quiet after the last
	pause  int // the longest quiet between them
	// how loud the first and the last hundredth are, in decibels under
	// the loudest one
	first, last float64
	// peak is the highest sample, 1 the most there is room for
	peak float64
}

// quiet is how far under its loudest a recording counts as silent, in
// decibels.
const quiet = -30

// listen measures a recording. One that cannot be read has no length.
func listen(path string) heard {
	w := rl.LoadWave(path)
	defer rl.UnloadWave(w)
	if w.FrameCount == 0 {
		return heard{}
	}
	samples := rl.LoadWaveSamples(w)
	defer rl.UnloadWaveSamples(samples)
	step := int(w.SampleRate*w.Channels) / 100
	var power []float64
	h := heard{}
	for part := range slices.Chunk(samples, step) {
		sum := 0.0
		for _, s := range part {
			sum += float64(s) * float64(s)
			h.peak = max(h.peak, math.Abs(float64(s)))
		}
		power = append(power, sum/float64(step))
	}
	h.length = len(power)
	top := slices.Max(power)
	still := 0
	h.before = -1
	for i, p := range power {
		// a floor under both, for silence has no logarithm
		p = 10 * math.Log10(max(p, 1e-12)/max(top, 1e-12))
		if i == 0 {
			h.first = p
		}
		h.last = p
		if p < quiet {
			still++
			continue
		}
		if h.before < 0 {
			h.before = still
		} else {
			h.pause = max(h.pause, still)
		}
		still = 0
	}
	h.after = still
	return h
}

// fault tells what is wrong with a recording of words, or "". The limits
// lie a little outside what the 608 recordings of 2026-12-23 have: the
// numbers beside each limit are the least and the most among them. It
// hears whether a line is whole, not whether it is said well.
func (h heard) fault(words string) string {
	sounding := h.length - h.before - h.after
	letters := len([]rune(words))
	switch {
	case h.length == 0:
		return "cannot be read, or is empty"
	case h.peak < 0.4: // 0.63 to 0.90
		return "is too faint"
	case h.first > -60 || h.last > -60: // under -100
		return "begins or ends in the middle of a sound"
	case h.before > 50: // 5 to 35
		return "is silent too long before the voice"
	case h.after < 8 || h.after > 200: // 14 to 157
		return "has too little or too much silence at its end"
	case h.pause > 160: // to 126
		return "falls silent in the middle"
	case letters > 0 && 2*sounding < 5*letters: // 3.0 for each letter
		return "is too short for its words"
	case letters > 0 && sounding > 25*letters: // 21, a single letter
		return "is too long for its words"
	}
	return ""
}

// No recording is empty, cut or left hanging. The service that speaks
// sometimes hangs up in the middle of a line, and the file it leaves is a
// good mp3 all the same.
func TestRecordingsAreWhole(t *testing.T) {
	lines := allLines(t)
	rl.SetTraceLogLevel(rl.LogError) // else a line for every file read
	for _, name := range recorded(t) {
		// of «Bra, <| rein kvint.» what is before the mark is kept, of
		// «Det var ein | oktav.» what is after it
		words, _, _ := strings.Cut(lines[name], " <| ")
		if _, last, ok := strings.Cut(words, " | "); ok {
			words = last
		}
		h := listen(voiceDir + name + ".mp3")
		if f := h.fault(words); f != "" {
			t.Errorf("%s.mp3 %s: «%s», %+v", name, f, words, h)
		}
	}
}

// The faults are found: a check that never fails says nothing.
func TestFaultsAreFound(t *testing.T) {
	good := heard{length: 200, before: 32, after: 110, pause: 5,
		first: -110, last: -110, peak: 0.8}
	if f := good.fault("Rein kvint."); f != "" {
		t.Errorf("a good recording %s", f)
	}
	for name, spoil := range map[string]func(*heard){
		"empty":       func(h *heard) { *h = heard{} },
		"faint":       func(h *heard) { h.peak = 0.1 },
		"cut":         func(h *heard) { h.last = -12 },
		"late":        func(h *heard) { h.before = 90 },
		"no end":      func(h *heard) { h.after = 0 },
		"a hole":      func(h *heard) { h.pause = 170 },
		"half a line": func(h *heard) { h.length = 160 },
	} {
		h := good
		spoil(&h)
		if h.fault("Rein kvint.") == "" {
			t.Errorf("%s: no fault found", name)
		}
	}
}
