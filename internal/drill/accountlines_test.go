package drill

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gehoer/internal/files"
)

const answersName = documentFolder + "svar.jsonl"

func madeLines(from, to int) string {
	var b strings.Builder
	for i := from; i < to; i++ {
		fmt.Fprintf(&b, `{"time":"2026-12-05T10:00:00Z","n":%d}`+"\n", i)
	}
	return b.String()
}

func packedLog(log string) string {
	return files.PackLines(slices.Values(
		strings.Split(strings.TrimSuffix(log, "\n"), "\n")))
}

func madeDocument(t *testing.T, content map[string]string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"versjon": 1,
		"new": "field", "filer": content})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Two logs with a beginning in common, of any length and packed or not:
// what is shortened is made whole again, line for line, and little more is
// sent than what the other lacks.
func TestShortenedIsMadeWhole(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7))
	for range 200 {
		common := r.IntN(500)
		mine := madeLines(0, common+r.IntN(30))
		theirs := madeLines(0, common) + madeLines(9000, 9000+r.IntN(30))
		plain := mine
		if r.IntN(2) == 0 {
			mine = packedLog(mine)
		}
		if r.IntN(2) == 0 {
			theirs = packedLog(theirs)
		}
		own := map[string]string{answersName: theirs}
		cards := documentFolder + "kort.json"
		if same := r.IntN(3); same > 0 {
			own[cards] = []string{"", "{}", `{"cards":{}}`}[same]
		}
		sent := madeDocument(t, map[string]string{answersName: mine,
			cards: "{}"})
		short, err := Shorten(sent, MarksOf(own))
		if err != nil {
			t.Fatal(err)
		}
		whole, err := short.Whole(own)
		if err != nil {
			t.Fatal(err)
		}
		got, err := FilesIn(whole)
		if err != nil || unpacked(got[answersName]) != plain ||
			got[cards] != "{}" ||
			!strings.Contains(string(whole), `"new":"field"`) {
			t.Fatalf("not whole again: %v, %s", err, whole)
		}
		rest, _ := FilesIn(short.Document)
		if _, sent := rest[cards]; sent == (own[cards] == "{}") {
			t.Errorf("the cards sent: %v, there: %q", sent, own[cards])
		}
		lacks := countLines(plain) - common
		theirNew := countLines(theirs) - common
		if n := countLines(rest[answersName]); n > lacks+2*theirNew {
			t.Errorf("%d lines sent, %d are lacking and %d are theirs",
				n, lacks, theirNew)
		}
	}
}

// What does not begin as it is said to is never put together.
func TestOtherBeginning(t *testing.T) {
	const cards = documentFolder + "kort.json"
	own := map[string]string{answersName: madeLines(0, 10), cards: "{}"}
	sent := madeDocument(t, map[string]string{
		answersName: madeLines(0, 12), cards: "{}"})
	short, err := Shorten(sent, MarksOf(own))
	if err != nil || short.Begins[answersName].Lines != 10 {
		t.Fatalf("%+v, %v", short.Begins, err)
	}
	changed := map[string]string{answersName: strings.Replace(
		own[answersName], `"n":3}`, `"n":4}`, 1), cards: "{}"}
	for name, other := range map[string]map[string]string{
		"changed": changed, "gone": {},
		"shorter":       {answersName: madeLines(0, 9), cards: "{}"},
		"another card":  {answersName: madeLines(0, 10), cards: "[]"},
		"without cards": {answersName: madeLines(0, 10)},
	} {
		if _, err := short.Whole(other); !errors.Is(err,
			ErrOtherBeginning) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, lines := range []int{0, -1, 1 << 40} {
		s := short
		s.Begins = maps.Clone(s.Begins)
		s.Begins[answersName] = Mark{lines, short.Begins[answersName].Sum}
		if _, err := s.Whole(own); !errors.Is(err, ErrOtherBeginning) {
			t.Errorf("%d lines: %v", lines, err)
		}
	}
	// marks made with ill will: all is sent
	for _, marks := range [][]Mark{{{-1, "x"}}, {{5, "x"}, {5, "x"}},
		{{12, "x"}}} {
		s, err := Shorten(sent, Marks{answersName: marks})
		if err != nil || len(s.Begins) != 0 {
			t.Errorf("%v: %v, %v", marks, s.Begins, err)
		}
	}
}
