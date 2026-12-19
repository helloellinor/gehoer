package drill

import (
	"slices"
	"testing"
	"time"

	"gehoer/internal/localization"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// deck makes a store holding a card for each id, due at its time.
func deck(due map[string]time.Time) *CardStore {
	c := &CardStore{Cards: map[string]fsrs.Card{}}
	for id, t := range due {
		c.Cards[id] = fsrs.Card{Due: t}
	}
	return c
}

// NextDue gives the card due the longest, among the usable ones whose
// due time is not after now; on a tie, the smaller id.
func TestNextDue(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	r5 := Card{Kind: KindInterval, Shape: R5}.ID()
	r8 := Card{Kind: KindInterval, Shape: R8}.ID()
	s3 := Card{Kind: KindInterval, Shape: S3}.ID()
	bass := Card{Kind: KindInterval, Shape: R5, Bass: true}.ID()
	rhythm := RhythmCardID(RhythmCard{Task: rhythmTasks[0],
		Bars: [2][]int{{0}}})
	tests := []struct {
		name string
		due  map[string]time.Time
		want string // "" when no card is due
	}{
		{"empty deck", nil, ""},
		{"none due", map[string]time.Time{
			r5: now.Add(time.Hour),
			r8: now.Add(time.Nanosecond),
		}, ""},
		{"due exactly now", map[string]time.Time{
			r5: now,
			r8: now.Add(time.Nanosecond),
		}, r5},
		{"all due: the oldest", map[string]time.Time{
			r5: now.Add(-time.Hour),
			r8: now.Add(-48 * time.Hour),
			s3: now,
		}, r8},
		{"some due", map[string]time.Time{
			r5: now.Add(time.Minute),
			r8: now.Add(-time.Minute),
		}, r8},
		// ids compare as text: "0/11/0" (the octave) before
		// "0/6/0" (the fifth); it only has to be the same each time
		{"tie: the smaller id", map[string]time.Time{
			r5:   now.Add(-time.Hour),
			r8:   now.Add(-time.Hour),
			bass: now.Add(-time.Hour),
		}, r8},
		{"tie: the bass mark after the treble", map[string]time.Time{
			bass: now.Add(-time.Hour),
			r5:   now.Add(-time.Hour),
		}, r5},
		{"unusable cards are never asked", map[string]time.Time{
			"0/99/0":  now.Add(-72 * time.Hour),
			"nonsens": now.Add(-72 * time.Hour),
			r5:        now.Add(-time.Hour),
		}, r5},
		{"only unusable cards", map[string]time.Time{
			"0/99/0": now.Add(-time.Hour),
		}, ""},
		{"a rhythm card is a card", map[string]time.Time{
			rhythm: now.Add(-2 * time.Hour),
			r5:     now.Add(-time.Hour),
		}, rhythm},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := deck(tt.due).NextDue(now)
			if got != tt.want || ok != (tt.want != "") {
				t.Fatalf("NextDue = %q, %v; want %q, %v",
					got, ok, tt.want, tt.want != "")
			}
		})
	}
}

// Known gives the shapes of one kind met in one clef, whatever the
// style, each once, in order.
func TestKnown(t *testing.T) {
	BuildShapes(localization.NewNynorskLocalization("C", "dur"))
	id := func(k Kind, shape int, st Style, bass, circle bool) string {
		return Card{k, shape, st, bass, circle}.ID()
	}
	rhythm := RhythmCardID(RhythmCard{Task: rhythmTasks[0],
		Bars: [2][]int{{0}}})
	mixed := []string{
		id(KindInterval, R8, StyleUp, false, false),
		id(KindInterval, R5, StyleUp, false, false),
		id(KindInterval, R5, StyleDown, false, false),
		id(KindInterval, R5, StyleTogether, false, false),
		id(KindInterval, V2, StyleUp, true, false),
		id(KindChord, minor, StyleTogether, false, false),
		id(KindDegree, 4, StyleUp, false, false),
		id(KindDegree, 3, StyleUp, false, true),
		id(KindDegree, 5, StyleUp, true, true),
		"0/99/0",  // no such interval
		"1/0/0/k", // a circle mark on a chord
		rhythm,
	}
	tests := []struct {
		name   string
		ids    []string
		kind   Kind
		bass   bool
		circle bool
		want   []int
	}{
		{"empty deck", nil, KindInterval, false, false, nil},
		{"treble intervals, each once, sorted", mixed,
			KindInterval, false, false, []int{R5, R8}},
		{"bass intervals", mixed, KindInterval, true, false,
			[]int{V2}},
		{"chords", mixed, KindChord, false, false, []int{minor}},
		{"a chord in the bass: none", mixed, KindChord, true,
			false, nil},
		{"degrees", mixed, KindDegree, false, false, []int{4}},
		{"circle", mixed, KindDegree, false, true, []int{3}},
		{"circle in the bass", mixed, KindDegree, true, true,
			[]int{5}},
		{"scales: none met", mixed, KindScale, false, false, nil},
		{"rhythm is no shape", mixed, KindRhythm, false, false,
			nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			due := map[string]time.Time{}
			for _, id := range tt.ids {
				due[id] = time.Time{}
			}
			got := deck(due).Known(tt.kind, tt.bass, tt.circle)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("Known = %v, want %v", got, tt.want)
			}
		})
	}
}
