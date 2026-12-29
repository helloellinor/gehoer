package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"gehoer/internal/drill"
)

// Documents full of tiny entries are refused, sent whole or not, and the
// account keeps what it had. The device keeps its own, as with all that is
// too large.
func TestTooManyEntries(t *testing.T) {
	for _, kind := range tinyKinds {
		if kind == "lines" {
			continue // these have maxLogLines
		}
		t.Run(kind, func(t *testing.T) {
			x, session := newMerger(t)
			had := map[string]string{progressKey: `{"xp":7}`}
			x.keep(session, had)
			sent := string(tinyDocument(t, kind, "a", maxSize))
			w := x.do("PUT", "/gehoer-lagring/framgang", session, sent)
			x.wantStatus("whole", w, http.StatusRequestEntityTooLarge)
			_, err := readAdded([]byte(gzipped(t, []byte(asJSON(t,
				drill.Shortened{Document: []byte(sent)})))))
			outside := kind == "files" || kind == "rest"
			if (err != nil) != outside {
				t.Errorf("as lines that are new: %v", err)
			}
			if !tooManyEntries([]byte(sent)) {
				t.Error("it is not counted as too many")
			}
			if xp := progressOf(t, x.held(session)).XP; xp != 7 {
				t.Errorf("the account has %d points", xp)
			}
		})
	}
}

// Nor can they be put together from several, each small enough.
func TestTooManyEntriesTogether(t *testing.T) {
	x, first := newMerger(t)
	second := x.oneMore(first)
	account := x.accountOf(first)
	for i := range 8 {
		best := make([]string, mostEntries/3)
		for j := range best {
			best[j] = fmt.Sprintf(`"%d-%d":1`, i, j)
		}
		files := map[string]string{progressKey: fmt.Sprintf(
			`{"xp":%d,"best":{%s}}`, i+1, strings.Join(best, ","))}
		x.s.hits = map[string][]time.Time{}
		w := x.do("PUT", "/gehoer-lagring/framgang",
			[]string{first, second}[i%2],
			map[string]any{"versjon": 1, "filer": files})
		if w.Code >= 500 {
			t.Fatalf("upload %d: %d", i, w.Code)
		}
		data, err := os.ReadFile(x.s.progressFile(account))
		if err != nil {
			t.Fatal(err)
		}
		if tooManyEntries(data) {
			t.Fatalf("after upload %d the account has too many", i)
		}
	}
}

// Whoever has met everything there is to learn, in every style, and has
// taken a test each week for fifty years, has far fewer.
func TestNobodyHasTooManyEntries(t *testing.T) {
	drill.BuildShapes()
	cards, best := map[string]any{}, map[string]int{}
	due := "2126-12-28T10:00:00.123456789+01:00"
	for p, program := range drill.BuildPrograms() {
		for n, lesson := range program.Lessons {
			best[fmt.Sprintf("%d/%d", p, n)] = 100
			for _, shape := range lesson.Choices {
				for style := range 10 {
					for _, mark := range []string{"", "/f", "/s",
						"/f/s"} {
						id := fmt.Sprintf("%d/%d/%d%s", program.Kind,
							shape, style, mark)
						cards[id] = map[string]any{"Due": due,
							"Stability": 1.5, "Difficulty": 1.5,
							"ScheduledDays": 1, "Reps": 9, "Lapses": 1,
							"State": 2, "LastReview": due,
							"RemainingSteps": 1}
					}
				}
			}
		}
	}
	tests := make([]drill.WeeklyTest, 52*50)
	for i := range tests {
		tests[i] = drill.WeeklyTest{Day: "2126-12-28", Right: 9,
			Total: 20, Answers: make([]drill.WeeklyTestAnswer, 20)}
	}
	d := document{files: map[string]string{
		cardsKey: asJSON(t, map[string]any{"cards": cards}),
		progressKey: asJSON(t, map[string]any{"xp": 1, "best": best,
			"scores": best, "medals": best, "scaleSteps": best,
			"weeklyTests": tests})}}
	n := 0
	for _, text := range d.files {
		n += strings.Count(text, ",")
	}
	t.Logf("%d cards, %d entries in all", len(cards), n)
	if len(cards) < 500 || n > mostEntries {
		t.Errorf("%d cards and %d entries; %d are let in", len(cards), n,
			mostEntries)
	}
}

func TestCommasOutside(t *testing.T) {
	for text, want := range map[string]int{
		`{}`: 0, `{"a":1,"b":2}`: 1, `{"a,b":"c,d"}`: 0,
		`{"a\",":1,"b":2}`: 1, `{"a\\":1,"b":"\\\",,"}`: 1,
		`[1,2,[3,4]]`: 3, `"never ended, `: 0, `"\`: 0,
	} {
		if n := commasOutside([]byte(text)); n != want {
			t.Errorf("%s: %d, want %d", text, n, want)
		}
	}
}
